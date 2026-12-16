package system

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

const (
	Title       = "Smart DNS"
	ServiceName = "SmartDNS"
	exeName     = "SmartDNS.exe"
)

func known(id *windows.KNOWNFOLDERID, fallback string) string {
	if path, err := windows.KnownFolderPath(id, 0); err == nil {
		return path
	}
	return fallback
}

func InstallDir() string {
	return filepath.Join(known(windows.FOLDERID_ProgramFiles, `C:\Program Files`), Title)
}

func InstalledExe() string { return filepath.Join(InstallDir(), exeName) }

func DataDir() string {
	return filepath.Join(known(windows.FOLDERID_ProgramData, `C:\ProgramData`), ServiceName)
}

func Installed() bool {
	_, err := os.Stat(InstalledExe())
	return err == nil
}
