package system

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/Microsoft/go-winio"

	"smartdns-client/core"
)

const (
	pipe       = `\\.\pipe\SmartDNSClient`
	pipeAccess = "D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GRGW;;;IU)"
)

type Command struct {
	Mode   core.Mode   `json:"mode"`
	On     bool        `json:"on"`
	Pause  int         `json:"pause"`
	Name   string      `json:"name"`
	Action core.Action `json:"action"`
}

func handle(mux *http.ServeMux, path string, run func(Command) (any, error)) {
	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		var c Command
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&c); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		result, err := run(c)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
}

func routes(e *core.Engine) http.Handler {
	mux := http.NewServeMux()
	handle(mux, "/state", func(Command) (any, error) { return e.State(), nil })
	handle(mux, "/journal", func(Command) (any, error) { return e.Journal(), nil })
	handle(mux, "/clear", func(Command) (any, error) { e.ClearJournal(); return e.Journal(), nil })
	handle(mux, "/mode", func(c Command) (any, error) { return nil, e.SetMode(c.Mode) })
	handle(mux, "/power", func(c Command) (any, error) {
		return nil, e.SetPower(c.On, time.Duration(min(max(c.Pause, 0), 1440))*time.Minute)
	})
	handle(mux, "/rule", func(c Command) (any, error) { return nil, e.SetRule(c.Name, c.Action) })
	handle(mux, "/explain", func(c Command) (any, error) { return e.Explain(c.Name) })
	return mux
}

func serveAPI(ctx context.Context, e *core.Engine) error {
	l, err := winio.ListenPipe(pipe, &winio.PipeConfig{SecurityDescriptor: pipeAccess})
	if err != nil {
		return err
	}
	server := &http.Server{Handler: routes(e), ReadHeaderTimeout: 5 * time.Second}
	go server.Serve(l)
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	return nil
}

var ErrNoService = errors.New("Служба не отвечает")

var client = http.Client{
	Timeout: 5 * time.Second,
	Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return winio.DialPipeContext(ctx, pipe)
	}},
}

func Call(path string, c Command, out any) error {
	body, err := json.Marshal(c)
	if err != nil {
		return err
	}
	res, err := client.Post("http://service"+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return ErrNoService
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return errors.New(string(bytes.TrimSpace(data)))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}
