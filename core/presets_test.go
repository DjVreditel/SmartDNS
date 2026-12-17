package core

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func TestPresetsAreSane(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Presets {
		if !goodID(p.ID) || seen[p.ID] || p.Name == "" || !slices.Contains([]string{"ai", "chat", "games", "media", "work", "torrents", "browsers"}, p.Group) {
			t.Errorf("%+v", p)
		}
		seen[p.ID] = true
		if len(p.Sites) == 0 && len(p.Folders) == 0 {
			t.Errorf("%s is empty", p.ID)
		}
		for _, folder := range p.Folders {
			if !strings.HasPrefix(folder, "{") || !strings.Contains(folder, `}\`) {
				t.Errorf("%s: %s", p.ID, folder)
			}
		}
		for _, site := range p.Sites {
			if clean, ok := CleanMask(site); !ok || clean != site {
				t.Errorf("%s: %q", p.ID, site)
			}
		}
	}
}

func TestPresetSitesCloseWithTheServer(t *testing.T) {
	w := newWorld(t, Normal)
	next := w.engine.Settings()
	next.Apps = []App{{Preset: "claude"}}
	if err := w.engine.SetSettings(next); err != nil {
		t.Fatal(err)
	}
	ask := func(name string) int {
		return w.engine.Resolve(t.Context(), new(dns.Msg).SetQuestion(name, dns.TypeA)).Rcode
	}
	w.engine.probe(t.Context())
	if code := ask("api.claude.ai."); code != dns.RcodeSuccess {
		t.Fatal("closed while the server answers", code)
	}
	w.broken.Store(true)
	for range 3 {
		if code := ask("claude.ai."); code != dns.RcodeServerFailure {
			t.Fatal("open without the server", code)
		}
		if code := ask("other.example."); code != dns.RcodeSuccess {
			t.Fatal("another site is closed", code)
		}
	}
	w.broken.Store(false)
	w.engine.probe(t.Context())
	for _, pause := range []time.Duration{0, time.Minute} {
		w.engine.SetPower(false, pause)
		if code := ask("claude.ai."); code != dns.RcodeServerFailure {
			t.Fatal("open while the program is off", code)
		}
		for _, name := range []string{"listed.example", "ads.example", "other.example"} {
			if ip := w.ask(t, name); ip != "203.0.113.9" {
				t.Fatal("not direct while the program is off", name, ip)
			}
		}
		if p := w.engine.Policy(); !p.Active || !p.Capture || p.Healthy || p.Mode != Normal {
			t.Fatalf("%+v", p)
		}
	}
	w.engine.SetPower(true, 0)
	if code := ask("claude.ai."); code != dns.RcodeSuccess {
		t.Fatal("closed after the pause", code)
	}
	next.Apps = []App{{Name: "Chat", Path: `C:\Apps\chat.exe`}}
	w.engine.SetSettings(next)
	w.engine.SetPower(false, 0)
	if p := w.engine.Policy(); !p.Active || p.Capture {
		t.Fatalf("%+v", p)
	}
	next.Apps = []App{{Preset: "unknown"}}
	if w.engine.SetSettings(next) == nil {
		t.Fatal("an unknown set was accepted")
	}
}

func TestListedSitesWaitForTheBlock(t *testing.T) {
	w := newWorld(t, Normal)
	ask := func(name string) int {
		return w.engine.Resolve(t.Context(), new(dns.Msg).SetQuestion(name, dns.TypeA)).Rcode
	}
	w.broken.Store(true)
	if code := ask("listed.example."); code != dns.RcodeSuccess {
		t.Fatal("closed without chosen programs", code)
	}
	next := w.engine.Settings()
	next.Apps = []App{{Name: "Chat", Path: `C:\Apps\chat.exe`}}
	if err := w.engine.SetSettings(next); err != nil {
		t.Fatal(err)
	}
	if code := ask("listed.example."); code != dns.RcodeServerFailure {
		t.Fatal("open before the block", code)
	}
	if code := ask("other.example."); code != dns.RcodeSuccess {
		t.Fatal("another site is closed", code)
	}
	w.engine.SetSealed(true)
	if code := ask("listed.example."); code != dns.RcodeSuccess {
		t.Fatal("closed after the block", code)
	}
}
