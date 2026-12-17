package system

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"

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
	Link   string      `json:"link"`
}

type SiteChange struct {
	Name   string `json:"name"`
	Action string `json:"action"`
}

type SourceChange struct {
	URL string `json:"url"`
	Add bool   `json:"add"`
}

type List struct {
	ID   string `json:"id"`
	File string `json:"file"`
	Text string `json:"text"`
}

type State struct {
	core.State
	AdminOnly bool `json:"adminOnly"`
	Locked    bool `json:"locked"`
}

type access int

const (
	reading access = iota
	changing

	smallBody    = 4 << 10
	settingsBody = 8 << 20
	backupBody   = 128 << 20
)

type elevatedKey struct{}

func elevatedCaller(r *http.Request) bool {
	elevated, _ := r.Context().Value(elevatedKey{}).(bool)
	return elevated
}

func elevatedPeer(c net.Conn) bool {
	file, ok := c.(interface{ Fd() uintptr })
	if !ok {
		return false
	}
	var id uint32
	if windows.GetNamedPipeClientProcessId(windows.Handle(file.Fd()), &id) != nil {
		return false
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(process)
	var token windows.Token
	if windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token) != nil {
		return false
	}
	defer token.Close()
	return token.IsElevated()
}

func handle[T any](mux *http.ServeMux, path string, limit int64, need access, run func(*http.Request, T) (any, error)) {
	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		if need == changing && AdminOnly() && !elevatedCaller(r) {
			io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, limit))
			http.Error(w, "Менять настройки может только администратор", http.StatusForbidden)
			return
		}
		var body T
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		result, err := run(r, body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
}

func routes(e *core.Engine, resolver *Resolver) http.Handler {
	mux := http.NewServeMux()
	handle(mux, "/state", smallBody, reading, func(r *http.Request, _ Command) (any, error) {
		admin := AdminOnly()
		return State{State: e.State(), AdminOnly: admin, Locked: admin && !elevatedCaller(r)}, nil
	})
	handle(mux, "/journal", smallBody, reading, func(*http.Request, Command) (any, error) { return e.Journal(), nil })
	handle(mux, "/clear", smallBody, reading, func(*http.Request, Command) (any, error) { e.ClearJournal(); return nil, nil })
	handle(mux, "/explain", smallBody, reading, func(_ *http.Request, c Command) (any, error) { return e.Explain(c.Name) })
	handle(mux, "/presets", smallBody, reading, func(*http.Request, Command) (any, error) { return FindPresets(), nil })
	handle(mux, "/settings", smallBody, reading, func(*http.Request, Command) (any, error) { return e.Settings(), nil })
	handle(mux, "/adapters", smallBody, reading, func(*http.Request, Command) (any, error) { return resolver.Adapters(), nil })
	handle(mux, "/same", smallBody, reading, func(_ *http.Request, c Command) (any, error) {
		return e.State().Health != core.Unlinked && e.Backup().Link == strings.TrimSpace(c.Link), nil
	})
	handle(mux, "/backup", smallBody, changing, func(r *http.Request, _ Command) (any, error) {
		b := e.Backup()
		if !elevatedCaller(r) {
			b.Link = ""
		}
		return b, nil
	})
	handle(mux, "/mode", smallBody, changing, func(_ *http.Request, c Command) (any, error) { return nil, e.SetMode(c.Mode) })
	handle(mux, "/power", smallBody, changing, func(_ *http.Request, c Command) (any, error) {
		return nil, e.SetPower(c.On, time.Duration(min(max(c.Pause, 0), 1440))*time.Minute)
	})
	handle(mux, "/rule", smallBody, changing, func(_ *http.Request, c Command) (any, error) { return nil, e.SetRule(c.Name, c.Action) })
	handle(mux, "/settings/save", settingsBody, changing, func(_ *http.Request, next core.Settings) (any, error) { return nil, e.SetSettings(next) })
	handle(mux, "/sites", smallBody, reading, func(*http.Request, Command) (any, error) { return e.Sites(), nil })
	handle(mux, "/sites/editing", smallBody, reading, func(r *http.Request, _ Command) (any, error) { return e.Editing(r.Context()) })
	handle(mux, "/sites/change", smallBody, changing, func(r *http.Request, c SiteChange) (any, error) {
		return e.ChangeSite(r.Context(), c.Name, c.Action)
	})
	handle(mux, "/sources/change", smallBody, changing, func(r *http.Request, c SourceChange) (any, error) {
		return e.ChangeSource(r.Context(), c.URL, c.Add)
	})
	handle(mux, "/lists/refresh", smallBody, reading, func(*http.Request, Command) (any, error) {
		e.RefreshLists()
		return nil, nil
	})
	handle(mux, "/portal", smallBody, changing, func(*http.Request, Command) (any, error) { return nil, e.OpenPortal() })
	handle(mux, "/list", backupBody, changing, func(_ *http.Request, l List) (any, error) { return e.SetList(l.ID, l.File, l.Text) })
	handle(mux, "/restore", backupBody, changing, func(_ *http.Request, b core.Backup) (any, error) { return nil, e.Restore(b) })
	return mux
}

func serveAPI(ctx context.Context, e *core.Engine, resolver *Resolver) error {
	l, err := winio.ListenPipe(pipe, &winio.PipeConfig{SecurityDescriptor: pipeAccess})
	if err != nil {
		return err
	}
	server := &http.Server{Handler: routes(e, resolver), ReadHeaderTimeout: 5 * time.Second, ConnContext: func(ctx context.Context, c net.Conn) context.Context {
		return context.WithValue(ctx, elevatedKey{}, elevatedPeer(c))
	}}
	go server.Serve(l)
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	return nil
}

var ErrNoService = errors.New("Служба не отвечает")

var client = http.Client{
	Timeout: 90 * time.Second,
	Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return winio.DialPipeContext(ctx, pipe)
	}},
}

func Call(path string, in, out any) error {
	body, err := json.Marshal(in)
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
