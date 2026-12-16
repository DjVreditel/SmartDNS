package main

import (
	"context"
	"os"
	"os/exec"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"smartdns-client/core"
	"smartdns-client/system"
)

type App struct{ ctx context.Context }

type Status struct {
	Installed bool       `json:"installed"`
	Running   bool       `json:"running"`
	Version   string     `json:"version"`
	State     core.State `json:"state"`
}

func (a *App) Status() Status {
	s := Status{Installed: system.Installed(), Version: version}
	s.Running = system.Call("/state", system.Command{}, &s.State) == nil
	return s
}

func (a *App) Journal() ([]core.Entry, error) {
	entries := []core.Entry{}
	return entries, system.Call("/journal", system.Command{}, &entries)
}

func (a *App) ClearJournal() error { return system.Call("/clear", system.Command{}, nil) }

func (a *App) SetMode(mode string) error {
	return system.Call("/mode", system.Command{Mode: core.Mode(mode)}, nil)
}

func (a *App) SetPower(on bool, pause int) error {
	return system.Call("/power", system.Command{On: on, Pause: pause}, nil)
}

func (a *App) SetRule(name, action string) error {
	return system.Call("/rule", system.Command{Name: name, Action: core.Action(action)}, nil)
}

func (a *App) Explain(name string) (core.Verdict, error) {
	var v core.Verdict
	return v, system.Call("/explain", system.Command{Name: name}, &v)
}

func (a *App) Connect(link string) error { return connect(link) }

func connect(link string) error {
	if _, err := core.ParseLink(link); err != nil {
		return err
	}
	if err := system.RunElevated("install", link); err != nil {
		return err
	}
	return exec.Command(system.InstalledExe(), "--tray").Start()
}

func (a *App) StartService() error { return system.RunElevated("start") }

func (a *App) StopService() error { return system.RunElevated("restore") }

func (a *App) Browsers() []system.Browser {
	return system.Bypassing(os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA"))
}

func (a *App) Copy(text string) error { return runtime.ClipboardSetText(a.ctx, text) }
