package core

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"crypto/sha256"

	"github.com/ameshkov/dnscrypt/v2"
	"github.com/miekg/dns"
	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"
)

func echo(w dns.ResponseWriter, q *dns.Msg) { w.WriteMsg(answer(q, "192.0.2.7")) }

type echoCrypt struct{}

func (echoCrypt) ServeDNS(w dnscrypt.ResponseWriter, q *dns.Msg) error {
	r := answer(q, "192.0.2.7")
	if strings.HasPrefix(q.Question[0].Name, "big.") {
		for range 100 {
			r.Answer = append(r.Answer, r.Answer[0])
		}
	}
	return w.WriteMsg(r)
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func localServers(t *testing.T) (map[Protocol]Server, *tls.Config, *atomic.Int32) {
	web := httptest.NewUnstartedServer(http.HandlerFunc(serveDoH))
	web.EnableHTTP2 = true
	web.StartTLS()
	t.Cleanup(web.Close)
	certificate := web.TLS.Certificates[0]
	pool := x509.NewCertPool()
	pool.AddCert(web.Certificate())

	udp := must(net.ListenPacket("udp4", "127.0.0.1:0"))
	simple := &dns.Server{PacketConn: udp, Handler: dns.HandlerFunc(echo)}
	go simple.ActivateAndServe()
	secure := &dns.Server{Listener: must(tls.Listen("tcp4", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{certificate}})), Handler: dns.HandlerFunc(echo)}
	go secure.ActivateAndServe()

	doq := must(quic.ListenAddr("127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{certificate}, NextProtos: []string{"doq"}}, nil))
	go serveDoQ(doq)
	h3udp := must(net.ListenPacket("udp4", "127.0.0.1:0"))
	h3 := &http3.Server{Handler: http.HandlerFunc(serveDoH), TLSConfig: http3.ConfigureTLSConfig(&tls.Config{Certificates: []tls.Certificate{certificate}})}
	go h3.Serve(h3udp)

	config := must(dnscrypt.GenerateResolverConfig("example.org", nil))
	crypt := &dnscrypt.Server{ProviderName: config.ProviderName, ResolverCert: must(config.CreateCert()), Handler: echoCrypt{}}
	cryptUDP := must(net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}))
	cryptTCP := must(net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: cryptUDP.LocalAddr().(*net.UDPAddr).Port}))
	go crypt.ServeUDP(cryptUDP)
	go crypt.ServeTCP(cryptTCP)

	relayed := &atomic.Int32{}
	relay := must(net.ListenPacket("udp4", "127.0.0.1:0"))
	go serveRelay(relay, relayed)

	t.Cleanup(func() {
		simple.Shutdown()
		secure.Shutdown()
		doq.Close()
		h3.Close()
		relay.Close()
	})
	sum := sha256.Sum256(web.Certificate().RawTBSCertificate)
	hash := []string{hex.EncodeToString(sum[:])}
	return map[Protocol]Server{
		Plain:    {Protocol: Plain, Address: udp.LocalAddr().String()},
		DoH:      {Protocol: DoH, URL: web.URL + "/dns-query", Hashes: hash},
		DoH3:     {Protocol: DoH3, URL: "https://example.com/dns-query", Address: h3udp.LocalAddr().String()},
		DoT:      {Protocol: DoT, Host: "example.com", Address: secure.Listener.Addr().String()},
		DoQ:      {Protocol: DoQ, Host: "example.com", Address: doq.Addr().String(), Hashes: hash},
		DNSCrypt: {Protocol: DNSCrypt, Address: cryptUDP.LocalAddr().String(), Provider: config.ProviderName, PublicKey: config.PublicKey},
		Relay:    {Protocol: Relay, Address: relay.LocalAddr().String()},
	}, &tls.Config{RootCAs: pool}, relayed
}

func serveDoH(w http.ResponseWriter, r *http.Request) {
	q := new(dns.Msg)
	body, _ := io.ReadAll(r.Body)
	if q.Unpack(body) != nil {
		http.Error(w, "", http.StatusBadRequest)
		return
	}
	data, _ := answer(q, "192.0.2.7").Pack()
	w.Write(data)
}

func serveDoQ(l *quic.Listener) {
	for {
		c, err := l.Accept(context.Background())
		if err != nil {
			return
		}
		go func() {
			for {
				stream, err := c.AcceptStream(context.Background())
				if err != nil {
					return
				}
				data, _ := readFrame(stream)
				q := new(dns.Msg)
				q.Unpack(data)
				reply, _ := answer(q, "192.0.2.7").Pack()
				stream.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(reply))), reply...))
				stream.Close()
			}
		}()
	}
}

func serveRelay(l net.PacketConn, count *atomic.Int32) {
	buf := make([]byte, 4096)
	for {
		n, from, err := l.ReadFrom(buf)
		if err != nil {
			return
		}
		if n < 28 || hex.EncodeToString(buf[:10]) != "ffffffffffffffff0000" {
			continue
		}
		count.Add(1)
		c, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IP(append([]byte{}, buf[10:26]...)), Port: int(binary.BigEndian.Uint16(buf[26:28]))})
		if err != nil {
			continue
		}
		c.SetDeadline(time.Now().Add(time.Second))
		c.Write(buf[28:n])
		reply := make([]byte, 4096)
		if n, err := c.Read(reply); err == nil {
			l.WriteTo(reply[:n], from)
		}
		c.Close()
	}
}

func TestEveryProtocolAnswers(t *testing.T) {
	servers, tlsConfig, relayed := localServers(t)
	q := new(dns.Msg).SetQuestion("a.example.", dns.TypeA)
	for protocol, s := range servers {
		if protocol == Relay {
			continue
		}
		s.Name = string(protocol)
		up, err := Open(s, nil, Path{TLS: tlsConfig})
		if err != nil {
			t.Fatal(protocol, err)
		}
		for range 3 {
			r, err := up.Ask(t.Context(), q)
			if err != nil || len(r.Answer) != 1 || r.Id != q.Id {
				t.Fatal(protocol, err, r)
			}
		}
		up.Close()
		if r, err := up.Ask(t.Context(), q); protocol != DoH3 && (err != nil || len(r.Answer) != 1) {
			t.Fatal(protocol, "after close", err)
		}
	}
	crypt, relay := servers[DNSCrypt], servers[Relay]
	crypt.Name, relay.Name = "c", "r"
	for _, crypt.NoPadding = range []bool{false, true} {
		up, err := Open(crypt, &relay, Path{})
		if err != nil {
			t.Fatal(err)
		}
		before := relayed.Load()
		if _, err := up.Ask(t.Context(), q); err != nil || relayed.Load() != before+2 {
			t.Fatal("relay", err, relayed.Load()-before)
		}
	}
	up, _ := Open(crypt, nil, Path{})
	if r, err := up.Ask(t.Context(), new(dns.Msg).SetQuestion("big.example.", dns.TypeA)); err != nil || len(r.Answer) != 101 {
		t.Fatal("tcp after a truncated answer", err, r)
	}
}

func TestWrongHashIsRefused(t *testing.T) {
	servers, tlsConfig, _ := localServers(t)
	for _, protocol := range []Protocol{DoH, DoT, DoQ, DoH3} {
		s := servers[protocol]
		s.Name, s.Hashes = "x", []string{strings.Repeat("ab", 32)}
		up, err := Open(s, nil, Path{TLS: tlsConfig})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := up.Ask(t.Context(), new(dns.Msg).SetQuestion("a.example.", dns.TypeA)); err == nil {
			t.Error(protocol, "answered")
		}
	}
}

func TestStamps(t *testing.T) {
	for _, s := range []Server{
		{Protocol: Plain, Address: "8.8.8.8"}, {Protocol: Plain, Address: "[2001:4860:4860::8888]:5353", DNSSEC: true},
		{Protocol: DoH, URL: "https://dns.example.com:8443/dns-query/abc", Address: "192.0.2.1:8443", Hashes: []string{strings.Repeat("ab", 32)}},
		{Protocol: DoH, URL: "https://dns.example.com/dns-query"},
		{Protocol: DoT, Host: "dns.example.com", Address: "192.0.2.1"}, {Protocol: DoQ, Host: "dns.example.com"},
		{Protocol: DNSCrypt, Address: "192.0.2.1:8443", Provider: "2.dnscrypt-cert.example.com", PublicKey: strings.Repeat("cd", 32)},
		{Protocol: Relay, Address: "192.0.2.1"}, {Protocol: Relay, Address: "[2001:db8::1]:8443"},
	} {
		s.Name = "x"
		text, err := s.Stamp()
		if err != nil {
			t.Fatal(s, err)
		}
		back, err := FromStamp(text)
		back.Name = "x"
		if a, b := must(back.Stamp()), text; err != nil || a != b || back.Protocol != s.Protocol || back.Address != s.Address || back.URL != s.URL || back.Host != s.Host {
			t.Errorf("%+v\n%+v %v", s, back, err)
		}
	}
	for _, bad := range []string{"", "sdns://", "sdns://gQ", "https://a.b", "sdns://AQ", "sdns://AgcAAAAAAAAABzEuMC4wLjGg"} {
		if _, err := FromStamp(bad); err == nil {
			t.Error(bad)
		}
	}
	list := ParseServerList("# title\n\n## one\nAbout it\n\n" + must(Server{Name: "x", Protocol: Plain, Address: "8.8.8.8"}.Stamp()) + "\n\n## bad\nsdns://zz\n## two\nsdns://gQ8xNjMuMTcyLjE4MC4xMjU\n")
	if len(list) != 2 || list[0].About != "About it" || list[1].Server.Protocol != Relay {
		t.Fatalf("%+v", list)
	}
}

func alone(t *testing.T, mode Mode) (*Engine, map[Protocol]Server) {
	servers, tlsConfig, _ := localServers(t)
	dir := t.TempDir()
	if err := (Config{Standalone: true, On: true, Mode: mode}).Save(dir); err != nil {
		t.Fatal(err)
	}
	e, err := NewEngine(dir, network(func(_ context.Context, q *dns.Msg) (*dns.Msg, error) { return answer(q, "203.0.113.9"), nil }), tlsConfig, func() {}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for protocol, s := range servers {
		s.ID, s.Name = string(protocol), string(protocol)
		servers[protocol] = s
	}
	return e, servers
}

func resolved(e *Engine, name string) string {
	r := e.Resolve(context.Background(), new(dns.Msg).SetQuestion(name+".", dns.TypeA))
	if len(r.Answer) == 0 {
		return dns.RcodeToString[r.Rcode]
	}
	return r.Answer[0].(*dns.A).A.String()
}

func TestRulesChooseTheServer(t *testing.T) {
	e, servers := alone(t, Protect)
	dead := Server{ID: "dead", Name: "dead", Protocol: Plain, Address: "127.0.0.1:1"}
	next := Settings{
		Servers: []Server{servers[DoT], servers[DNSCrypt], servers[Relay], dead},
		Pools:   []Pool{{ID: "p", Name: "pool", Servers: []string{"dead", "dot"}}, {ID: "anon", Name: "anon", Servers: []string{"dnscrypt", "relay"}}},
		Rules: []Rule{
			{ID: "r0", Name: "off", Off: true, Hosts: []string{"*"}, Action: Block},
			{ID: "r1", Name: "exact", Hosts: []string{"=one.example"}, Action: Block},
			{ID: "r2", Name: "mask", Hosts: []string{"ad?.*.example", "*.sub.example"}, Action: Process, Server: "p"},
			{ID: "r3", Name: "down", Hosts: []string{"vpn.example"}, Action: Direct, Interface: "gone"},
			{ID: "r4", Name: "anon", Hosts: []string{"secret.example"}, Action: Process, Server: "anon"},
			{ID: "r5", Name: "corp", Hosts: []string{"corp"}, Action: Process, Server: "dot", Interface: "up"},
			{ID: "r6", Name: "broken", Hosts: []string{"broken.example"}, Action: Process, Server: "dead"},
		},
		Default: Rule{Action: Direct},
	}
	if err := e.SetSettings(next); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"one.example": "NXDOMAIN", "a.one.example": "203.0.113.9", "ad1.x.example": "192.0.2.7", "a.sub.example": "192.0.2.7", "sub.example": "203.0.113.9",
		"vpn.example": "SERVFAIL", "secret.example": "192.0.2.7", "wiki.corp": "192.0.2.7", "corp": "192.0.2.7", "broken.example": "SERVFAIL", "other.example": "203.0.113.9",
	} {
		if got := resolved(e, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	if n, err := e.SetList("r1", "hosts.txt", "# hosts\n0.0.0.0 bad.example\n127.0.0.1 localhost worse.example\nplain.example\n"); err != nil || n != 3 {
		t.Fatal(n, err)
	}
	next = e.Settings()
	next.SkipDown = true
	if err := e.SetSettings(next); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"x.worse.example": "NXDOMAIN", "vpn.example": "203.0.113.9"} {
		if got := resolved(e, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	b := e.Backup()
	fresh, _ := alone(t, Lock)
	if err := fresh.Restore(b); err != nil || resolved(fresh, "bad.example") != "NXDOMAIN" || fresh.State().Mode != Protect || fresh.Settings().Rules[1].FileCount != 3 {
		t.Fatal("restore", err)
	}
	entry := fresh.Journal()[0]
	if entry.Rule != "exact" || entry.Type != "A" || entry.Code != "NXDOMAIN" {
		t.Fatalf("%+v", entry)
	}
	bad := e.Settings()
	bad.Default = Rule{Action: Process, Server: "relay"}
	if e.SetSettings(bad) == nil {
		t.Fatal("a relay is not a server")
	}
}

func TestQuickRuleDoesNotHideNarrowerOnes(t *testing.T) {
	e, _ := alone(t, Protect)
	for _, c := range []struct {
		name   string
		action Action
	}{{"home.example.com", Block}, {"example.com", Direct}, {"deep.home.example.com", Direct}} {
		if err := e.SetRule(c.name, c.action); err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string]string{"x.home.example.com": "NXDOMAIN", "example.com": "203.0.113.9", "deep.home.example.com": "203.0.113.9"} {
		if got := resolved(e, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	e.SetRule("home.example.com", "")
	if resolved(e, "x.home.example.com") != "203.0.113.9" || len(e.Settings().Rules) != 2 {
		t.Fatal("the rule was not removed")
	}
}

func TestStandaloneModes(t *testing.T) {
	for mode, want := range map[Mode]string{Protect: "SERVFAIL", Lock: "SERVFAIL", Normal: "203.0.113.9"} {
		e, _ := alone(t, mode)
		dead := Settings{Servers: []Server{{ID: "d", Name: "d", Protocol: Plain, Address: "127.0.0.1:1"}}, Default: Rule{Action: Process, Server: "d"}}
		if err := e.SetSettings(dead); err != nil {
			t.Fatal(err)
		}
		if got := resolved(e, "a.example.net"); got != want {
			t.Errorf("%s: %s", mode, got)
		}
		e.probe(t.Context())
		if s := e.State(); s.Health != Down || s.Main != "d" || !s.On {
			t.Errorf("%s: %+v", mode, s)
		}
	}
}

func TestLive(t *testing.T) {
	if os.Getenv("SDNS_LIVE") == "" {
		t.Skip("set SDNS_LIVE=1 to ask public servers")
	}
	direct := func(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
		r, _, err := (&dns.Client{Timeout: 3 * time.Second}).ExchangeContext(ctx, q, "9.9.9.9:53")
		return r, err
	}
	path := Path{Direct: direct}
	crypt := must(FromStamp(relayProbe))
	for _, s := range []Server{
		{Name: "plain", Protocol: Plain, Address: "8.8.8.8"}, {Name: "doh", Protocol: DoH, URL: "https://cloudflare-dns.com/dns-query"},
		{Name: "doh3", Protocol: DoH3, URL: "https://cloudflare-dns.com/dns-query"}, {Name: "dot", Protocol: DoT, Host: "dns.google"},
		{Name: "doq", Protocol: DoQ, Host: "dns.adguard-dns.com"}, {Name: "crypt", Protocol: DNSCrypt, Address: crypt.Address, Provider: crypt.Provider, PublicKey: crypt.PublicKey},
		{Name: "dot by ip", Protocol: DoT, Address: "1.1.1.1"}, {Name: "nextdns", Protocol: NextDNS, Profile: "abcdef"},
	} {
		took, err := Measure(t.Context(), s, nil, path, "example.com")
		t.Log(s.Name, took, err)
		if err != nil {
			t.Error(s.Name)
		}
	}
	up := must(Open(Server{Name: "x", Protocol: DoH, URL: "https://dns.google/dns-query"}, nil, path))
	v := newValidator()
	for _, c := range []struct {
		name string
		kind uint16
		good bool
	}{
		{"cloudflare.com", dns.TypeA, true}, {"www.ietf.org", dns.TypeA, true}, {"nic.cz", dns.TypeAAAA, true}, {"no-such-name-xyz.ietf.org", dns.TypeA, true},
		{"no-such-name-xyz.nic.cz", dns.TypeA, true}, {"cloudflare.com", dns.TypeNAPTR, true}, {"no-such-tld-xyz", dns.TypeA, true}, {"isc.org", dns.TypeMX, true},
		{"ietf.org", dns.TypeSRV, true}, {"internetsociety.org", dns.TypeA, true},
		{"google.com", dns.TypeA, false}, {"dnssec-failed.org", dns.TypeA, false}, {"rhybar.cz", dns.TypeA, false}, {"sigfail.ippacket.stream", dns.TypeA, false},
	} {
		q := withDNSSEC(new(dns.Msg).SetQuestion(c.name+".", c.kind))
		q.CheckingDisabled = true
		r, err := up.Ask(t.Context(), q)
		if err == nil {
			err = v.Verify(t.Context(), up.Ask, r)
		}
		t.Log(c.name, dns.TypeToString[c.kind], err)
		if (err == nil) != c.good || (err != nil && !errors.Is(err, ErrUnsigned)) {
			t.Error(c.name, err)
		}
	}
}
