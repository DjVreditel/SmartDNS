package core

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miekg/dns"
)

const token = "abcdefghijklmnopqrstuvwxyz"

type world struct {
	server  *httptest.Server
	broken  atomic.Bool
	revoked atomic.Bool
	noNet   atomic.Bool
	asked   atomic.Int32
	engine  *Engine
}

func office(name string) bool { return strings.HasSuffix(name, ".office.example") }

func network(direct Ask) Network {
	return Network{Direct: direct, Owned: office, Via: func(name string) (Ask, Control, bool) { return direct, nil, name == "up" },
		Portal: func(context.Context, Ask) bool { return false }}
}

func answer(q *dns.Msg, ip string) *dns.Msg {
	r := new(dns.Msg).SetReply(q)
	if q.Question[0].Qtype == dns.TypeA {
		r.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: q.Question[0].Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 300}, A: net.ParseIP(ip)}}
	}
	return r
}

func newWorld(t *testing.T, mode Mode) *world {
	w := &world{}
	w.server = httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch {
		case w.revoked.Load():
			http.Error(rw, "", http.StatusForbidden)
		case w.broken.Load():
			http.Error(rw, "", http.StatusBadGateway)
		case r.URL.Path == "/routes/"+token:
			rw.Header().Set("Content-Type", "text/plain")
			io.WriteString(rw, "chat.example\nlisted.example\n")
		case r.URL.Path == "/dns-query/"+token:
			w.asked.Add(1)
			body, _ := io.ReadAll(r.Body)
			q := new(dns.Msg)
			q.Unpack(body)
			ip := "198.51.100.1"
			if strings.HasSuffix(q.Question[0].Name, "listed.example.") {
				ip = "127.0.0.1"
			}
			data, _ := answer(q, ip).Pack()
			rw.Write(data)
		default:
			http.NotFound(rw, r)
		}
	}))
	t.Cleanup(w.server.Close)
	direct := func(_ context.Context, q *dns.Msg) (*dns.Msg, error) {
		if w.noNet.Load() {
			return nil, errors.New("no network")
		}
		return answer(q, "203.0.113.9"), nil
	}
	dir := t.TempDir()
	cfg := Config{Link: w.server.URL + "/dns-query/" + token, On: true, Mode: mode, Old: map[string]Action{"ads.example": Block, "home.listed.example": Direct}}
	if err := cfg.Save(dir); err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(w.server.Certificate())
	var err error
	if w.engine, err = NewEngine(dir, network(direct), &tls.Config{RootCAs: pool}, func() {}, nil); err != nil {
		t.Fatal(err)
	}
	w.engine.probe(t.Context())
	if !w.engine.refreshRoutes(t.Context()) {
		t.Fatal("routes were not loaded")
	}
	return w
}

func (w *world) ask(t *testing.T, name string) string {
	t.Helper()
	r := w.engine.Resolve(t.Context(), new(dns.Msg).SetQuestion(name+".", dns.TypeA))
	if len(r.Answer) == 0 {
		return dns.RcodeToString[r.Rcode]
	}
	return r.Answer[0].(*dns.A).A.String()
}

func (w *world) fall(t *testing.T) {
	w.broken.Store(true)
	w.engine.probe(t.Context())
	w.engine.probe(t.Context())
	if h := w.engine.State().Health; h != Down {
		t.Fatal(h)
	}
}

func TestModes(t *testing.T) {
	for _, c := range []struct {
		mode               Mode
		listed, other, own string
	}{
		{Normal, "203.0.113.9", "203.0.113.9", "203.0.113.9"},
		{Protect, "SERVFAIL", "203.0.113.9", "203.0.113.9"},
		{Lock, "SERVFAIL", "SERVFAIL", "203.0.113.9"},
	} {
		t.Run(string(c.mode), func(t *testing.T) {
			w := newWorld(t, c.mode)
			for name, want := range map[string]string{"a.listed.example": "127.0.0.1", "other.example": "198.51.100.1", "x.home.listed.example": "203.0.113.9", "x.ads.example": "NXDOMAIN"} {
				if got := w.ask(t, name); got != want {
					t.Errorf("up: %s = %s, want %s", name, got, want)
				}
			}
			w.fall(t)
			for name, want := range map[string]string{"a.listed.example": c.listed, "other.example": c.other, "x.home.listed.example": c.own} {
				if got := w.ask(t, name); got != want {
					t.Errorf("down: %s = %s, want %s", name, got, want)
				}
			}
			w.broken.Store(false)
			w.engine.probe(t.Context())
			if got := w.ask(t, "a.listed.example"); got != "127.0.0.1" {
				t.Error("did not recover:", got)
			}
		})
	}
}

func TestProtectClosesEverythingWhileTheListIsUnknown(t *testing.T) {
	w := newWorld(t, Protect)
	w.engine.routes = nil
	w.fall(t)
	if got := w.ask(t, "other.example"); got != "SERVFAIL" {
		t.Fatal(got)
	}
}

func TestFirstFailedAnswerNeverLeaks(t *testing.T) {
	w := newWorld(t, Protect)
	w.broken.Store(true)
	if got := w.ask(t, "a.listed.example"); got != "SERVFAIL" {
		t.Fatal(got)
	}
}

func TestFallbackAnswersLiveShortly(t *testing.T) {
	w := newWorld(t, Normal)
	w.fall(t)
	r := w.engine.Resolve(t.Context(), new(dns.Msg).SetQuestion("a.listed.example.", dns.TypeA))
	if ttl := r.Answer[0].Header().Ttl; ttl > shortTTL {
		t.Fatal(ttl)
	}
}

func TestHealth(t *testing.T) {
	w := newWorld(t, Protect)
	w.revoked.Store(true)
	w.engine.probe(t.Context())
	if h := w.engine.State().Health; h != Revoked {
		t.Fatal(h)
	}
	w.revoked.Store(false)
	w.broken.Store(true)
	w.noNet.Store(true)
	w.engine.probe(t.Context())
	if h := w.engine.State().Health; h != Offline {
		t.Fatal(h)
	}
}

func TestLocalNamesStayLocal(t *testing.T) {
	w := newWorld(t, Lock)
	before := w.asked.Load()
	for _, name := range []string{"printer", "nas.local", "router.lan", "wiki.office.example"} {
		if got := w.ask(t, name); got != "203.0.113.9" {
			t.Errorf("%s = %s", name, got)
		}
	}
	for name, want := range map[string]bool{"1.1.168.192.in-addr.arpa": true, "168.192.in-addr.arpa": true, "8.8.8.8.in-addr.arpa": false} {
		if isLocal(name, dns.TypePTR) != want {
			t.Error(name)
		}
	}
	if w.asked.Load() != before {
		t.Fatal("a local name went to the server")
	}
}

func TestOwnServerIsKnownWithoutTheNetwork(t *testing.T) {
	w := newWorld(t, Protect)
	w.engine.link.Host, w.engine.cfg.ServerIP = "dns.example", "198.51.100.7"
	w.noNet.Store(true)
	w.broken.Store(true)
	ask := func(kind uint16) *dns.Msg {
		return w.engine.Resolve(context.Background(), new(dns.Msg).SetQuestion("DNS.example.", kind))
	}
	if r := ask(dns.TypeA); r.Rcode != dns.RcodeSuccess || len(r.Answer) != 1 || r.Answer[0].(*dns.A).A.String() != "198.51.100.7" {
		t.Errorf("A: %v", r)
	}
	if r := ask(dns.TypeAAAA); r.Rcode != dns.RcodeSuccess || len(r.Answer) != 0 {
		t.Errorf("AAAA: %v", r)
	}
	if r := ask(dns.TypeTXT); r.Rcode != dns.RcodeServerFailure {
		t.Errorf("TXT: %v", r)
	}
	w.engine.cfg.ServerIP = ""
	if r := ask(dns.TypeA); r.Rcode != dns.RcodeServerFailure {
		t.Errorf("unknown address: %v", r)
	}
}

func TestTunnelAddressDoesNotReplaceThePublicOne(t *testing.T) {
	for _, c := range []struct {
		fresh, known string
		want         bool
	}{
		{"10.66.66.1", "203.0.113.5", false},
		{"203.0.113.6", "203.0.113.5", true},
		{"203.0.113.5", "203.0.113.5", false},
		{"203.0.113.5", "10.66.66.1", true},
		{"10.0.0.6", "10.0.0.5", true},
		{"10.0.0.5", "", true},
	} {
		if got := replaces(c.fresh, c.known); got != c.want {
			t.Errorf("%s instead of %q: %v", c.fresh, c.known, got)
		}
	}
}

func TestSettingsSurviveARestart(t *testing.T) {
	w := newWorld(t, Protect)
	if err := w.engine.SetRule(" https://www.Shop.example/path ", Direct); err != nil {
		t.Fatal(err)
	}
	if w.engine.SetRule("не сайт", Direct) == nil || w.engine.SetMode("x") == nil {
		t.Fatal("bad input was accepted")
	}
	w.engine.SetMode(Lock)
	again, err := NewEngine(w.engine.dir, w.engine.net, nil, func() {}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rule, _ := again.pick("a.shop.example")
	if s := again.State(); s.Mode != Lock || rule.Action != Direct || s.RouteCount != 2 {
		t.Fatalf("%+v", s)
	}
}

func TestProgramsAreCheckedAndKept(t *testing.T) {
	w := newWorld(t, Protect)
	next := w.engine.Settings()
	for path, good := range map[string]bool{`C:\Program Files\Chat\chat.exe`: true, `d:\Игры\Game [x64]\GAME.EXE`: true, `chat.exe`: false, `\\nas\share\chat.exe`: false, `C:\Chat\readme.txt`: false, `C:\*\chat.exe`: false, ``: false} {
		next.Apps = []App{{Name: "Chat", Path: path}}
		if err := w.engine.SetSettings(next); (err == nil) != good {
			t.Errorf("%q: %v", path, err)
		}
	}
	next.Apps = []App{{Name: "Chat", Path: `C:\chat.exe`}}
	if err := w.engine.SetSettings(next); err != nil {
		t.Fatal(err)
	}
	again, err := NewEngine(w.engine.dir, w.engine.net, nil, func() {}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := again.Settings().Apps; !slices.Equal(got, next.Apps) {
		t.Fatal(got)
	}
}

func TestPauseEndsByItself(t *testing.T) {
	w := newWorld(t, Protect)
	w.engine.SetPower(false, 20*time.Millisecond)
	if w.engine.Policy().Active {
		t.Fatal("still active")
	}
	time.Sleep(30 * time.Millisecond)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	go w.engine.Run(ctx)
	for !w.engine.Policy().Active {
		if ctx.Err() != nil {
			t.Fatal("did not resume")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestServe(t *testing.T) {
	w := newWorld(t, Protect)
	addr, err := Serve(t.Context(), w.engine, "0")
	if err != nil {
		t.Fatal(err)
	}
	for _, network := range []string{"udp", "tcp"} {
		c := dns.Client{Net: network}
		r, _, err := c.Exchange(new(dns.Msg).SetQuestion("a.listed.example.", dns.TypeA), addr)
		if err != nil || len(r.Answer) != 1 {
			t.Fatal(network, err, r)
		}
	}
}

func TestParseLink(t *testing.T) {
	l, err := ParseLink(" https://dns.example.com:8443/dns-query/" + token + "\n")
	if err != nil || l.Host != "dns.example.com" || l.Port != "8443" || l.Token != token {
		t.Fatal(l, err)
	}
	for _, bad := range []string{"", "http://a.b/dns-query/" + token, "https://a.b/dns-query/short", "https://a.b/" + token, "https://u@a.b/dns-query/" + token} {
		if _, err := ParseLink(bad); err == nil {
			t.Error(bad)
		}
	}
}

func TestJournalMergesRepeats(t *testing.T) {
	var j journal
	for range 3 {
		j.add(Event{Name: "a.example", Via: ViaDirect})
	}
	j.add(Event{Name: "b.example", Via: ViaDirect})
	if l := j.list(); len(l) != 2 || l[0].Count != 3 {
		t.Fatal(l)
	}
	for i := range 2500 {
		j.add(Event{Name: strings.Repeat("x", i%50+1) + string(rune('a'+i%26)) + ".example", Via: ViaServer})
	}
	if n := len(j.list()); n > journalSize {
		t.Fatal(n)
	}
}
func TestRepeatedAnswerlessEntryKeepsAList(t *testing.T) {
	j := &journal{}
	for range 2 {
		j.add(Event{Name: "a.com", Answers: []string{}})
	}
	if entries := j.list(); len(entries) != 1 || entries[0].Answers == nil {
		t.Fatalf("entries = %+v", entries)
	}
}
