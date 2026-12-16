package system

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"smartdns-client/core"
)

var versionPart = regexp.MustCompile(`\d+(?:\.\d+)+`)

func programFiles(apps []core.App) []string {
	var files []string
	var c *computer
	for _, app := range apps {
		if p, ok := core.FindPreset(app.Preset); ok {
			if c == nil {
				read := readComputer()
				c = &read
			}
			files = append(files, presetFiles(p, c.roots(p), fileLimit)...)
			continue
		}
		for _, path := range everyVersion(app.Path) {
			if real, err := filepath.EvalSymlinks(path); err == nil {
				path = real
			}
			if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
				files = append(files, path)
			}
		}
	}
	slices.Sort(files)
	return slices.Compact(files)
}

func everyVersion(path string) []string {
	volume := filepath.VolumeName(path)
	found := []string{volume + `\`}
	for _, part := range strings.Split(strings.Trim(path[len(volume):], `\`), `\`) {
		var next []string
		for _, dir := range found {
			next = append(next, sameName(dir, part)...)
		}
		found = next
	}
	return found
}

func sameName(dir, part string) []string {
	exact := []string{filepath.Join(dir, part)}
	if !versionPart.MatchString(part) {
		return exact
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return exact
	}
	pieces := versionPart.Split(part, -1)
	for i := range pieces {
		pieces[i] = regexp.QuoteMeta(pieces[i])
	}
	pattern := regexp.MustCompile(`(?i)^` + strings.Join(pieces, versionPart.String()) + `$`)
	var found []string
	for _, entry := range entries {
		if pattern.MatchString(entry.Name()) {
			found = append(found, filepath.Join(dir, entry.Name()))
		}
	}
	return found
}

func RunningPrograms() ([]core.App, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snapshot)
	own, _ := os.Executable()
	system := strings.ToLower(os.Getenv("SystemRoot")) + `\`
	seen := map[string]bool{strings.ToLower(own): true, strings.ToLower(InstalledExe()): true}
	found := []core.App{}
	entry := windows.ProcessEntry32{}
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		path := processPath(entry.ProcessID)
		key := strings.ToLower(path)
		if !strings.HasSuffix(key, ".exe") || seen[key] || strings.HasPrefix(key, system) {
			continue
		}
		seen[key] = true
		found = append(found, core.App{Name: ProgramName(path), Path: path})
	}
	slices.SortFunc(found, func(a, b core.App) int {
		return strings.Compare(strings.ToLower(a.Name+a.Path), strings.ToLower(b.Name+b.Path))
	})
	return found, nil
}

func processPath(id uint32) string {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(process)
	path := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(path))
	if windows.QueryFullProcessImageName(process, 0, &path[0], &size) != nil {
		return ""
	}
	return windows.UTF16ToString(path[:size])
}

func ProgramName(path string) string {
	if name := strings.TrimSpace(describedName(path)); name != "" {
		return name
	}
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func describedName(path string) string {
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil || size == 0 {
		return ""
	}
	info := make([]byte, size)
	if windows.GetFileVersionInfo(path, 0, size, unsafe.Pointer(&info[0])) != nil {
		return ""
	}
	var language *[2]uint16
	var length uint32
	if windows.VerQueryValue(unsafe.Pointer(&info[0]), `\VarFileInfo\Translation`, unsafe.Pointer(&language), &length) != nil || length < 4 {
		return ""
	}
	var text *uint16
	if windows.VerQueryValue(unsafe.Pointer(&info[0]), fmt.Sprintf(`\StringFileInfo\%04x%04x\FileDescription`, language[0], language[1]), unsafe.Pointer(&text), &length) != nil || length == 0 {
		return ""
	}
	return windows.UTF16ToString(unsafe.Slice(text, length))
}
