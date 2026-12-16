package system

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	traceName        = "SmartDNSClient"
	queryStarted     = 3006
	traceRealTime    = 0x100
	traceEventRecord = 0x10000000
	traceStop        = 1
	traceGuid        = 0x20000
	traceInformation = 4
)

var (
	dnsClientEvents = windows.GUID{Data1: 0x1C95126E, Data2: 0x7EEA, Data3: 0x49A9, Data4: [8]byte{0xA3, 0xFE, 0xA3, 0x78, 0xB0, 0x3D, 0xDB, 0x4D}}

	advapi          = windows.NewLazySystemDLL("advapi32.dll")
	procStartTrace  = advapi.NewProc("StartTraceW")
	procControl     = advapi.NewProc("ControlTraceW")
	procEnable      = advapi.NewProc("EnableTraceEx2")
	procOpenTrace   = advapi.NewProc("OpenTraceW")
	procProcess     = advapi.NewProc("ProcessTrace")
	procCloseTrace  = advapi.NewProc("CloseTrace")
	invalidConsumer = ^uint64(0)
)

type traceProperties struct {
	bufferSize     uint32
	_              [20]byte
	guid           windows.GUID
	clientContext  uint32
	flags          uint32
	bufferKB       uint32
	minimumBuffers uint32
	maximumBuffers uint32
	maximumFile    uint32
	mode           uint32
	flushSeconds   uint32
	_              [40]byte
	logNameOffset  uint32
	nameOffset     uint32
	name           [64]uint16
}

type traceConsumer struct {
	_        uintptr
	name     *uint16
	_        [12]byte
	mode     uint32
	_        [392]byte
	callback uintptr
	_        [16]byte
}

type eventRecord struct {
	_          [12]byte
	process    uint32
	_          [24]byte
	id         uint16
	_          [44]byte
	dataLength uint16
	_          uintptr
	data       unsafe.Pointer
	_          uintptr
}

type asked struct {
	program string
	time    int64
}

type programs struct {
	mu     sync.Mutex
	recent map[string][]asked
	names  map[uint32]string
	tell   func(name, program string)
}

func status(code uintptr) error {
	if code == 0 {
		return nil
	}
	return syscall.Errno(code)
}

func newProperties() *traceProperties {
	p := &traceProperties{guid: windows.GUID(guid("trace")), clientContext: 1, flags: traceGuid, bufferKB: 64, minimumBuffers: 4, maximumBuffers: 16, mode: traceRealTime, flushSeconds: 1}
	p.bufferSize = uint32(unsafe.Sizeof(*p))
	p.nameOffset = uint32(unsafe.Offsetof(p.name))
	return p
}

func stopTrace(name *uint16) {
	procControl.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(newProperties())), traceStop)
}

func (p *programs) run(ctx context.Context, tell func(name, program string)) {
	p.mu.Lock()
	p.recent, p.names, p.tell = map[string][]asked{}, map[uint32]string{}, tell
	p.mu.Unlock()
	name, _ := windows.UTF16PtrFromString(traceName)
	stopTrace(name)
	var session uint64
	if code, _, _ := procStartTrace.Call(uintptr(unsafe.Pointer(&session)), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(newProperties()))); code != 0 {
		slog.Error("trace", "err", status(code))
		return
	}
	go func() {
		<-ctx.Done()
		stopTrace(name)
	}()
	if code, _, _ := procEnable.Call(uintptr(session), uintptr(unsafe.Pointer(&dnsClientEvents)), 1, traceInformation, 0, 0, 0, 0); code != 0 {
		slog.Error("trace", "err", status(code))
		return
	}
	consumer := traceConsumer{name: name, mode: traceRealTime | traceEventRecord, callback: syscall.NewCallback(p.receive)}
	opened, _, err := procOpenTrace.Call(uintptr(unsafe.Pointer(&consumer)))
	if uint64(opened) == invalidConsumer {
		slog.Error("trace", "err", err)
		return
	}
	defer procCloseTrace.Call(opened)
	handle := uint64(opened)
	if code, _, _ := procProcess.Call(uintptr(unsafe.Pointer(&handle)), 1, 0, 0); code != 0 && !errors.Is(status(code), windows.ERROR_CANCELLED) {
		slog.Error("trace", "err", status(code))
	}
}

func (p *programs) receive(record *eventRecord) uintptr {
	if record.id != queryStarted || record.data == nil {
		return 0
	}
	text := unsafe.Slice((*uint16)(record.data), record.dataLength/2)
	name := strings.ToLower(strings.TrimSuffix(windows.UTF16ToString(text), "."))
	if name == "" {
		return 0
	}
	if program := p.program(record.process); program != "" {
		p.remember(name, program, time.Now().UnixMilli())
		p.tell(name, program)
	}
	return 0
}

func (p *programs) program(id uint32) string {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id)
	if err != nil {
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.names[id]
	}
	defer windows.CloseHandle(process)
	path := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(path))
	if windows.QueryFullProcessImageName(process, 0, &path[0], &size) != nil {
		return ""
	}
	name := filepath.Base(windows.UTF16ToString(path[:size]))
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.names) > 1000 {
		clear(p.names)
	}
	p.names[id] = name
	return name
}

func (p *programs) remember(name, program string, now int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.recent) > 2000 {
		for key, list := range p.recent {
			if now-list[len(list)-1].time > 10_000 {
				delete(p.recent, key)
			}
		}
	}
	list := append(p.recent[name], asked{program, now})
	p.recent[name] = list[max(0, len(list)-8):]
}

func (p *programs) find(name string, at int64) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	best, gap := "", int64(5000)
	for _, one := range p.recent[name] {
		if distance := max(one.time-at, at-one.time); distance < gap {
			best, gap = one.program, distance
		}
	}
	return best
}
