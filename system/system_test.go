package system

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/miekg/dns"

	"smartdns-client/core"
)

func TestTraceLayout(t *testing.T) {
	var c traceConsumer
	var r eventRecord
	for name, pair := range map[string][2]uintptr{
		"properties": {unsafe.Offsetof(traceProperties{}.name), 120}, "consumer": {unsafe.Sizeof(c), 448}, "mode": {unsafe.Offsetof(c.mode), 28},
		"callback": {unsafe.Offsetof(c.callback), 424}, "process": {unsafe.Offsetof(r.process), 12}, "id": {unsafe.Offsetof(r.id), 40},
		"length": {unsafe.Offsetof(r.dataLength), 86}, "data": {unsafe.Offsetof(r.data), 96}, "record": {unsafe.Sizeof(r), 112},
	} {
		if pair[0] != pair[1] {
			t.Errorf("%s: %d, want %d", name, pair[0], pair[1])
		}
	}
}

func TestProgramNearestInTimeWins(t *testing.T) {
	p := &programs{recent: map[string][]asked{}}
	p.remember("a.example", "one.exe", 1_000)
	p.remember("a.example", "two.exe", 9_000)
	if got := p.find("a.example", 8_500) + p.find("a.example", 1_200) + p.find("a.example", 20_000) + p.find("b.example", 1_000); got != "two.exeone.exe" {
		t.Fatal(got)
	}
}

func TestLogLevels(t *testing.T) {
	good := core.Event{Name: "a.example", Type: "A", Via: core.ViaServer, Answers: []string{"192.0.2.1"}, Rule: "work", Match: "example", Time: time.Now().UnixMilli()}
	bad := core.Event{Name: "b.example", Type: "A", Via: core.ViaClosed, Problem: "timeout", Code: "SERVFAIL"}
	program := func() string { return "chrome.exe" }
	for level, want := range map[core.LogLevel][2][]string{
		core.LogOff: {}, core.LogErrors: {nil, {"b.example", "timeout"}}, core.LogNormal: {{"a.example", "192.0.2.1"}, {"SERVFAIL"}},
		core.LogVerbose: {{"rule: work", "program: chrome.exe"}, {"timeout"}}, core.LogDebug: {{"match: example"}, {"code: SERVFAIL"}},
	} {
		for i, event := range []core.Event{good, bad} {
			line := describe(event, level, program)
			if (line == "") != (want[i] == nil) {
				t.Errorf("%s: %q", level, line)
			}
			for _, part := range want[i] {
				if !strings.Contains(line, part) {
					t.Errorf("%s: no %q in %q", level, part, line)
				}
			}
		}
	}
	if strings.Contains(describe(good, core.LogNormal, program), "chrome") {
		t.Error("normal level names the program")
	}
}

func TestBoundQuestionLeavesThroughTheAdapter(t *testing.T) {
	if os.Getenv("SDNS_LIVE") == "" {
		t.Skip("set SDNS_LIVE=1 to use the network")
	}
	r := &Resolver{}
	for _, a := range r.Adapters() {
		ask, _, up := r.Via(a.Name)
		if !up {
			t.Log(a.Name, "down")
			continue
		}
		_, err := ask(context.Background(), new(dns.Msg).SetQuestion("example.com.", dns.TypeA))
		t.Log(a.Name, err)
	}
}

func TestOldLogsAreRemoved(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "dns-2020-01-01.log")
	os.WriteFile(old, nil, 0o600)
	os.Chtimes(old, time.Now().Add(-keepLogs*2), time.Now().Add(-keepLogs*2))
	l := newFileLog(nil)
	path := filepath.Join(dir, "dns-2030-01-01.log")
	if err := l.open(dir, path); err != nil {
		t.Fatal(err)
	}
	defer l.close()
	if _, err := os.Stat(old); err == nil {
		t.Fatal("the old log is still there")
	}
}
