package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	win "golang.org/x/sys/windows"

	"smartdns-client/system"
	"smartdns-client/tray"
)

const (
	version = "1.0.0"
	idYes   = 6
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	role := ""
	if len(os.Args) > 1 {
		role = os.Args[1]
	}
	switch role {
	case "service":
		exit(system.RunService())
	case "--tray":
		tray.Run()
	case "install":
		link := ""
		if len(os.Args) > 2 {
			link = os.Args[2]
		}
		elevated(func() error { return system.Install(link, version) })
	case "connect":
		if len(os.Args) < 3 {
			exit(errors.New("usage: SmartDNS.exe connect <link>"))
		}
		err := connect(os.Args[2])
		if err == nil {
			err = exec.Command(system.InstalledExe()).Start()
		}
		exit(err)
	case "start":
		elevated(system.StartService)
	case "restore":
		elevated(system.StopService)
	case "uninstall":
		if !system.Quiet() && message("Удалить Smart DNS с этого компьютера? Прежние настройки DNS вернутся.", win.MB_YESNO|win.MB_ICONQUESTION) != idYes {
			return
		}
		if !system.Admin() {
			report(system.RunElevated("uninstall", "--quiet"))
			return
		}
		err := system.Uninstall()
		if err != nil {
			system.ReportResult(err)
		}
		report(err)
		exit(err)
	default:
		exit(window())
	}
}

func elevated(run func() error) {
	if !system.Admin() {
		exit(errors.New("administrator rights are required"))
	}
	err := run()
	system.ReportResult(err)
	exit(err)
}

func exit(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func message(text string, style uint32) int32 {
	body, _ := win.UTF16PtrFromString(text)
	title, _ := win.UTF16PtrFromString(system.Title)
	answer, _ := win.MessageBox(0, body, title, style|win.MB_SETFOREGROUND)
	return answer
}

func report(err error) {
	if system.Quiet() {
		return
	}
	if err != nil {
		message(err.Error(), win.MB_ICONERROR)
		return
	}
	message("Smart DNS удалён, прежние настройки DNS вернулись.", win.MB_ICONINFORMATION)
}

func window() error {
	app := &App{}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	return wails.Run(&options.App{
		Title:            system.Title,
		Width:            940,
		Height:           720,
		MinWidth:         760,
		MinHeight:        560,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 21, G: 24, B: 23, A: 255},
		OnStartup:        func(ctx context.Context) { app.ctx = ctx },
		Bind:             []any{app},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "smartdns-client-window",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				runtime.WindowUnminimise(app.ctx)
				runtime.Show(app.ctx)
			},
		},
		Windows: &windows.Options{
			Theme:               windows.SystemDefault,
			WebviewUserDataPath: filepath.Join(cache, "SmartDNS"),
			CustomTheme: &windows.ThemeSettings{
				DarkModeTitleBar:           windows.RGB(16, 19, 18),
				DarkModeTitleBarInactive:   windows.RGB(16, 19, 18),
				DarkModeTitleText:          windows.RGB(200, 206, 203),
				DarkModeTitleTextInactive:  windows.RGB(120, 128, 124),
				DarkModeBorder:             windows.RGB(40, 45, 43),
				DarkModeBorderInactive:     windows.RGB(40, 45, 43),
				LightModeTitleBar:          windows.RGB(237, 240, 238),
				LightModeTitleBarInactive:  windows.RGB(237, 240, 238),
				LightModeTitleText:         windows.RGB(45, 52, 49),
				LightModeTitleTextInactive: windows.RGB(120, 128, 124),
				LightModeBorder:            windows.RGB(208, 214, 211),
				LightModeBorderInactive:    windows.RGB(208, 214, 211),
			},
		},
	})
}
