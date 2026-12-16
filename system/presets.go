package system

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/sys/windows/registry"

	"smartdns-client/core"
)

const (
	fileLimit     = 400
	folderDepth   = 7
	uninstallPath = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`
	profilesPath  = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList`
)

type installedProgram struct{ title, maker, dir string }

type computer struct {
	bases    map[string][]string
	programs []installedProgram
}

func readComputer() computer {
	var homes []string
	for _, id := range subkeys(registry.LOCAL_MACHINE, profilesPath) {
		if strings.HasPrefix(id, "S-1-5-21-") || strings.HasPrefix(id, "S-1-12-1-") {
			if home := readValue(registry.LOCAL_MACHINE, profilesPath+`\`+id, "ProfileImagePath"); home != "" {
				homes = append(homes, home)
			}
		}
	}
	each := func(part string) []string {
		out := make([]string, len(homes))
		for i, home := range homes {
			out[i] = filepath.Join(home, part)
		}
		return out
	}
	c := computer{bases: map[string][]string{
		"{home}": homes, "{local}": each(`AppData\Local`), "{roaming}": each(`AppData\Roaming`),
		"{programs}": {os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")}, "{data}": {os.Getenv("ProgramData")}, "{drive}": {os.Getenv("SystemDrive") + `\`},
	}}
	c.read(registry.LOCAL_MACHINE, uninstallPath)
	c.read(registry.LOCAL_MACHINE, strings.Replace(uninstallPath, `SOFTWARE\`, `SOFTWARE\WOW6432Node\`, 1))
	for _, user := range subkeys(registry.USERS, "") {
		c.read(registry.USERS, user+`\`+uninstallPath)
	}
	return c
}

func subkeys(root registry.Key, name string) []string {
	key, err := registry.OpenKey(root, name, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer key.Close()
	names, _ := key.ReadSubKeyNames(-1)
	return names
}

func readValue(root registry.Key, name, value string) string {
	key, err := registry.OpenKey(root, name, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	return valueOf(key, value)
}

func valueOf(key registry.Key, value string) string {
	text, kind, err := key.GetStringValue(value)
	if err != nil {
		return ""
	}
	if kind == registry.EXPAND_SZ {
		if full, err := registry.ExpandString(text); err == nil {
			return full
		}
	}
	return text
}

func (c *computer) read(root registry.Key, name string) {
	for _, id := range subkeys(root, name) {
		key, err := registry.OpenKey(root, name+`\`+id, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		p := installedProgram{title: valueOf(key, "DisplayName"), maker: valueOf(key, "Publisher"), dir: valueOf(key, "InstallLocation")}
		if p.dir == "" {
			icon, _, _ := strings.Cut(strings.Trim(valueOf(key, "DisplayIcon"), `"`), ",")
			if strings.EqualFold(filepath.Ext(icon), ".exe") {
				p.dir = filepath.Dir(icon)
			}
		}
		key.Close()
		p.dir = filepath.Clean(strings.Trim(p.dir, `"`))
		if p.title != "" && c.narrow(p.dir) {
			c.programs = append(c.programs, p)
		}
	}
}

func (c *computer) narrow(dir string) bool {
	if !filepath.IsAbs(dir) || len(filepath.VolumeName(dir)) != 2 || filepath.Dir(dir) == dir {
		return false
	}
	if inside(dir, os.Getenv("SystemRoot")) {
		return false
	}
	for _, bases := range c.bases {
		for _, base := range bases {
			if inside(base, dir) {
				return false
			}
		}
	}
	return true
}

func inside(path, dir string) bool {
	path, dir = strings.ToLower(filepath.Clean(path)), strings.ToLower(filepath.Clean(dir))
	return path == dir || strings.HasPrefix(path, strings.TrimSuffix(dir, `\`)+`\`)
}

func (c *computer) roots(p core.Preset) []string {
	var found []string
	for _, folder := range p.Folders {
		base, rest, _ := strings.Cut(folder, `\`)
		dirs := c.bases[base]
		for _, part := range strings.Split(rest, `\`) {
			dirs = step(dirs, part)
		}
		found = append(found, dirs...)
	}
	for _, one := range c.programs {
		if slices.ContainsFunc(p.Titles, func(title string) bool { return titled(one.title, title) }) || slices.Contains(p.Makers, one.maker) {
			found = append(found, one.dir)
		}
	}
	slices.SortFunc(found, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	var roots []string
	for _, dir := range found {
		if len(roots) > 0 && slices.ContainsFunc(roots, func(root string) bool { return inside(dir, root) }) {
			continue
		}
		if _, err := os.Stat(dir); err == nil {
			roots = append(roots, dir)
		}
	}
	return roots
}

func titled(full, title string) bool {
	rest, ok := strings.CutPrefix(strings.ToLower(full), strings.ToLower(title))
	rest = strings.TrimSpace(rest)
	return ok && (rest == "" || rest[0] == '(' || (rest[0] >= '0' && rest[0] <= '9'))
}

func step(dirs []string, part string) []string {
	var found []string
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		if !strings.Contains(part, "*") {
			found = append(found, filepath.Join(dir, part))
			continue
		}
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			if ok, _ := path.Match(strings.ToLower(part), strings.ToLower(entry.Name())); ok {
				found = append(found, filepath.Join(dir, entry.Name()))
			}
		}
	}
	return found
}

func presetFiles(p core.Preset, roots []string, limit int) []string {
	var files []string
	for _, root := range roots {
		filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return nil
			case len(files) >= limit:
				return fs.SkipAll
			case entry.IsDir():
				deep := strings.Count(path[len(root):], `\`) >= folderDepth
				if deep || slices.ContainsFunc(p.Skip, func(name string) bool { return strings.EqualFold(name, entry.Name()) }) {
					return fs.SkipDir
				}
			case entry.Type().IsRegular() && strings.EqualFold(filepath.Ext(path), ".exe"):
				files = append(files, path)
			}
			return nil
		})
	}
	return files
}

type FoundPreset struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Group string   `json:"group"`
	Sites []string `json:"sites"`
	Roots []string `json:"roots"`
}

func FindPresets() []FoundPreset {
	c := readComputer()
	found := make([]FoundPreset, len(core.Presets))
	for i, p := range core.Presets {
		found[i] = FoundPreset{ID: p.ID, Name: p.Name, Group: p.Group, Sites: p.Sites, Roots: []string{}}
		if roots := c.roots(p); len(presetFiles(p, roots, 1)) > 0 {
			found[i].Roots = roots
		}
		if p.Sites == nil {
			found[i].Sites = []string{}
		}
	}
	return found
}
