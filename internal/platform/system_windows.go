package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Recheck management state at the elevated boundary. Do not replace deployed
// policy. A non-empty preexisting policy is never treated as an NVME backup.
type windowsSystem struct {
	personal bool
	edition  string
}

func localSystem() windowsSystem {
	var name *uint16
	var join uint32
	if windows.NetGetJoinInformation(nil, &name, &join) != nil {
		return windowsSystem{}
	}
	if name != nil {
		windows.NetApiBufferFree((*byte)(unsafe.Pointer(name)))
	}
	if join != windows.NetSetupWorkgroupName && join != windows.NetSetupUnjoined {
		return windowsSystem{}
	}
	lm := registry.LOCAL_MACHINE
	for _, path := range []string{`SYSTEM\CurrentControlSet\Control\CloudDomainJoin\JoinInfo`, `SOFTWARE\Microsoft\Provisioning\OMADM\Accounts`} {
		k, e := registry.OpenKey(lm, path, registry.ENUMERATE_SUB_KEYS)
		if isAbsent(e) {
			continue
		}
		if e != nil {
			return windowsSystem{}
		}
		names, e := k.ReadSubKeyNames(-1)
		k.Close()
		if e != nil || len(names) != 0 {
			return windowsSystem{}
		}
	}
	return windowsSystem{true, ReadReg(lm, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "EditionID")}
}
func hasTemplate(file, key string) bool {
	root, e := windows.GetWindowsDirectory()
	if e != nil {
		return false
	}
	b, e := os.ReadFile(filepath.Join(root, "PolicyDefinitions", file))
	if e != nil {
		return false
	}
	return strings.Contains(strings.ReplaceAll(strings.ToLower(string(b)), "\x00", ""), strings.ToLower(key))
}
func (b windowsSystem) legacyCopilot() bool {
	pro := strings.HasPrefix(b.edition, "Professional") || strings.HasPrefix(b.edition, "Enterprise") || strings.HasPrefix(b.edition, "Education")
	if !pro || !b.personal || !hasTemplate("WindowsCopilot.admx", "TurnOffWindowsCopilot") {
		return false
	}
	patch, _ := strconv.Atoi(ReadReg(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "UBR"))
	return Build == 19045 && patch >= 3758 || Build == 22621 && patch >= 2361 || Build == 22631
}
func (b windowsSystem) canRestore(c SystemChoice) bool {
	return b.personal && Build >= 19045
}
func ntfsPresent() bool {
	for _, d := range FixedDrives() {
		var fs [32]uint16
		if windows.GetVolumeInformation(ptr(d+`:\`), nil, 0, nil, nil, nil, &fs[0], uint32(len(fs))) == nil && strings.EqualFold(windows.UTF16ToString(fs[:]), "NTFS") {
			return true
		}
	}
	return false
}
func (b windowsSystem) allowed(c SystemChoice) bool {
	if !b.personal || Build < 19045 {
		return false
	}
	if c.Group == "Storage" {
		return ntfsPresent()
	}
	if c.Services() {
		return true
	}
	business := strings.HasPrefix(b.edition, "Enterprise") || strings.HasPrefix(b.edition, "Education")
	pro := business || strings.HasPrefix(b.edition, "Professional")
	switch c.ID {
	case "widgets-panel":
		return pro && Build >= 22000
	case "web-results":
		return business
	case "cortana":
		return pro && Build < 22000
	case "recall", "clicktodo":
		return pro && Build >= 26100 && hasTemplate("WindowsCopilot.admx", c.parts[0].field)
	case "paint":
		return pro && Build >= 22621 && hasTemplate("WindowsCopilot.admx", "DisableGenerativeFill")
	case "notepad":
		return pro && Build >= 22621 && hasTemplate("WindowsNotepad.admx", "DisableAIFeatures")
	case "edge-compose":
		return ReadReg(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\msedge.exe`, "") != ""
	case "diagnostic-data":
		return pro && ReadReg(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\DataCollection`, "AllowTelemetry") != "0"
	}
	return pro
}
func (b windowsSystem) loadSystem(c SystemChoice) (string, error) {
	k, e := registry.OpenKey(registry.LOCAL_MACHINE, journalPath, registry.QUERY_VALUE)
	if isAbsent(e) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	defer k.Close()
	v, t, e := k.GetStringValue("System-" + c.ID)
	if isAbsent(e) {
		return "", nil
	}
	if e != nil || t != registry.SZ || v == "" {
		return "", errors.New("Invalid system recovery record.")
	}
	return v, nil
}
func (b windowsSystem) saveSystem(c SystemChoice, v string) error {
	if !Elevated {
		return errors.New("Administrator review required.")
	}
	k, _, e := registry.CreateKey(registry.LOCAL_MACHINE, journalPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if e != nil {
		return e
	}
	defer k.Close()
	if v == "" {
		e = k.DeleteValue("System-" + c.ID)
	} else {
		e = k.SetStringValue("System-"+c.ID, v)
	}
	if e != nil {
		return e
	}
	if r, _, _ := windows.NewLazySystemDLL("advapi32.dll").NewProc("RegFlushKey").Call(uintptr(k)); r != 0 {
		return windows.Errno(r)
	}
	if check, e := b.loadSystem(c); e != nil || check != v {
		return errors.New("Cannot verify system recovery data.")
	}
	return nil
}

func serviceStartup(field, to string) (string, error) {
	mgr, e := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if e != nil {
		return "", e
	}
	defer windows.CloseServiceHandle(mgr)
	access := uint32(windows.SERVICE_QUERY_CONFIG)
	if to != "" {
		access |= windows.SERVICE_CHANGE_CONFIG
	}
	svc, e := windows.OpenService(mgr, ptr(field), access)
	if e != nil {
		return "", e
	}
	defer windows.CloseServiceHandle(svc)
	var buf [1024]uint64
	cfg := (*windows.QUERY_SERVICE_CONFIG)(unsafe.Pointer(&buf[0]))
	var needed uint32
	if e = windows.QueryServiceConfig(svc, cfg, uint32(unsafe.Sizeof(buf)), &needed); e != nil {
		return "", e
	}
	if cfg.ServiceType&windows.SERVICE_WIN32 == 0 {
		return "", errors.New("Service type unsupported.")
	}
	mode := ""
	switch cfg.StartType {
	case windows.SERVICE_DISABLED:
		mode = "disabled"
	case windows.SERVICE_DEMAND_START:
		mode = "manual"
	case windows.SERVICE_AUTO_START:
		mode = "auto"
		var delay uint32
		if e = windows.QueryServiceConfig2(svc, windows.SERVICE_CONFIG_DELAYED_AUTO_START_INFO, (*byte)(unsafe.Pointer(&delay)), 4, &needed); e != nil {
			return "", e
		}
		if delay != 0 {
			mode = "delayed"
		}
	default:
		return "", errors.New("Startup mode unsupported.")
	}
	if to == "" || mode == to {
		return mode, nil
	}
	if !Elevated {
		return "", errors.New("Administrator review required.")
	}
	target, ok := map[string]uint32{"auto": 2, "delayed": 2, "manual": 3, "disabled": 4}[to]
	if !ok {
		return "", errors.New("Invalid mode.")
	}
	e = windows.ChangeServiceConfig(svc, windows.SERVICE_NO_CHANGE, target, windows.SERVICE_NO_CHANGE, nil, nil, nil, nil, nil, nil, nil)
	if e == nil && target == 2 {
		var flag uint32
		if to == "delayed" {
			flag = 1
		}
		e = windows.ChangeServiceConfig2(svc, windows.SERVICE_CONFIG_DELAYED_AUTO_START_INFO, (*byte)(unsafe.Pointer(&flag)))
	}
	return "", e
}
func (b windowsSystem) currentPart(p settingPart) (string, error) {
	if p.path == "" {
		return serviceStartup(p.field, "")
	}
	key, e := registry.OpenKey(registry.LOCAL_MACHINE, p.path, registry.QUERY_VALUE)
	if isAbsent(e) {
		return "absent", nil
	}
	if e != nil {
		return "", e
	}
	defer key.Close()
	n, t, e := key.GetIntegerValue(p.field)
	if isAbsent(e) {
		return "absent", nil
	}
	if e != nil || t != registry.DWORD {
		return "", errors.New("Unexpected setting type.")
	}
	if p.field == "NtfsDisableLastAccessUpdate" {
		n &^= 0x80000000
	}
	return fmt.Sprint(n), nil
}
func (b windowsSystem) writePart(p settingPart, to string) error {
	if !Elevated || to != p.target && !validOriginal(p, to) {
		return errors.New("Invalid setting request.")
	}
	if p.path == "" {
		_, e := serviceStartup(p.field, to)
		return e
	}
	if strings.HasPrefix(p.field, "Ntfs") {
		if p.field == "NtfsDisable8dot3NameCreation" {
			_, _, e := machineCmd("fsutil.exe", "8dot3name", "set", to)
			return e
		}
		_, _, e := machineCmd("fsutil.exe", "behavior", "set", "disablelastaccess", to)
		return e
	}
	k, _, e := registry.CreateKey(registry.LOCAL_MACHINE, p.path, registry.SET_VALUE|registry.QUERY_VALUE)
	if e != nil {
		return e
	}
	defer k.Close()
	if to == "absent" {
		v, t, e := k.GetIntegerValue(p.field)
		if e != nil || t != registry.DWORD || fmt.Sprint(v) != p.target {
			return errors.New("Policy changed.")
		}
		return k.DeleteValue(p.field)
	}
	if _, _, e := k.GetValue(p.field, nil); !isAbsent(e) {
		return errors.New("Policy exists.")
	}
	value, e := strconv.ParseUint(to, 10, 32)
	if e != nil {
		return e
	}
	return k.SetDWordValue(p.field, uint32(value))
}
func ReadSystemChoices() SystemSnapshot {
	out := SystemSnapshot{}
	b := localSystem()
	live := map[string]string{}
	for _, c := range systemList {
		r := inspectSystem(b, c)
		view := r.view
		if c.Services() && view.Status != "" && len(r.before) == len(c.parts) {
			for _, p := range c.parts {
				if _, ok := live[p.field]; !ok {
					live[p.field] = serviceRuntime(p.field)
				}
			}
			view.Details = serviceDetails(c, r.before, live)
		}
		out[c.ID] = view
	}
	return out
}
func FixedDrives() []string {
	bits, e := windows.GetLogicalDrives()
	if e != nil {
		return nil
	}
	var drives []string
	for letter := 'A'; letter <= 'Z'; letter++ {
		if bits&(1<<(letter-'A')) != 0 && windows.GetDriveType(ptr(string(letter)+`:\`)) == windows.DRIVE_FIXED {
			drives = append(drives, string(letter))
		}
	}
	return drives
}
func validDrive(arg string) bool {
	letter, ok := strings.CutPrefix(arg, "--optimize-drive-")
	return ok && len(letter) == 1 && letter[0] >= 'A' && letter[0] <= 'Z'
}
func isSystemAction(arg string) bool { _, _, ok := systemAction(arg); return ok || validDrive(arg) }
func handleSystem(arg string, confirm func(string) bool) string {
	if validDrive(arg) {
		for _, letter := range FixedDrives() {
			if arg == "--optimize-drive-"+letter {
				if !confirm("Optimize " + letter + ": using Windows drive optimization?\n\nWindows chooses the operation by media type. This can take a long time and increase disk activity, power use and heat. Keep the PC connected to power. This maintenance operation cannot be undone.") {
					return "Canceled."
				}
				if windows.GetDriveType(ptr(letter+`:\`)) != windows.DRIVE_FIXED {
					return "Drive changed. No action taken."
				}
				if _, _, e := machineCmd("defrag.exe", letter+":", "/O"); e != nil {
					return "Windows could not complete drive optimization."
				}
				return "Windows reported successful drive optimization on " + letter + ":."
			}
		}
		return "No matching fixed drive."
	}
	b := localSystem()
	msg, e := reviewSystem(arg, func(prompt string) bool {
		if !confirm(prompt) {
			return false
		}
		b = localSystem()
		return true
	}, &b)
	if e != nil {
		return e.Error()
	}
	return msg
}

// SERVICE_QUERY_STATUS is separate from startup configuration permission.
func serviceRuntime(name string) string {
	mgr, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return "unknown"
	}
	defer windows.CloseServiceHandle(mgr)
	h, err := windows.OpenService(mgr, ptr(name), windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return "unknown"
	}
	defer windows.CloseServiceHandle(h)
	var s windows.SERVICE_STATUS
	if windows.QueryServiceStatus(h, &s) != nil {
		return "unknown"
	}
	switch s.CurrentState {
	case windows.SERVICE_STOPPED:
		return "stopped"
	case windows.SERVICE_RUNNING:
		return "running"
	case windows.SERVICE_PAUSED:
		return "paused"
	case windows.SERVICE_START_PENDING, windows.SERVICE_STOP_PENDING, windows.SERVICE_PAUSE_PENDING, windows.SERVICE_CONTINUE_PENDING:
		return "changing"
	}
	return "unknown"
}
