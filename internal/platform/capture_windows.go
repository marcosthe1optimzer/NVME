package platform

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// The optional external console must be installed in a protected folder by
// the PC owner. No executable can be selected through a profile or CSV.
func Capture(dir, game string) (string, error) {
	if Elevated {
		return "", errors.New("capture requires a standard user session")
	}
	pf, e := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if e != nil {
		return "", e
	}
	file := filepath.Join(pf, "PresentMon", "PresentMon.exe")
	if _, e = os.Stat(file); e != nil {
		return "", fmt.Errorf("Optional PresentMon console not found at %s. Use Import PresentMon CSV to analyze an existing capture.", file)
	}
	live, e := Running([]string{game})
	if e != nil || !live {
		return "", errors.New("open the selected game before capture")
	}
	dest := filepath.Join(dir, "capture-"+time.Now().Format("20060102-150405")+".csv")
	cmd := exec.Command(file, "--process_name", game, "--output_file", dest, "--session_name", fmt.Sprintf("NVME_%d", os.Getpid()), "--delay", "10", "--timed", "60", "--terminate_after_timed")
	cmd.Dir = filepath.Dir(file)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if e = cmd.Run(); e != nil {
		return "", fmt.Errorf("PresentMon could not capture. Check ETW permission and console compatibility. %w", e)
	}
	return dest, nil
}
