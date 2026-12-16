package core

import (
	"crypto/rand"
	"net/netip"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

const listLimit = 16 << 20

var mask = regexp.MustCompile(`^=?([a-z0-9_*?]([a-z0-9_*?-]{0,61}[a-z0-9_*?])?)(\.[a-z0-9_*?]([a-z0-9_*?-]{0,61}[a-z0-9_*?])?)*$`)

func NewID() string { return strings.ToLower(rand.Text()[:12]) }

func CleanMask(text string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(text))
	if name, ok := CleanName(s); ok && !strings.ContainsAny(s, "*?=") {
		return name, true
	}
	s = strings.TrimSuffix(s, ".")
	return s, len(s) <= 253 && mask.MatchString(s)
}

type matcher struct {
	exact map[string]struct{}
	under map[string]struct{}
	masks []string
}

func newMatcher(hosts []string, list string) matcher {
	m := matcher{map[string]struct{}{}, map[string]struct{}{}, nil}
	for _, host := range hosts {
		host, ok := CleanMask(host)
		name, exact := strings.CutPrefix(host, "=")
		switch {
		case !ok:
		case strings.ContainsAny(name, "*?"):
			m.masks = append(m.masks, name)
		case exact:
			m.exact[name] = struct{}{}
		default:
			m.under[name] = struct{}{}
		}
	}
	for _, name := range ParseHosts(list) {
		m.under[name] = struct{}{}
	}
	return m
}

func (m matcher) match(name string) string {
	if _, ok := m.exact[name]; ok {
		return name
	}
	found := ""
	suffixes(name, func(s string) bool {
		if _, ok := m.under[s]; ok {
			found = s
		}
		return found != ""
	})
	if found != "" {
		return found
	}
	for _, one := range m.masks {
		if ok, err := path.Match(one, name); ok && err == nil {
			return one
		}
	}
	return ""
}

func ParseHosts(text string) []string {
	var names []string
	seen := map[string]struct{}{}
	for line := range strings.Lines(text) {
		line, _, _ = strings.Cut(line, "#")
		for _, word := range strings.FieldsFunc(line, func(r rune) bool { return r <= ' ' || r == ';' || r == ',' || r == 0xFEFF }) {
			if _, err := netip.ParseAddr(word); err == nil {
				continue
			}
			name, ok := CleanName(word)
			if _, known := seen[name]; ok && !known {
				seen[name] = struct{}{}
				names = append(names, name)
			}
		}
	}
	return names
}

func listPath(dir, id string) string { return filepath.Join(dir, "lists", id+".txt") }

func readList(dir string, r Rule) string {
	if r.File == "" {
		return ""
	}
	data, _ := os.ReadFile(listPath(dir, r.ID))
	return string(data)
}
