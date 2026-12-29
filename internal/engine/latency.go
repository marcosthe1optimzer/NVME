package engine

import (
	"fmt"
	"strconv"
)

// Only highlight an identified interval with an explicit, slower baseline.
// A change to power use, scheduler policy or FPS is never timing evidence.
func Delay(i Item, s State) (bool, string) {
	if !i.Auto() {
		return false, "Unsupported action. No verified delay reduction."
	}
	if s.Reason != "" {
		return false, "Unavailable on this configuration. No delay claim."
	}
	old, err := strconv.Atoi(s.Value)
	switch i.ID {
	case "hover":
		if err == nil && old > 0 && old <= 60000 {
			return true, fmt.Sprintf("Mouse hover • %d to 0 ms requested in apps using the system interval. No change to click latency.", old)
		}
		return false, "Hover events only. No confirmed decrease from the current interval."
	case "instant", "menus":
		target, _ := strconv.Atoi(i.Target)
		if err == nil && old > target && old <= 60000 {
			return true, fmt.Sprintf("Classic submenu hover • %d to %d ms. Desktop menus only.", old, target)
		}
		return false, "Classic menus only. No confirmed decrease from the current delay."
	case "delay":
		if err == nil && old > 0 && old <= 3 {
			return true, "Shorter pause before a held key repeats. First keypress is unchanged."
		}
		return false, "Held-key repeat only. No confirmed decrease from the current delay."
	case "rate":
		if err == nil && old >= 0 && old < 31 {
			return true, "Shorter interval between repeated characters. First keypress is unchanged."
		}
		return false, "Repeated characters only. No confirmed decrease from the current interval."
	case "window":
		if s.Value == "0" {
			return true, "Can reduce frame latency when a compatible DX10/11 windowed game switches to flip presentation."
		}
		return false, "Only compatible DX10/11 windowed games can benefit. No confirmed switch from the legacy mode."
	}
	return false, "No verified delay reduction for this change."
}

func Alternative(id string) string {
	switch id {
	case "show-hidden":
		return "hidden"
	case "hidden":
		return "show-hidden"
	case "fullpath":
		return "show-path"
	case "show-path":
		return "fullpath"
	case "seconds":
		return "clock-detail"
	case "clock-detail":
		return "seconds"
	case "taskbar-center":
		return "align"
	case "align":
		return "taskbar-center"
	case "menus":
		return "instant"
	case "instant":
		return "menus"
	case "park-auto":
		return "park"
	case "park":
		return "park-auto"
	case "boost":
		return "aggressive"
	case "aggressive":
		return "boost"
	}
	return ""
}
