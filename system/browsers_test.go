package system

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBypassing(t *testing.T) {
	local, roaming := t.TempDir(), t.TempDir()
	write := func(path, text string) {
		os.MkdirAll(filepath.Dir(path), 0o700)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(local, `Google\Chrome\User Data\Local State`), `{"dns_over_https":{"mode":"secure","templates":"https://dns.example/"}}`)
	write(filepath.Join(local, `Microsoft\Edge\User Data\Local State`), `{"dns_over_https":{"mode":"automatic"}}`)
	write(filepath.Join(roaming, `Mozilla\Firefox\Profiles\a.default\prefs.js`), `user_pref("network.trr.mode", 3);`)
	nobody := func(string) bool { return false }
	if found := Bypassing(local, roaming, nobody); !slices.Equal(found, []string{"Chrome", "Firefox"}) {
		t.Fatal(found)
	}
	if found := Bypassing(local, roaming, func(policy string) bool { return policy == `Google\Chrome` }); !slices.Equal(found, []string{"Firefox"}) {
		t.Fatal(found)
	}
}

func TestUnder(t *testing.T) {
	for _, c := range []struct {
		name, suffix string
		want         bool
	}{{"a.corp.example", "corp.example", true}, {"corp.example", "corp.example", true}, {"notcorp.example", "corp.example", false}, {"a.home", "home", false}, {"a.b", "", false}} {
		if under(c.name, c.suffix) != c.want {
			t.Error(c)
		}
	}
}
