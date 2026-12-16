package core

import (
	"net/netip"
	"regexp"
	"strings"

	"github.com/miekg/dns"
)

var hostName = regexp.MustCompile(`^([a-z0-9_]([a-z0-9_-]{0,61}[a-z0-9])?\.)+[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`)

func CleanName(text string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(text))
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
	}
	if i := strings.IndexAny(s, "/?#:"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSuffix(s, ".")
	s = strings.TrimPrefix(strings.TrimPrefix(s, "*."), "www.")
	return s, len(s) <= 253 && hostName.MatchString(s)
}

func suffixes(name string, visit func(string) bool) {
	for name != "" {
		if visit(name) {
			return
		}
		_, rest, ok := strings.Cut(name, ".")
		if !ok {
			return
		}
		name = rest
	}
}

type Routes map[string]struct{}

func ParseRoutes(text string) Routes {
	routes := Routes{}
	for line := range strings.Lines(text) {
		if name := strings.TrimSpace(line); hostName.MatchString(name) {
			routes[name] = struct{}{}
		}
	}
	return routes
}

func (r Routes) Match(name string) string {
	found := ""
	suffixes(name, func(s string) bool {
		if _, ok := r[s]; ok {
			found = s
		}
		return found != ""
	})
	return found
}

func isLocal(name string, qtype uint16) bool {
	if !strings.Contains(name, ".") {
		return true
	}
	for _, zone := range []string{"local", "lan", "home", "internal", "localdomain", "home.arpa"} {
		if strings.HasSuffix(name, "."+zone) {
			return true
		}
	}
	if qtype != dns.TypePTR {
		return false
	}
	addr, ok := reverseAddr(name)
	return ok && (addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast())
}

func reverseAddr(name string) (netip.Addr, bool) {
	if v4, ok := strings.CutSuffix(name, ".in-addr.arpa"); ok {
		p := strings.Split(v4, ".")
		for len(p) < 4 {
			p = append([]string{"0"}, p...)
		}
		addr, err := netip.ParseAddr(p[3] + "." + p[2] + "." + p[1] + "." + p[0])
		return addr, err == nil && len(p) == 4
	}
	if v6, ok := strings.CutSuffix(name, ".ip6.arpa"); ok {
		p := strings.Split(v6, ".")
		if len(p) != 32 {
			return netip.Addr{}, false
		}
		var b strings.Builder
		for i := 31; i >= 0; i-- {
			b.WriteString(p[i])
			if i%4 == 0 && i > 0 {
				b.WriteByte(':')
			}
		}
		addr, err := netip.ParseAddr(b.String())
		return addr, err == nil
	}
	return netip.Addr{}, false
}
