package core

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

var ErrUnsigned = errors.New("Ответ не подписан DNSSEC или подпись не сошлась")

var rootAnchors = []string{
	". 172800 IN DS 20326 8 2 E06D44B80B8F1D39A95C0B0D7C65D08458E880409BBC683457104237C7F8EC8D",
	". 172800 IN DS 38696 8 2 683D2D0ACB8C9B712A1948B27F741219298D0A450D612C483AF444A4C0FB2B16",
}

func parseAnchors(lines []string) []*dns.DS {
	var found []*dns.DS
	for _, line := range lines {
		if rr, err := dns.NewRR(line); err == nil {
			found = append(found, rr.(*dns.DS))
		}
	}
	return found
}

type zoneKeys struct {
	keys  []*dns.DNSKEY
	until time.Time
}

type validator struct {
	anchors []*dns.DS

	mu    sync.Mutex
	zones map[string]zoneKeys
}

func newValidator() *validator {
	return &validator{anchors: parseAnchors(rootAnchors), zones: map[string]zoneKeys{}}
}

type rrset struct {
	records []dns.RR
	sigs    []*dns.RRSIG
}

func (s rrset) name() string { return strings.ToLower(s.records[0].Header().Name) }

func (s rrset) kind() uint16 { return s.records[0].Header().Rrtype }

func rrsets(section []dns.RR) []rrset {
	type id struct {
		name string
		kind uint16
	}
	sets := map[id]*rrset{}
	var order []id
	get := func(key id) *rrset {
		if sets[key] == nil {
			sets[key] = &rrset{}
			order = append(order, key)
		}
		return sets[key]
	}
	for _, rr := range section {
		name := strings.ToLower(rr.Header().Name)
		if sig, ok := rr.(*dns.RRSIG); ok {
			s := get(id{name, sig.TypeCovered})
			s.sigs = append(s.sigs, sig)
			continue
		}
		s := get(id{name, rr.Header().Rrtype})
		s.records = append(s.records, rr)
	}
	var out []rrset
	for _, key := range order {
		if len(sets[key].records) > 0 {
			out = append(out, *sets[key])
		}
	}
	return out
}

func withDNSSEC(q *dns.Msg) *dns.Msg {
	asked := q.Copy()
	if opt := asked.IsEdns0(); opt != nil {
		opt.SetDo()
		opt.SetUDPSize(max(opt.UDPSize(), dns.DefaultMsgSize))
	} else {
		asked.SetEdns0(dns.DefaultMsgSize, true)
	}
	return asked
}

func (v *validator) fetch(ctx context.Context, ask Ask, name string, kind uint16) (*dns.Msg, error) {
	q := withDNSSEC(new(dns.Msg).SetQuestion(name, kind))
	q.CheckingDisabled = true
	r, err := ask(ctx, q)
	if err != nil {
		return nil, err
	}
	if r.Rcode != dns.RcodeSuccess {
		return nil, fmt.Errorf("%s %s: %s", name, dns.TypeToString[kind], dns.RcodeToString[r.Rcode])
	}
	return r, nil
}

func signedBy(s rrset, keys []*dns.DNSKEY, zone string) (*dns.RRSIG, bool) {
	for _, sig := range s.sigs {
		if !strings.EqualFold(sig.SignerName, zone) || !sig.ValidityPeriod(time.Now()) {
			continue
		}
		for _, key := range keys {
			if key.KeyTag() == sig.KeyTag && key.Algorithm == sig.Algorithm && key.Flags&dns.ZONE != 0 && key.Protocol == 3 && sig.Verify(key, s.records) == nil {
				return sig, true
			}
		}
	}
	return nil, false
}

func (v *validator) keys(ctx context.Context, ask Ask, zone string) ([]*dns.DNSKEY, error) {
	zone = strings.ToLower(zone)
	v.mu.Lock()
	known, ok := v.zones[zone]
	v.mu.Unlock()
	if ok && time.Now().Before(known.until) {
		return known.keys, nil
	}
	trusted := v.anchors
	if zone != "." {
		r, err := v.fetch(ctx, ask, zone, dns.TypeDS)
		if err != nil {
			return nil, err
		}
		trusted = nil
		for _, s := range rrsets(r.Answer) {
			if s.kind() != dns.TypeDS || s.name() != zone {
				continue
			}
			if _, err := v.check(ctx, ask, s, true); err != nil {
				return nil, err
			}
			for _, rr := range s.records {
				trusted = append(trusted, rr.(*dns.DS))
			}
		}
		if len(trusted) == 0 {
			return nil, fmt.Errorf("%w: %s", ErrUnsigned, zone)
		}
	}
	r, err := v.fetch(ctx, ask, zone, dns.TypeDNSKEY)
	if err != nil {
		return nil, err
	}
	for _, s := range rrsets(r.Answer) {
		if s.kind() != dns.TypeDNSKEY || s.name() != zone {
			continue
		}
		var all, entry []*dns.DNSKEY
		for _, rr := range s.records {
			key := rr.(*dns.DNSKEY)
			all = append(all, key)
			if slices.ContainsFunc(trusted, func(ds *dns.DS) bool { return matches(key, ds) }) {
				entry = append(entry, key)
			}
		}
		if _, ok := signedBy(s, entry, zone); ok {
			ttl := time.Duration(min(max(s.records[0].Header().Ttl, 60), 3600)) * time.Second
			v.mu.Lock()
			if len(v.zones) > 5000 {
				clear(v.zones)
			}
			v.zones[zone] = zoneKeys{all, time.Now().Add(ttl)}
			v.mu.Unlock()
			return all, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrUnsigned, zone)
}

func matches(key *dns.DNSKEY, ds *dns.DS) bool {
	if key.KeyTag() != ds.KeyTag || key.Algorithm != ds.Algorithm || (ds.DigestType != dns.SHA256 && ds.DigestType != dns.SHA384) {
		return false
	}
	made := key.ToDS(ds.DigestType)
	return made != nil && strings.EqualFold(made.Digest, ds.Digest)
}

func (v *validator) check(ctx context.Context, ask Ask, s rrset, parentOnly bool) (*dns.RRSIG, error) {
	for _, sig := range s.sigs {
		zone := strings.ToLower(sig.SignerName)
		if !dns.IsSubDomain(zone, s.name()) || (parentOnly && zone == s.name()) {
			continue
		}
		keys, err := v.keys(ctx, ask, zone)
		if err != nil {
			return nil, err
		}
		if good, ok := signedBy(s, keys, zone); ok {
			return good, nil
		}
	}
	return nil, fmt.Errorf("%w: %s %s", ErrUnsigned, s.name(), dns.TypeToString[s.kind()])
}

type proof struct {
	nsec  []*dns.NSEC
	nsec3 []*dns.NSEC3
}

func (v *validator) proofs(ctx context.Context, ask Ask, section []dns.RR) (proof, error) {
	var p proof
	for _, s := range rrsets(section) {
		switch s.kind() {
		case dns.TypeNSEC, dns.TypeNSEC3, dns.TypeSOA:
		default:
			continue
		}
		if _, err := v.check(ctx, ask, s, false); err != nil {
			return p, err
		}
		for _, rr := range s.records {
			switch n := rr.(type) {
			case *dns.NSEC:
				p.nsec = append(p.nsec, n)
			case *dns.NSEC3:
				if n.Hash == dns.SHA1 && n.Iterations <= 500 {
					p.nsec3 = append(p.nsec3, n)
				}
			}
		}
	}
	return p, nil
}

func canonical(a, b string) int {
	x, y := dns.SplitDomainName(strings.ToLower(a)), dns.SplitDomainName(strings.ToLower(b))
	for i := 1; i <= len(x) && i <= len(y); i++ {
		if c := strings.Compare(x[len(x)-i], y[len(y)-i]); c != 0 {
			return c
		}
	}
	return len(x) - len(y)
}

func nsecCovers(n *dns.NSEC, name string) bool {
	after := canonical(n.Hdr.Name, name) < 0
	before := canonical(name, n.NextDomain) < 0
	if canonical(n.Hdr.Name, n.NextDomain) < 0 {
		return after && before
	}
	return after || before
}

func (p proof) absent(name string) bool {
	for _, n := range p.nsec {
		if nsecCovers(n, name) {
			return true
		}
	}
	for _, n := range p.nsec3 {
		if n.Cover(name) {
			return true
		}
	}
	return false
}

func (p proof) lacks(name string, kind uint16) bool {
	without := func(types []uint16) bool {
		return !slices.Contains(types, kind) && !slices.Contains(types, dns.TypeCNAME)
	}
	for _, n := range p.nsec {
		if strings.EqualFold(n.Hdr.Name, name) && without(n.TypeBitMap) {
			return true
		}
		if nsecCovers(n, name) && dns.IsSubDomain(name, n.NextDomain) {
			return true
		}
	}
	for _, n := range p.nsec3 {
		if n.Match(name) && without(n.TypeBitMap) {
			return true
		}
	}
	return false
}

func (p proof) encloser(name string) (string, string) {
	if len(p.nsec3) == 0 {
		best := "."
		for _, n := range p.nsec {
			for _, other := range []string{n.Hdr.Name, n.NextDomain} {
				labels := dns.CompareDomainName(name, other)
				if labels > dns.CountLabel(best) {
					best = parentOf(name, labels)
				}
			}
		}
		return best, nextCloser(name, best)
	}
	for labels := dns.CountLabel(name); labels >= 0; labels-- {
		candidate := parentOf(name, labels)
		if slices.ContainsFunc(p.nsec3, func(n *dns.NSEC3) bool { return n.Match(candidate) }) {
			return candidate, nextCloser(name, candidate)
		}
	}
	return "", ""
}

func parentOf(name string, labels int) string {
	parts := dns.SplitDomainName(name)
	if labels <= 0 || len(parts) == 0 {
		return "."
	}
	return dns.Fqdn(strings.Join(parts[max(len(parts)-labels, 0):], "."))
}

func nextCloser(name, encloser string) string {
	return parentOf(name, dns.CountLabel(encloser)+1)
}

func (p proof) denies(name string, kind uint16, missing bool) bool {
	if !missing && p.lacks(name, kind) {
		return true
	}
	encloser, next := p.encloser(name)
	if encloser == "" || encloser == name || !p.absent(next) {
		return false
	}
	wildcard := "*." + strings.TrimPrefix(encloser, ".")
	if missing {
		return p.absent(wildcard)
	}
	return p.lacks(wildcard, kind)
}

func (v *validator) Verify(ctx context.Context, ask Ask, r *dns.Msg) error {
	if len(r.Question) != 1 || (r.Rcode != dns.RcodeSuccess && r.Rcode != dns.RcodeNameError) {
		return fmt.Errorf("%w: %s", ErrUnsigned, dns.RcodeToString[r.Rcode])
	}
	name, kind := strings.ToLower(r.Question[0].Name), r.Question[0].Qtype
	answers := rrsets(r.Answer)
	var denied *proof
	evidence := func() (proof, error) {
		if denied == nil {
			p, err := v.proofs(ctx, ask, r.Ns)
			if err != nil {
				return p, err
			}
			denied = &p
		}
		return *denied, nil
	}
	find := func(name string, kinds ...uint16) *rrset {
		for i := range answers {
			if answers[i].name() == name && slices.Contains(kinds, answers[i].kind()) {
				return &answers[i]
			}
		}
		return nil
	}
	for range 16 {
		s := find(name, kind)
		if s == nil && kind != dns.TypeCNAME {
			s = find(name, dns.TypeCNAME)
		}
		if s == nil {
			break
		}
		if alias, ok := dnameAlias(name, *s, answers); ok {
			if _, err := v.check(ctx, ask, alias, false); err != nil {
				return err
			}
		} else {
			sig, err := v.check(ctx, ask, *s, false)
			if err != nil {
				return err
			}
			if int(sig.Labels) < dns.CountLabel(strings.TrimPrefix(name, "*.")) {
				p, err := evidence()
				if err != nil {
					return err
				}
				if !p.absent(parentOf(name, int(sig.Labels)+1)) {
					return fmt.Errorf("%w: %s", ErrUnsigned, name)
				}
			}
		}
		if s.kind() == kind {
			return nil
		}
		name = strings.ToLower(s.records[0].(*dns.CNAME).Target)
	}
	p, err := evidence()
	if err != nil {
		return err
	}
	if !p.denies(name, kind, r.Rcode == dns.RcodeNameError) {
		return fmt.Errorf("%w: %s", ErrUnsigned, name)
	}
	return nil
}

func dnameAlias(name string, s rrset, answers []rrset) (rrset, bool) {
	cname, ok := s.records[0].(*dns.CNAME)
	if !ok || len(s.sigs) > 0 {
		return rrset{}, false
	}
	for _, a := range answers {
		d, ok := a.records[0].(*dns.DNAME)
		if !ok || a.name() == name || !dns.IsSubDomain(a.name(), name) {
			continue
		}
		if strings.EqualFold(strings.TrimSuffix(name, a.name())+d.Target, cname.Target) {
			return a, true
		}
	}
	return rrset{}, false
}

func stripDNSSEC(r *dns.Msg, kind uint16) {
	plain := func(rr dns.RR) bool {
		switch t := rr.Header().Rrtype; t {
		case dns.TypeRRSIG, dns.TypeNSEC, dns.TypeNSEC3:
			return t != kind
		}
		return false
	}
	r.Answer, r.Ns, r.Extra = slices.DeleteFunc(r.Answer, plain), slices.DeleteFunc(r.Ns, plain), slices.DeleteFunc(r.Extra, plain)
}
