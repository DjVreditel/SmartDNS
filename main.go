package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	win "golang.org/x/sys/windows"

	"smartdns-client/prefs"
	"smartdns-client/system"
	"smartdns-client/tray"
)

const (
	version = "1.5.6"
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
		elevated(func() error { return system.Install(argument(2), version, argument(3)) })
	case "update":
		elevated(func() error { return system.Update(version, argument(2)) })
	case "--after":
		system.WaitForExit(argument(2))
		exit(window())
	case "connect":
		if len(os.Args) < 3 {
			exit(errors.New("usage: SmartDNS.exe connect <link>"))
		}
		err := connect(os.Args[2])
		if err == nil {
			err = system.Open(system.InstalledExe())
		}
		exit(translated(err))
	case "export":
		elevated(func() error { return exportTo(argument(2)) })
	case "import":
		elevated(func() error { return importFrom(argument(2)) })
	case "option":
		elevated(func() error { return system.SetOption(argument(2), argument(3)) })
	case "start":
		elevated(system.StartService)
	case "restore":
		elevated(system.StopService)
	case "uninstall":
		if !system.Quiet() && message(prefs.T("Удалить Smart DNS с этого компьютера? Прежние настройки DNS вернутся.", "Remove Smart DNS from this computer? Your previous DNS settings will come back."), win.MB_YESNO|win.MB_ICONQUESTION) != idYes {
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

func argument(i int) string {
	if i < len(os.Args) {
		return os.Args[i]
	}
	return ""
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
		message(prefs.Message(err.Error()), win.MB_ICONERROR)
		return
	}
	message(prefs.T("Smart DNS удалён, прежние настройки DNS вернулись.", "Smart DNS is removed, your previous DNS settings are back."), win.MB_ICONINFORMATION)
}

func windowTheme() windows.Theme {
	switch prefs.Load().Theme {
	case prefs.Light:
		return windows.Light
	case prefs.Dark:
		return windows.Dark
	}
	return windows.SystemDefault
}

func window() error {
	app := &App{lists: map[string]system.List{}}
	id := "smartdns-client-window"
	if system.Admin() {
		id += "-admin"
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	if documents, err := win.KnownFolderPath(win.FOLDERID_Documents, 0); err == nil {
		os.Chdir(documents)
	}
	return wails.Run(&options.App{
		Title:            system.Title,
		Width:            940,
		Height:           720,
		MinWidth:         760,
		MinHeight:        560,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 21, G: 24, B: 23, A: 255},
		OnStartup: func(ctx context.Context) {
			app.ctx = ctx
			go system.Call("/lists/refresh", system.Command{}, nil)
		},
		Bind: []any{app},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: id,
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				runtime.WindowUnminimise(app.ctx)
				runtime.Show(app.ctx)
			},
		},
		Windows: &windows.Options{
			Theme:               windowTheme(),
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
