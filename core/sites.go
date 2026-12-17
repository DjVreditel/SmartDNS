package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	siteAdd    = "add"
	siteRemove = "remove"
	siteReset  = "reset"
	siteDel    = "del"
	kindVia    = "via"
	kindNever  = "never"
)

var retryPause = 2 * time.Second

var (
	errNoServer   = errors.New("Компьютер не подключён к серверу Smart DNS")
	errNotAllowed = errors.New("Владелец сервера не разрешил этому компьютеру менять список")
	errNoEditing  = errors.New("Этот сервер не умеет менять список из программы")
	errNotChanged = errors.New("Сервер не изменил список. Попробуйте ещё раз")
)

type Sites struct {
	Names     []string `json:"names"`
	CheckedAt int64    `json:"checkedAt"`
}

type SiteRule struct {
	Domain string `json:"domain"`
	Kind   string `json:"kind"`
}

type Editing struct {
	Supported bool       `json:"supported"`
	CanEdit   bool       `json:"canEdit"`
	Rules     []SiteRule `json:"rules"`
	Sources   []string   `json:"sources"`
}

func (e *Engine) Sites() Sites {
	e.mu.RLock()
	defer e.mu.RUnlock()
	s := Sites{Names: make([]string, 0, len(e.routes))}
	for name := range e.routes {
		s.Names = append(s.Names, name)
	}
	slices.Sort(s.Names)
	if !e.routesAt.IsZero() {
		s.CheckedAt = e.routesAt.UnixMilli()
	}
	return s
}

func (e *Engine) refreshRoutes(ctx context.Context) bool {
	e.listing.Lock()
	defer e.listing.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	text, stamp, err := e.up.fetchRoutes(ctx, e.routesStamp)
	if err != nil {
		return false
	}
	if text == "" {
		e.mu.Lock()
		e.routesAt = time.Now()
		e.mu.Unlock()
		return true
	}
	routes := ParseRoutes(text)
	if len(routes) == 0 {
		return false
	}
	if err := writeFile(filepath.Join(e.dir, "routes.txt"), []byte(text)); err != nil {
		return false
	}
	e.mu.Lock()
	e.routes, e.routesAt, e.routesStamp = routes, time.Now(), stamp
	e.listRevision++
	e.mu.Unlock()
	e.onChange()
	return true
}

func (e *Engine) loadRoutes() {
	if data, err := os.ReadFile(filepath.Join(e.dir, "routes.txt")); err == nil {
		e.routes = ParseRoutes(string(data))
	}
}

func (e *Engine) Editing(ctx context.Context) (Editing, error) {
	if e.up == nil {
		return Editing{Rules: []SiteRule{}}, nil
	}
	return e.up.sites(ctx, nil)
}

func (e *Engine) ChangeSite(ctx context.Context, text, action string) (Editing, error) {
	if e.up == nil {
		return Editing{}, errNoServer
	}
	name, ok := CleanName(text)
	if !ok {
		return Editing{}, errors.New("Не похоже на адрес сайта")
	}
	if action != siteRemove {
		if action != siteAdd && action != siteReset {
			return Editing{}, errors.New("unknown action")
		}
		return e.sendSite(ctx, name, action)
	}
	now, err := e.up.sites(ctx, nil)
	if err != nil {
		return now, err
	}
	if slices.Contains(now.Rules, SiteRule{name, kindVia}) {
		now, err = e.sendSite(ctx, name, siteReset)
		if err != nil || !e.hasRoute(name) {
			return now, err
		}
	}
	return e.sendSite(ctx, name, siteDel)
}

func (e *Engine) ChangeSource(ctx context.Context, link string, add bool) (Editing, error) {
	if e.up == nil {
		return Editing{}, errNoServer
	}
	if !ListURL(link) {
		return Editing{}, errNotListURL
	}
	action := "delSource"
	if add {
		action = "addSource"
	}
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	now, err := e.up.sites(ctx, nil)
	if err != nil {
		return now, err
	}
	if now.Sources == nil {
		return now, errNoEditing
	}
	return e.up.sites(ctx, map[string]any{"action": action, "url": link})
}

func (e *Engine) hasRoute(name string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.routes.Match(name) != ""
}

func (e *Engine) sendSite(ctx context.Context, name, action string) (Editing, error) {
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	var now Editing
	var err error
	for {
		now, err = e.up.sites(ctx, map[string]any{"action": action, "domains": []string{name}})
		if !errors.Is(err, errNotReached) {
			break
		}
		e.up.close()
		select {
		case <-ctx.Done():
			return now, err
		case <-time.After(retryPause):
		}
	}
	if err == nil && !e.refreshRoutes(ctx) && !e.refreshRoutes(ctx) {
		e.patchRoutes(name, action)
	}
	return now, err
}

func (e *Engine) patchRoutes(name, action string) {
	if action == siteReset {
		return
	}
	e.mu.Lock()
	e.routes = maps.Clone(e.routes)
	if action == siteAdd && e.routes != nil {
		e.routes[name] = struct{}{}
	}
	if action == siteDel {
		maps.DeleteFunc(e.routes, func(listed string, _ struct{}) bool { return listed == name || strings.HasSuffix(listed, "."+name) })
	}
	e.listRevision++
	e.mu.Unlock()
	e.onChange()
}

func (u *upstream) sites(ctx context.Context, change any) (Editing, error) {
	now := Editing{Rules: []SiteRule{}}
	method, body := http.MethodGet, []byte(nil)
	if change != nil {
		method = http.MethodPost
		body, _ = json.Marshal(change)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, u.link.sites(), bytes.NewReader(body))
	if err != nil {
		return now, err
	}
	req.Header.Set("Content-Type", "application/json")
	slow := http.Client{Transport: u.http.Transport, CheckRedirect: u.http.CheckRedirect}
	res, err := slow.Do(req)
	if err != nil {
		return now, errNotReached
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		if change == nil {
			return now, nil
		}
		return now, errNoEditing
	case http.StatusForbidden:
		return now, errNotAllowed
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return now, errNotReached
	default:
		return now, errNotChanged
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&now); err != nil {
		return now, errNotChanged
	}
	now.Supported, now.Rules = true, orEmpty(now.Rules)
	return now, nil
}
