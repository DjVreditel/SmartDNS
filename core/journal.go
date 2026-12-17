package core

import (
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

type Via string

const (
	ViaServer   Via = "server"
	ViaCustom   Via = "custom"
	ViaDirect   Via = "direct"
	ViaFallback Via = "fallback"
	ViaClosed   Via = "closed"
	ViaBlocked  Via = "blocked"
	ViaLocal    Via = "local"
	ViaFailed   Via = "failed"
)

type Event struct {
	Name      string   `json:"name"`
	Via       Via      `json:"via"`
	Match     string   `json:"match"`
	Type      string   `json:"type"`
	Server    string   `json:"server"`
	Relay     string   `json:"relay"`
	Rule      string   `json:"rule"`
	Interface string   `json:"interface"`
	Program   string   `json:"program"`
	Answers   []string `json:"answers"`
	Code      string   `json:"code"`
	Problem   string   `json:"problem"`
	Time      int64    `json:"time"`
	Ms        int64    `json:"ms"`

	start time.Time
}

func (e *Event) fill(r *dns.Msg) {
	e.Ms, e.Time, e.Code, e.Answers = time.Since(e.start).Milliseconds(), time.Now().UnixMilli(), dns.RcodeToString[r.Rcode], []string{}
	for _, rr := range r.Answer {
		switch a := rr.(type) {
		case *dns.A:
			e.Answers = append(e.Answers, a.A.String())
		case *dns.AAAA:
			e.Answers = append(e.Answers, a.AAAA.String())
		case *dns.CNAME:
			e.Answers = append(e.Answers, strings.TrimSuffix(a.Target, "."))
		}
	}
}

type Entry struct {
	Event
	ID    int64 `json:"id"`
	Count int   `json:"count"`
}

const journalSize = 1000

type journal struct {
	mu      sync.Mutex
	entries []Entry
	next    int64
}

func (j *journal) add(event Event) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.next++
	entry := Entry{Event: event, ID: j.next, Count: 1}
	for i := len(j.entries) - 1; i >= 0 && i >= len(j.entries)-20; i-- {
		old := j.entries[i]
		if old.Name != event.Name || old.Via != event.Via || old.Server != event.Server || event.Time-old.Time >= 5000 {
			continue
		}
		entry.Count, entry.Type, entry.Program = old.Count+1, joined(old.Type, event.Type), old.Program
		entry.Answers = append(append([]string{}, old.Answers...), slices.DeleteFunc(slices.Clone(event.Answers), func(a string) bool { return slices.Contains(old.Answers, a) })...)
		j.entries = append(j.entries[:i:i], j.entries[i+1:]...)
		break
	}
	if len(j.entries) >= journalSize {
		j.entries = append([]Entry{}, j.entries[len(j.entries)-journalSize+100:]...)
	}
	j.entries = append(j.entries, entry)
}

func joined(list, one string) string {
	if slices.Contains(strings.Split(list, ", "), one) {
		return list
	}
	return list + ", " + one
}

func (j *journal) list() []Entry {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]Entry{}, j.entries...)
}

func (j *journal) clear() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.entries = nil
}

func (e *Engine) SetProgram(name, program string) {
	j := &e.journal
	j.mu.Lock()
	defer j.mu.Unlock()
	now := time.Now().UnixMilli()
	for i := len(j.entries) - 1; i >= 0 && now-j.entries[i].Time < 10_000; i-- {
		if j.entries[i].Name == name {
			if j.entries[i].Program == "" {
				j.entries[i].Program = program
			} else {
				j.entries[i].Program = joined(j.entries[i].Program, program)
			}
			return
		}
	}
}
