package core

import (
	"context"
	"crypto/tls"
	"errors"
	"math/rand/v2"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
)

type Health string

const (
	Unlinked   Health = "unlinked"
	Connecting Health = "connecting"
	Up         Health = "up"
	Down       Health = "down"
	Offline    Health = "offline"
	Portal     Health = "portal"
	Revoked    Health = "revoked"
)

const shortTTL = 15

type State struct {
	Health     Health `json:"health"`
	On         bool   `json:"on"`
	ResumeAt   int64  `json:"resumeAt"`
	Mode       Mode   `json:"mode"`
	Host       string `json:"host"`
	ServerIP   string `json:"serverIp"`
	Linked     bool   `json:"linked"`
	Main       string `json:"main"`
	RouteCount int    `json:"routeCount"`
	PassUntil  int64  `json:"passUntil"`
	Since      int64  `json:"since"`
	Problem    string `json:"problem"`
	Revision   int64  `json:"revision"`
}

type Network struct {
	Direct Ask
	Owned  func(name string) bool
	Via    func(name string) (ask Ask, bind Control, up bool)
	Portal func(ctx context.Context, direct Ask) bool
}

type Engine struct {
	dir      string
	net      Network
	tls      *tls.Config
	checker  *validator
	note     func(Event)
	onChange func()
	journal  journal
	wake     chan struct{}
	portal   bool
	portalAt time.Time
	listing  sync.Mutex
	fetching sync.Mutex
	retry    map[string]time.Time
	launched atomic.Bool

	mu           sync.RWMutex
	cfg          Config
	up           *upstream
	link         Link
	routes       Routes
	routesAt     time.Time
	health       Health
	since        time.Time
	lastOK       time.Time
	fails        int
	resumeAt     time.Time
	passUntil    time.Time
	routesStamp  string
	listRevision int64
	problem      string
	revision     int64
	matchers     []matcher
	kept         matcher
	sealed       bool
	opened       map[string]Upstream
}

func NewEngine(dir string, network Network, tlsConfig *tls.Config, onChange func(), note func(Event)) (*Engine, error) {
	cfg, err := LoadConfig(dir)
	if err != nil {
		return nil, err
	}
	if network.Portal == nil {
		network.Portal = askPortal
	}
	e := &Engine{dir: dir, net: network, tls: tlsConfig, onChange: onChange, note: note, cfg: cfg, health: Unlinked, since: time.Now(), wake: make(chan struct{}, 1),
		checker: newValidator(), revision: time.Now().UnixMilli(), opened: map[string]Upstream{}}
	e.compile()
	if cfg.Link == "" {
		if cfg.Standalone {
			e.health = Connecting
		}
		return e, nil
	}
	if e.link, err = ParseLink(cfg.Link); err != nil {
		return nil, err
	}
	e.health = Connecting
	e.up = newUpstream(e.link, network.Direct, e.serverIP, e.setServerIP, tlsConfig)
	e.loadRoutes()
	return e, nil
}

func (e *Engine) serverIP() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.cfg.ServerIP
}

func (e *Engine) setServerIP(ip string) {
	e.change(func() { e.cfg.ServerIP = ip })
}

func (e *Engine) change(edit func()) error {
	e.mu.Lock()
	edit()
	err := e.cfg.Save(e.dir)
	e.mu.Unlock()
	e.onChange()
	return err
}

func (e *Engine) SetMode(mode Mode) error {
	if !mode.valid() {
		return errors.New("unknown mode")
	}
	return e.change(func() { e.cfg.Mode = mode })
}

func (e *Engine) SetPower(on bool, pause time.Duration) error {
	return e.change(func() {
		e.cfg.On, e.resumeAt = on, time.Time{}
		if !on && pause > 0 {
			e.cfg.On = true
			e.resumeAt = time.Now().Add(pause)
		}
	})
}

func (e *Engine) compile() {
	e.matchers = make([]matcher, len(e.cfg.Settings.Rules))
	for i, rule := range e.cfg.Settings.Rules {
		e.matchers[i] = newMatcher(rule.Hosts, readList(e.dir, rule))
	}
	for _, up := range e.opened {
		up.Close()
	}
	clear(e.opened)
	e.kept = newMatcher(e.cfg.Settings.presetSites(), "")
	e.revision++
}

func (e *Engine) Settings() Settings {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.cfg.Settings
}

func (e *Engine) SetSettings(next Settings) error {
	next.fill()
	if err := next.Check(); err != nil {
		return err
	}
	return e.change(func() {
		for i := range next.Rules {
			next.Rules[i].FileCount, next.Rules[i].Updated = 0, 0
			for _, old := range e.cfg.Settings.Rules {
				if old.ID == next.Rules[i].ID && next.Rules[i].File != "" {
					next.Rules[i].FileCount = old.FileCount
					if old.URL == next.Rules[i].URL {
						next.Rules[i].Updated = old.Updated
					}
				}
			}
		}
		for _, old := range e.cfg.Settings.Rules {
			if !slices.ContainsFunc(next.Rules, func(r Rule) bool { return r.ID == old.ID && r.File != "" }) {
				os.Remove(listPath(e.dir, old.ID))
			}
		}
		e.cfg.Settings = next
		e.sealed = false
		e.compile()
		e.restart()
	})
}

func (e *Engine) restart() {
	if e.up == nil && e.cfg.Standalone {
		e.health, e.fails, e.lastOK, e.since = Connecting, 0, time.Time{}, time.Now()
		e.nudge()
	}
}

func (e *Engine) SetList(id, file, text string) (int, error) {
	if len(text) > listLimit {
		return 0, errors.New("Файл больше 16 МБ")
	}
	names := ParseHosts(text)
	if len(names) == 0 {
		return 0, errors.New("В файле нет адресов сайтов")
	}
	e.mu.RLock()
	i := slices.IndexFunc(e.cfg.Settings.Rules, func(r Rule) bool { return r.ID == id })
	e.mu.RUnlock()
	if i < 0 {
		return 0, errors.New("Настройки повреждены")
	}
	if err := os.MkdirAll(filepath.Join(e.dir, "lists"), 0o700); err != nil {
		return 0, err
	}
	if err := writeFile(listPath(e.dir, id), []byte(strings.Join(names, "\n")+"\n")); err != nil {
		return 0, err
	}
	return len(names), e.change(func() {
		rules := slices.Clone(e.cfg.Settings.Rules)
		for i := range rules {
			if rules[i].ID == id {
				rules[i].File, rules[i].FileCount, rules[i].Updated = file, len(names), time.Now().UnixMilli()
			}
		}
		e.cfg.Settings.Rules = rules
		e.compile()
	})
}

func (e *Engine) SetRule(text string, action Action) error {
	name, ok := CleanMask(text)
	if !ok {
		return errors.New("Не похоже на адрес сайта")
	}
	if action != "" && action != Smart && action != Direct && action != Block {
		return errors.New("unknown action")
	}
	next := e.Settings()
	next.Rules = slices.Clone(next.Rules)
	own := slices.IndexFunc(next.Rules, func(r Rule) bool { return r.File == "" && len(r.Hosts) == 1 && r.Hosts[0] == name })
	switch {
	case own >= 0 && action == "":
		next.Rules = slices.Delete(next.Rules, own, own+1)
	case own >= 0:
		rule := next.Rules[own]
		next.Rules[own] = Rule{ID: rule.ID, Name: rule.Name, Hosts: rule.Hosts, Action: action}
	case action != "":
		at := len(next.Rules)
		e.mu.RLock()
		for i, m := range e.matchers {
			if m.match(strings.TrimPrefix(name, "=")) != "" {
				at = i
				break
			}
		}
		e.mu.RUnlock()
		next.Rules = slices.Insert(next.Rules, at, Rule{ID: NewID(), Name: name, Hosts: []string{name}, Action: action})
	}
	return e.SetSettings(next)
}

type Backup struct {
	Version  int               `json:"version"`
	Link     string            `json:"link"`
	Mode     Mode              `json:"mode"`
	Settings Settings          `json:"settings"`
	Lists    map[string]string `json:"lists"`
}

func (e *Engine) Backup() Backup {
	e.mu.RLock()
	defer e.mu.RUnlock()
	b := Backup{Version: 1, Link: e.cfg.Link, Mode: e.cfg.Mode, Settings: e.cfg.Settings, Lists: map[string]string{}}
	for _, rule := range e.cfg.Settings.Rules {
		if rule.File != "" {
			b.Lists[rule.ID] = readList(e.dir, rule)
		}
	}
	return b
}

func (e *Engine) Restore(b Backup) error {
	if b.Version != 1 {
		return errors.New("Файл создан в более новой версии программы. Обновите Smart DNS")
	}
	if err := e.SetSettings(b.Settings); err != nil {
		return err
	}
	for _, rule := range e.Settings().Rules {
		if rule.File == "" {
			continue
		}
		if _, err := e.SetList(rule.ID, rule.File, b.Lists[rule.ID]); err != nil {
			return err
		}
	}
	if !b.Mode.valid() {
		return nil
	}
	return e.SetMode(b.Mode)
}

func (e *Engine) SetProblem(text string) {
	e.mu.Lock()
	e.problem = text
	e.mu.Unlock()
}

func (e *Engine) linked() bool { return e.up != nil || e.cfg.Standalone }

func (e *Engine) active() bool { return e.cfg.On && e.resumeAt.IsZero() && e.linked() }

func (e *Engine) holding() bool {
	return !e.active() && e.linked() && len(e.cfg.Settings.Apps) > 0
}

func (e *Engine) keeps(name string) bool { return e.linked() && e.kept.match(name) != "" }

func (e *Engine) SetSealed(sealed bool) {
	e.mu.Lock()
	e.sealed = sealed
	e.mu.Unlock()
}

func (e *Engine) exposed() bool {
	return e.active() && len(e.cfg.Settings.Apps) > 0 && !e.sealed
}

type Policy struct {
	Active   bool
	Capture  bool
	Mode     Mode
	Healthy  bool
	ServerIP string
	List     int64
}

func (e *Engine) Policy() Policy {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.holding() {
		return Policy{Active: true, Capture: len(e.cfg.Settings.presetSites()) > 0, Mode: Normal, ServerIP: e.address(), List: e.listRevision}
	}
	return Policy{Active: e.active(), Capture: e.active(), Mode: e.mode(), Healthy: e.health == Up, ServerIP: e.address(), List: e.listRevision}
}

func (e *Engine) address() string {
	if e.cfg.ServerIP == "" {
		return e.link.Host
	}
	return e.cfg.ServerIP
}

func (e *Engine) State() State {
	e.mu.RLock()
	defer e.mu.RUnlock()
	s := State{Health: e.health, On: e.active(), Mode: e.cfg.Mode, Host: e.link.Host, ServerIP: e.cfg.ServerIP,
		Linked: e.up != nil, RouteCount: len(e.routes), Since: e.since.UnixMilli(), Problem: e.problem, Revision: e.revision}
	if rule := e.cfg.Settings.Default; e.up == nil && rule.Action == Process {
		if one, ok := e.cfg.Settings.server(rule.Server); ok {
			s.Main = one.Name
		} else if p, ok := e.cfg.Settings.pool(rule.Server); ok {
			s.Main = p.Name
		}
	}
	if e.passing() {
		s.PassUntil = e.passUntil.UnixMilli()
	}
	if !e.resumeAt.IsZero() {
		s.ResumeAt = e.resumeAt.UnixMilli()
	}
	return s
}

func (e *Engine) Journal() []Entry { return e.journal.list() }

func (e *Engine) ClearJournal() { e.journal.clear() }

func (e *Engine) mark(health Health) {
	e.mu.Lock()
	changed := e.health != health
	if changed {
		e.health, e.since = health, time.Now()
	}
	if health == Up {
		e.passUntil = time.Time{}
	}
	e.mu.Unlock()
	if changed {
		e.onChange()
	}
}

func (e *Engine) askServer(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	r, err := e.up.ask(ctx, q)
	if errors.Is(err, ErrRevoked) {
		e.mark(Revoked)
		return nil, err
	}
	e.count(err)
	return r, err
}

func (e *Engine) count(err error) {
	e.mu.Lock()
	if err == nil {
		e.fails, e.lastOK = 0, time.Now()
	} else {
		e.fails++
	}
	waiting := e.health == Offline || e.health == Portal
	down := !waiting && (e.fails >= 2 || (err != nil && e.health != Up))
	e.mu.Unlock()
	if err == nil {
		e.mark(Up)
	} else if down {
		e.mark(Down)
		e.nudge()
	}
}

func (e *Engine) nudge() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

func (e *Engine) Run(ctx context.Context) {
	if e.up == nil && !e.cfg.Standalone {
		<-ctx.Done()
		return
	}
	if e.up != nil {
		defer e.up.close()
	}
	var refreshed time.Time
	for {
		e.mu.Lock()
		resumed := !e.resumeAt.IsZero() && time.Now().After(e.resumeAt)
		if resumed {
			e.resumeAt = time.Time{}
		}
		if !e.passUntil.IsZero() && !e.passing() {
			e.passUntil, resumed = time.Time{}, true
		}
		health, lastOK, idle := e.health, e.lastOK, 20*time.Second
		if e.cfg.Mode == Lock || len(e.cfg.Settings.Apps) > 0 {
			idle = 4 * time.Second
		}
		e.mu.Unlock()
		if resumed {
			e.onChange()
		}
		if health != Up || time.Since(lastOK) > idle {
			e.probe(ctx)
		}
		if e.up != nil && e.State().Health == Up && time.Since(refreshed) > time.Minute {
			e.refreshRoutes(ctx)
			refreshed = time.Now()
		}
		go e.refreshLists(ctx)
		select {
		case <-ctx.Done():
			return
		case <-e.wake:
			time.Sleep(time.Second)
		case <-time.After(5 * time.Second):
		}
	}
}

func (e *Engine) probe(ctx context.Context) {
	q := new(dns.Msg).SetQuestion("example.com.", dns.TypeA)
	ask := e.askMain
	if e.up != nil {
		ask = e.askServer
	}
	if _, err := ask(ctx, q); err == nil || errors.Is(err, ErrRevoked) || ctx.Err() != nil {
		return
	}
	if e.State().Health == Up {
		e.nudge()
		return
	}
	if _, err := e.net.Direct(ctx, q); err != nil {
		e.mark(Offline)
	} else if e.behindPortal(ctx) {
		e.mark(Portal)
	} else {
		e.mark(Down)
	}
}

func (e *Engine) NetworkChanged() {
	e.mu.Lock()
	e.lastOK = time.Time{}
	for _, up := range e.opened {
		up.Close()
	}
	clear(e.opened)
	e.mu.Unlock()
	if e.up != nil {
		e.up.close()
	}
	e.nudge()
}

type Verdict struct {
	Name     string `json:"name"`
	Listed   string `json:"listed"`
	Rule     Rule   `json:"rule"`
	RuleName string `json:"ruleName"`
	Known    bool   `json:"known"`
}

func (e *Engine) pick(name string) (Rule, string) {
	for i, rule := range e.cfg.Settings.Rules {
		if rule.Off {
			continue
		}
		match := e.matchers[i].match(name)
		if match == "" {
			continue
		}
		if rule.Interface != "" && e.cfg.Settings.SkipDown {
			if _, _, up := e.net.Via(rule.Interface); !up {
				continue
			}
		}
		return rule, match
	}
	return e.cfg.Settings.Default, ""
}

func (e *Engine) Explain(text string) (Verdict, error) {
	name, ok := CleanName(text)
	if !ok {
		return Verdict{}, errors.New("Не похоже на адрес сайта")
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	rule, match := e.pick(name)
	return Verdict{Name: name, Listed: e.routes.Match(name), Rule: rule, RuleName: match, Known: e.routes != nil}, nil
}

func (e *Engine) Resolve(ctx context.Context, q *dns.Msg) *dns.Msg {
	if len(q.Question) != 1 {
		return fail(q, dns.RcodeFormatError)
	}
	question := q.Question[0]
	name := strings.ToLower(strings.TrimSuffix(question.Name, "."))
	if name == "use-application-dns.net" {
		return fail(q, dns.RcodeNameError)
	}
	event := Event{Name: name, Type: dns.TypeToString[question.Qtype], start: time.Now()}
	r := e.route(ctx, q, &event)
	event.fill(r)
	e.journal.add(event)
	if e.note != nil {
		e.note(event)
	}
	return r
}

func (e *Engine) route(ctx context.Context, q *dns.Msg, event *Event) *dns.Msg {
	name, kind := event.Name, q.Question[0].Qtype
	e.mu.RLock()
	rule, match := e.pick(name)
	ownHost := e.up != nil && name == e.link.Host
	active := e.active()
	if !active {
		rule, match = Rule{Action: Direct}, ""
	}
	closed := !ownHost && (!active || e.health != Up) && e.keeps(name)
	e.mu.RUnlock()
	event.Match = match
	if match != "" {
		event.Rule = rule.Name
	}

	if closed {
		event.Via = ViaClosed
		return fail(q, dns.RcodeServerFailure)
	}
	if match == "" || ownHost {
		switch {
		case ownHost && rule.Action != Block:
			return e.straight(ctx, q, event, e.askOwnHost, ViaDirect)
		case isLocal(name, kind):
			if r := e.straight(ctx, q, event, e.net.Direct, ViaLocal); event.Via != ViaFailed {
				return r
			}
			event.Via = ViaLocal
			return fail(q, dns.RcodeNameError)
		case e.net.Owned(name):
			return e.straight(ctx, q, event, e.net.Direct, ViaLocal)
		}
	}
	switch rule.Action {
	case Block:
		event.Via = ViaBlocked
		return fail(q, dns.RcodeNameError)
	case Process:
		return e.custom(ctx, q, event, rule)
	case Direct:
		return e.viaWindows(ctx, q, event, rule)
	}
	if e.up == nil {
		return e.viaWindows(ctx, q, event, rule)
	}
	return e.smart(ctx, q, event)
}

func (e *Engine) askOwnHost(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	ip := net.ParseIP(e.serverIP())
	question := q.Question[0]
	if ip == nil || (question.Qtype != dns.TypeA && question.Qtype != dns.TypeAAAA) {
		return e.net.Direct(ctx, q)
	}
	r := new(dns.Msg).SetReply(q)
	r.RecursionAvailable = true
	if question.Qtype == dns.TypeA {
		r.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: question.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: shortTTL}, A: ip}}
	}
	return r, nil
}

func (e *Engine) straight(ctx context.Context, q *dns.Msg, event *Event, ask Ask, via Via) *dns.Msg {
	event.Server, event.Relay = "", ""
	r, err := ask(ctx, q)
	if err != nil {
		event.Via, event.Problem = ViaFailed, err.Error()
		return fail(q, dns.RcodeServerFailure)
	}
	event.Via = via
	return r
}

var errInterface = errors.New("Сетевое подключение из правила не работает")

func (e *Engine) direct(name string) (Ask, Control, error) {
	if name == "" {
		return e.net.Direct, nil, nil
	}
	ask, bind, up := e.net.Via(name)
	if !up {
		return nil, nil, errInterface
	}
	return ask, bind, nil
}

func (e *Engine) viaWindows(ctx context.Context, q *dns.Msg, event *Event, rule Rule) *dns.Msg {
	event.Interface = rule.Interface
	ask, _, err := e.direct(rule.Interface)
	if err != nil {
		event.Via, event.Problem = ViaFailed, err.Error()
		return fail(q, dns.RcodeServerFailure)
	}
	return e.straight(ctx, q, event, e.signed(ask, rule), ViaDirect)
}

func (e *Engine) signed(ask Ask, rule Rule) Ask {
	if !rule.Signed && !rule.Validate {
		return ask
	}
	return func(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
		r, err := ask(ctx, withDNSSEC(q))
		if err != nil {
			return nil, err
		}
		if rule.Validate {
			err = e.checker.Verify(ctx, ask, r)
		} else if !r.AuthenticatedData {
			err = ErrUnsigned
		}
		if err != nil {
			return nil, err
		}
		r.AuthenticatedData = true
		if opt := q.IsEdns0(); opt == nil || !opt.Do() {
			stripDNSSEC(r, q.Question[0].Qtype)
		}
		if q.IsEdns0() == nil {
			r.Extra = slices.DeleteFunc(r.Extra, func(rr dns.RR) bool { return rr.Header().Rrtype == dns.TypeOPT })
		}
		return r, nil
	}
}

func (e *Engine) open(one Server, relay *Server, via string) (Upstream, error) {
	key := one.ID + "|" + via
	if relay != nil {
		key += "|" + relay.ID
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if up := e.opened[key]; up != nil {
		return up, nil
	}
	ask, bind, err := e.direct(via)
	if err != nil {
		return nil, err
	}
	up, err := Open(one, relay, Path{Direct: ask, Bind: bind, TLS: e.tls})
	if err == nil {
		e.opened[key] = up
	}
	return up, err
}

func (e *Engine) candidates(id string) (servers []Server, relays []Server) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if one, ok := e.cfg.Settings.server(id); ok {
		return []Server{one}, nil
	}
	p, _ := e.cfg.Settings.pool(id)
	servers, relays = e.cfg.Settings.members(p)
	rand.Shuffle(len(servers), func(i, j int) { servers[i], servers[j] = servers[j], servers[i] })
	rand.Shuffle(len(relays), func(i, j int) { relays[i], relays[j] = relays[j], relays[i] })
	return servers, relays
}

func (e *Engine) exchange(ctx context.Context, q *dns.Msg, event *Event, rule Rule) (*dns.Msg, error) {
	if _, _, err := e.direct(rule.Interface); err != nil {
		return nil, err
	}
	servers, relays := e.candidates(rule.Server)
	last := errors.New("Выберите сервер для правила")
	for i := range 2 {
		if len(servers) == 0 || ctx.Err() != nil || (i == len(servers) && len(relays) < 2) {
			break
		}
		one := servers[i%len(servers)]
		var relay *Server
		event.Server, event.Relay = one.Name, ""
		if len(relays) > 0 {
			relay = &relays[i%len(relays)]
			event.Relay = relay.Name
		}
		up, err := e.open(one, relay, rule.Interface)
		if err == nil {
			var r *dns.Msg
			if r, err = e.signed(up.Ask, rule)(ctx, q); err == nil {
				return r, nil
			}
		}
		last = err
		if errors.Is(err, ErrUnsigned) {
			break
		}
	}
	return nil, last
}

func (e *Engine) askMain(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	e.mu.RLock()
	rule := e.cfg.Settings.Default
	e.mu.RUnlock()
	if rule.Action != Process {
		r, err := e.net.Direct(ctx, q)
		e.count(err)
		return r, err
	}
	rule.Signed, rule.Validate = false, false
	r, err := e.exchange(ctx, q, &Event{}, rule)
	e.count(err)
	return r, err
}

func (e *Engine) custom(ctx context.Context, q *dns.Msg, event *Event, rule Rule) *dns.Msg {
	event.Interface = rule.Interface
	r, err := e.exchange(ctx, q, event, rule)
	main := event.Match == ""
	if main && e.up == nil && !errors.Is(err, ErrUnsigned) {
		e.count(err)
	}
	if err == nil {
		event.Via = ViaCustom
		return r
	}
	event.Problem = err.Error()
	e.mu.RLock()
	open := main && e.mode() == Normal && !errors.Is(err, ErrUnsigned) && !e.keeps(event.Name) && !e.exposed()
	e.mu.RUnlock()
	if !open {
		event.Via = ViaClosed
		return fail(q, dns.RcodeServerFailure)
	}
	return e.fallback(ctx, q, event)
}

func (e *Engine) fallback(ctx context.Context, q *dns.Msg, event *Event) *dns.Msg {
	r := e.straight(ctx, q, event, e.net.Direct, ViaFallback)
	for _, rr := range r.Answer {
		rr.Header().Ttl = min(rr.Header().Ttl, shortTTL)
	}
	return r
}

func (e *Engine) smart(ctx context.Context, q *dns.Msg, event *Event) *dns.Msg {
	e.mu.RLock()
	listed := e.routes.Match(event.Name)
	guarded := listed != "" || (e.routes == nil && !e.passing())
	mode, health, server := e.mode(), e.health, e.address()
	kept := e.keeps(event.Name) || (guarded && e.exposed())
	e.mu.RUnlock()
	event.Server = e.link.Host
	if health == Up || health == Connecting {
		r, err := e.askServer(ctx, q)
		if err == nil {
			if listed == "" && pointsTo(r, server) {
				listed = event.Name
			}
			event.Match, event.Via = listed, ViaServer
			if listed == "" {
				event.Via = ViaDirect
			}
			return r
		}
		event.Problem = err.Error()
	}
	event.Match = listed
	if mode == Lock || (mode == Protect && guarded) || kept {
		event.Via = ViaClosed
		return fail(q, dns.RcodeServerFailure)
	}
	return e.fallback(ctx, q, event)
}

func pointsTo(r *dns.Msg, ip string) bool {
	for _, rr := range r.Answer {
		if a, ok := rr.(*dns.A); ok && a.A.String() == ip {
			return true
		}
	}
	return false
}

func fail(q *dns.Msg, code int) *dns.Msg {
	return new(dns.Msg).SetRcode(q, code)
}
