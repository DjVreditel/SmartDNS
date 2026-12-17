package core

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/ameshkov/dnsstamps"
)

type Protocol string

const (
	Plain    Protocol = "plain"
	DoH      Protocol = "doh"
	DoH3     Protocol = "doh3"
	DoT      Protocol = "dot"
	DoQ      Protocol = "doq"
	DNSCrypt Protocol = "dnscrypt"
	Relay    Protocol = "relay"
	NextDNS  Protocol = "nextdns"
)

type Server struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Protocol  Protocol `json:"protocol"`
	Address   string   `json:"address"`
	URL       string   `json:"url"`
	Host      string   `json:"host"`
	Hashes    []string `json:"hashes"`
	PublicKey string   `json:"publicKey"`
	Provider  string   `json:"provider"`
	NoPadding bool     `json:"noPadding"`
	DNSSEC    bool     `json:"dnssec"`
	Profile   string   `json:"profile"`
	Device    string   `json:"device"`
}

type Pool struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Servers []string `json:"servers"`
}

func splitAddress(text, port string) (string, string, error) {
	if text == "" {
		return "", port, nil
	}
	if addr, err := netip.ParseAddr(strings.Trim(text, "[]")); err == nil {
		return addr.String(), port, nil
	}
	if addr, err := netip.ParseAddrPort(text); err == nil {
		return addr.Addr().String(), strconv.Itoa(int(addr.Port())), nil
	}
	return "", "", errors.New("Адрес сервера должен быть IP или IP:порт")
}

func splitHost(text, port string) (string, string, error) {
	host := text
	if h, p, err := net.SplitHostPort(text); err == nil {
		if n, err := strconv.ParseUint(p, 10, 16); err != nil || n == 0 {
			return "", "", errors.New("Неверное имя сервера")
		}
		host, port = h, p
	}
	if _, err := netip.ParseAddr(host); err != nil && !hostName.MatchString(strings.ToLower(host)) {
		return "", "", errors.New("Неверное имя сервера")
	}
	return strings.ToLower(host), port, nil
}

func (s Server) defaultPort() string {
	switch s.Protocol {
	case Plain:
		return "53"
	case DoT, DoQ:
		return "853"
	}
	return "443"
}

func (s Server) link() (*url.URL, error) {
	text := s.URL
	if s.Protocol == NextDNS {
		text = "https://dns.nextdns.io/" + url.PathEscape(s.Profile)
		if s.Device != "" {
			text += "/" + url.PathEscape(s.Device)
		}
	}
	u, err := url.Parse(text)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return nil, errors.New("Ссылка DoH должна начинаться с https://")
	}
	return u, nil
}

func keyBytes(text string) ([]byte, error) {
	key, err := hex.DecodeString(strings.NewReplacer(":", "", " ", "").Replace(text))
	if err != nil || len(key) != 32 {
		return nil, errors.New("Ключ и отпечаток состоят из 64 знаков 0-9 и A-F")
	}
	return key, nil
}

func (s Server) Check() error {
	if strings.TrimSpace(s.Name) == "" {
		return errors.New("Назовите сервер")
	}
	if _, _, err := splitAddress(s.Address, s.defaultPort()); err != nil {
		return err
	}
	for _, hash := range s.Hashes {
		if _, err := keyBytes(hash); err != nil {
			return err
		}
	}
	noAddress := s.Address == ""
	switch s.Protocol {
	case Plain, Relay:
		if noAddress {
			return errors.New("Укажите IP-адрес сервера")
		}
	case DoH, DoH3:
		_, err := s.link()
		return err
	case NextDNS:
		if s.Profile == "" || strings.ContainsAny(s.Profile, "/?# ") {
			return errors.New("Укажите ID конфигурации NextDNS")
		}
	case DoT, DoQ:
		if s.Host == "" && noAddress {
			return errors.New("Укажите имя или IP-адрес сервера")
		}
		if s.Host != "" {
			_, _, err := splitHost(s.Host, s.defaultPort())
			return err
		}
	case DNSCrypt:
		if noAddress {
			return errors.New("Укажите IP-адрес сервера")
		}
		if s.Provider == "" {
			return errors.New("Укажите имя провайдера DNSCrypt")
		}
		_, err := keyBytes(s.PublicKey)
		return err
	default:
		return errors.New("Неизвестный протокол")
	}
	return nil
}

const relayStamp = 0x81

var stampProtocols = map[dnsstamps.StampProtoType]Protocol{
	dnsstamps.StampProtoTypePlain: Plain, dnsstamps.StampProtoTypeDNSCrypt: DNSCrypt, dnsstamps.StampProtoTypeDoH: DoH,
	dnsstamps.StampProtoTypeTLS: DoT, dnsstamps.StampProtoTypeDoQ: DoQ,
}

func FromStamp(text string) (s Server, err error) {
	bad := errors.New("Это не похоже на ссылку sdns://")
	defer func() {
		if recover() != nil {
			s, err = Server{}, bad
		}
	}()
	text = strings.TrimSpace(text)
	raw, ok := strings.CutPrefix(text, "sdns://")
	if !ok {
		return s, bad
	}
	data, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(raw, "="))
	if err != nil || len(data) < 2 {
		return s, bad
	}
	if data[0] == relayStamp {
		if len(data) != int(data[1])+2 {
			return s, bad
		}
		host, port, err := splitAddress(string(data[2:]), "443")
		if err != nil {
			return s, bad
		}
		return Server{Protocol: Relay, Address: compact(host, port, "443")}, nil
	}
	stamp, err := dnsstamps.NewServerStampFromString("sdns://" + base64.RawURLEncoding.EncodeToString(data))
	if err != nil {
		return s, bad
	}
	protocol, ok := stampProtocols[stamp.Proto]
	if !ok {
		return s, bad
	}
	s = Server{Protocol: protocol, DNSSEC: stamp.Props&dnsstamps.ServerInformalPropertyDNSSEC != 0, Hashes: []string{}}
	host, port, err := splitAddress(stamp.ServerAddrStr, s.defaultPort())
	if err != nil && strings.HasPrefix(stamp.ServerAddrStr, ":") {
		port, err = stamp.ServerAddrStr[1:], nil
	}
	if err != nil {
		return Server{}, bad
	}
	if host != "" {
		s.Address = compact(host, port, s.defaultPort())
	}
	for _, hash := range stamp.Hashes {
		if len(hash) > 0 {
			s.Hashes = append(s.Hashes, hex.EncodeToString(hash))
		}
	}
	switch protocol {
	case DNSCrypt:
		s.PublicKey, s.Provider = hex.EncodeToString(stamp.ServerPk), strings.TrimSuffix(stamp.ProviderName, ".")
	case DoH:
		s.URL = "https://" + withPort(stamp.ProviderName, port, "443") + stamp.Path
	case DoT, DoQ:
		s.Host = withPort(stamp.ProviderName, port, "853")
	}
	return s, nil
}

func withPort(host, port, usual string) string {
	if _, _, err := net.SplitHostPort(host); err == nil || port == usual || port == "" {
		return host
	}
	return net.JoinHostPort(host, port)
}

func compact(host, port, usual string) string {
	if port == usual {
		return host
	}
	return net.JoinHostPort(host, port)
}

func (s Server) Stamp() (string, error) {
	if err := s.Check(); err != nil {
		return "", err
	}
	host, port, _ := splitAddress(s.Address, s.defaultPort())
	address := ""
	if host != "" {
		address = net.JoinHostPort(host, port)
	}
	if s.Protocol == Relay {
		return "sdns://" + base64.RawURLEncoding.EncodeToString(append([]byte{relayStamp, byte(len(address))}, address...)), nil
	}
	stamp := dnsstamps.ServerStamp{ServerAddrStr: address}
	if s.DNSSEC {
		stamp.Props = dnsstamps.ServerInformalPropertyDNSSEC
	}
	for _, text := range s.Hashes {
		hash, _ := keyBytes(text)
		stamp.Hashes = append(stamp.Hashes, hash)
	}
	switch s.Protocol {
	case Plain:
		stamp.Proto = dnsstamps.StampProtoTypePlain
	case DNSCrypt:
		stamp.Proto, stamp.ProviderName = dnsstamps.StampProtoTypeDNSCrypt, s.Provider
		stamp.ServerPk, _ = keyBytes(s.PublicKey)
	case DoH, DoH3, NextDNS:
		u, err := s.link()
		if err != nil {
			return "", err
		}
		stamp.Proto, stamp.ProviderName, stamp.Path = dnsstamps.StampProtoTypeDoH, u.Host, u.RequestURI()
	case DoT, DoQ:
		stamp.Proto, stamp.ProviderName = dnsstamps.StampProtoTypeTLS, s.Host
		if s.Protocol == DoQ {
			stamp.Proto = dnsstamps.StampProtoTypeDoQ
		}
		if stamp.ProviderName == "" {
			stamp.ProviderName = host
		}
	}
	return stamp.String(), nil
}

type Listed struct {
	Server Server `json:"server"`
	About  string `json:"about"`
}

func ParseServerList(text string) []Listed {
	found := []Listed{}
	name, about := "", ""
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "## "):
			name, about = strings.TrimSpace(line[3:]), ""
		case strings.HasPrefix(line, "sdns://"):
			s, err := FromStamp(line)
			if err != nil {
				continue
			}
			s.Name = name
			if name == "" {
				s.Name = s.Address
			}
			if s.Check() == nil && !slices.ContainsFunc(found, func(l Listed) bool {
				return l.Server.Name == s.Name && l.Server.Protocol == s.Protocol && l.Server.Address == s.Address
			}) {
				found = append(found, Listed{Server: s, About: about})
			}
		case line != "" && name != "" && about == "" && !strings.HasPrefix(line, "#"):
			about = line
		}
	}
	return found
}
