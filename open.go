package main

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"sync"
	"time"

	"smartdns-client/core"
)

const (
	stageDNS     = "dns"
	stageConnect = "connect"
	stageTLS     = "tls"
	stageAnswer  = "answer"
	stageClosed  = "closed"
)

type Opened struct {
	Stage     string `json:"stage"`
	Status    int    `json:"status"`
	IP        string `json:"ip"`
	ViaServer bool   `json:"viaServer"`
	MS        int64  `json:"ms"`
}

func tryOpen(ctx context.Context, text string, state core.State) (Opened, error) {
	name, ok := core.CleanName(text)
	if !ok {
		return Opened{}, errors.New("Не похоже на адрес сайта")
	}
	if state.On && state.Mode == core.Lock && state.Health != core.Up && state.PassUntil == 0 {
		return Opened{Stage: stageClosed}, nil
	}
	return openSite(ctx, "https://"+name+"/", state.ServerIP, http.DefaultTransport.(*http.Transport).Clone())
}

func openSite(ctx context.Context, address, serverIP string, transport *http.Transport) (Opened, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	opened := Opened{Stage: stageDNS}
	var mu sync.Mutex
	reach := func(stage string) {
		mu.Lock()
		opened.Stage = stage
		mu.Unlock()
	}
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		DNSDone: func(info httptrace.DNSDoneInfo) {
			if info.Err == nil {
				reach(stageConnect)
			}
		},
		TLSHandshakeStart: func() { reach(stageTLS) },
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			if err == nil {
				reach(stageAnswer)
			}
		},
		GotConn: func(info httptrace.GotConnInfo) {
			mu.Lock()
			defer mu.Unlock()
			opened.IP, _, _ = net.SplitHostPort(info.Conn.RemoteAddr().String())
			opened.ViaServer = serverIP != "" && opened.IP == serverIP
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return Opened{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	transport.DisableKeepAlives = true
	client := http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	start := time.Now()
	res, err := client.Do(req)
	if err == nil {
		defer res.Body.Close()
	}
	mu.Lock()
	defer mu.Unlock()
	opened.MS = time.Since(start).Milliseconds()
	if err != nil {
		return opened, nil
	}
	io.CopyN(io.Discard, res.Body, 1)
	opened.Stage, opened.Status = "", res.StatusCode
	return opened, nil
}
