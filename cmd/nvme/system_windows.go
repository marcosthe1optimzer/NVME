package main

import (
	"nvme/internal/platform"
	"strings"
)

var systemStates platform.SystemSnapshot
var driveLetters []string

func matchesSystem(c platform.SystemChoice, filter string) bool {
	state := systemStates[c.ID]
	if page == "Conveniences" && c.Group != "Taskbar" {
		return false
	}
	if state.Status == "" {
		return false
	}
	switch filter {
	case "All":
	case "Available":
		if !strings.HasPrefix(state.Arg, "--system-set-") {
			return false
		}
	case "NVME":
		if !strings.HasPrefix(state.Arg, "--system-undo-") {
			return false
		}
	case "Applied":
		if state.Status != "Already set" && state.Status != "NVME applied" {
			return false
		}
	case "Games":
		if c.Group != "Gaming" {
			return false
		}
	case "Privacy":
		if !c.Privacy {
			return false
		}
	default:
		if filter != c.Group {
			return false
		}
	}
	return c.Matches(query)
}
func systemCards(filter string) {
	choices := platform.SystemChoices()
	anyShown := false
	for _, group := range []string{"Taskbar", "Privacy", "AI", "Search", "Network", "Gaming", "Storage", "Services"} {
		printed := false
		for _, c := range choices {
			if c.Group != group || !matchesSystem(c, filter) {
				continue
			}
			if !printed {
				printed = true
				anyShown = true
				title(c.Group + "   /   All users")
				if group == "Services" {
					note("Review a group or one service at a time. Running services continue until shutdown. Each change saves its original startup mode for Restore here.")
				} else {
					note("Each change requires administrator review. Use Restore on the same card to undo it.")
				}
			}
			state := systemStates[c.ID]
			caption := "Review"
			if strings.HasPrefix(state.Arg, "--system-undo-") {
				caption = "Restore"
			}
			heat := "No additional heat expected. Actual power use depends on workload."
			info := c.Detail()
			if state.Details != "" {
				info = c.Info + "\n" + state.Details
			}
			adminCard(c.Name, info, c.Risk, state.Status, caption, state.Arg, heat, "No verified game delay reduction.", c.Privacy)
		}
	}
	if !anyShown && (filter == "Services" || filter == "Network") {
		if scanning {
			note("Checking Windows services and policies…")
		} else {
			note("No matching controls for this Windows installation. Missing services and unsupported device policies are omitted.")
		}
	}
}
func diskTools() {
	title("Optimize drives")
	note("Windows selects the appropriate operation for each fixed volume, such as SSD retrim or hard disk defragmentation. Optimize one drive at a time.")
	for _, letter := range driveLetters {
		adminCard("Drive "+letter+":", "Run the built-in Windows drive optimizer for this volume.", "Can take a long time. This maintenance task has no undo.", "Fixed volume", "Optimize", "--optimize-drive-"+letter, "Disk activity can increase heat and power consumption.", "No verified game delay reduction.")
	}
	if len(driveLetters) == 0 {
		note("No fixed volumes reported yet.")
	}
	renderGrid("Storage")
	systemCards("Storage")
}
