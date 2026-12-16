package system

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
)

type Browser struct {
	Name string `json:"name"`
	Page string `json:"page"`
}

var (
	chromium = []struct{ name, page, folder string }{
		{"Chrome", "chrome://settings/security", `Google\Chrome\User Data`},
		{"Edge", "edge://settings/privacy", `Microsoft\Edge\User Data`},
		{"Яндекс Браузер", "browser://settings/security", `Yandex\YandexBrowser\User Data`},
		{"Brave", "brave://settings/security", `BraveSoftware\Brave-Browser\User Data`},
		{"Vivaldi", "vivaldi://settings/privacy", `Vivaldi\User Data`},
	}
	firefoxMode = regexp.MustCompile(`user_pref\("network\.trr\.mode", [23]\)`)
)

func Bypassing(local, roaming string) []Browser {
	found := []Browser{}
	for _, b := range chromium {
		data, err := os.ReadFile(filepath.Join(local, b.folder, "Local State"))
		if err != nil {
			continue
		}
		var state struct {
			DoH struct {
				Mode string `json:"mode"`
			} `json:"dns_over_https"`
		}
		if json.Unmarshal(data, &state) == nil && state.DoH.Mode == "secure" {
			found = append(found, Browser{b.name, b.page})
		}
	}
	profiles, _ := filepath.Glob(filepath.Join(roaming, `Mozilla\Firefox\Profiles\*\prefs.js`))
	for _, path := range profiles {
		if data, err := os.ReadFile(path); err == nil && firefoxMode.Match(data) {
			return append(found, Browser{"Firefox", "about:preferences#privacy"})
		}
	}
	return found
}
