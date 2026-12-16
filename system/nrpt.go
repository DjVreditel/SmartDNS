package system

import (
	"errors"
	"slices"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	localPolicy = `SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig`
	groupPolicy = `SOFTWARE\Policies\Microsoft\Windows NT\DNSClient\DnsPolicyConfig`
	policyRule  = `{6B1E4C5A-9D0F-4B7E-8A53-5D4E5344434C}`
)

func policyRules(path string) []string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer k.Close()
	names, _ := k.ReadSubKeyNames(-1)
	return names
}

func ruleServer(path string) string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, path+`\`+policyRule, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	server, _, _ := k.GetStringValue("GenericDNSServers")
	return server
}

func writeRule(path, server string) error {
	k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, path+`\`+policyRule, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return errors.Join(
		k.SetStringsValue("Name", []string{"."}),
		k.SetStringValue("GenericDNSServers", server),
		k.SetDWordValue("ConfigOptions", 8),
		k.SetDWordValue("Version", 2),
		k.SetStringValue("Comment", Title),
		k.SetStringValue("DisplayName", Title),
		k.SetStringValue("IPSECCARestriction", ""),
	)
}

func groupPolicyInUse() bool {
	return slices.ContainsFunc(policyRules(groupPolicy), func(name string) bool { return name != policyRule })
}

func Capture(server string) error {
	group := groupPolicyInUse()
	if ruleServer(localPolicy) == server && (!group || ruleServer(groupPolicy) == server) {
		return nil
	}
	if err := writeRule(localPolicy, server); err != nil {
		return err
	}
	if group {
		if err := writeRule(groupPolicy, server); err != nil {
			return err
		}
	}
	return reloadDNS()
}

func Release() error {
	if ruleServer(localPolicy) == "" && ruleServer(groupPolicy) == "" {
		return nil
	}
	registry.DeleteKey(registry.LOCAL_MACHINE, groupPolicy+`\`+policyRule)
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, groupPolicy, registry.QUERY_VALUE); err == nil {
		k.Close()
		if len(policyRules(groupPolicy)) == 0 {
			registry.DeleteKey(registry.LOCAL_MACHINE, groupPolicy)
		}
	}
	err := registry.DeleteKey(registry.LOCAL_MACHINE, localPolicy+`\`+policyRule)
	if errors.Is(err, registry.ErrNotExist) {
		err = nil
	}
	return errors.Join(err, reloadDNS())
}

func reloadDNS() error {
	windows.NewLazySystemDLL("userenv.dll").NewProc("RefreshPolicyEx").Call(1, 1)
	manager, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer manager.Disconnect()
	name, err := windows.UTF16PtrFromString("Dnscache")
	if err != nil {
		return err
	}
	handle, err := windows.OpenService(manager.Handle, name, windows.SERVICE_PAUSE_CONTINUE)
	if err != nil {
		return err
	}
	defer windows.CloseServiceHandle(handle)
	var status windows.SERVICE_STATUS
	err = windows.ControlService(handle, uint32(svc.ParamChange), &status)
	FlushDNS()
	return err
}

func FlushDNS() {
	windows.NewLazySystemDLL("dnsapi.dll").NewProc("DnsFlushResolverCache").Call()
}
