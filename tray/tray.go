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
	"smartdns-client/system"
)

//go:embed icons
var icons embed.FS

type look struct{ icon, text string }

func describe(s core.State, err error) look {
	switch {
	case err != nil:
		return look{"down", "Служба не запущена"}
	case s.Health == core.Unlinked:
		return look{"off", "Не подключено к серверу"}
	case s.ResumeAt > 0:
		return look{"off", "Пауза до " + time.UnixMilli(s.ResumeAt).Format("15:04")}
	case !s.On:
		return look{"off", "Выключено"}
	case s.Health == core.Up:
		return look{"on", "Сервер отвечает"}
	case s.Health == core.Connecting:
		return look{"wait", "Подключаюсь к серверу"}
	case s.Health == core.Offline:
		return look{"wait", "Нет интернета"}
	case s.Health == core.Revoked:
		return look{"down", "Сервер закрыл доступ"}
	}
	return look{"down", "Сервер не отвечает"}
}

func consequence(mode core.Mode) string {
	switch mode {
	case core.Normal:
		return "Сайты открываются напрямую, ваш IP виден"
	case core.Lock:
		return "Интернет закрыт, пока сервер не вернётся"
	}
	return "Сайты из списка закрыты, остальные работают"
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
	show := systray.AddMenuItem("Открыть", "")
	quarter := systray.AddMenuItem("Пауза на 15 минут", "")
	hour := systray.AddMenuItem("Пауза на час", "")
	resume := systray.AddMenuItem("Включить", "")
	systray.AddSeparator()
	quit := systray.AddMenuItem("Убрать значок", "")

	var shown look
	var last core.Health
	refresh := func() {
		var s core.State
		err := system.Call("/state", system.Command{}, &s)
		if now := describe(s, err); now != shown {
			shown = now
			if data, err := icons.ReadFile("icons/" + now.icon + ".ico"); err == nil {
				systray.SetIcon(data)
			}
			systray.SetTooltip(fmt.Sprintf("%s: %s", system.Title, now.text))
			status.SetTitle(now.text)
		}
		if err != nil {
			quarter.Hide()
			hour.Hide()
			resume.Hide()
			return
		}
		if s.On {
			quarter.Show()
			hour.Show()
			resume.Hide()
		} else {
			quarter.Hide()
			hour.Hide()
			resume.Show()
		}
		if s.On && s.Health == core.Down && last != core.Down {
			notify("Сервер не отвечает", consequence(s.Mode))
		}
		if s.On && s.Health == core.Up && last == core.Down {
			notify("Сервер снова отвечает", "Всё работает как обычно")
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
				systray.Quit()
				return
			}
		}
	}()
}
