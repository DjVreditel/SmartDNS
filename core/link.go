package core

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

var linkPath = regexp.MustCompile(`^/dns-query/([A-Za-z0-9_-]{20,64})$`)

type Link struct {
	Host  string
	Port  string
	Token string
}

func ParseLink(text string) (Link, error) {
	bad := errors.New("Это не похоже на ссылку Smart DNS. Она начинается с https:// и содержит /dns-query/")
	u, err := url.Parse(strings.TrimSpace(text))
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" {
		return Link{}, bad
	}
	m := linkPath.FindStringSubmatch(u.Path)
	if m == nil {
		return Link{}, bad
	}
	port := u.Port()
	if port == "" {
		port = "443"
	}
	return Link{Host: u.Hostname(), Port: port, Token: m[1]}, nil
}

func (l Link) origin() string {
	host := l.Host
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return "https://" + host + ":" + l.Port
}

func (l Link) String() string { return l.origin() + "/dns-query/" + l.Token }

func (l Link) sites() string { return l.origin() + "/sites/" + l.Token }

func (l Link) routes() string { return l.origin() + "/routes/" + l.Token }
