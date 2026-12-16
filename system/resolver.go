package system

import (
	"context"
	"errors"
	"math/bits"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/miekg/dns"
	"golang.org/x/sys/windows"

	"smartdns-client/core"
)

var publicServers = []string{"1.1.1.1", "9.9.9.9"}

type adapter struct {
	name    string
	about   string
	index4  uint32
	index6  uint32
	up      bool
	metric  uint32
	suffix  string
	servers []string
}

type Resolver struct {
	mu       sync.Mutex
	adapters []adapter
	read     time.Time
}

func readAdapters() ([]adapter, error) {
	size := uint32(32 << 10)
	var buf []byte
	for {
		buf = make([]byte, size)
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, windows.GAA_FLAG_SKIP_ANYCAST|windows.GAA_FLAG_SKIP_MULTICAST|windows.GAA_FLAG_SKIP_UNICAST, 0, (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0])), &size)
		if err == nil {
			break
		}
		if !errors.Is(err, windows.ERROR_BUFFER_OVERFLOW) {
			return nil, err
		}
	}
	var found []adapter
	for a := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0])); a != nil; a = a.Next {
		if a.IfType == windows.IF_TYPE_SOFTWARE_LOOPBACK {
			continue
		}
		item := adapter{name: windows.UTF16PtrToString(a.FriendlyName), about: windows.UTF16PtrToString(a.Description), index4: a.IfIndex, index6: a.Ipv6IfIndex,
			up: a.OperStatus == windows.IfOperStatusUp, metric: a.Ipv4Metric, suffix: strings.ToLower(strings.Trim(windows.UTF16PtrToString(a.DnsSuffix), "."))}
		for s := a.FirstDnsServerAddress; s != nil; s = s.Next {
			addr, ok := netip.AddrFromSlice(s.Address.IP())
			addr = addr.Unmap()
			if !ok || addr.IsLoopback() || strings.HasPrefix(addr.String(), "fec0:") {
				continue
			}
			if addr.IsLinkLocalUnicast() && addr.Is6() {
				continue
			}
			item.servers = append(item.servers, addr.String())
		}
		found = append(found, item)
	}
	slices.SortStableFunc(found, func(a, b adapter) int { return int(a.metric) - int(b.metric) })
	return found, nil
}

func (r *Resolver) list() []adapter {
	r.mu.Lock()
	defer r.mu.Unlock()
	if time.Since(r.read) > 5*time.Second {
		if found, err := readAdapters(); err == nil {
			r.adapters, r.read = found, time.Now()
		}
	}
	return r.adapters
}

func under(name, suffix string) bool {
	return strings.Contains(suffix, ".") && (name == suffix || strings.HasSuffix(name, "."+suffix))
}

func (r *Resolver) Owned(name string) bool {
	return slices.ContainsFunc(r.list(), func(a adapter) bool { return a.up && len(a.servers) > 0 && under(name, a.suffix) })
}

func (r *Resolver) servers(name string) []string {
	var own, rest []string
	for _, a := range r.list() {
		if !a.up {
			continue
		}
		if under(name, a.suffix) {
			own = append(own, a.servers...)
		} else {
			rest = append(rest, a.servers...)
		}
	}
	if len(own) > 0 {
		return own
	}
	return append(rest, publicServers...)
}

func (r *Resolver) Ask(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	name := strings.ToLower(strings.TrimSuffix(q.Question[0].Name, "."))
	return askAny(ctx, q, r.servers(name), nil)
}

type Adapter struct {
	Name  string `json:"name"`
	About string `json:"about"`
	Up    bool   `json:"up"`
}

func (r *Resolver) Adapters() []Adapter {
	found := []Adapter{}
	for _, a := range r.list() {
		found = append(found, Adapter{Name: a.name, About: a.about, Up: a.up})
	}
	return found
}

func (r *Resolver) Via(name string) (core.Ask, core.Control, bool) {
	for _, a := range r.list() {
		if a.name != name || !a.up {
			continue
		}
		bind := bound(a)
		servers := a.servers
		if len(servers) == 0 {
			servers = publicServers
		}
		return func(ctx context.Context, q *dns.Msg) (*dns.Msg, error) { return askAny(ctx, q, servers, bind) }, bind, true
	}
	return nil, nil, false
}

const unicastInterface = 31

func bound(a adapter) core.Control {
	return func(network, _ string, c syscall.RawConn) error {
		var failed error
		err := c.Control(func(fd uintptr) {
			if strings.HasSuffix(network, "6") {
				failed = windows.SetsockoptInt(windows.Handle(fd), windows.IPPROTO_IPV6, unicastInterface, int(a.index6))
			} else {
				failed = windows.SetsockoptInt(windows.Handle(fd), windows.IPPROTO_IP, unicastInterface, int(bits.ReverseBytes32(a.index4)))
			}
		})
		return errors.Join(err, failed)
	}
}

func askAny(ctx context.Context, q *dns.Msg, servers []string, bind core.Control) (*dns.Msg, error) {
	err := errors.New("no DNS servers")
	for _, server := range servers {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var answer *dns.Msg
		if answer, err = exchange(ctx, q, net.JoinHostPort(server, "53"), bind); err == nil {
			return answer, nil
		}
	}
	return nil, err
}

func exchange(ctx context.Context, q *dns.Msg, server string, bind core.Control) (*dns.Msg, error) {
	client := dns.Client{Timeout: 1500 * time.Millisecond, Dialer: &net.Dialer{Timeout: 1500 * time.Millisecond, Control: bind}}
	r, _, err := client.ExchangeContext(ctx, q, server)
	if err == nil && r.Truncated {
		client.Net = "tcp"
		r, _, err = client.ExchangeContext(ctx, q, server)
	}
	if err != nil {
		return nil, err
	}
	if r.Rcode == dns.RcodeServerFailure || r.Rcode == dns.RcodeRefused {
		return nil, errors.New(dns.RcodeToString[r.Rcode])
	}
	return r, nil
}
