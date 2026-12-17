package core

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/miekg/dns"
	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"
)

const (
	askTime  = 4 * time.Second
	idleTime = 25 * time.Second
)

type Control func(network, address string, c syscall.RawConn) error

type Path struct {
	Direct Ask
	Bind   Control
	TLS    *tls.Config
}

type Upstream interface {
	Ask(ctx context.Context, q *dns.Msg) (*dns.Msg, error)
	Close()
}

type target struct {
	path Path
	host string
	ip   string
	port string

	mu    sync.Mutex
	found string
}

func (t *target) address(ctx context.Context, again bool) (string, error) {
	if t.ip != "" {
		return net.JoinHostPort(t.ip, t.port), nil
	}
	t.mu.Lock()
	known := t.found
	t.mu.Unlock()
	if known != "" && !again {
		return net.JoinHostPort(known, t.port), nil
	}
	ip, err := lookup(ctx, t.path.Direct, t.host)
	if err != nil {
		return "", err
	}
	t.mu.Lock()
	t.found = ip
	t.mu.Unlock()
	return net.JoinHostPort(ip, t.port), nil
}

func lookup(ctx context.Context, direct Ask, host string) (string, error) {
	if net.ParseIP(host) != nil {
		return host, nil
	}
	err := fmt.Errorf("no address for %s", host)
	for _, kind := range []uint16{dns.TypeA, dns.TypeAAAA} {
		r, failed := direct(ctx, new(dns.Msg).SetQuestion(dns.Fqdn(host), kind))
		if failed != nil {
			return "", failed
		}
		for _, rr := range r.Answer {
			switch a := rr.(type) {
			case *dns.A:
				return a.A.String(), nil
			case *dns.AAAA:
				return a.AAAA.String(), nil
			}
		}
	}
	return "", err
}

func (t *target) dial(ctx context.Context, network string) (net.Conn, error) {
	d := net.Dialer{Timeout: 3 * time.Second, Control: t.path.Bind}
	address, err := t.address(ctx, false)
	if err != nil {
		return nil, err
	}
	c, err := d.DialContext(ctx, network, address)
	if err == nil || t.ip != "" {
		return c, err
	}
	if address, err = t.address(ctx, true); err != nil {
		return nil, err
	}
	return d.DialContext(ctx, network, address)
}

func (t *target) quic(ctx context.Context, tlsConfig *tls.Config, config *quic.Config) (*quic.Conn, func(), error) {
	address, err := t.address(ctx, false)
	if err != nil {
		return nil, nil, err
	}
	remote, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		return nil, nil, err
	}
	network, local := "udp4", "0.0.0.0:0"
	if remote.IP.To4() == nil {
		network, local = "udp6", "[::]:0"
	}
	socket, err := (&net.ListenConfig{Control: t.path.Bind}).ListenPacket(ctx, network, local)
	if err != nil {
		return nil, nil, err
	}
	transport := &quic.Transport{Conn: socket}
	closeAll := func() { transport.Close(); socket.Close() }
	c, err := transport.Dial(ctx, remote, tlsConfig, config)
	if err != nil {
		closeAll()
		return nil, nil, err
	}
	context.AfterFunc(c.Context(), closeAll)
	return c, closeAll, nil
}

func pinned(base *tls.Config, name string, hashes []string, protocols ...string) *tls.Config {
	c := &tls.Config{}
	if base != nil {
		c = base.Clone()
	}
	c.ServerName, c.NextProtos, c.MinVersion = name, protocols, tls.VersionTLS12
	if len(hashes) == 0 {
		return c
	}
	want := make([]string, len(hashes))
	for i, hash := range hashes {
		want[i] = strings.ToLower(strings.NewReplacer(":", "", " ", "").Replace(hash))
	}
	c.VerifyConnection = func(state tls.ConnectionState) error {
		for _, chain := range state.VerifiedChains {
			for _, certificate := range chain {
				sum := sha256.Sum256(certificate.RawTBSCertificate)
				if slices.Contains(want, hex.EncodeToString(sum[:])) {
					return nil
				}
			}
		}
		return errors.New("Отпечаток сертификата не совпал")
	}
	return c
}

func Open(s Server, relay *Server, path Path) (Upstream, error) {
	if err := s.Check(); err != nil {
		return nil, err
	}
	ip, port, err := splitAddress(s.Address, s.defaultPort())
	if err != nil {
		return nil, err
	}
	t := &target{path: path, ip: ip, port: port}
	switch s.Protocol {
	case Plain:
		return &plain{t}, nil
	case DoH, DoH3, NextDNS:
		u, err := s.link()
		if err != nil {
			return nil, err
		}
		t.host = u.Hostname()
		if port == "443" && u.Port() != "" {
			t.port = u.Port()
		}
		return openHTTP(t, s, u.String()), nil
	case DoT, DoQ:
		name := ip
		if s.Host != "" {
			if name, port, err = splitHost(s.Host, port); err != nil {
				return nil, err
			}
			t.port = port
		}
		t.host = name
		if s.Protocol == DoT {
			return &overTLS{target: t, tls: pinned(path.TLS, name, s.Hashes)}, nil
		}
		return &overQUIC{target: t, tls: pinned(path.TLS, name, s.Hashes, "doq")}, nil
	case DNSCrypt:
		return openCrypt(t, s, relay)
	}
	return nil, errors.New("Ретранслятор работает только в группе вместе с сервером DNSCrypt")
}

type plain struct{ *target }

func (p *plain) Ask(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	ctx, cancel := context.WithTimeout(ctx, askTime)
	defer cancel()
	var last error
	for _, network := range []string{"udp", "udp", "tcp"} {
		r, err := p.try(ctx, network, q)
		if err == nil && !(r.Truncated && network == "udp") {
			return r, nil
		}
		last = err
		if err == nil {
			r, err = p.try(ctx, "tcp", q)
			return r, err
		}
		if ctx.Err() != nil {
			break
		}
	}
	return nil, last
}

func (p *plain) try(ctx context.Context, network string, q *dns.Msg) (*dns.Msg, error) {
	c, err := p.dial(ctx, network)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	return onConn(ctx, c, q, 1500*time.Millisecond)
}

func onConn(ctx context.Context, c net.Conn, q *dns.Msg, limit time.Duration) (*dns.Msg, error) {
	client := dns.Client{Timeout: limit, UDPSize: dns.DefaultMsgSize}
	r, _, err := client.ExchangeWithConnContext(ctx, q, &dns.Conn{Conn: c, UDPSize: dns.DefaultMsgSize})
	return r, err
}

func (*plain) Close() {}

type overTLS struct {
	*target
	tls *tls.Config

	mu   sync.Mutex
	idle []idleConn
}

type idleConn struct {
	net.Conn
	since time.Time
}

func (o *overTLS) take() net.Conn {
	o.mu.Lock()
	defer o.mu.Unlock()
	for len(o.idle) > 0 {
		last := o.idle[len(o.idle)-1]
		o.idle = o.idle[:len(o.idle)-1]
		if time.Since(last.since) < idleTime {
			return last.Conn
		}
		last.Close()
	}
	return nil
}

func (o *overTLS) Ask(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	ctx, cancel := context.WithTimeout(ctx, askTime)
	defer cancel()
	for {
		c := o.take()
		fresh := c == nil
		if fresh {
			raw, err := o.dial(ctx, "tcp")
			if err != nil {
				return nil, err
			}
			secure := tls.Client(raw, o.tls)
			if err := secure.HandshakeContext(ctx); err != nil {
				raw.Close()
				return nil, err
			}
			c = secure
		}
		r, err := onConn(ctx, c, q, 3*time.Second)
		if err == nil {
			o.mu.Lock()
			o.idle = append(o.idle, idleConn{c, time.Now()})
			o.mu.Unlock()
			return r, nil
		}
		c.Close()
		if fresh || ctx.Err() != nil {
			return nil, err
		}
	}
}

func (o *overTLS) Close() {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, c := range o.idle {
		c.Close()
	}
	o.idle = nil
}

type overQUIC struct {
	*target
	tls *tls.Config

	mu      sync.Mutex
	conn    *quic.Conn
	release func()
}

func (o *overQUIC) connect(ctx context.Context) (*quic.Conn, bool, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.conn != nil && o.conn.Context().Err() == nil {
		return o.conn, false, nil
	}
	c, release, err := o.quic(ctx, o.tls, &quic.Config{MaxIdleTimeout: idleTime, HandshakeIdleTimeout: 3 * time.Second})
	if err != nil {
		return nil, true, err
	}
	o.conn, o.release = c, release
	return c, true, nil
}

func (o *overQUIC) Ask(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	ctx, cancel := context.WithTimeout(ctx, askTime)
	defer cancel()
	for {
		c, fresh, err := o.connect(ctx)
		if err != nil {
			return nil, err
		}
		r, err := onStream(ctx, c, q)
		if err == nil {
			return r, nil
		}
		o.drop(c)
		if fresh || ctx.Err() != nil {
			return nil, err
		}
	}
}

func onStream(ctx context.Context, c *quic.Conn, q *dns.Msg) (*dns.Msg, error) {
	asked := q.Copy()
	asked.Id = 0
	body, err := asked.Pack()
	if err != nil {
		return nil, err
	}
	stream, err := c.OpenStreamSync(ctx)
	if err != nil {
		return nil, err
	}
	defer stream.CancelRead(0)
	if deadline, ok := ctx.Deadline(); ok {
		stream.SetDeadline(deadline)
	}
	if _, err := stream.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(body))), body...)); err != nil {
		return nil, err
	}
	stream.Close()
	data, err := readFrame(stream)
	if err != nil {
		return nil, err
	}
	return unpackFor(q, data)
}

func readFrame(from io.Reader) ([]byte, error) {
	var size [2]byte
	if _, err := io.ReadFull(from, size[:]); err != nil {
		return nil, err
	}
	data := make([]byte, binary.BigEndian.Uint16(size[:]))
	_, err := io.ReadFull(from, data)
	return data, err
}

func unpackFor(q *dns.Msg, data []byte) (*dns.Msg, error) {
	r := new(dns.Msg)
	if err := r.Unpack(data); err != nil {
		return nil, err
	}
	r.Id = q.Id
	return r, nil
}

func (o *overQUIC) drop(c *quic.Conn) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.conn == c && c != nil {
		c.CloseWithError(0, "")
		o.release()
		o.conn = nil
	}
}

func (o *overQUIC) Close() {
	o.mu.Lock()
	c := o.conn
	o.mu.Unlock()
	o.drop(c)
}

type overHTTP struct {
	url    string
	client *http.Client
	close  func()
}

func openHTTP(t *target, s Server, url string) *overHTTP {
	if s.Protocol == DoH3 {
		h := &http3.Transport{
			TLSClientConfig: pinned(t.path.TLS, t.host, s.Hashes, http3.NextProtoH3),
			QUICConfig:      &quic.Config{MaxIdleTimeout: idleTime, HandshakeIdleTimeout: 3 * time.Second, KeepAlivePeriod: 10 * time.Second},
		}
		h.Dial = func(ctx context.Context, _ string, tlsConfig *tls.Config, config *quic.Config) (*quic.Conn, error) {
			c, _, err := t.quic(ctx, tlsConfig, config)
			return c, err
		}
		return &overHTTP{url, &http.Client{Transport: h, CheckRedirect: noRedirect}, func() { h.Close() }}
	}
	h := &http.Transport{
		DialContext:         func(ctx context.Context, network, _ string) (net.Conn, error) { return t.dial(ctx, network) },
		TLSClientConfig:     pinned(t.path.TLS, t.host, s.Hashes),
		TLSHandshakeTimeout: askTime,
		IdleConnTimeout:     time.Minute,
		MaxConnsPerHost:     4,
		ForceAttemptHTTP2:   true,
		HTTP2:               &http.HTTP2Config{SendPingTimeout: 5 * time.Second, PingTimeout: 3 * time.Second},
	}
	return &overHTTP{url, &http.Client{Transport: h, CheckRedirect: noRedirect}, h.CloseIdleConnections}
}

func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

func (o *overHTTP) Ask(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	asked := q.Copy()
	asked.Id = 0
	body, err := asked.Pack()
	if err != nil {
		return nil, err
	}
	var data []byte
	for range 2 {
		if data, err = o.post(ctx, body); err == nil || ctx.Err() != nil {
			break
		}
		o.client.CloseIdleConnections()
	}
	if err != nil {
		return nil, err
	}
	return unpackFor(q, data)
}

func (o *overHTTP) post(ctx context.Context, body []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, askTime)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")
	res, err := o.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server answered %s", res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 65536))
}

func (o *overHTTP) Close() { o.close() }

func Measure(ctx context.Context, s Server, relay *Server, path Path, domain string) (time.Duration, error) {
	name, ok := CleanName(domain)
	if !ok {
		name = "example.com"
	}
	if s.Protocol == Relay {
		return measureRelay(ctx, s, path)
	}
	u, err := Open(s, relay, path)
	if err != nil {
		return 0, err
	}
	defer u.Close()
	q := new(dns.Msg).SetQuestion(dns.Fqdn(name), dns.TypeA)
	if _, err := u.Ask(ctx, q); err != nil {
		return 0, err
	}
	start := time.Now()
	r, err := u.Ask(ctx, q)
	if err == nil && r.Rcode != dns.RcodeSuccess {
		err = errors.New(dns.RcodeToString[r.Rcode])
	}
	return time.Since(start), err
}
