package system

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"smartdns-client/core"
	"smartdns-client/prefs"
)

const (
	programDelay = 3 * time.Second
	keepLogs     = 30 * 24 * time.Hour
)

type fileLog struct {
	programs *programs
	events   chan core.Event
	file     *os.File
	path     string
}

func newFileLog(p *programs) *fileLog {
	return &fileLog{programs: p, events: make(chan core.Event, 4096)}
}

func (l *fileLog) add(event core.Event) {
	select {
	case l.events <- event:
	default:
	}
}

func (l *fileLog) run(ctx context.Context, level func() core.LogLevel) {
	defer l.close()
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-l.events:
			line := describe(event, level(), func() string {
				if wait := time.Until(time.UnixMilli(event.Time).Add(programDelay)); wait > 0 {
					time.Sleep(wait)
				}
				return l.programs.find(event.Name, event.Time)
			})
			if line != "" {
				l.write(line)
			}
		}
	}
}

func describe(e core.Event, level core.LogLevel, program func() string) string {
	failed := e.Via == core.ViaFailed || e.Via == core.ViaClosed || e.Problem != ""
	if level == core.LogOff || level == "" || (level == core.LogErrors && !failed) {
		return ""
	}
	result := strings.Join(e.Answers, ", ")
	if result == "" {
		result = e.Code
	}
	parts := []string{time.UnixMilli(e.Time).Format("15:04:05.000"), e.Type, e.Name, string(e.Via), result}
	if e.Problem != "" {
		parts = append(parts, "problem: "+prefs.Message(e.Problem))
	}
	if level != core.LogVerbose && level != core.LogDebug {
		return strings.Join(parts, "  ")
	}
	parts = append(parts, fmt.Sprintf("%d ms", e.Ms))
	for _, extra := range [][2]string{{"program", program()}, {"rule", e.Rule}, {"server", e.Server}, {"relay", e.Relay}, {"interface", e.Interface}} {
		if extra[1] != "" {
			parts = append(parts, extra[0]+": "+extra[1])
		}
	}
	if level == core.LogDebug {
		parts = append(parts, "code: "+e.Code, "match: "+e.Match)
	}
	return strings.Join(parts, "  ")
}

func (l *fileLog) write(line string) {
	dir := LogDir()
	path := filepath.Join(dir, "dns-"+time.Now().Format("2006-01-02")+".log")
	if path != l.path || l.file == nil {
		l.close()
		if err := l.open(dir, path); err != nil {
			slog.Error("log", "err", err)
			return
		}
	}
	if _, err := l.file.WriteString(line + "\r\n"); err != nil {
		l.close()
	}
}

func (l *fileLog) open(dir, path string) error {
	if dir == filepath.Join(DataDir(), "logs") {
		if err := protect(dir, logAccess); err != nil {
			return err
		}
	}
	old, _ := filepath.Glob(filepath.Join(dir, "dns-????-??-??.log"))
	for _, name := range old {
		if info, err := os.Stat(name); err == nil && time.Since(info.ModTime()) > keepLogs {
			os.Remove(name)
		}
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if info, err := file.Stat(); err == nil && info.Size() == 0 {
		file.WriteString("\uFEFF")
	}
	l.file, l.path = file, path
	return nil
}

func (l *fileLog) close() {
	if l.file != nil {
		l.file.Close()
		l.file = nil
	}
}
