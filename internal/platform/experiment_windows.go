package platform

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type machine struct{}

const journalPath = `SOFTWARE\NVMEOptimizer\MachineRecovery`

func (machine) receipt(k string) (string, error) {
	key, e := registry.OpenKey(registry.LOCAL_MACHINE, journalPath, registry.QUERY_VALUE)
	if isAbsent(e) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	defer key.Close()
	v, t, e := key.GetStringValue(k)
	if isAbsent(e) {
		return "", nil
	}
	if e != nil || t != registry.SZ || !validID(k, v) {
		return "", errors.New("machine recovery record cannot be validated")
	}
	return v, nil
}
func MachineReceipt(k string) (string, error) { return (machine{}).receipt(k) }
func (b machine) save(k, id string) error {
	if !Elevated || k != HPET && k != HyperV || id != "" && !validID(k, id) {
		return errors.New("invalid machine record")
	}
	key, _, e := registry.CreateKey(registry.LOCAL_MACHINE, journalPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if e != nil {
		return e
	}
	defer key.Close()
	if id == "" {
		e = key.DeleteValue(k)
	} else {
		e = key.SetStringValue(k, id)
	}
	if e != nil {
		return e
	}
	if r, _, _ := windows.NewLazySystemDLL("advapi32.dll").NewProc("RegFlushKey").Call(uintptr(key)); r != 0 {
		return windows.Errno(r)
	}
	if v, e := b.receipt(k); e != nil || v != id {
		return errors.New("could not verify machine recovery data")
	}
	return nil
}
func HPETState() (MachineState, error) {
	class, err := windows.GUIDFromString("{4d36e97d-e325-11ce-bfc1-08002be10318}") // System devices
	if err != nil {
		return MachineState{}, err
	}
	set, err := windows.SetupDiGetClassDevsEx(&class, "ACPI", 0, windows.DIGCF_PRESENT, 0, "")
	if err != nil {
		return MachineState{}, err
	}
	defer set.Close()
	current := MachineState{State: "Not detected"}
	for j := 0; ; j++ {
		d, e := set.EnumDeviceInfo(j)
		if errors.Is(e, windows.ERROR_NO_MORE_ITEMS) {
			break
		}
		if e != nil {
			return MachineState{}, e
		}
		id, e := set.DeviceInstanceID(d)
		if e != nil {
			return MachineState{}, e
		}
		if !hpetID(id) {
			continue
		}
		if current.ID != "" {
			return MachineState{}, errors.New("more than one HPET instance")
		}
		var flags, code uint32
		if e = windows.CM_Get_DevNode_Status(&flags, &code, d.DevInst, 0); e != nil {
			return MachineState{}, e
		}
		current.ID = id
		switch {
		case code == 22:
			current.State = "Off"
		case code != 0:
			current.State = fmt.Sprintf("Problem %d", code)
		case flags&windows.DN_STARTED == 0:
			current.State = "Not started"
		case flags&windows.DN_DISABLEABLE == 0:
			current.State = "On • protected"
		default:
			current.State = "On"
		}
	}
	return current, nil
}

// Only fixed Windows executables, in System32, run from this path. No shell,
// profile, per-user module search paths or user-controlled script arguments.
func machineCmd(file string, args ...string) (string, int, error) {
	if !Elevated {
		return "", -1, errors.New("administrator access required")
	}
	sys, e := windows.GetSystemDirectory()
	if e != nil {
		return "", -1, e
	}
	root, e := windows.GetWindowsDirectory()
	if e != nil {
		return "", -1, e
	}
	ps := filepath.Join(sys, `WindowsPowerShell\v1.0`)
	c := exec.Command(filepath.Join(sys, file), args...)
	c.Dir = sys
	c.Env = []string{"SystemRoot=" + root, "WINDIR=" + root, "PATH=" + sys + ";" + root + ";" + ps, "PSModulePath=" + filepath.Join(ps, "Modules"), "TEMP=" + filepath.Join(root, "Temp"), "TMP=" + filepath.Join(root, "Temp"), "SystemDrive=" + filepath.VolumeName(root), "PROCESSOR_ARCHITECTURE=AMD64", "ComSpec=" + filepath.Join(sys, "cmd.exe")}
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, e := c.Output()
	if c.ProcessState == nil {
		return "", -1, e
	}
	return string(out), c.ProcessState.ExitCode(), e
}
func (machine) read(k string) (MachineState, error) {
	if k == HPET {
		return HPETState()
	}
	if k != HyperV {
		return MachineState{}, errors.New("invalid feature")
	}
	out, _, e := machineCmd("dism.exe", "/Online", "/English", "/Get-FeatureInfo", "/FeatureName:"+hvFeature)
	if e != nil {
		return MachineState{}, errors.New("Hyper-V feature is missing or unavailable on this Windows edition")
	}
	return MachineState{hvFeature, featureState(out)}, nil
}
func (machine) guard(k string) error {
	if k == HPET {
		return nil
	}
	if k != HyperV {
		return errors.New("invalid feature")
	}
	// Deny on missing data, configured or running VBS, managed policy,
	// active virtual machines and pending servicing. Never disable protections.
	for _, p := range []string{`SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending`, `SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired`, `SOFTWARE\Policies\Microsoft\Windows\DeviceGuard`} {
		if has(registry.LOCAL_MACHINE, p, "") {
			return errors.New("pending restart, managed policy or unreadable protection settings. Hyper-V was left alone")
		}
	}
	const check = `$ErrorActionPreference='Stop'
 $dg=@(Get-WmiObject -Namespace root\Microsoft\Windows\DeviceGuard -Class Win32_DeviceGuard)
 if($dg.Count -ne 1 -or $null -eq $dg[0].VirtualizationBasedSecurityStatus -or $dg[0].VirtualizationBasedSecurityStatus -ne 0){exit 2}
 if($null -eq $dg[0].SecurityServicesConfigured -or $null -eq $dg[0].SecurityServicesRunning){exit 3}
 if(@($dg[0].SecurityServicesConfigured + $dg[0].SecurityServicesRunning | Where-Object {$_ -ne 0}).Count){exit 4}
 if(@(Get-Process | Where-Object {$_.ProcessName -match '^(vmwp|vmmem.*|wsl.*|Docker Desktop|WindowsSandbox.*)$'}).Count){exit 5}
 $cs=Get-WmiObject Win32_ComputerSystem
 if($null -eq $cs.PartOfDomain -or $cs.PartOfDomain -or $cs.Model -match 'Virtual Machine|VMware|VirtualBox|KVM|QEMU'){exit 6}
 'NVME-ELIGIBLE'`
	out, _, e := machineCmd(`WindowsPowerShell\v1.0\powershell.exe`, "-NoProfile", "-NonInteractive", "-Command", check)
	if e != nil || strings.TrimSpace(out) != "NVME-ELIGIBLE" {
		return errors.New("Hyper-V preserved. Virtualization security, active VMs, a managed system or incomplete checks prevent this experiment")
	}
	return nil
}
func (machine) change(k, id string, restore bool) (bool, error) {
	if !validID(k, id) {
		return false, errors.New("invalid device or feature")
	}
	var exit int
	var err error
	if k == HPET {
		verb := "/disable-device"
		if restore {
			verb = "/enable-device"
		}
		_, exit, err = machineCmd("pnputil.exe", verb, id)
	} else {
		verb := "/Disable-Feature"
		if restore {
			verb = "/Enable-Feature"
		}
		_, exit, err = machineCmd("dism.exe", "/Online", "/English", verb, "/FeatureName:"+hvFeature, "/NoRestart")
	}
	if exit == 3010 {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("Windows could not complete the request (code %d). Check the state before retrying", exit)
	}
	return false, nil
}

func ReviewMachine(arg string, confirm func(string) bool) string {
	if !Elevated || Build < 19045 || !IsMachineAction(arg) {
		return "This experiment requires administrator approval and supported Windows."
	}
	mutex, e := windows.CreateMutex(nil, false, ptr(`Global\NVME_MachineExperiment_v1`))
	if e != nil {
		return "Another system review is open or blocked."
	}
	defer windows.CloseHandle(mutex)
	if isSystemAction(arg) {
		return handleSystem(arg, confirm)
	}
	if IsDefenseAction(arg) || IsGameAction(arg) {
		var msg string
		var err error
		if IsDefenseAction(arg) {
			msg, err = reviewDefense(arg, confirm, psAdmin)
		} else {
			msg, err = reviewGame(arg, confirm, psAdmin, qosRegistry{})
		}
		if err != nil {
			return err.Error()
		}
		return msg
	}
	if arg == "--restore-point" {
		return createCheckpoint(confirm)
	}
	msg, e := experiment(machine{}, arg, confirm)
	if e != nil {
		return e.Error()
	}
	return msg
}
func LaunchMachine(arg string) error {
	if !IsMachineAction(arg) || Elevated {
		return errors.New("invalid review request")
	}
	self, e := os.Executable()
	if e != nil {
		return e
	}
	dir, e := windows.GetSystemDirectory()
	if e != nil {
		return e
	}
	// Keep a process handle so the normal window can rescan after UAC and review.
	var s struct {
		Size, Mask                   uint32
		HWND                         windows.HWND
		Verb, File, Params, Dir      *uint16
		Show                         int32
		Instance, IDList, Class, Key uintptr
		Hotkey                       uint32
		Icon                         uintptr
		Process                      windows.Handle
	}
	s.Size = uint32(unsafe.Sizeof(s))
	s.Mask = 0x40 | 0x100 | 0x400
	s.Verb = ptr("runas")
	s.File = ptr(self)
	s.Params = ptr(arg)
	s.Dir = ptr(dir)
	s.Show = windows.SW_SHOWNORMAL
	proc := windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
	r, _, e := proc.Call(uintptr(unsafe.Pointer(&s)))
	runtime.KeepAlive(&s)
	if r == 0 {
		if errors.Is(e, windows.ERROR_CANCELLED) {
			return errors.New("review canceled. No change made")
		}
		return e
	}
	if s.Process == 0 {
		return errors.New("no review process handle. Rescan after closing the review")
	}
	defer windows.CloseHandle(s.Process)
	_, e = windows.WaitForSingleObject(s.Process, windows.INFINITE)
	return e
}

func IsMachineAction(arg string) bool {
	return arg == "--restore-point" || IsExperiment(arg) || IsDefenseAction(arg) || IsGameAction(arg) || isSystemAction(arg)
}

func createCheckpoint(confirm func(string) bool) string {
	if !confirm("Create a Windows restore point now?\n\nThis can use disk space and take several minutes. Windows may decline if system protection is off or a checkpoint was created recently. NVME leaves those limits unchanged.") {
		return "Restore point cancelled."
	}
	// A rate-limited request can finish without creating a point. Require
	// a match on a fresh identifier before telling the user it succeeded.
	const script = `$ErrorActionPreference='Stop'
 $label='NVME '+[Guid]::NewGuid().ToString('N')
 Checkpoint-Computer -Description $label -RestorePointType MODIFY_SETTINGS -WarningAction SilentlyContinue
 foreach($entry in (Get-ComputerRestorePoint)){
  if($entry.Description -eq $label){[Console]::Write('NVME_OK');exit 0}
 }
 exit 2`
	out, code, err := machineCmd(`WindowsPowerShell\v1.0\powershell.exe`, "-NoProfile", "-NonInteractive", "-Command", script)
	if err != nil || code != 0 || strings.TrimSpace(out) != "NVME_OK" {
		return "Windows did not verify a new checkpoint. System protection may be unavailable or a recent restore point may block creation. NVME recovery history is unchanged."
	}
	return "Windows created and verified a new NVME restore point."
}
