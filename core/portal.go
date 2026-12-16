package core

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	PortalPage  = "http://www.msftconnecttest.com/redirect"
	portalCheck = "http://www.msftconnecttest.com/connecttest.txt"
	portalReply = "Microsoft Connect Test"
	portalPass  = 10 * time.Minute
	portalEvery = 10 * time.Second
)

func askPortal(ctx context.Context, direct Ask) bool {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	dialer := net.Dialer{Timeout: 2 * time.Second}
	client := http.Client{
		Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ip, err := lookup(ctx, direct, host)
			if err != nil {
				return nil, err
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(ip, port))
		}},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, portalCheck, nil)
	if err != nil {
		return false
	}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	text, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
	switch {
	case res.StatusCode == http.StatusOK:
		return strings.TrimSpace(string(text)) != portalReply
	case res.StatusCode >= 300 && res.StatusCode < 400:
		return true
	}
	return res.StatusCode == http.StatusNetworkAuthenticationRequired
}

func (e *Engine) behindPortal(ctx context.Context) bool {
	if time.Since(e.portalAt) > portalEvery {
		e.portal = e.net.Portal(ctx, e.net.Direct)
		e.portalAt = time.Now()
	}
	return e.portal
}

func (e *Engine) OpenPortal() error {
	e.mu.Lock()
	e.passUntil = time.Now().Add(portalPass)
	e.mu.Unlock()
	e.onChange()
	e.nudge()
	return nil
}

func (e *Engine) passing() bool { return time.Now().Before(e.passUntil) }

func (e *Engine) mode() Mode {
	switch {
	case !e.passing():
		return e.cfg.Mode
	case e.up == nil:
		return Normal
	case e.cfg.Mode == Lock:
		return Protect
	}
	return e.cfg.Mode
}
