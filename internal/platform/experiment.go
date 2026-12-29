package platform

import (
	"errors"
	"fmt"
	"strings"
)

const HPET = "HPET"
const HyperV = "Hyper-V"
const hvFeature = "Microsoft-Hyper-V-Hypervisor"

type MachineState struct {
	ID, State string
}

func experimentRequest(arg string) (string, bool) {
	switch arg {
	case "--hpet-off":
		return HPET, false
	case "--hpet-restore":
		return HPET, true
	case "--hyperv-off":
		return HyperV, false
	case "--hyperv-restore":
		return HyperV, true
	}
	return "", false
}
func IsExperiment(arg string) bool { k, _ := experimentRequest(arg); return k != "" }

func hpetID(id string) bool {
	parts := strings.Split(strings.ToUpper(id), "\\")
	if len(parts) != 3 || parts[0] != "ACPI" || parts[1] != "PNP0103" || parts[2] == "" {
		return false
	}
	for _, ch := range parts[2] {
		if !(ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '&' || ch == '_' || ch == '-') {
			return false
		}
	}
	return true
}
func featureState(s string) string {
	found := ""
	for _, line := range strings.Split(s, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(k) == "State" {
			if found != "" {
				return "Unknown"
			}
			switch strings.TrimSpace(v) {
			case "Enabled":
				found = "On"
			case "Disabled":
				found = "Off"
			case "Enable Pending", "Disable Pending":
				found = "Restart required"
			default:
				return "Unknown"
			}
		}
	}
	if found == "" {
		return "Unknown"
	}
	return found
}
func validID(k, id string) bool { return k == HPET && hpetID(id) || k == HyperV && id == hvFeature }

type machineBackend interface {
	read(string) (MachineState, error)
	receipt(string) (string, error)
	save(string, string) error
	guard(string) error
	change(string, string, bool) (bool, error)
}

// This is a separate machine-wide transaction. No paths, registry values or
// device IDs can be provided by a profile or by the unelevated process.
func experiment(b machineBackend, arg string, confirm func(string) bool) (string, error) {
	k, restore := experimentRequest(arg)
	if k == "" {
		return "", errors.New("unrecognized experiment")
	}
	current, e := b.read(k)
	if e != nil {
		return "", e
	}
	if !validID(k, current.ID) || current.State != "On" && current.State != "Off" {
		return "", fmt.Errorf("%s state is %s. Restart if needed, then check again", k, current.State)
	}
	receipt, e := b.receipt(k)
	if e != nil {
		return "", e
	}
	if restore && receipt != current.ID {
		return "", errors.New("no matching original state saved by NVME")
	}
	if !restore && (current.State != "On" || receipt != "") {
		return "", errors.New("already off or a recovery record exists. Review Extreme first")
	}
	if !restore {
		if e = b.guard(k); e != nil {
			return "", e
		}
	}
	prompt := "Turn off the HPET device for all users?\n\nTiming, audio or stability can regress. Windows may refuse this request. No boot timer is changed."
	if k == HyperV {
		prompt = "Turn off the optional Hyper-V hypervisor feature for all users?\n\nVirtual machines, Docker, Sandbox and WSL 2 can stop working. Save your work. Windows may need a restart. No change to boot or security policies."
	}
	if restore {
		prompt = "Restore " + k + " to its original On state for all users? A restart may be needed."
	}
	if restore && current.State == "On" {
		prompt = k + " already reports On. If you have already restarted, clear this recovery record? No system setting will change."
	}
	if !confirm(prompt + "\n\n" + current.ID + "\n\nNo FPS or input latency gain is guaranteed.") {
		return "Canceled. Nothing changed.", nil
	}
	check, e := b.read(k)
	if e != nil || check != current {
		return "", errors.New("state changed during review. Rescan first")
	}
	if saved, e := b.receipt(k); e != nil || saved != receipt {
		return "", errors.New("recovery state changed during review")
	}
	if restore && current.State == "On" {
		return "Original state confirmed.", b.save(k, "")
	}
	if !restore {
		if e = b.guard(k); e != nil {
			return "", e
		}
		if e = b.save(k, current.ID); e != nil {
			return "", e
		}
	}
	reboot, actionErr := b.change(k, current.ID, restore)
	after, readErr := b.read(k)
	if reboot || readErr == nil && after.State == "Restart required" {
		return "Restart required. Check the state in Extreme after restarting. The recovery record is retained.", nil
	}
	if readErr != nil || after.ID != current.ID {
		return "", errors.New("could not verify the device or feature. Recovery record retained. Check Windows and rescan")
	}
	if actionErr != nil || after.State == current.State {
		if !restore && after.State == "On" && actionErr != nil {
			if err := b.save(k, ""); err != nil {
				return "", err
			}
		}
		if actionErr != nil {
			return "", actionErr
		}
		return "", errors.New("Windows has not confirmed the requested change. Check after restarting")
	}
	if restore && after.State == "On" {
		return k + " restored and verified.", b.save(k, "")
	}
	if !restore && after.State == "Off" {
		return k + " now reports Off. Use Extreme to restore it after testing.", nil
	}
	return "", errors.New("unconfirmed result. Recovery record retained")
}
