package system

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"golang.org/x/sys/windows/registry"
)

const browsersValue = "Browsers"

type browser struct{ name, folder, policy string }

var (
	chromium = []browser{
		{"Chrome", `Google\Chrome\User Data`, `Google\Chrome`},
		{"Edge", `Microsoft\Edge\User Data`, `Microsoft\Edge`},
		{"Яндекс Браузер", `Yandex\YandexBrowser\User Data`, `YandexBrowser`},
		{"Brave", `BraveSoftware\Brave-Browser\User Data`, `BraveSoftware\Brave`},
		{"Vivaldi", `Vivaldi\User Data`, `Vivaldi`},
	}
	firefoxMode = regexp.MustCompile(`user_pref\("network\.trr\.mode", [23]\)`)
)

const (
	policies      = `SOFTWARE\Policies\`
	chromiumDoH   = "DnsOverHttpsMode"
	firefoxPolicy = `Mozilla\Firefox\DNSOverHTTPS`
	firefoxDoH    = "Enabled"
	firefoxLocked = "Locked"
)

func Bypassing(local, roaming string, forbidden func(policy string) bool) []string {
	found := []string{}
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
		if json.Unmarshal(data, &state) == nil && state.DoH.Mode == "secure" && !forbidden(b.policy) {
			found = append(found, b.name)
		}
	}
	profiles, _ := filepath.Glob(filepath.Join(roaming, `Mozilla\Firefox\Profiles\*\prefs.js`))
	for _, path := range profiles {
		if data, err := os.ReadFile(path); err == nil && firefoxMode.Match(data) && !forbidden(firefoxPolicy) {
			return append(found, "Firefox")
		}
	}
	return found
}

func ForbiddenByPolicy(policy string) bool {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, policies+policy, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	if policy == firefoxPolicy {
		value, _, err := k.GetIntegerValue(firefoxDoH)
		return err == nil && value == 0
	}
	value, _, err := k.GetStringValue(chromiumDoH)
	return err == nil && value == Off
}

func ourPolicies() []string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, optionsKey, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	list, _, _ := k.GetStringsValue(browsersValue)
	return list
}

func BrowsersManaged() bool { return len(ourPolicies()) > 0 }

func policyExists(policy string) bool {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, policies+policy, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	name := chromiumDoH
	if policy == firefoxPolicy {
		name = firefoxDoH
	}
	_, _, err = k.GetValue(name, nil)
	return err == nil
}

func forbidSecureDNS() error {
	ours := ourPolicies()
	for _, policy := range append([]string{firefoxPolicy}, policyNames()...) {
		if policyExists(policy) {
			continue
		}
		values := map[string]any{chromiumDoH: Off}
		if policy == firefoxPolicy {
			values = map[string]any{firefoxDoH: 0, firefoxLocked: 1}
		}
		if err := setValues(policies+policy, values); err != nil {
			return err
		}
		if !slices.Contains(ours, policy) {
			ours = append(ours, policy)
		}
		if err := setValues(optionsKey, map[string]any{browsersValue: ours}); err != nil {
			return err
		}
	}
	return nil
}

func policyNames() []string {
	names := make([]string, len(chromium))
	for i, b := range chromium {
		names[i] = b.policy
	}
	return names
}

func allowSecureDNS() error {
	var failed error
	for _, policy := range ourPolicies() {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, policies+policy, registry.QUERY_VALUE|registry.SET_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			continue
		}
		if err != nil {
			failed = errors.Join(failed, err)
			continue
		}
		for _, name := range []string{chromiumDoH, firefoxDoH, firefoxLocked} {
			if err := k.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
				failed = errors.Join(failed, err)
			}
		}
		k.Close()
		removeEmptyKeys(policies + policy)
	}
	if failed != nil {
		return failed
	}
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, optionsKey, registry.SET_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	if err := k.DeleteValue(browsersValue); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

func removeEmptyKeys(path string) {
	for len(path) > len(policies) {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			return
		}
		info, err := k.Stat()
		k.Close()
		if err != nil || info.SubKeyCount > 0 || info.ValueCount > 0 || registry.DeleteKey(registry.LOCAL_MACHINE, path) != nil {
			return
		}
		path = filepath.Dir(path)
	}
}
