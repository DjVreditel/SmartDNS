package system

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"github.com/miekg/dns"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"smartdns-client/core"
	"smartdns-client/prefs"
)

const (
	runKey       = `SOFTWARE\Microsoft\Windows\CurrentVersion\Run`
	uninstallKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\SmartDNS`
	dataAccess   = "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;;GRGX;;;IU)"
)

func withService(run func(*mgr.Service) error) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(ServiceName)
	if err != nil {
		return err
	}
	defer s.Close()
	return run(s)
}

func stop(s *mgr.Service) error {
	status, err := s.Query()
	if err != nil || status.State == svc.Stopped {
		return err
	}
	if _, err := s.Control(svc.Stop); err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
		return err
	}
	for range 100 {
		if status, err = s.Query(); err != nil || status.State == svc.Stopped {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}
	return errors.New("служба не остановилась")
}

func StartService() error {
	return withService(func(s *mgr.Service) error {
		if err := s.Start(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
			return err
		}
		for range 50 {
			if Call("/state", Command{}, nil) == nil {
				return nil
			}
			time.Sleep(200 * time.Millisecond)
		}
		return errors.New("служба не запустилась")
	})
}

func StopService() error {
	err := withService(stop)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		err = nil
	}
	return errors.Join(err, Restore())
}

func askAnyone(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	if r, err := (&Resolver{}).Ask(ctx, q); err == nil {
		return r, nil
	}
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", strings.TrimSuffix(q.Question[0].Name, "."))
	if err != nil {
		return nil, err
	}
	r := new(dns.Msg).SetReply(q)
	for _, ip := range ips {
		r.Answer = append(r.Answer, &dns.A{Hdr: dns.RR_Header{Name: q.Question[0].Name, Rrtype: dns.TypeA, Class: dns.ClassINET}, A: ip})
	}
	return r, nil
}

const Standalone = "--standalone"

func Install(text, version, keep string) error {
	var serverIP string
	if text != "" && text != Standalone {
		link, err := core.ParseLink(text)
		if err != nil {
			return err
		}
		if serverIP, err = checkLink(link); err != nil {
			return err
		}
	}
	if err := withService(stop); err != nil && !errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return err
	}
	if err := prepareData(text, serverIP); err != nil {
		return err
	}
	if err := copyExe(strings.Split(keep, ",")); err != nil {
		return err
	}
	if err := register(version); err != nil {
		return err
	}
	return StartService()
}

func checkLink(link core.Link) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	defer allowSelf()()
	known := ""
	if config, err := core.LoadConfig(DataDir()); err == nil && sameHost(config.Link, link) {
		known = config.ServerIP
	}
	return core.CheckLink(ctx, link, known, askAnyone, nil)
}

func sameHost(text string, link core.Link) bool {
	old, err := core.ParseLink(text)
	return err == nil && strings.EqualFold(old.Host, link.Host)
}

func prepareData(link, serverIP string) error {
	dir := DataDir()
	if err := protect(dir, dataAccess); err != nil {
		return err
	}
	if link == "" {
		return nil
	}
	config, err := core.LoadConfig(dir)
	if err != nil {
		return err
	}
	if next, err := core.ParseLink(link); err != nil || !sameHost(config.Link, next) {
		os.Remove(filepath.Join(dir, "routes.txt"))
	}
	config.Link, config.ServerIP, config.On, config.Standalone = strings.TrimSpace(link), serverIP, true, link == Standalone
	if config.Standalone {
		config.Link = ""
	}
	return config.Save(dir)
}

func copyExe(keep []string) error {
	from, err := os.Executable()
	if err != nil {
		return err
	}
	to := InstalledExe()
	if strings.EqualFold(from, to) {
		return nil
	}
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(InstallDir(), 0o755); err != nil {
		return err
	}
	closeWindows(keep)
	if _, err := os.Stat(to); err == nil {
		old := to + ".old"
		os.Remove(old)
		if err := os.Rename(to, old); err != nil {
			return err
		}
		deleteLater(old)
	}
	return os.WriteFile(to, data, 0o755)
}

func deleteLater(path string) {
	if os.Remove(path) == nil {
		return
	}
	if p, err := windows.UTF16PtrFromString(path); err == nil {
		windows.MoveFileEx(p, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT)
	}
}

func closeWindows(keep []string) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return
	}
	defer windows.CloseHandle(snapshot)
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		id := strconv.FormatUint(uint64(entry.ProcessID), 10)
		if entry.ProcessID == uint32(os.Getpid()) || slices.Contains(keep, id) || !strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), exeName) {
			continue
		}
		process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, entry.ProcessID)
		if err != nil {
			continue
		}
		path := make([]uint16, windows.MAX_LONG_PATH)
		size := uint32(len(path))
		if windows.QueryFullProcessImageName(process, 0, &path[0], &size) == nil && strings.EqualFold(windows.UTF16ToString(path[:size]), InstalledExe()) {
			windows.TerminateProcess(process, 0)
			windows.WaitForSingleObject(process, 3000)
		}
		windows.CloseHandle(process)
	}
}

func setValues(path string, values map[string]any) error {
	k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, path, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	for name, value := range values {
		switch v := value.(type) {
		case string:
			err = errors.Join(err, k.SetStringValue(name, v))
		case []string:
			err = errors.Join(err, k.SetStringsValue(name, v))
		case int:
			err = errors.Join(err, k.SetDWordValue(name, uint32(v)))
		}
	}
	return err
}

func setRunKey() error {
	return setValues(runKey, map[string]any{ServiceName: `"` + InstalledExe() + `" --tray`})
}

func removeRunKey() {
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, runKey, registry.SET_VALUE); err == nil {
		k.DeleteValue(ServiceName)
		k.Close()
	}
}

func register(version string) error {
	exe := InstalledExe()
	quoted := `"` + exe + `"`
	if Autostart() {
		if err := setRunKey(); err != nil {
			return err
		}
	}
	if err := setValues(uninstallKey, map[string]any{"DisplayName": Title, "DisplayVersion": version, "Publisher": Title, "DisplayIcon": exe,
		"InstallLocation": InstallDir(), "UninstallString": quoted + " uninstall", "QuietUninstallString": quoted + " uninstall --quiet", "NoModify": 1, "NoRepair": 1, "EstimatedSize": 16000}); err != nil {
		return err
	}
	if err := shortcut(); err != nil {
		return fmt.Errorf("shortcut: %w", err)
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(ServiceName)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		s, err = m.CreateService(ServiceName, exe, mgr.Config{StartType: mgr.StartAutomatic, DisplayName: Title,
			Description: prefs.T("Отправляет запросы DNS на ваш сервер Smart DNS и закрывает сайты, когда он не отвечает", "Sends DNS queries to your Smart DNS server and blocks sites when it does not answer"), Dependencies: []string{"BFE", "nsi", "Tcpip"}}, "service")
	}
	if err != nil {
		return err
	}
	defer s.Close()
	again := mgr.RecoveryAction{Type: mgr.ServiceRestart, Delay: time.Second}
	return errors.Join(s.SetRecoveryActions([]mgr.RecoveryAction{again, again, {Type: mgr.ServiceRestart, Delay: 10 * time.Second}}, 3600), s.SetRecoveryActionsOnNonCrashFailures(true))
}

func shortcutPath() string {
	return filepath.Join(known(windows.FOLDERID_CommonPrograms, `C:\ProgramData\Microsoft\Windows\Start Menu\Programs`), Title+".lnk")
}

func shortcut() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var already *ole.OleError
	if err := ole.CoInitialize(0); err != nil && !(errors.As(err, &already) && already.Code() == uintptr(windows.S_FALSE)) {
		return err
	}
	defer ole.CoUninitialize()
	object, err := oleutil.CreateObject("WScript.Shell")
	if err != nil {
		return err
	}
	defer object.Release()
	shell, err := object.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer shell.Release()
	made, err := oleutil.CallMethod(shell, "CreateShortcut", shortcutPath())
	if err != nil {
		return err
	}
	link := made.ToIDispatch()
	defer link.Release()
	if _, err := oleutil.PutProperty(link, "TargetPath", InstalledExe()); err != nil {
		return err
	}
	_, err = oleutil.CallMethod(link, "Save")
	return err
}

func Uninstall() error {
	err := StopService()
	if removed := withService((*mgr.Service).Delete); removed != nil && !errors.Is(removed, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		err = errors.Join(err, removed)
	}
	if err = errors.Join(err, allowSecureDNS()); err != nil {
		return err
	}
	closeWindows(nil)
	removeRunKey()
	registry.DeleteKey(registry.LOCAL_MACHINE, uninstallKey)
	registry.DeleteKey(registry.LOCAL_MACHINE, optionsKey)
	os.Remove(shortcutPath())
	err = os.RemoveAll(DataDir())
	return errors.Join(err, removeFolderLater(InstallDir()))
}

func removeFolderLater(dir string) error {
	cmd := exec.Command(filepath.Join(known(windows.FOLDERID_System, `C:\Windows\System32`), "cmd.exe"))
	cmd.Dir = os.TempDir()
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NEW_PROCESS_GROUP,
		CmdLine: fmt.Sprintf(`cmd.exe /d /c for /l %%i in (1,1,150) do (rd /s /q "%s" 2>nul & if not exist "%s" exit & ping -n 3 127.0.0.1 >nul)`, dir, dir)}
	return cmd.Start()
}

func Admin() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

func Quiet() bool { return slices.Contains(os.Args, "--quiet") }
