package prefs

import "testing"

func TestLanguageFollowsWindowsUntilChosen(t *testing.T) {
	for _, c := range []struct {
		chosen string
		system []string
		want   string
	}{
		{"", []string{"ru-RU", "en-US"}, Russian}, {"", []string{"en-US", "ru-RU"}, English}, {"", []string{"de-DE"}, English},
		{"", nil, English}, {Russian, []string{"en-US"}, Russian}, {English, []string{"ru-RU"}, English},
	} {
		if got := complete(Preferences{Language: c.chosen}, c.system); got.Language != c.want || got.Theme != System {
			t.Errorf("%v: %v", c, got)
		}
	}
}

func TestChoicesAreKeptApart(t *testing.T) {
	t.Setenv("LocalAppData", t.TempDir())
	if err := SetTheme(Dark); err != nil {
		t.Fatal(err)
	}
	if p := stored(); p.Language != "" || p.Theme != Dark {
		t.Fatal(p)
	}
	if err := SetLanguage(English); err != nil {
		t.Fatal(err)
	}
	if p := Load(); p.Language != English || p.Theme != Dark {
		t.Fatal(p)
	}
}
