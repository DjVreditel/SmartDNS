package main

import (
	"context"
	"errors"
	"os"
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

func (a *App) Browsers() []system.Browser {
	found := system.Bypassing(os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA"))
	for i := range found {
		found[i].Name = prefs.Message(found[i].Name)
	}
	return found
}

func (a *App) Copy(text string) error { return runtime.ClipboardSetText(a.ctx, text) }

func (a *App) Preferences() prefs.Preferences { return prefs.Load() }

func (a *App) SetLanguage(language string) error { return prefs.SetLanguage(language) }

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
