package platform

import (
	"errors"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"path/filepath"
	"strings"
)

// The --security-status invocation shows one read-only report. It never opens a profile,
// the interactive user's journal, a script host, or any settings writer.
func AdminCheck() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	return launchReport(self, dir, windows.ShellExecute)
}
func launchReport(self, dir string, launch func(windows.Handle, *uint16, *uint16, *uint16, *uint16, int32) error) error {
	if !filepath.IsAbs(self) || !filepath.IsAbs(dir) {
		return errors.New("Unable to verify application location")
	}
	err := launch(0, ptr("runas"), ptr(self), ptr("--security-status"), ptr(dir), windows.SW_SHOWNORMAL)
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return errors.New("Administrator check canceled. No settings changed.")
	}
	return err
}

func SecurityStatus() string {
	rows := []string{"NVME    /    Read-only system check", ""}
	if !Elevated {
		return "Administrator privileges were unavailable. No changes made."
	}
	for _, v := range []struct{ label, path, name string }{
		{"UAC", `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System`, "EnableLUA"},
		{"Secure Boot", `SYSTEM\CurrentControlSet\Control\SecureBoot\State`, "UEFISecureBootEnabled"},
		{"Memory integrity policy", `SYSTEM\CurrentControlSet\Control\DeviceGuard\Scenarios\HypervisorEnforcedCodeIntegrity`, "Enabled"},
	} {
		s := "Unknown"
		switch ReadReg(registry.LOCAL_MACHINE, v.path, v.name) {
		case "0":
			s = "Off"
		case "1":
			s = "On"
		}
		rows = append(rows, v.label+"    •    "+s)
	}
	return strings.Join(rows, "\n") + "\n\nThese are configured values. Verify runtime protection in Windows Security.\nOpen NVME normally for the full app."
}
