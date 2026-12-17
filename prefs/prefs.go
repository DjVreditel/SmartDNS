package prefs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

const (
	Russian = "ru"
	English = "en"
	Light   = "light"
	Dark    = "dark"
	System  = "system"
)

type Preferences struct {
	Language string `json:"language"`
	Theme    string `json:"theme"`
	HideTray bool   `json:"hideTray"`
	Advanced bool   `json:"advanced"`
	Asked    bool   `json:"asked"`
}

func file() (string, error) {
	cache, err := os.UserCacheDir()
	return filepath.Join(cache, "SmartDNS", "preferences.json"), err
}

func stored() Preferences {
	var p Preferences
	if path, err := file(); err == nil {
		if data, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(data, &p)
		}
	}
	return p
}

func complete(p Preferences, system []string) Preferences {
	if p.Language != Russian && p.Language != English {
		p.Language = English
		if len(system) > 0 && strings.HasPrefix(strings.ToLower(system[0]), Russian) {
			p.Language = Russian
		}
	}
	if p.Theme != Light && p.Theme != Dark {
		p.Theme = System
	}
	return p
}

func Load() Preferences {
	system, _ := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	return complete(stored(), system)
}

func save(p Preferences) error {
	path, err := file()
	if err != nil {
		return err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func SetLanguage(language string) error {
	p := stored()
	p.Language = language
	return save(p)
}

func SetTheme(theme string) error {
	p := stored()
	p.Theme = theme
	return save(p)
}

func SetTray(visible bool) error {
	p := stored()
	p.HideTray = !visible
	return save(p)
}

func SetAdvanced(on bool) error {
	p := stored()
	p.Advanced = on
	return save(p)
}

func SetAsked() error {
	p := stored()
	p.Asked = true
	return save(p)
}

func Replace(p Preferences) error { return save(p) }

func T(ru, en string) string {
	if Load().Language == Russian {
		return ru
	}
	return en
}
