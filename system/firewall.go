package system

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/netip"
	"os"
	"slices"

	"github.com/tailscale/wf"
	"golang.org/x/sys/windows"

	"smartdns-client/core"
)

var (
	providerID = wf.ProviderID(guid("provider"))
	sublayerID = wf.SublayerID(guid("sublayer"))

	amneziaSublayerID = wf.SublayerID{Data1: 0xc78056ff, Data2: 0x2bc1, Data3: 0x4211, Data4: [8]byte{0xaa, 0xdd, 0x7f, 0x35, 0x8d, 0xef, 0x20, 0x2d}}

	home = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16", "224.0.0.0/4", "255.255.255.255/32",
		"fc00::/7", "fe80::/10", "ff00::/8"}
	ruleNames = []string{"local dns", "local dns under amnezia", "loopback", "service", "dns", "server", "dhcp", "home", "everything"}
)

const (
	filesPerRule    = 100
	alreadyExists   = windows.Errno(windows.FWP_E_ALREADY_EXISTS)
	sublayerMissing = windows.Errno(windows.FWP_E_SUBLAYER_NOT_FOUND)
)

func guid(name string) windows.GUID {
	sum := sha256.Sum256([]byte("smartdns-client " + name))
	g := windows.GUID{Data1: uint32(sum[0])<<24 | uint32(sum[1])<<16 | uint32(sum[2])<<8 | uint32(sum[3]), Data2: uint16(sum[4])<<8 | uint16(sum[5]), Data3: uint16(sum[6])<<8 | uint16(sum[7])}
	copy(g.Data4[:], sum[8:16])
	return g
}

type family struct {
	name  string
	layer wf.LayerID
	v6    bool
	in    bool
}

var families = []family{{"4", wf.LayerALEAuthConnectV4, false, false}, {"6", wf.LayerALEAuthConnectV6, true, false},
	{"in4", wf.LayerALEAuthRecvAcceptV4, false, true}, {"in6", wf.LayerALEAuthRecvAcceptV6, true, true}}

type Firewall struct {
	open    *wf.Session
	applied *core.Policy
	files   []string
}

func is(field wf.FieldID, value any) *wf.Match {
	return &wf.Match{Field: field, Op: wf.MatchTypeEqual, Value: value}
}

func loopback() []*wf.Match {
	return []*wf.Match{{Field: wf.FieldFlags, Op: wf.MatchTypeFlagsAllSet, Value: wf.ConditionFlagIsLoopback}}
}

func addresses(v6 bool, list ...string) []*wf.Match {
	var out []*wf.Match
	for _, text := range list {
		prefix, err := netip.ParsePrefix(text)
		if err == nil && prefix.Addr().Is6() == v6 {
			out = append(out, is(wf.FieldIPRemoteAddress, prefix))
		}
	}
	return out
}

func (f *Firewall) Apply(p core.Policy, files []string) error {
	if f.applied != nil && *f.applied == p && slices.Equal(f.files, files) {
		return nil
	}
	open := p.Active && p.Healthy && (p.Mode == core.Lock || len(files) > 0)
	if !open {
		f.setOpen(false)
	}
	if err := f.rebuild(p, files); err != nil {
		f.applied = nil
		return err
	}
	if err := f.setOpen(open); err != nil {
		f.applied = nil
		return err
	}
	f.applied, f.files = &p, files
	return nil
}

func (f *Firewall) rebuild(p core.Policy, files []string) error {
	if f.applied != nil && f.applied.Active == p.Active && f.applied.Mode == p.Mode && f.applied.ServerIP == p.ServerIP && slices.Equal(f.files, files) {
		return nil
	}
	session, err := wf.New(&wf.Options{Name: Title})
	if err != nil {
		return err
	}
	defer session.Close()
	tx, err := session.BeginTransaction()
	if err != nil {
		return err
	}
	defer tx.Abort()
	clean(session)
	if p.Active {
		if err := install(session, p, files); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func clean(session *wf.Session) {
	for _, name := range ruleNames {
		for _, f := range families {
			session.DeleteRule(wf.RuleID(guid(name + f.name)))
		}
	}
	for _, f := range families {
		for i := 0; session.DeleteRule(wf.RuleID(guid(appsRule(i)+f.name))) == nil; i++ {
		}
	}
	session.DeleteSublayer(sublayerID)
	session.DeleteProvider(providerID)
}

func allowLocalDNS(session *wf.Session, f family, name string, sublayer wf.SublayerID, persistent bool) error {
	return session.AddRule(&wf.Rule{ID: wf.RuleID(guid(name + f.name)), Name: Title + ": " + name, Layer: f.layer, Sublayer: sublayer,
		Provider: providerID, Persistent: persistent, Weight: math.MaxUint64, Action: wf.ActionPermit, HardAction: true,
		Conditions: append(loopback(), is(wf.FieldIPRemotePort, uint16(53)))})
}

func appsRule(i int) string { return fmt.Sprintf("apps%d", i) }

func install(session *wf.Session, p core.Policy, files []string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	app, err := wf.AppID(exe)
	if err != nil {
		return err
	}
	var apps []*wf.Match
	for _, file := range files {
		id, err := wf.AppID(file)
		if err != nil {
			slog.Warn("program file", "path", file, "err", err)
			continue
		}
		apps = append(apps, is(wf.FieldALEAppID, id))
	}
	if err := session.AddProvider(&wf.Provider{ID: providerID, Name: Title, Persistent: true}); err != nil && !errors.Is(err, alreadyExists) {
		return err
	}
	if err := session.AddSublayer(&wf.Sublayer{ID: sublayerID, Name: Title, Provider: providerID, Persistent: true, Weight: 0xFFFF}); err != nil && !errors.Is(err, alreadyExists) {
		return err
	}
	for _, f := range families {
		if f.in && len(apps) == 0 {
			continue
		}
		add := func(name string, weight uint64, action wf.Action, conditions ...*wf.Match) {
			err = errors.Join(err, session.AddRule(&wf.Rule{ID: wf.RuleID(guid(name + f.name)), Name: Title + ": " + name,
				Layer: f.layer, Sublayer: sublayerID, Provider: providerID, Persistent: true, Weight: weight, Action: action, Conditions: conditions}))
		}
		if !f.in {
			err = errors.Join(err, allowLocalDNS(session, f, "local dns", sublayerID, true))
			if e := allowLocalDNS(session, f, "local dns under amnezia", amneziaSublayerID, false); !errors.Is(e, sublayerMissing) {
				err = errors.Join(err, e)
			}
		}
		add("loopback", 1500, wf.ActionPermit, loopback()...)
		for i, part := range slices.Collect(slices.Chunk(apps, filesPerRule)) {
			add(appsRule(i), 1050, wf.ActionBlock, part...)
		}
		if len(apps) > 0 || p.Mode == core.Lock {
			add("home", 1100, wf.ActionPermit, addresses(f.v6, home...)...)
		}
		if f.in {
			continue
		}
		add("service", 1400, wf.ActionPermit, is(wf.FieldALEAppID, app))
		if p.Mode == core.Normal {
			continue
		}
		add("dns", 1300, wf.ActionBlock, is(wf.FieldIPRemotePort, uint16(53)), is(wf.FieldIPRemotePort, uint16(853)))
		if p.Mode != core.Lock {
			continue
		}
		if server := addresses(f.v6, p.ServerIP+"/32"); len(server) > 0 {
			add("server", 1100, wf.ActionPermit, server...)
		}
		add("dhcp", 1100, wf.ActionPermit, is(wf.FieldIPProtocol, wf.IPProtoUDP), is(wf.FieldIPRemotePort, uint16(67)), is(wf.FieldIPRemotePort, uint16(547)))
		add("everything", 1000, wf.ActionBlock)
	}
	return err
}

func (f *Firewall) setOpen(open bool) error {
	if !open {
		if f.open != nil {
			for _, fam := range families {
				f.open.DeleteRule(wf.RuleID(guid("open" + fam.name)))
			}
			f.open.Close()
			f.open = nil
		}
		return nil
	}
	if f.open != nil {
		return nil
	}
	session, err := wf.New(&wf.Options{Name: Title + " open", Dynamic: true})
	if err != nil {
		return err
	}
	for _, fam := range families {
		err = errors.Join(err, session.AddRule(&wf.Rule{ID: wf.RuleID(guid("open" + fam.name)), Name: Title + ": server answers",
			Layer: fam.layer, Sublayer: sublayerID, Weight: 1200, Action: wf.ActionPermit}))
	}
	if err != nil {
		session.Close()
		return err
	}
	f.open = session
	return nil
}

func allowSelf() (release func()) {
	release = func() {}
	exe, err := os.Executable()
	if err != nil {
		return release
	}
	app, err := wf.AppID(exe)
	if err != nil {
		return release
	}
	session, err := wf.New(&wf.Options{Name: Title + " setup", Dynamic: true})
	if err != nil {
		return release
	}
	for _, f := range families {
		if f.in {
			continue
		}
		if err := session.AddRule(&wf.Rule{ID: wf.RuleID(guid("setup" + f.name)), Name: Title + ": setup", Layer: f.layer, Sublayer: sublayerID,
			Weight: 1400, Action: wf.ActionPermit, Conditions: []*wf.Match{is(wf.FieldALEAppID, app)}}); err != nil {
			slog.Info("setup rule", "err", err)
		}
	}
	return func() { session.Close() }
}

func (f *Firewall) Clear() error {
	f.applied = nil
	return f.Apply(core.Policy{}, nil)
}
