package tray

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"time"

	"fyne.io/systray"
	toast "git.sr.ht/~jackmordaunt/go-toast/v2"
	"golang.org/x/sys/windows"

	"smartdns-client/core"
	"smartdns-client/prefs"
	"smartdns-client/system"
)

//go:embed icons
var icons embed.FS

type look struct{ icon, text string }

func describe(s core.State, err error) look {
	switch {
	case err != nil:
		return look{"down", prefs.T("Smart DNS остановлен", "Smart DNS is stopped")}
	case s.Health == core.Unlinked:
		return look{"off", prefs.T("Не подключено к серверу", "Not connected to a server")}
	case s.ResumeAt > 0:
		return look{"off", prefs.T("На паузе до ", "Paused until ") + time.UnixMilli(s.ResumeAt).Format("15:04")}
	case !s.On:
		return look{"off", prefs.T("Smart DNS выключен", "Smart DNS is off")}
	case s.Health == core.Up:
		return look{"on", prefs.T("Smart DNS работает", "Smart DNS is working")}
	case s.Health == core.Connecting:
		return look{"wait", prefs.T("Подключаюсь к серверу", "Connecting to the server")}
	case s.Health == core.Offline:
		return look{"wait", prefs.T("Нет интернета", "No internet")}
	case s.Health == core.Portal:
		return look{"wait", prefs.T("Сеть просит войти", "The network asks you to sign in")}
	case s.Health == core.Revoked:
		return look{"down", prefs.T("Сервер закрыл доступ", "The server closed access")}
	}
	return look{"down", prefs.T("Сервер не отвечает", "The server is not answering")}
}

func consequence(mode core.Mode) string {
	switch mode {
	case core.Normal:
		return prefs.T("Сайты открываются без сервера и видят ваш IP-адрес", "Sites open without the server and see your IP address")
	case core.Lock:
		return prefs.T("Интернет закрыт, пока сервер не ответит", "The internet is blocked until the server answers")
	}
	return prefs.T("Сайты из списка закрыты, остальные работают", "Listed sites are blocked, the rest work")
}

func notify(title, text string) {
	toast.SetAppData(toast.AppData{AppID: system.Title})
	(&toast.Notification{AppID: system.Title, Title: title, Body: text}).Push()
}

func open() {
	if exe, err := os.Executable(); err == nil {
		exec.Command(exe).Start()
	}
}

func Run() {
	if prefs.Load().HideTray {
		return
	}
	name, _ := windows.UTF16PtrFromString(`Local\SmartDNSTray`)
	if _, err := windows.CreateMutex(nil, false, name); err != nil {
		return
	}
	systray.Run(ready, nil)
}

func ready() {
	systray.SetOnTapped(open)
	status := systray.AddMenuItem("", "")
	status.Disable()
	systray.AddSeparator()
	show := systray.AddMenuItem("", "")
	quarter := systray.AddMenuItem("", "")
	hour := systray.AddMenuItem("", "")
	resume := systray.AddMenuItem("", "")
	systray.AddSeparator()
	quit := systray.AddMenuItem("", "")

	var language string
	var shown look
	var last core.Health
	refresh := func() {
		current := prefs.Load()
		if current.HideTray {
			systray.Quit()
			return
		}
		if now := current.Language; now != language {
			language = now
			show.SetTitle(prefs.T("Открыть Smart DNS", "Open Smart DNS"))
			quarter.SetTitle(prefs.T("Пауза на 15 минут", "Pause for 15 minutes"))
			hour.SetTitle(prefs.T("Пауза на час", "Pause for an hour"))
			resume.SetTitle(prefs.T("Включить Smart DNS", "Turn on Smart DNS"))
			quit.SetTitle(prefs.T("Скрыть значок, Smart DNS продолжит работать", "Hide the icon, Smart DNS keeps working"))
		}
		var s system.State
		err := system.Call("/state", system.Command{}, &s)
		if now := describe(s.State, err); now != shown {
			shown = now
			if data, err := icons.ReadFile("icons/" + now.icon + ".ico"); err == nil {
				systray.SetIcon(data)
			}
			systray.SetTooltip(fmt.Sprintf("%s: %s", system.Title, now.text))
			status.SetTitle(now.text)
		}
		if err != nil || s.Locked {
			quarter.Hide()
			hour.Hide()
			resume.Hide()
		} else if s.On {
			quarter.Show()
			hour.Show()
			resume.Hide()
		} else {
			quarter.Hide()
			hour.Hide()
			resume.Show()
		}
		if err != nil {
			return
		}
		if s.On && s.Health == core.Down && last != core.Down {
			notify(prefs.T("Сервер не отвечает", "The server is not answering"), consequence(s.Mode))
		}
		if s.On && s.Health == core.Portal && last != core.Portal {
			notify(prefs.T("Сеть просит войти", "The network asks you to sign in"), prefs.T("Откройте Smart DNS, чтобы попасть на страницу входа", "Open Smart DNS to get to the sign-in page"))
		}
		if s.On && s.Health == core.Up && last == core.Down {
			notify(prefs.T("Сервер снова отвечает", "The server is answering again"), prefs.T("Сайты из списка снова открываются через него", "Listed sites open through it again"))
		}
		last = s.Health
	}
	power := func(on bool, pause int) {
		system.Call("/power", system.Command{On: on, Pause: pause}, nil)
		refresh()
	}
	refresh()
	go func() {
		tick := time.Tick(2 * time.Second)
		for {
			select {
			case <-tick:
				refresh()
			case <-show.ClickedCh:
				open()
			case <-quarter.ClickedCh:
				power(false, 15)
			case <-hour.ClickedCh:
				power(false, 60)
			case <-resume.ClickedCh:
				power(true, 0)
			case <-quit.ClickedCh:
				prefs.SetTray(false)
				systray.Quit()
				return
			}
		}
	}()
}
