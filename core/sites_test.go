package core

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miekg/dns"
)

type siteServer struct {
	listed, auto []string
	rules        []SiteRule
	allowed      bool
	missing      bool
	busy         atomic.Int32
	stale        atomic.Bool
	full, same   atomic.Int32
	changed      time.Time
	sent         []string
	sources      []string
	old          bool
}

func (s *siteServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/routes/") {
		if s.stale.Load() {
			http.Error(w, "", http.StatusBadGateway)
			return
		}
		if r.Header.Get("If-Modified-Since") == "" {
			s.full.Add(1)
		} else {
			s.same.Add(1)
		}
		w.Header().Set("Content-Type", "text/plain")
		http.ServeContent(w, r, "", s.changed, strings.NewReader(strings.Join(append(slices.Clone(s.auto), s.listed...), "\n")))
		return
	}
	if s.busy.Add(-1) >= 0 {
		http.Error(w, "", http.StatusBadGateway)
		return
	}
	if s.missing {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodPost {
		var body struct {
			Action  string
			Domains []string
			URL     string
		}
		json.NewDecoder(r.Body).Decode(&body)
		if !s.allowed {
			http.Error(w, "{}", http.StatusForbidden)
			return
		}
		if body.URL != "" {
			s.sent = append(s.sent, body.Action+" "+body.URL)
			s.sources = slices.DeleteFunc(s.sources, func(x string) bool { return x == body.URL })
			if body.Action == "addSource" {
				s.sources = append(s.sources, body.URL)
			}
			json.NewEncoder(w).Encode(map[string]any{"canEdit": true, "rules": s.rules, "sources": s.sources})
			return
		}
		name := body.Domains[0]
		s.sent = append(s.sent, body.Action+" "+name)
		drop := func(list []string) []string { return slices.DeleteFunc(list, func(x string) bool { return x == name }) }
		s.rules = slices.DeleteFunc(s.rules, func(x SiteRule) bool { return x.Domain == name })
		s.listed = drop(s.listed)
		switch body.Action {
		case siteAdd:
			s.listed, s.rules = append(s.listed, name), append(s.rules, SiteRule{name, kindVia})
		case siteDel:
			s.auto, s.rules = drop(s.auto), append(s.rules, SiteRule{name, kindNever})
		}
		s.changed = s.changed.Add(time.Minute)
	}
	now := map[string]any{"canEdit": s.allowed, "rules": s.rules}
	if !s.old {
		now["sources"] = s.sources
	}
	json.NewEncoder(w).Encode(now)
}

func siteWorld(t *testing.T, s *siteServer) *Engine {
	s.changed = time.Now().Add(-time.Hour)
	server := httptest.NewTLSServer(s)
	t.Cleanup(server.Close)
	dir := t.TempDir()
	if err := (Config{Link: server.URL + "/dns-query/" + token, On: true, Mode: Protect}).Save(dir); err != nil {
		t.Fatal(err)
	}
	e, err := NewEngine(dir, network(nil), server.Client().Transport.(*http.Transport).TLSClientConfig, func() {}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestListIsFetchedOnlyWhenItChanges(t *testing.T) {
	s := &siteServer{auto: []string{"chat.example"}}
	e := siteWorld(t, s)
	for range 3 {
		if !e.refreshRoutes(t.Context()) {
			t.Fatal("not refreshed")
		}
	}
	if s.full.Load() != 1 || s.same.Load() != 2 || e.Policy().List != 1 || e.Sites().CheckedAt == 0 {
		t.Fatal(s.full.Load(), s.same.Load(), e.Policy().List)
	}
	s.auto, s.changed = []string{"chat.example", "new.example"}, time.Now()
	e.refreshRoutes(t.Context())
	if names := e.Sites().Names; len(names) != 2 || e.Policy().List != 2 {
		t.Fatal(names)
	}
}

func TestSitesAreChangedOnTheServer(t *testing.T) {
	s := &siteServer{auto: []string{"auto.example", "both.example"}, allowed: true}
	e := siteWorld(t, s)
	e.refreshRoutes(t.Context())
	change := func(name, action string) Editing {
		t.Helper()
		now, err := e.ChangeSite(t.Context(), name, action)
		if err != nil {
			t.Fatal(err)
		}
		return now
	}
	change("https://www.Mine.example/path", siteAdd)
	change("both.example", siteAdd)
	if !slices.Equal(e.Sites().Names, []string{"auto.example", "both.example", "mine.example"}) {
		t.Fatal(e.Sites().Names)
	}
	change("mine.example", siteRemove)
	change("both.example", siteRemove)
	now := change("auto.example", siteRemove)
	want := []string{"add mine.example", "add both.example", "reset mine.example", "reset both.example", "del both.example", "del auto.example"}
	if !slices.Equal(s.sent, want) || !slices.Contains(now.Rules, SiteRule{"auto.example", kindNever}) {
		t.Fatal(s.sent, now)
	}
}

func TestSiteIsAddedWhenTheServerStumbles(t *testing.T) {
	defer func(was time.Duration) { retryPause = was }(retryPause)
	retryPause = time.Millisecond
	s := &siteServer{auto: []string{"auto.example", "deep.auto.example"}, allowed: true}
	e := siteWorld(t, s)
	e.refreshRoutes(t.Context())
	s.busy.Store(3)
	s.stale.Store(true)
	if now, err := e.ChangeSite(t.Context(), "mine.example", siteAdd); err != nil || !now.CanEdit {
		t.Fatal(now, err)
	}
	if names := e.Sites().Names; !slices.Contains(names, "mine.example") {
		t.Fatal(names)
	}
	if _, err := e.ChangeSite(t.Context(), "auto.example", siteRemove); err != nil {
		t.Fatal(err)
	}
	if names := e.Sites().Names; !slices.Equal(names, []string{"mine.example"}) {
		t.Fatal(names)
	}
}

func TestLinkIsCheckedWithoutDNS(t *testing.T) {
	w := newWorld(t, Protect)
	port := w.server.URL[strings.LastIndex(w.server.URL, ":")+1:]
	link := Link{Host: "example.com", Port: port, Token: token}
	pool := x509.NewCertPool()
	pool.AddCert(w.server.Certificate())
	broken := func(context.Context, *dns.Msg) (*dns.Msg, error) { return nil, errors.New("blocked") }
	ip, err := CheckLink(t.Context(), link, "127.0.0.1", broken, &tls.Config{RootCAs: pool})
	if err != nil || ip != "127.0.0.1" {
		t.Fatal(ip, err)
	}
	if _, err := CheckLink(t.Context(), link, "", broken, nil); err == nil {
		t.Fatal("a server without an address was accepted")
	}
}

func TestEditingNeedsThePermission(t *testing.T) {
	s := &siteServer{auto: []string{"auto.example"}}
	e := siteWorld(t, s)
	if now, err := e.Editing(t.Context()); err != nil || now.CanEdit || !now.Supported {
		t.Fatal(now, err)
	}
	if _, err := e.ChangeSite(t.Context(), "a.example", siteAdd); err != errNotAllowed {
		t.Fatal(err)
	}
	s.missing = true
	if now, err := e.Editing(t.Context()); err != nil || now.Supported {
		t.Fatal(now, err)
	}
	if _, err := e.ChangeSite(t.Context(), "a.example", siteAdd); err != errNoEditing {
		t.Fatal(err)
	}
}

func TestPortalOpensEverythingExceptTheList(t *testing.T) {
	w := newWorld(t, Lock)
	w.engine.net.Portal = func(context.Context, Ask) bool { return true }
	w.broken.Store(true)
	w.engine.probe(t.Context())
	w.engine.probe(t.Context())
	if h := w.engine.State().Health; h != Portal {
		t.Fatal(h)
	}
	if got := w.ask(t, "login.example"); got != "SERVFAIL" {
		t.Fatal("open before the user asked:", got)
	}
	w.engine.OpenPortal()
	if got := w.ask(t, "login.example"); got != "203.0.113.9" {
		t.Fatal(got)
	}
	if got := w.ask(t, "a.listed.example"); got != "SERVFAIL" {
		t.Fatal("a listed site saw the IP:", got)
	}
	if p := w.engine.Policy(); p.Mode != Protect || w.engine.State().Mode != Lock {
		t.Fatal(p)
	}
	w.broken.Store(false)
	w.engine.probe(t.Context())
	if p := w.engine.Policy(); p.Mode != Lock || w.engine.State().PassUntil != 0 {
		t.Fatal("still open after the login", p)
	}
}

func TestPortalPassEndsByItself(t *testing.T) {
	w := newWorld(t, Lock)
	w.fall(t)
	w.engine.OpenPortal()
	w.engine.passUntil = time.Now().Add(-time.Second)
	if p := w.engine.Policy(); p.Mode != Lock {
		t.Fatal(p)
	}
}

func TestNetworkChangeIsCheckedAtOnce(t *testing.T) {
	w := newWorld(t, Protect)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	go w.engine.Run(ctx)
	time.Sleep(200 * time.Millisecond)
	before := w.asked.Load()
	w.engine.NetworkChanged()
	for w.asked.Load() == before {
		if ctx.Err() != nil {
			t.Fatal("the server was not asked")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestSourcesAreChangedOnTheServer(t *testing.T) {
	s := &siteServer{allowed: true, sources: []string{}}
	e := siteWorld(t, s)
	link := "https://lists.example/youtube.lst"
	now, err := e.ChangeSource(t.Context(), link, true)
	if err != nil || !slices.Equal(now.Sources, []string{link}) {
		t.Fatal(now, err)
	}
	if now, err = e.ChangeSource(t.Context(), link, false); err != nil || len(now.Sources) != 0 {
		t.Fatal(now, err)
	}
	if _, err := e.ChangeSource(t.Context(), "http://lists.example/x", true); !errors.Is(err, errNotListURL) {
		t.Fatal(err)
	}
	s.old = true
	if _, err := e.ChangeSource(t.Context(), link, true); !errors.Is(err, errNoEditing) {
		t.Fatal(err)
	}
}
