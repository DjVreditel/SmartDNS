package main

import (
	"context"
	"errors"
	"os"
	"strconv"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"smartdns-client/core"
	"smartdns-client/prefs"
	"smartdns-client/system"
)

type App struct {
	ctx   context.Context
	mu    sync.Mutex
	lists map[string]system.List

	catalogMu sync.Mutex
	catalog   []CatalogList
}

func translated(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(prefs.Message(err.Error()))
}

type Status struct {
	Installed bool         `json:"installed"`
	Running   bool         `json:"running"`
	Version   string       `json:"version"`
	State     system.State `json:"state"`
}

func (a *App) Status() Status {
	s := Status{Installed: system.Installed(), Version: version}
	s.Running = system.Call("/state", system.Command{}, &s.State) == nil
	s.State.Problem = prefs.Message(s.State.Problem)
	return s
}

func (a *App) Journal() ([]core.Entry, error) {
	entries := []core.Entry{}
	err := system.Call("/journal", system.Command{}, &entries)
	for i := range entries {
		entries[i].Problem = prefs.Message(entries[i].Problem)
	}
	return entries, translated(err)
}

func (a *App) ClearJournal() error { return translated(system.Call("/clear", system.Command{}, nil)) }

func (a *App) SetMode(mode string) error {
	return translated(system.Call("/mode", system.Command{Mode: core.Mode(mode)}, nil))
}

func (a *App) SetPower(on bool, pause int) error {
	return translated(system.Call("/power", system.Command{On: on, Pause: pause}, nil))
}

func (a *App) SetRule(name, action string) error {
	return translated(system.Call("/rule", system.Command{Name: name, Action: core.Action(action)}, nil))
}

func (a *App) Explain(name string) (core.Verdict, error) {
	var v core.Verdict
	return v, translated(system.Call("/explain", system.Command{Name: name}, &v))
}

func (a *App) Connect(link string) error { return translated(connect(link)) }

func connect(link string) error {
	if _, err := core.ParseLink(link); err != nil {
		return err
	}
	if err := system.RunElevated("install", link); err != nil {
		return err
	}
	return startTray()
}

func startTray() error { return system.Open(system.InstalledExe(), "--tray") }

func (a *App) StartService() error { return translated(system.RunElevated("start")) }

func (a *App) StopService() error { return translated(system.RunElevated("restore")) }

func (a *App) Browsers() []string {
	found := system.Bypassing(os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA"), system.ForbiddenByPolicy)
	for i := range found {
		found[i] = prefs.Message(found[i])
	}
	return found
}

func (a *App) Sites() (core.Sites, error) {
	sites := core.Sites{Names: []string{}}
	return sites, translated(system.Call("/sites", system.Command{}, &sites))
}

func (a *App) Editing() (core.Editing, error) {
	editing := core.Editing{Rules: []core.SiteRule{}}
	return editing, translated(system.Call("/sites/editing", system.Command{}, &editing))
}

func (a *App) ChangeSource(url string, add bool) (core.Editing, error) {
	editing := core.Editing{Rules: []core.SiteRule{}}
	if add {
		if _, err := fetchNames(a.ctx, url); err != nil {
			return editing, translated(err)
		}
	}
	return editing, translated(system.Call("/sources/change", system.SourceChange{URL: url, Add: add}, &editing))
}

func (a *App) ChangeSite(name, action string) (core.Editing, error) {
	editing := core.Editing{Rules: []core.SiteRule{}}
	return editing, translated(system.Call("/sites/change", system.SiteChange{Name: name, Action: action}, &editing))
}

func (a *App) OpenPortal() error {
	if err := system.Call("/portal", system.Command{}, nil); err != nil {
		return translated(err)
	}
	runtime.BrowserOpenURL(a.ctx, core.PortalPage)
	return nil
}

func (a *App) OpenGitHub() {
	runtime.BrowserOpenURL(a.ctx, "https://github.com/DjVreditel/SmartDNS")
}

func (a *App) TryOpen(name string) (Opened, error) {
	var state system.State
	if err := system.Call("/state", system.Command{}, &state); err != nil {
		return Opened{}, translated(err)
	}
	opened, err := tryOpen(a.ctx, name, state.State)
	return opened, translated(err)
}

func (a *App) NewVersion() (string, error) {
	found, err := system.NewVersion(a.ctx, version)
	return found, translated(err)
}

func (a *App) Update() error {
	if err := system.RunUpdate(); err != nil {
		return translated(err)
	}
	if err := startTray(); err != nil {
		return translated(err)
	}
	if err := system.Open(system.InstalledExe(), "--after", strconv.Itoa(os.Getpid())); err != nil {
		return translated(err)
	}
	runtime.Quit(a.ctx)
	return nil
}

func (a *App) Copy(text string) error { return runtime.ClipboardSetText(a.ctx, text) }

func (a *App) Preferences() prefs.Preferences { return prefs.Load() }

func (a *App) SetLanguage(language string) error { return prefs.SetLanguage(language) }

func (a *App) SetAdvanced(on bool) error { return prefs.SetAdvanced(on) }

func (a *App) SetAsked() error { return prefs.SetAsked() }

func (a *App) SetTheme(theme string) error {
	switch theme {
	case prefs.Light:
		runtime.WindowSetLightTheme(a.ctx)
	case prefs.Dark:
		runtime.WindowSetDarkTheme(a.ctx)
	default:
		runtime.WindowSetSystemDefaultTheme(a.ctx)
	}
	return prefs.SetTheme(theme)
}
