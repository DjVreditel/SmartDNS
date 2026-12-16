package system

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"smartdns-client/core"
)

func TestNewVersionOfAProgramIsFound(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{`app-1.0.9\Chat.exe`, `app-1.0.10\Chat.exe`, `app-old\Chat.exe`, `packages\Chat.exe`, `[a]+\Tool.exe`} {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string][]string{
		`app-1.0.9\Chat.exe`:            {`app-1.0.10\Chat.exe`, `app-1.0.9\Chat.exe`},
		`APP-0.9\chat.EXE`:              {`app-1.0.10\Chat.exe`, `app-1.0.9\Chat.exe`},
		`[a]+\Tool.exe`:                 {`[a]+\Tool.exe`},
		`packages\Missing.exe`:          nil,
		`packages\..\packages\Chat.exe`: {`packages\Chat.exe`},
	} {
		got := programFiles([]core.App{{Path: filepath.Join(dir) + `\` + name}})
		for i := range got {
			got[i] = strings.TrimPrefix(got[i], dir+`\`)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

func TestRunningProgramsAreNamed(t *testing.T) {
	powershell := filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`)
	if name := ProgramName(powershell); !strings.HasPrefix(name, "Windows PowerShell") {
		t.Fatal(name)
	}
	list, err := RunningPrograms()
	if err != nil {
		t.Fatal(err)
	}
	for _, app := range list {
		if app.Name == "" || strings.HasPrefix(strings.ToLower(app.Path), strings.ToLower(os.Getenv("SystemRoot"))+`\`) {
			t.Errorf("%+v", app)
		}
	}
}

func TestPresetIsFoundWhereverItIsInstalled(t *testing.T) {
	disk := t.TempDir()
	home, own := filepath.Join(disk, `Users\me`), filepath.Join(disk, `Games\Steam`)
	for _, file := range []string{home + `\AppData\Local\Discord\app-1.0.9\Discord.exe`, home + `\AppData\Local\Discord\Update.exe`,
		own + `\steam.exe`, own + `\bin\cef\steamwebhelper.exe`, own + `\readme.txt`, own + `\steamapps\common\Game\game.exe`} {
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	c := computer{bases: map[string][]string{"{local}": {home + `\AppData\Local`}, "{programs}": {disk + `\Program Files`}},
		programs: []installedProgram{{"Steam", "Valve", own}, {"Steamship Simulator", "Other", home}}}
	for id, want := range map[string][]string{
		"discord": {home + `\AppData\Local\Discord\Update.exe`, home + `\AppData\Local\Discord\app-1.0.9\Discord.exe`},
		"steam":   {own + `\bin\cef\steamwebhelper.exe`, own + `\steam.exe`}, "slack": nil, "gemini": nil,
	} {
		preset, _ := core.FindPreset(id)
		if got := presetFiles(preset, c.roots(preset), fileLimit); !slices.Equal(got, want) {
			t.Errorf("%s: %q", id, got)
		}
	}
	for dir, want := range map[string]bool{own: true, disk + `\Program Files`: false, disk: false, home + `\AppData`: false, `C:\`: false, `\\nas\steam`: false, `.`: false, os.Getenv("SystemRoot") + `\System32`: false} {
		if c.narrow(dir) != want {
			t.Errorf("narrow %q is not %v", dir, want)
		}
	}
}

func TestTitles(t *testing.T) {
	for full, want := range map[string]bool{"Signal": true, "Signal 8.1.0": true, "Zoom (64-bit)": false, "SignalR Tools": false, "Signal Desktop Helper": false} {
		if titled(full, "Signal") != want {
			t.Errorf("%q", full)
		}
	}
}

func TestProgramHasAnIcon(t *testing.T) {
	icon, err := ProgramIcon(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"))
	if err != nil || !strings.HasPrefix(icon, "data:image/png;base64,") || len(icon) < 500 {
		t.Fatal(err, len(icon))
	}
}
