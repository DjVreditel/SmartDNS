package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"smartdns-client/core"
	"smartdns-client/prefs"
	"smartdns-client/system"
)

const listLimit = 16 << 20

func (a *App) Settings() (core.Settings, error) {
	var s core.Settings
	return s, translated(system.Call("/settings", system.Command{}, &s))
}

func (a *App) SaveSettings(next core.Settings) error {
	if err := system.Call("/settings/save", next, nil); err != nil {
		return translated(err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	defer clear(a.lists)
	for _, rule := range next.Rules {
		if list, ok := a.lists[rule.ID]; ok && list.File == rule.File {
			if err := system.Call("/list", list, nil); err != nil {
				return translated(err)
			}
		}
	}
	return nil
}

func (a *App) Adapters() ([]system.Adapter, error) {
	found := []system.Adapter{}
	return found, translated(system.Call("/adapters", system.Command{}, &found))
}

func (a *App) Programs() ([]core.App, error) {
	found, err := system.RunningPrograms()
	return found, translated(err)
}

func (a *App) Presets() ([]system.FoundPreset, error) {
	found := []system.FoundPreset{}
	err := system.Call("/presets", system.Command{}, &found)
	for i := range found {
		found[i].Name = prefs.Message(found[i].Name)
	}
	return found, translated(err)
}

func (a *App) ProgramIcon(path string) (string, error) { return system.ProgramIcon(path) }

func (a *App) PickProgram() (core.App, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: prefs.T("Программа", "Program"),
		DefaultDirectory: os.Getenv("ProgramFiles"), Filters: []runtime.FileFilter{{DisplayName: prefs.T("Программы", "Programs"), Pattern: "*.exe"}}})
	if err != nil || path == "" {
		return core.App{}, err
	}
	return core.App{Name: system.ProgramName(path), Path: path}, nil
}

type PickedList struct {
	File  string `json:"file"`
	Count int    `json:"count"`
}

func (a *App) PickList(rule string) (PickedList, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: prefs.T("Файл со списком сайтов", "File with a list of sites"),
		Filters: []runtime.FileFilter{{DisplayName: prefs.T("Текст и hosts", "Text and hosts"), Pattern: "*.txt;*.list;*.hosts;hosts"}, {DisplayName: prefs.T("Все файлы", "All files"), Pattern: "*.*"}}})
	if err != nil || path == "" {
		return PickedList{}, err
	}
	text, err := readFile(path, listLimit)
	if err != nil {
		return PickedList{}, translated(err)
	}
	names := core.ParseHosts(string(text))
	if len(names) == 0 {
		return PickedList{}, translated(errors.New("В файле нет адресов сайтов"))
	}
	file := filepath.Base(path)
	a.mu.Lock()
	a.lists[rule] = system.List{ID: rule, File: file, Text: string(text)}
	a.mu.Unlock()
	return PickedList{File: file, Count: len(names)}, nil
}

func (a *App) FetchList(rule, url string) (PickedList, error) {
	text, err := fetchNames(a.ctx, url)
	if err != nil {
		return PickedList{}, translated(err)
	}
	a.mu.Lock()
	a.lists[rule] = system.List{ID: rule, File: url, Text: text}
	a.mu.Unlock()
	return PickedList{File: url, Count: len(core.ParseHosts(text))}, nil
}

func fetchNames(ctx context.Context, url string) (string, error) {
	text, err := core.FetchList(ctx, url)
	if err == nil && len(core.ParseHosts(text)) == 0 {
		err = errors.New("В файле нет адресов сайтов")
	}
	return text, err
}

func readFile(path string, limit int64) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > limit {
		return nil, errors.New("Файл больше 16 МБ")
	}
	return os.ReadFile(path)
}

func (a *App) FromStamp(text string) (core.Server, error) {
	s, err := core.FromStamp(text)
	return s, translated(err)
}

func (a *App) Stamp(s core.Server) (string, error) {
	text, err := s.Stamp()
	return text, translated(err)
}

func (a *App) Measure(s core.Server, card, domain string) (int64, error) {
	took, err := measure(a.ctx, s, card, domain)
	return max(took.Milliseconds(), 1), translated(err)
}

var resolver = &system.Resolver{}

func measure(ctx context.Context, s core.Server, card, domain string) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	path := core.Path{Direct: resolver.Ask}
	if card != "" {
		ask, bind, up := resolver.Via(card)
		if !up {
			return 0, errors.New("Сетевое подключение из правила не работает")
		}
		path.Direct, path.Bind = ask, bind
	}
	if s.Name == "" {
		s.Name = "new"
	}
	return core.Measure(ctx, s, nil, path, domain)
}

func (a *App) FetchServers(url string) ([]core.Listed, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 40*time.Second)
	defer cancel()
	failed := errors.New("Список не загрузился. Проверьте адрес и интернет")
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil || request.URL.Scheme != "https" {
		return nil, translated(errors.New("Адрес списка должен начинаться с https://"))
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, translated(failed)
	}
	defer response.Body.Close()
	text, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil || response.StatusCode != http.StatusOK {
		return nil, translated(failed)
	}
	found := core.ParseServerList(string(text))
	if len(found) == 0 {
		return nil, translated(errors.New("По этому адресу нет серверов sdns://"))
	}
	return found, nil
}

func (a *App) ConnectAlone(servers []core.Server) error {
	for _, s := range servers {
		if err := s.Check(); err != nil {
			return translated(err)
		}
		if _, err := measure(a.ctx, s, "", ""); err != nil {
			return errors.New(prefs.T("Сервер не ответил: ", "The server did not answer: ") + prefs.Message(err.Error()))
		}
	}
	if err := system.RunElevated("install", system.Standalone); err != nil {
		return translated(err)
	}
	if err := startTray(); err != nil || len(servers) == 0 {
		return translated(err)
	}
	next, err := a.Settings()
	if err != nil {
		return err
	}
	for _, s := range servers {
		next.Servers = append(slices.DeleteFunc(next.Servers, func(old core.Server) bool { return old.ID == s.ID }), s)
	}
	next.Default = core.Rule{Action: core.Process, Server: servers[0].ID}
	return a.SaveSettings(next)
}

type Options struct {
	Autostart bool   `json:"autostart"`
	Browsers  bool   `json:"browsers"`
	LogDir    string `json:"logDir"`
	Admin     bool   `json:"admin"`
}

func (a *App) Options() Options {
	return Options{Autostart: system.Autostart(), Browsers: system.BrowsersManaged(), LogDir: system.LogDir(), Admin: system.Admin()}
}

func (a *App) SetAdminOnly(on bool) error { return setFlag(system.OptionAdminOnly, on) }

func (a *App) SetBrowsers(on bool) error { return setFlag(system.OptionBrowsers, on) }

func (a *App) SetAutostart(on bool) error { return setFlag(system.OptionAutostart, on) }

func setFlag(name string, on bool) error {
	value := system.Off
	if on {
		value = system.On
	}
	return translated(system.RunElevated("option", name, value))
}

func (a *App) PickLogDir() error {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: prefs.T("Папка для журнала", "Log folder")})
	if err != nil || dir == "" {
		return err
	}
	return translated(system.RunElevated("option", system.OptionLogDir, dir))
}

func (a *App) OpenLogDir() error {
	dir := system.LogDir()
	if _, err := os.Stat(dir); err != nil {
		return translated(errors.New("Папки ещё нет: она появится с первой записью"))
	}
	return system.Open("explorer.exe", dir)
}

func (a *App) SetTray(visible bool) error {
	if err := prefs.SetTray(visible); err != nil || !visible {
		return err
	}
	return startTray()
}

func (a *App) ReopenAsAdmin() error {
	if err := system.OpenElevated(); err != nil {
		return translated(err)
	}
	runtime.Quit(a.ctx)
	return nil
}

func (a *App) ComputerName() string {
	name, _ := os.Hostname()
	return name
}
