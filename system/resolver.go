package system

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/miekg/dns"
	"golang.org/x/sys/windows"
)

var publicServers = []string{"1.1.1.1", "9.9.9.9"}

type adapter struct {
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
		if a.OperStatus != windows.IfOperStatusUp || a.IfType == windows.IF_TYPE_SOFTWARE_LOOPBACK {
			continue
		}
		item := adapter{metric: a.Ipv4Metric, suffix: strings.ToLower(strings.Trim(windows.UTF16PtrToString(a.DnsSuffix), "."))}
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
		if len(item.servers) > 0 {
			found = append(found, item)
		}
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
	return slices.ContainsFunc(r.list(), func(a adapter) bool { return under(name, a.suffix) })
}

func (r *Resolver) servers(name string) []string {
	var own, rest []string
	for _, a := range r.list() {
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
	err := errors.New("no DNS servers")
	for _, server := range r.servers(name) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var answer *dns.Msg
		if answer, err = exchange(ctx, q, net.JoinHostPort(server, "53")); err == nil {
			return answer, nil
		}
	}
	return nil, err
}

func exchange(ctx context.Context, q *dns.Msg, server string) (*dns.Msg, error) {
	client := dns.Client{Timeout: 1500 * time.Millisecond}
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
