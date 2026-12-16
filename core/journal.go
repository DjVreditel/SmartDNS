package core

import (
	"sync"
	"time"
)

type Via string

const (
	ViaServer   Via = "server"
	ViaDirect   Via = "direct"
	ViaFallback Via = "fallback"
	ViaClosed   Via = "closed"
	ViaBlocked  Via = "blocked"
	ViaLocal    Via = "local"
	ViaFailed   Via = "failed"
)

type Entry struct {
	ID    int64  `json:"id"`
	Time  int64  `json:"time"`
	Name  string `json:"name"`
	Via   Via    `json:"via"`
	Match string `json:"match"`
	Ms    int64  `json:"ms"`
	Count int    `json:"count"`
}

const journalSize = 1000

type journal struct {
	mu      sync.Mutex
	entries []Entry
	next    int64
}

func (j *journal) add(name string, via Via, match string, took time.Duration) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.next++
	now := time.Now().UnixMilli()
	for i := len(j.entries) - 1; i >= 0 && i >= len(j.entries)-20; i-- {
		if e := j.entries[i]; e.Name == name && e.Via == via && now-e.Time < 5000 {
			e.ID, e.Count = j.next, e.Count+1
			j.entries = append(append(j.entries[:i:i], j.entries[i+1:]...), e)
			return
		}
	}
	if len(j.entries) >= journalSize {
		j.entries = append([]Entry{}, j.entries[len(j.entries)-journalSize+100:]...)
	}
	j.entries = append(j.entries, Entry{ID: j.next, Time: now, Name: name, Via: via, Match: match, Ms: took.Milliseconds(), Count: 1})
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
