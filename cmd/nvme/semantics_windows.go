package main

import (
	"fmt"
	"nvme/internal/engine"
	"nvme/internal/platform"
	"path/filepath"
)

// Read-only control metadata for a later accessibility provider. Nothing here
// can focus or invoke a control, and it is not screen reader support by itself.
type semantic struct {
	id                      string
	role, name, description string
	enabled, selected       bool
}

var semantics []semantic

func controlID(key string) string { return page + "\x00" + scope + "\x00" + key }

// describe uses the same key as the matching hit so the two can be joined.
// Disabled controls get metadata only, never a hit.
func describe(key, role, name, description string, enabled, isSelected bool) {
	semantics = append(semantics, semantic{controlID(key), role, name, description, enabled, isSelected})
}

func valueText(i engine.Item) string {
	s := snap.States[i.ID]
	var current string
	if stale || i.Kind == "Plan" || i.Kind == "Create" || i.Kind == "AC" {
		current = reading(i)
	} else {
		label := func(v, none string) string {
			switch v {
			case "":
				return none
			case engine.Missing:
				return "unset"
			}
			return i.Label(v)
		}
		current = "Live value  " + label(snap.Live[i.ID], "not reported") + ". Saved value  " + label(s.Value, "unknown")
	}
	if !stale && s.Reason != "" {
		current += ". Unavailable. " + s.Reason
	}
	queued := "nothing"
	if selected[i.ID] {
		queued = targetText(i)
	}
	return current + ". Queued  " + queued + "."
}

// Use the same availability decision for the drawn button and the metadata.
func describeTweak(i engine.Item) (undo, pickable bool) {
	values := valueText(i)
	describe("card", "button", i.Title, "Opens details. "+i.Info+" "+values, true, false)
	if legacyHover(i) {
		return true, false
	}
	pickable = canPick(i)
	name := "Queue " + i.Title + " at " + targetText(i)
	if selected[i.ID] {
		name = "Remove " + i.Title + " from review"
	}
	if !pickable {
		why := stateLabel(i)
		if busy {
			why = "Operation in progress"
		}
		values += " " + why
	}
	describe("queue", "button", name, values, pickable, selected[i.ID])
	return false, pickable
}

func describeQueueToggle(i engine.Item) {
	name := "Queue " + i.Title + " for review"
	if selected[i.ID] {
		name = "Remove " + i.Title + " from review"
	}
	describe("toggle", "toggle", name, valueText(i), true, selected[i.ID])
}

// The visible title falls back to a hardware ID, so the name never uses it.
// An unnamed record is told apart by its INF file name, never a path.
func describeDriver(d platform.Driver, title, summary string, count int) {
	name := d.Name
	if name == "" {
		name = "Unnamed device"
		if d.INF != "" {
			name += " " + filepath.Base(d.INF)
		}
	}
	name += ", " + or(d.Class)
	if count > 1 {
		name += fmt.Sprintf(", %d identical records", count)
	}
	describe("row:"+title, "button", name, summary, true, false)
}

// Readings can hold addresses, paths or account names, so the value goes in
// the description and the name is only the section and position.
func describeReading(key, section, value string, index, total int) {
	name := section
	if total > 1 {
		name = fmt.Sprintf("%s, %d of %d", section, index+1, total)
	}
	describe(key, "button", name, value, true, false)
}
