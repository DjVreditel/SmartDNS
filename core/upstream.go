package core

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/miekg/dns"
)

var errNotReached = errors.New("Сервер не ответил. Попробуйте ещё раз")

var ErrRevoked = errors.New("Сервер не принял эту ссылку. Попросите новую у владельца")

type Ask func(ctx context.Context, q *dns.Msg) (*dns.Msg, error)

type upstream struct {
	link   Link
	direct Ask
	ip     func() string
	setIP  func(string)
	http   *http.Client
	fresh  *http.Client
}

func newUpstream(link Link, direct Ask, ip func() string, setIP func(string), tlsConfig *tls.Config) *upstream {
	u := &upstream{link: link, direct: direct, ip: ip, setIP: setIP}
	transport := &http.Transport{
		DialContext:         u.dial,
		TLSClientConfig:     tlsConfig,
		TLSHandshakeTimeout: 4 * time.Second,
		IdleConnTimeout:     2 * time.Minute,
		MaxConnsPerHost:     4,
		ForceAttemptHTTP2:   true,
		HTTP2:               &http.HTTP2Config{SendPingTimeout: 5 * time.Second, PingTimeout: 3 * time.Second},
	}
	noRedirect := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	u.http = &http.Client{Timeout: 8 * time.Second, Transport: transport, CheckRedirect: noRedirect}
	single := transport.Clone()
	single.DisableKeepAlives = true
	u.fresh = &http.Client{Timeout: 8 * time.Second, Transport: single, CheckRedirect: noRedirect}
	return u
}

func (u *upstream) dial(ctx context.Context, network, _ string) (net.Conn, error) {
	d := net.Dialer{Timeout: 3 * time.Second}
	if _, err := netip.ParseAddr(u.link.Host); err == nil {
		return d.DialContext(ctx, network, net.JoinHostPort(u.link.Host, u.link.Port))
	}
	known := u.ip()
	if known != "" {
		if c, err := d.DialContext(ctx, network, net.JoinHostPort(known, u.link.Port)); err == nil {
			return c, nil
		}
	}
	fresh, err := u.lookup(ctx)
	if err != nil {
		return nil, err
	}
	c, err := d.DialContext(ctx, network, net.JoinHostPort(fresh, u.link.Port))
	if err == nil && replaces(fresh, known) {
		u.setIP(fresh)
	}
	return c, err
}

func replaces(fresh, known string) bool {
	private := func(ip string) bool {
		addr, err := netip.ParseAddr(ip)
		return err == nil && addr.IsPrivate()
	}
	return fresh != known && (known == "" || private(known) || !private(fresh))
}

func (u *upstream) lookup(ctx context.Context) (string, error) {
	q := new(dns.Msg).SetQuestion(dns.Fqdn(u.link.Host), dns.TypeA)
	r, err := u.direct(ctx, q)
	if err != nil {
		return "", err
	}
	for _, rr := range r.Answer {
		if a, ok := rr.(*dns.A); ok {
			return a.A.String(), nil
		}
	}
	return "", fmt.Errorf("no address for %s", u.link.Host)
}

func (u *upstream) ask(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	q = q.Copy()
	id := q.Id
	q.Id = 0
	body, err := q.Pack()
	if err != nil {
		return nil, err
	}
	var r *dns.Msg
	for _, client := range []*http.Client{u.http, u.fresh} {
		if r, err = u.post(ctx, client, body); err == nil || errors.Is(err, ErrRevoked) || ctx.Err() != nil {
			break
		}
		u.http.CloseIdleConnections()
	}
	if err != nil {
		return nil, err
	}
	r.Id = id
	return r, nil
}

func (u *upstream) post(ctx context.Context, client *http.Client, body []byte) (*dns.Msg, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.link.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusNotFound:
		return nil, ErrRevoked
	case res.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("server answered %s", res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 65536))
	if err != nil {
		return nil, err
	}
	r := new(dns.Msg)
	return r, r.Unpack(data)
}

func (u *upstream) fetchRoutes(ctx context.Context, stamp string) (text, next string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.link.routes(), nil)
	if err != nil {
		return "", "", err
	}
	if stamp != "" {
		req.Header.Set("If-Modified-Since", stamp)
	}
	res, err := u.http.Do(req)
	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotModified {
		return "", stamp, nil
	}
	if res.StatusCode != http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/plain") {
		return "", "", fmt.Errorf("routes: %s", res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	return string(data), res.Header.Get("Last-Modified"), err
}

func (u *upstream) close() { u.http.CloseIdleConnections() }

func CheckLink(ctx context.Context, link Link, known string, direct Ask, tlsConfig *tls.Config) (string, error) {
	ip := known
	u := newUpstream(link, direct, func() string { return ip }, func(s string) { ip = s }, tlsConfig)
	defer u.close()
	if _, err := netip.ParseAddr(link.Host); err == nil {
		ip = link.Host
	} else if ip == "" {
		ip, _ = u.lookup(ctx)
	}
	var err error
	for range 3 {
		_, err = u.ask(ctx, new(dns.Msg).SetQuestion("example.com.", dns.TypeA))
		if err == nil || errors.Is(err, ErrRevoked) || ctx.Err() != nil {
			break
		}
	}
	if err != nil && !errors.Is(err, ErrRevoked) {
		err = fmt.Errorf("Сервер не ответил. Проверьте интернет и ссылку: %w", err)
	}
	return ip, err
}
