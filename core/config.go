package core

import (
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type Mode string

const (
	Normal  Mode = "normal"
	Protect Mode = "protect"
	Lock    Mode = "lock"
)

func (m Mode) valid() bool { return m == Normal || m == Protect || m == Lock }

type Action string

const (
	Smart   Action = "smart"
	Direct  Action = "direct"
	Process Action = "server"
	Block   Action = "block"
)

func (a Action) valid() bool { return a == Smart || a == Direct || a == Process || a == Block }

type Rule struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Off       bool     `json:"off"`
	Hosts     []string `json:"hosts"`
	File      string   `json:"file"`
	FileCount int      `json:"fileCount"`
	URL       string   `json:"url"`
	Updated   int64    `json:"updated"`
	Action    Action   `json:"action"`
	Server    string   `json:"server"`
	Interface string   `json:"interface"`
	Signed    bool     `json:"signed"`
	Validate  bool     `json:"validate"`
}

type LogLevel string

const (
	LogOff     LogLevel = "off"
	LogErrors  LogLevel = "errors"
	LogNormal  LogLevel = "normal"
	LogVerbose LogLevel = "verbose"
	LogDebug   LogLevel = "debug"
)

type App struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Preset string `json:"preset"`
}

const appLimit = 200

var programPath = regexp.MustCompile(`(?i)^[a-z]:\\[^"<>|?*\x00-\x1f]+\.exe$`)

type Settings struct {
	Servers  []Server `json:"servers"`
	Pools    []Pool   `json:"pools"`
	Rules    []Rule   `json:"rules"`
	Default  Rule     `json:"default"`
	Apps     []App    `json:"apps"`
	SkipDown bool     `json:"skipDown"`
	FileLog  LogLevel `json:"fileLog"`

	ListUpdate ListUpdate `json:"listUpdate"`
}

type ListUpdate string

const (
	ListsDaily    ListUpdate = "24h"
	ListsOnLaunch ListUpdate = "launch"
	ListsOff      ListUpdate = "off"
)

type Config struct {
	Link       string            `json:"link"`
	ServerIP   string            `json:"serverIp"`
	Standalone bool              `json:"standalone"`
	On         bool              `json:"on"`
	Mode       Mode              `json:"mode"`
	Settings   Settings          `json:"settings"`
	Old        map[string]Action `json:"rules,omitempty"`
}

func (s *Settings) fill() {
	if !s.Default.Action.valid() {
		s.Default.Action = Smart
	}
	s.Default.ID, s.Default.Hosts, s.Default.Off = "default", nil, false
	if s.FileLog == "" {
		s.FileLog = LogOff
	}
	if s.ListUpdate == "" {
		s.ListUpdate = ListsDaily
	}
	s.Servers, s.Pools, s.Rules, s.Apps = orEmpty(s.Servers), orEmpty(s.Pools), orEmpty(s.Rules), orEmpty(s.Apps)
	for i := range s.Servers {
		s.Servers[i].Hashes = orEmpty(s.Servers[i].Hashes)
	}
	for i := range s.Pools {
		s.Pools[i].Servers = orEmpty(s.Pools[i].Servers)
	}
	for i := range s.Rules {
		s.Rules[i].Hosts = orEmpty(s.Rules[i].Hosts)
	}
	s.Default.Hosts = []string{}
}

func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

func (s Settings) server(id string) (Server, bool) {
	i := slices.IndexFunc(s.Servers, func(x Server) bool { return x.ID == id })
	if i < 0 {
		return Server{}, false
	}
	return s.Servers[i], true
}

func (s Settings) pool(id string) (Pool, bool) {
	i := slices.IndexFunc(s.Pools, func(x Pool) bool { return x.ID == id })
	if i < 0 {
		return Pool{}, false
	}
	return s.Pools[i], true
}

func (s Settings) members(p Pool) (servers, relays []Server) {
	for _, id := range p.Servers {
		if one, ok := s.server(id); ok && one.Protocol == Relay {
			relays = append(relays, one)
		} else if ok {
			servers = append(servers, one)
		}
	}
	return servers, relays
}

var plainID = strings.NewReplacer("-", "", "_", "")

func goodID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	return !strings.ContainsFunc(plainID.Replace(id), func(r rune) bool {
		return (r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z')
	})
}

func (s Settings) Check() error {
	seen := map[string]bool{"default": true}
	for _, id := range slices.Concat(ids(s.Servers, func(x Server) string { return x.ID }), ids(s.Pools, func(x Pool) string { return x.ID }), ids(s.Rules, func(x Rule) string { return x.ID })) {
		if !goodID(id) || seen[id] {
			return errors.New("Настройки повреждены")
		}
		seen[id] = true
	}
	for _, server := range s.Servers {
		if err := server.Check(); err != nil {
			return err
		}
	}
	for _, p := range s.Pools {
		if strings.TrimSpace(p.Name) == "" {
			return errors.New("Назовите группу")
		}
		servers, relays := s.members(p)
		if len(servers)+len(relays) != len(p.Servers) {
			return errors.New("Настройки повреждены")
		}
		if len(relays) > 0 && slices.ContainsFunc(servers, func(x Server) bool { return x.Protocol != DNSCrypt }) {
			return errors.New("В группе с ретранслятором могут быть только серверы DNSCrypt")
		}
	}
	for _, r := range append(slices.Clone(s.Rules), s.Default) {
		if err := s.checkRule(r); err != nil {
			return err
		}
	}
	if len(s.Apps) > appLimit {
		return errors.New("Слишком много программ в списке")
	}
	for _, app := range s.Apps {
		if app.Preset != "" {
			if _, ok := FindPreset(app.Preset); !ok {
				return errors.New("Эта версия Smart DNS не поддерживает набор программ из файла. Обновите Smart DNS")
			}
			continue
		}
		if len(app.Path) > 1024 || !programPath.MatchString(app.Path) {
			return errors.New("Выберите файл программы .exe")
		}
	}
	switch s.ListUpdate {
	case "", "6h", "12h", ListsDaily, "168h", ListsOnLaunch, ListsOff:
	default:
		return errors.New("Настройки повреждены")
	}
	switch s.FileLog {
	case LogOff, LogErrors, LogNormal, LogVerbose, LogDebug:
		return nil
	}
	return errors.New("Настройки повреждены")
}

func ids[T any](list []T, id func(T) string) []string {
	out := make([]string, len(list))
	for i, item := range list {
		out[i] = id(item)
	}
	return out
}

func (s Settings) checkRule(r Rule) error {
	if !r.Action.valid() {
		return errors.New("Настройки повреждены")
	}
	for _, host := range r.Hosts {
		if _, ok := CleanMask(host); !ok {
			return errors.New("Не похоже на адрес или маску")
		}
	}
	if r.URL != "" && !ListURL(r.URL) {
		return errNotListURL
	}
	if r.Action != Process {
		return nil
	}
	if p, ok := s.pool(r.Server); ok {
		if servers, _ := s.members(p); len(servers) == 0 {
			return errors.New("В группе нет ни одного сервера DNS")
		}
		return nil
	}
	one, ok := s.server(r.Server)
	if !ok {
		return errors.New("Выберите сервер для правила")
	}
	if one.Protocol == Relay {
		return errors.New("Ретранслятор работает только в группе вместе с сервером DNSCrypt")
	}
	return nil
}

func LoadConfig(dir string) (Config, error) {
	c := Config{On: true, Mode: Protect}
	data, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return c, err
	}
	if err == nil {
		if err := json.Unmarshal(data, &c); err != nil {
			return c, err
		}
	}
	if !c.Mode.valid() {
		c.Mode = Protect
	}
	for _, name := range slices.SortedFunc(maps.Keys(c.Old), func(a, b string) int {
		return cmp.Or(strings.Count(b, ".")-strings.Count(a, "."), strings.Compare(a, b))
	}) {
		c.Settings.Rules = append(c.Settings.Rules, Rule{ID: NewID(), Name: name, Hosts: []string{name}, Action: c.Old[name]})
	}
	c.Old = nil
	c.Settings.fill()
	return c, nil
}

func (c Config) Save(dir string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(dir, "config.json"), data)
}

func writeFile(path string, data []byte) error {
	if err := os.WriteFile(path+".new", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}
