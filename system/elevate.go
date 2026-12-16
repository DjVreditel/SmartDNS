package system

import (
	"errors"
	"os"
	"strconv"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const optionsKey = `SOFTWARE\SmartDNS`

var ErrDeclined = errors.New("Windows не получила разрешение на изменения")

type shellExecuteInfo struct {
	size      uint32
	mask      uint32
	hwnd      uintptr
	verb      *uint16
	file      *uint16
	params    *uint16
	dir       *uint16
	show      int32
	instApp   uintptr
	idList    uintptr
	class     *uint16
	classKey  uintptr
	hotKey    uint32
	iconOrMon uintptr
	process   windows.Handle
}

func RunElevated(args ...string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return runElevated(exe, args...)
}

func RunUpdate() error {
	return runElevated(InstalledExe(), "update", strconv.Itoa(os.Getpid()))
}

func runElevated(exe string, args ...string) error {
	var err error
	line := ""
	for _, arg := range args {
		line += syscall.EscapeArg(arg) + " "
	}
	info := shellExecuteInfo{mask: 0x40, show: windows.SW_HIDE}
	info.size = uint32(unsafe.Sizeof(info))
	info.verb, _ = windows.UTF16PtrFromString("runas")
	if info.file, err = windows.UTF16PtrFromString(exe); err != nil {
		return err
	}
	if info.params, err = windows.UTF16PtrFromString(line); err != nil {
		return err
	}
	if ok, _, err := windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW").Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return ErrDeclined
		}
		return err
	}
	defer windows.CloseHandle(info.process)
	if _, err := windows.WaitForSingleObject(info.process, windows.INFINITE); err != nil {
		return err
	}
	var code uint32
	if err := windows.GetExitCodeProcess(info.process, &code); err != nil || code == 0 {
		return err
	}
	return errors.New(lastError())
}

func OpenElevated() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	if err := windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		return ErrDeclined
	}
	return nil
}

func ReportResult(err error) {
	text := ""
	if err != nil {
		text = err.Error()
	}
	setValues(optionsKey, map[string]any{"LastError": text})
}

func lastError() string {
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, optionsKey, registry.QUERY_VALUE); err == nil {
		defer k.Close()
		if text, _, err := k.GetStringValue("LastError"); err == nil && text != "" {
			return text
		}
	}
	return "Не получилось применить изменения"
}
