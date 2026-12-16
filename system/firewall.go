package system

import (
	"crypto/sha256"
	"errors"
	"net/netip"
	"os"

	"github.com/tailscale/wf"
	"golang.org/x/sys/windows"

	"smartdns-client/core"
)

var (
	providerID = wf.ProviderID(guid("provider"))
	sublayerID = wf.SublayerID(guid("sublayer"))

	home = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16", "224.0.0.0/4", "255.255.255.255/32",
		"fc00::/7", "fe80::/10", "ff00::/8"}
	ruleNames = []string{"loopback", "service", "dns", "server", "dhcp", "home", "everything"}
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
}

var families = []family{{"4", wf.LayerALEAuthConnectV4, false}, {"6", wf.LayerALEAuthConnectV6, true}}

type Firewall struct {
	open    *wf.Session
	applied *core.Policy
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

func (f *Firewall) Apply(p core.Policy) error {
	if f.applied != nil && *f.applied == p {
		return nil
	}
	if err := f.rebuild(p); err != nil {
		f.applied = nil
		return err
	}
	if err := f.setOpen(p.Active && p.Mode == core.Lock && p.Healthy); err != nil {
		f.applied = nil
		return err
	}
	f.applied = &p
	return nil
}

func (f *Firewall) rebuild(p core.Policy) error {
	if f.applied != nil && f.applied.Active == p.Active && f.applied.Mode == p.Mode && f.applied.ServerIP == p.ServerIP {
		return nil
	}
	f.setOpen(false)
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
	if p.Active && p.Mode != core.Normal {
		if err := install(session, p); err != nil {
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
	session.DeleteSublayer(sublayerID)
	session.DeleteProvider(providerID)
}

func install(session *wf.Session, p core.Policy) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	app, err := wf.AppID(exe)
	if err != nil {
		return err
	}
	if err := session.AddProvider(&wf.Provider{ID: providerID, Name: Title, Persistent: true}); err != nil {
		return err
	}
	if err := session.AddSublayer(&wf.Sublayer{ID: sublayerID, Name: Title, Provider: providerID, Persistent: true, Weight: 0xFFFF}); err != nil {
		return err
	}
	for _, f := range families {
		add := func(name string, weight uint64, action wf.Action, conditions ...*wf.Match) {
			err = errors.Join(err, session.AddRule(&wf.Rule{ID: wf.RuleID(guid(name + f.name)), Name: Title + ": " + name,
				Layer: f.layer, Sublayer: sublayerID, Provider: providerID, Persistent: true, Weight: weight, Action: action, Conditions: conditions}))
		}
		add("loopback", 1500, wf.ActionPermit, loopback()...)
		add("service", 1400, wf.ActionPermit, is(wf.FieldALEAppID, app))
		add("dns", 1300, wf.ActionBlock, is(wf.FieldIPRemotePort, uint16(53)), is(wf.FieldIPRemotePort, uint16(853)))
		if p.Mode != core.Lock {
			continue
		}
		if server := addresses(f.v6, p.ServerIP+"/32"); len(server) > 0 {
			add("server", 1100, wf.ActionPermit, server...)
		}
		add("dhcp", 1100, wf.ActionPermit, is(wf.FieldIPProtocol, wf.IPProtoUDP), is(wf.FieldIPRemotePort, uint16(67)), is(wf.FieldIPRemotePort, uint16(547)))
		add("home", 1100, wf.ActionPermit, addresses(f.v6, home...)...)
		add("everything", 1000, wf.ActionBlock)
	}
	return err
}

func (f *Firewall) setOpen(open bool) error {
	if !open {
		if f.open != nil {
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

func (f *Firewall) Clear() error {
	f.applied = nil
	return f.rebuild(core.Policy{})
}
