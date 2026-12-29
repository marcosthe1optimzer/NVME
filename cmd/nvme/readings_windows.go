package main

import (
	"nvme/internal/engine"
	"strings"
)

func legacyHover(i engine.Item) bool {
	if i.ID != "hover" || snap.States[i.ID].Value != "200" || snap.States[i.ID].Reason != "" {
		return false
	}
	for _, b := range snap.History.Batches {
		for _, c := range b.Changes {
			if !c.Restored && c.ID == i.ID && c.After == "200" {
				return true
			}
		}
	}
	return false
}
func sessionDiffers(i engine.Item) bool {
	v := snap.Live[i.ID]
	return v != "" && v != snap.States[i.ID].Value
}
func liveDefault(i engine.Item) bool {
	s := snap.States[i.ID]
	return !stale && s.Reason == "" && s.Value == engine.Missing && i.Target != "" && snap.Live[i.ID] == i.Target
}
func matchesTarget(i engine.Item) bool {
	if liveDefault(i) {
		return true
	}
	s := snap.States[i.ID]
	if stale || s.Reason != "" || s.Value == "" || s.Value != engine.Target(i, snap.Scheme) || sessionDiffers(i) {
		return false
	}
	return i.Kind != "AC" || snap.States["create"].Reason == ""
}
func detectedDelay(i engine.Item) (bool, string) {
	s := snap.States[i.ID]
	if stale || s.Reason != "" || s.Value == "" {
		return false, "Current state unverified. Rescan to check."
	}
	if v := snap.Live[i.ID]; v != "" {
		if s.Value == i.Target && v != i.Target {
			return false, "Saved value differs from the live session. Check again after sign-in."
		}
		s.Value = v
	}
	return engine.Delay(i, s)
}
func targetText(i engine.Item) string {
	switch i.Kind {
	case "Plan":
		return "Active"
	case "Create":
		return "Create copy"
	}
	return i.Label(i.Target)
}
func reading(i engine.Item) string {
	s := snap.States[i.ID]
	if stale {
		return "Rescan needed"
	}
	if s.Reason != "" {
		if s.Value != "" && s.Value != engine.Missing && i.Kind != "Plan" && i.Kind != "Create" && i.Kind != "AC" && strings.Contains(s.Reason, "restricted") {
			return "Saved  " + i.Label(s.Value) + "   ·   Effective value unknown"
		}
		return stateLabel(i)
	}
	if s.Value == "" {
		if scanning {
			return "Checking…"
		}
		return "Unknown"
	}
	v := i.Label(s.Value)
	if s.Value == engine.Missing {
		v = "Unset"
	}
	switch i.Kind {
	case "AC":
		if snap.States["create"].Reason != "" {
			return "Plan unverified"
		}
		if snap.States["create"].Value == engine.Missing {
			return "Source AC  " + v
		}
		return "NVME AC  " + v
	case "Plan":
		if strings.EqualFold(s.Value, snap.Scheme.ID) {
			return "Active"
		}
		return "Inactive"
	case "Create":
		if s.Value == engine.Missing {
			return "No NVME copy"
		}
		return "NVME copy"
	}
	if current := snap.Live[i.ID]; current != "" {
		now := "Live  " + i.Label(current)
		if current != s.Value && s.Value != engine.Missing {
			now += "   ·   Saved  " + v
		}
		return now
	}
	if s.Value == engine.Missing {
		return "No saved value"
	}
	return "Saved  " + v
}

// Make the two status colors explicit on monochrome palettes. A missing
// preference can have a live default, but is not a conflicting saved value.
func cardReading(i engine.Item) (string, int) {
	value := reading(i)
	s := snap.States[i.ID]
	if matchesTarget(i) {
		if contrast.active {
			value = "At target  ·  " + value
		}
		return value, green
	}
	if !stale && s.Reason == "" && s.Value != "" && s.Value != engine.Missing && sessionDiffers(i) {
		if contrast.active {
			value = "Differs  ·  " + value
		}
		return value, gold
	}
	return value, muted
}
