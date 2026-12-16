package main

import (
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"smartdns-client/core"
	"smartdns-client/prefs"
	"smartdns-client/system"
)

const backupLimit = 128 << 20

type backupFile struct {
	Program     string            `json:"program"`
	Backup      core.Backup       `json:"backup"`
	Preferences prefs.Preferences `json:"preferences"`
}

func exportTo(path string) error {
	file := backupFile{Program: system.Title, Preferences: prefs.Load()}
	if err := system.Call("/backup", system.Command{}, &file.Backup); err != nil {
		return err
	}
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func readBackup(path string) (backupFile, error) {
	var file backupFile
	data, err := os.ReadFile(path)
	if err != nil {
		return file, err
	}
	if len(data) > backupLimit || json.Unmarshal(data, &file) != nil || file.Program != system.Title {
		return file, errors.New("Это не файл настроек Smart DNS")
	}
	if file.Backup.Link != "" {
		_, err = core.ParseLink(file.Backup.Link)
	}
	return file, err
}

func importFrom(path string) error {
	file, err := readBackup(path)
	if err != nil {
		return err
	}
	var same bool
	if system.Call("/same", system.Command{Link: file.Backup.Link}, &same) != nil || !same {
		link := file.Backup.Link
		if link == "" {
			link = system.Standalone
		}
		if err := system.Install(link, version, ""); err != nil {
			return err
		}
	}
	return system.Call("/restore", file.Backup, nil)
}

func (a *App) Export() (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: prefs.T("Сохранить настройки", "Save the settings"),
		DefaultFilename: "Smart DNS " + time.Now().Format("2006-01-02") + ".json", Filters: []runtime.FileFilter{{DisplayName: "Smart DNS", Pattern: "*.json"}}})
	if err != nil || path == "" {
		return "", err
	}
	state := a.Status().State
	if state.Linked || state.Locked {
		err = system.RunElevated("export", path)
	} else {
		err = exportTo(path)
	}
	return path, translated(err)
}

type PickedBackup struct {
	Path    string `json:"path"`
	Host    string `json:"host"`
	Servers int    `json:"servers"`
	Rules   int    `json:"rules"`
}

func (a *App) PickBackup() (PickedBackup, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: prefs.T("Файл настроек Smart DNS", "Smart DNS settings file"),
		Filters: []runtime.FileFilter{{DisplayName: "Smart DNS", Pattern: "*.json"}}})
	if err != nil || path == "" {
		return PickedBackup{}, err
	}
	file, err := readBackup(path)
	if err != nil {
		return PickedBackup{}, translated(err)
	}
	picked := PickedBackup{Path: path, Servers: len(file.Backup.Settings.Servers) + len(file.Backup.Settings.Pools), Rules: len(file.Backup.Settings.Rules)}
	if link, err := core.ParseLink(file.Backup.Link); err == nil {
		picked.Host = link.Host
	}
	return picked, nil
}

func (a *App) Import(path string) error {
	if err := system.RunElevated("import", path); err != nil {
		return translated(err)
	}
	file, err := readBackup(path)
	if err != nil {
		return translated(err)
	}
	if err := prefs.Replace(file.Preferences); err != nil {
		return err
	}
	if file.Preferences.HideTray {
		return nil
	}
	return startTray()
}
