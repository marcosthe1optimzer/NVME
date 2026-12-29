package platform

import (
	"errors"
	"strconv"
)

// These control scheduled work, not whether files are scanned. Names and
// boolean values are derived here, never from a user-supplied field or script.
type ScanOption struct{ ID, Field, Title, Info, Risk string }

func ScanOptions() []ScanOption {
	return []ScanOption{
		{"priority", "EnableLowCpuPriority", "Low CPU priority for scheduled scans", "Run scheduled scans at a lower CPU priority so foreground apps get priority when the CPU is busy.", "Scans may finish later. This does not set a CPU usage cap."},
		{"throttle", "ThrottleForScheduledScanOnly", "Limit CPU throttling to scheduled scans", "On applies the Defender CPU throttle only to scheduled scans. Off also applies it to manually started scans.", "Manual scans can use more CPU with this on. Windows controls the actual limit."},
		{"fresh", "CheckForSignaturesBeforeRunningScan", "Check updates before scans", "Request an extra intelligence update check before scheduled scans. Regular updates continue either way.", "Turning this off can start a scan with older definitions."},
	}
}
func (d DefenderSnapshot) ScanValue(o ScanOption) string {
	if yes, ok := d.Prefs[o.Field].(bool); ok {
		if yes {
			return "On"
		}
		return "Off"
	}
	return "Unknown"
}
func scanOption(arg string) (ScanOption, bool, bool) {
	for _, o := range ScanOptions() {
		switch arg {
		case "--scan-" + o.ID + "-on":
			return o, true, true
		case "--scan-" + o.ID + "-off":
			return o, false, true
		}
	}
	return ScanOption{}, false, false
}
func reviewScan(o ScanOption, on bool, confirm func(string) bool, run psRunner) (string, error) {
	check := func(want bool) bool {
		raw, err := run(defenderQuery())
		if err != nil {
			return false
		}
		d := decodeDefender([]byte(raw))
		v, ok := d.Prefs[o.Field].(bool)
		return ok && d.Active() && v == want
	}
	if !check(!on) {
		return "", errors.New("Defender mode or the saved preference could not be confirmed. No change made.")
	}
	action := "off"
	if on {
		action = "on"
	}
	if !confirm("Turn " + action + " “" + o.Title + "” for all users?\n\n" + o.Info + "\n\n" + o.Risk + "\n\nThis setting persists. You can switch it back here.") {
		return "Canceled.", nil
	}
	if !check(!on) {
		return "", errors.New("The preference changed during review. Nothing was written.")
	}
	if _, err := run(psPrelude + "Set-MpPreference -" + o.Field + " $" + strconv.FormatBool(on)); err != nil {
		return "", errors.New("Defender declined the setting. Organization policy may control it.")
	}
	if !check(on) {
		return "", errors.New("Windows did not confirm this change. Check the refreshed preference.")
	}
	return o.Title + " verified " + action + ".", nil
}
