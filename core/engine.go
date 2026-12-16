package core

import (
	"context"
	"crypto/tls"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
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
	Revoked    Health = "revoked"
)

const shortTTL = 15

type State struct {
	Health     Health            `json:"health"`
	On         bool              `json:"on"`
	ResumeAt   int64             `json:"resumeAt"`
	Mode       Mode              `json:"mode"`
	Host       string            `json:"host"`
	ServerIP   string            `json:"serverIp"`
	Rules      map[string]Action `json:"rules"`
	RouteCount int               `json:"routeCount"`
	Since      int64             `json:"since"`
	Problem    string            `json:"problem"`
}

type Engine struct {
	dir      string
	direct   Ask
	owned    func(name string) bool
	tls      *tls.Config
	onChange func()
	journal  journal
	wake     chan struct{}

	mu       sync.RWMutex
	cfg      Config
	up       *upstream
	link     Link
	routes   Routes
	health   Health
	since    time.Time
	lastOK   time.Time
	fails    int
	resumeAt time.Time
	problem  string
}

func NewEngine(dir string, direct Ask, owned func(string) bool, tlsConfig *tls.Config, onChange func()) (*Engine, error) {
	cfg, err := LoadConfig(dir)
	if err != nil {
		return nil, err
	}
	e := &Engine{dir: dir, direct: direct, owned: owned, tls: tlsConfig, onChange: onChange, cfg: cfg, health: Unlinked, since: time.Now(), wake: make(chan struct{}, 1)}
	if cfg.Link == "" {
		return e, nil
	}
	if e.link, err = ParseLink(cfg.Link); err != nil {
		return nil, err
	}
	e.health = Connecting
	e.up = newUpstream(e.link, direct, e.serverIP, e.setServerIP, tlsConfig)
	if data, err := os.ReadFile(filepath.Join(dir, "routes.txt")); err == nil {
		e.routes = ParseRoutes(string(data))
	}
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

func (e *Engine) SetRule(text string, action Action) error {
	name, ok := CleanName(text)
	if !ok {
		return errors.New("Не похоже на адрес сайта")
	}
	if action != "" && !action.valid() {
		return errors.New("unknown action")
	}
	return e.change(func() {
		rules := maps.Clone(e.cfg.Rules)
		if action == "" {
			delete(rules, name)
		} else {
			rules[name] = action
		}
		e.cfg.Rules = rules
	})
}

func (e *Engine) SetProblem(text string) {
	e.mu.Lock()
	e.problem = text
	e.mu.Unlock()
}

func (e *Engine) active() bool { return e.cfg.On && e.resumeAt.IsZero() && e.up != nil }

type Policy struct {
	Active   bool
	Mode     Mode
	Healthy  bool
	ServerIP string
}

func (e *Engine) Policy() Policy {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return Policy{Active: e.active(), Mode: e.cfg.Mode, Healthy: e.health == Up, ServerIP: e.address()}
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
		Rules: maps.Clone(e.cfg.Rules), RouteCount: len(e.routes), Since: e.since.UnixMilli(), Problem: e.problem}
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
	e.mu.Lock()
	if err == nil {
		e.fails, e.lastOK = 0, time.Now()
	} else {
		e.fails++
	}
	down := e.fails >= 2 || (err != nil && e.health != Up)
	e.mu.Unlock()
	if err == nil {
		e.mark(Up)
	} else if down {
		e.mark(Down)
		e.nudge()
	}
	return r, err
}

func (e *Engine) nudge() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

func (e *Engine) Run(ctx context.Context) {
	if e.up == nil {
		<-ctx.Done()
		return
	}
	defer e.up.close()
	var refreshed time.Time
	for {
		e.mu.Lock()
		resumed := !e.resumeAt.IsZero() && time.Now().After(e.resumeAt)
		if resumed {
			e.resumeAt = time.Time{}
		}
		health, lastOK, idle := e.health, e.lastOK, 20*time.Second
		if e.cfg.Mode == Lock {
			idle = 4 * time.Second
		}
		e.mu.Unlock()
		if resumed {
			e.onChange()
		}
		if health != Up || time.Since(lastOK) > idle {
			e.probe(ctx)
		}
		if e.State().Health == Up && time.Since(refreshed) > time.Hour {
			if e.refreshRoutes(ctx) {
				refreshed = time.Now()
			} else {
				refreshed = time.Now().Add(-55 * time.Minute)
			}
		}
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
	if _, err := e.askServer(ctx, q); err == nil || errors.Is(err, ErrRevoked) || ctx.Err() != nil {
		return
	}
	if e.State().Health == Up {
		return
	}
	if _, err := e.direct(ctx, q); err != nil {
		e.mark(Offline)
	} else {
		e.mark(Down)
	}
}

func (e *Engine) refreshRoutes(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	text, err := e.up.fetchRoutes(ctx)
	if err != nil {
		return false
	}
	routes := ParseRoutes(text)
	if len(routes) == 0 {
		return false
	}
	e.mu.Lock()
	e.routes = routes
	e.mu.Unlock()
	return writeFile(filepath.Join(e.dir, "routes.txt"), []byte(text)) == nil
}

func (e *Engine) rule(name string) (Action, string) {
	var action Action
	var match string
	suffixes(name, func(s string) bool {
		action = e.cfg.Rules[s]
		match = s
		return action != ""
	})
	if action == "" {
		match = ""
	}
	return action, match
}

type Verdict struct {
	Name     string `json:"name"`
	Listed   string `json:"listed"`
	Rule     Action `json:"rule"`
	RuleName string `json:"ruleName"`
	Known    bool   `json:"known"`
}

func (e *Engine) Explain(text string) (Verdict, error) {
	name, ok := CleanName(text)
	if !ok {
		return Verdict{}, errors.New("Не похоже на адрес сайта")
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	action, match := e.rule(name)
	return Verdict{Name: name, Listed: e.routes.Match(name), Rule: action, RuleName: match, Known: e.routes != nil}, nil
}

func (e *Engine) Resolve(ctx context.Context, q *dns.Msg) *dns.Msg {
	if len(q.Question) != 1 {
		return fail(q, dns.RcodeFormatError)
	}
	start := time.Now()
	question := q.Question[0]
	name := strings.ToLower(strings.TrimSuffix(question.Name, "."))
	log := func(via Via, match string) { e.journal.add(name, via, match, time.Since(start)) }

	if name == "use-application-dns.net" {
		return fail(q, dns.RcodeNameError)
	}
	if isLocal(name, question.Qtype) {
		r, err := e.direct(ctx, q)
		if err != nil {
			return fail(q, dns.RcodeNameError)
		}
		log(ViaLocal, "")
		return r
	}

	e.mu.RLock()
	action, match := e.rule(name)
	listed := e.routes.Match(name)
	guarded := listed != "" || e.routes == nil
	mode, health, server, ownHost := e.cfg.Mode, e.health, e.address(), e.link.Host
	e.mu.RUnlock()

	switch {
	case action == Block:
		log(ViaBlocked, match)
		return fail(q, dns.RcodeNameError)
	case action == "" && listed == "" && e.owned(name):
		if r, err := e.direct(ctx, q); err == nil {
			log(ViaLocal, "")
			return r
		}
		return fail(q, dns.RcodeServerFailure)
	case action == Direct, name == ownHost:
		if r, err := e.direct(ctx, q); err == nil {
			log(ViaDirect, match)
			return r
		}
		log(ViaFailed, match)
		return fail(q, dns.RcodeServerFailure)
	}

	if e.up != nil && (health == Up || health == Connecting) {
		if r, err := e.askServer(ctx, q); err == nil {
			if listed == "" && pointsTo(r, server) {
				listed = name
			}
			if listed != "" {
				log(ViaServer, listed)
			} else {
				log(ViaDirect, "")
			}
			return r
		}
	}
	if mode == Lock || (mode == Protect && guarded) {
		log(ViaClosed, listed)
		return fail(q, dns.RcodeServerFailure)
	}
	r, err := e.direct(ctx, q)
	if err != nil {
		log(ViaFailed, "")
		return fail(q, dns.RcodeServerFailure)
	}
	for _, rr := range r.Answer {
		rr.Header().Ttl = min(rr.Header().Ttl, shortTTL)
	}
	log(ViaFallback, listed)
	return r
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
