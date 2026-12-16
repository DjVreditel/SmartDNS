package system

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	logAccess = "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;GRGX;;;IU)"

	OptionAdminOnly = "admin-only"
	OptionAutostart = "autostart"
	OptionLogDir    = "log-dir"
	OptionBrowsers  = "browsers"
	On              = "on"
	Off             = "off"
)

func AdminOnly() bool {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, optionsKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	value, _, err := k.GetIntegerValue("AdminOnly")
	return err == nil && value == 1
}

func LogDir() string {
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, optionsKey, registry.QUERY_VALUE); err == nil {
		defer k.Close()
		if dir, _, err := k.GetStringValue("LogDir"); err == nil && dir != "" {
			return dir
		}
	}
	return filepath.Join(DataDir(), "logs")
}

func Autostart() bool {
	m, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return true
	}
	defer windows.CloseServiceHandle(m)
	name, _ := windows.UTF16PtrFromString(ServiceName)
	handle, err := windows.OpenService(m, name, windows.SERVICE_QUERY_CONFIG)
	if err != nil {
		return true
	}
	s := &mgr.Service{Name: ServiceName, Handle: handle}
	defer s.Close()
	config, err := s.Config()
	return err != nil || config.StartType == mgr.StartAutomatic
}

func SetOption(name, value string) error {
	switch name {
	case OptionAdminOnly:
		flag := 0
		if value == On {
			flag = 1
		}
		return setValues(optionsKey, map[string]any{"AdminOnly": flag})
	case OptionLogDir:
		if value != "" {
			if info, err := os.Stat(value); !filepath.IsAbs(value) || err != nil || !info.IsDir() {
				return errors.New("Папка не найдена")
			}
		}
		return setValues(optionsKey, map[string]any{"LogDir": value})
	case OptionBrowsers:
		if value == On {
			return forbidSecureDNS()
		}
		return allowSecureDNS()
	case OptionAutostart:
		return setAutostart(value == On)
	}
	return errors.New("unknown option")
}

func setAutostart(on bool) error {
	err := withService(func(s *mgr.Service) error {
		config, err := s.Config()
		if err != nil {
			return err
		}
		config.StartType = mgr.StartManual
		if on {
			config.StartType = mgr.StartAutomatic
		}
		return s.UpdateConfig(config)
	})
	if err != nil {
		return err
	}
	if on {
		return setRunKey()
	}
	removeRunKey()
	return nil
}

func protect(dir, access string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	descriptor, err := windows.SecurityDescriptorFromString(access)
	if err != nil {
		return err
	}
	acl, _, err := descriptor.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}

func Open(exe string, args ...string) error { return exec.Command(exe, args...).Start() }
