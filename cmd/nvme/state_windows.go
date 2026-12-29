package main

import (
	"context"
	"fmt"
	"nvme/internal/engine"
	"nvme/internal/platform"
	"nvme/internal/profiles"
	"path/filepath"
	"strings"
	"time"
)

var page = "Home"
var query, detail, session, role, dir, status, lastScan string
var profile = "Custom Profile"
var filter = "All"
var selected = map[string]bool{}
var editing, busy, scanning, stale bool
var snap platform.Snapshot
var database *engine.DB
var cancelScan context.CancelFunc
var data = map[string][]string{}
var results []string

// These two editable fields are drafts, distinct from transient list filters.
var gameProcess, runNotes string

func goPage(s string) {
	if s == "Timers" && page != "Timers" {
		refreshTimer()
	}
	if s != "Timers" && timerCancel != nil {
		timerCancel()
	}
	switch page {
	case "Games":
		gameProcess = query
	case "Benchmarks":
		runNotes = query
	}
	trail.clear()
	page = s
	switch page {
	case "Games":
		query = gameProcess
	case "Benchmarks":
		query = runNotes
	default:
		query = ""
	}
	filter = "All"

	detail = ""
	focus, cur, opener = -1, "", ""
	scroll = 0
	editing = false
}
func initState() {
	role = "Standard user"
	if platform.Elevated {
		role = "Admin • read only"
	}
	var e error
	dir, e = platform.UserDir()
	if e != nil {
		notice(e.Error())
		return
	}

	database = engine.Load(filepath.Join(dir, "history.json"), platform.Native{})
	database.Notify = func(s string) { post(func() { status = s }) }
}
func scan() {
	if database == nil {
		status = "No access to local user storage"
		return
	}
	if scanning || busy || timerCancel != nil {
		return
	}
	if session != "" {
		notice("End the active session before rescanning.")
		return
	}
	data = map[string][]string{}
	setDrivers(nil)
	defender = platform.DefenderSnapshot{}
	gameRules = nil
	systemStates = nil
	driveLetters = nil
	vendors = map[string]bool{}
	changedGPU = ""
	if !measuring {
		localPing = ""
		remotePing = ""
	}
	scanning = true
	stale = false
	status = "Checking system settings…"
	ctx, cancel := context.WithCancel(context.Background())
	cancelScan = cancel
	go func() {
		fresh := platform.Scan(database)
		post(func() {
			acceptSnapshot(fresh)
			status = "Reading hardware and driver status…"
		})
		inventory(ctx)
		post(func() {
			scanning = false
			lastScan = time.Now().Format("15:04:05")
			status = "Checked at " + lastScan + "    •    " + snap.AC
			if ctx.Err() != nil {
				status = "Scan canceled • partial results"
				stale = true
			}
			if platform.Elevated {
				status = "Administrator session • reopen normally to make changes"
			}
		})
	}()
}
func transaction(fn func() error, done func(error)) {
	if busy || scanning || importing || database == nil {
		notice("Finish the current operation first.")
		return
	}
	busy = true
	status = "Verifying the current state…"
	go func() {
		e := fn()
		fresh := platform.Scan(database)
		post(func() {
			snap = fresh
			busy = false
			selected = map[string]bool{}
			status = "Readback verified • open Recovery for details"
			if e != nil {
				status = e.Error()
			}
			done(e)
			if e != nil {
				notice(e.Error())
			}
		})
	}()
}
func ids() []string {
	var r []string
	for _, i := range engine.Catalog {
		if selected[i.ID] {
			r = append(r, i.ID)
		}
	}
	return r
}
func canPick(i engine.Item) bool {
	s := snap.States[i.ID]
	if engine.Alternative(i.ID) != "" && snap.History.Owned(engine.Alternative(i.ID)) {
		return false
	}
	if busy || stale || liveDefault(i) || !i.Auto() || s.Value == "" || s.Reason != "" || s.Value == engine.Target(i, snap.Scheme) || snap.History.Owned(i.ID) {
		return false
	}
	if i.ID == "plan" || i.Kind == "AC" {
		return snap.States["create"].Reason == ""
	}
	return true
}
func stateLabel(i engine.Item) string {
	s := snap.States[i.ID]
	if engine.Alternative(i.ID) != "" && snap.History.Owned(engine.Alternative(i.ID)) {
		return "Restore other choice"
	}
	if stale {
		return "Rescan needed"
	}
	if s.Reason == "" && (i.Kind == "AC" || i.ID == "plan") && snap.States["create"].Reason != "" {
		return "Check power plan"
	}
	if legacyHover(i) {
		return "Earlier target"
	}
	if snap.History.Owned(i.ID) && s.Value != "" && s.Reason == "" {
		if s.Value != engine.Target(i, snap.Scheme) {
			return "Changed outside"
		}
		if sessionDiffers(i) {
			return "Saved • pending"
		}
		return "NVME applied"
	}
	if s.Reason != "" || s.Value == "" {
		switch {
		case strings.Contains(s.Reason, "policy"):
			return "Policy restricted"
		case strings.Contains(s.Reason, "access restricted"):
			return "Access restricted"
		case strings.Contains(s.Reason, "build"):
			return "Other Windows version"
		case strings.Contains(s.Reason, "AC power"):
			return "Connect AC"
		case strings.Contains(s.Reason, "incompatible"):
			return "Type mismatch"
		case strings.Contains(s.Reason, "power plan API"):
			return "No plan API"
		case s.Reason == "" && scanning:
			return "Checking…"
		default:
			return "Check details"
		}
	}
	if liveDefault(i) {
		return "Live default"
	}
	if s.Value == engine.Target(i, snap.Scheme) {
		if sessionDiffers(i) {
			return "Saved • pending"
		}
		return "Already set"
	}
	return "Ready"
}
func undoLabel(i engine.Item, v string) string {
	if i.ID == "create" {
		return "Undo removes this copy after restoring its settings."
	}
	if v == engine.Missing {
		return "Undo removes only the new value and restores the Windows default."
	}
	return "Undo restores " + v + " after a conflict check."
}
func pick(id string) {
	if selected[id] {
		delete(selected, id)
		if id == "create" {
			for k := range selected {
				if k == "plan" || engine.Lookup(k).Kind == "AC" {
					delete(selected, k)
				}
			}
		}
		return
	}
	i := engine.Lookup(id)
	if !canPick(i) {
		return
	}
	if (i.Kind == "AC" || id == "plan") && snap.States["create"].Value == engine.Missing {
		selected["create"] = true
	}
	delete(selected, engine.Alternative(id))
	selected[id] = true
}
func stage(name string, list []string) {
	if busy {
		return
	}
	profile = name
	results = nil
	selected = map[string]bool{}
	for _, id := range list {
		i := engine.Lookup(id)
		if id == "boost" && snap.States["boost"].Value == "2" && name != "Custom Profile" {
			results = append(results, i.Title+"   •   keeping existing aggressive mode")
			continue
		}
		if canPick(i) {
			if !selected[id] {
				pick(id)
			}
		} else {
			results = append(results, i.Title+"   •   "+stateLabel(i)+"   "+snap.States[id].Reason)
		}
	}
	goPage("Review")
}
func preset(n int) {
	p := profiles.Presets[n]
	stage(p.Name, p.IDs)
	if n == 5 {
		goPage("Optimize")
	}
}
func apply() {
	if stale || busy || scanning || session != "" {
		notice("End the session and complete a fresh scan before applying.")
		return
	}
	b, e := engine.Preview(profile, ids(), snap.Scheme, snap.States)
	if e != nil {
		notice(e.Error())
		return
	}
	if !confirm(fmt.Sprintf("Apply %d reviewed changes?\n\nNVME will save original values before writing. User preferences may require signing out. Check component temperatures and fan noise when testing power changes.", len(b.Changes))) {
		return
	}
	transaction(func() error { return database.Apply(b) }, func(e error) { goPage("Recovery") })
}
func undo(n int, id string) {
	if session != "" {
		notice("End your game session first.")
		return
	}
	if n < 0 && n != -2 {
		notice("No active changes to undo.")
		return
	}
	s := "Restore this batch?"
	if n == -2 {
		s = "Restore all active NVME batches, newest first?"
	} else if id != "" {
		s = "Restore " + engine.Lookup(id).Title + "?"
	}
	if !confirm(s + "\n\nChanges made by other tools will be left for review. Removing an NVME plan also removes any customizations you made to that copy. User preferences may require signing out.") {
		return
	}
	transaction(func() error {
		if n == -2 {
			return database.UndoAll()
		}
		return database.Undo(n, id)
	}, func(e error) { goPage("Recovery") })
}
func value(k string) string {
	if len(data[k]) > 0 {
		return data[k][0]
	}
	if scanning {
		return "Reading…"
	}
	return "Unavailable"
}
func matches(s string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(strings.TrimSpace(query)))
}

// Keep independent selections. Never silently apply a queued change to a
// different starting value after another app edits Windows preferences.
func acceptSnapshot(next platform.Snapshot) {
	if next.Active != snap.Active || next.States["create"] != snap.States["create"] {
		for id := range selected {
			if i := engine.Lookup(id); i.Kind == "AC" || i.Kind == "Create" || i.Kind == "Plan" {
				delete(selected, id)
			}
		}
	}
	for id := range selected {
		if next.States[id] != snap.States[id] || next.Live[id] != snap.Live[id] {
			delete(selected, id)
		}
	}
	snap = next
}

var away bool

func queueCheck(h H) {
	if !busy && !scanning && !importing && !looking && session == "" && timerCancel == nil {
		u("SetTimer", h, 2, 420, 0)
	}
}

// Re-read only the applicable settings after an app switch. Avoid polling
// during gameplay, capture, pending writes, or timer measurements.
func checkOnReturn() {
	if database == nil || busy || scanning || importing || looking || session != "" || timerCancel != nil || measuring || stale {
		return
	}
	switch page {
	case "Security", "Diagnostics", "Network", "Extreme":
		scan()
		return
	case "Optimize", "Conveniences", "Power", "Home", "Review", "Recovery", "Cleanup":
	default:
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	scanning = true
	cancelScan = cancel
	status = "Refreshing settings…"
	go func() {
		fresh := platform.Scan(database)
		machine := platform.ReadSystemChoices()
		post(func() {
			defer cancel()
			scanning = false
			if ctx.Err() != nil {
				status = "Settings refresh canceled"
				return
			}
			before := len(selected)
			acceptSnapshot(fresh)
			systemStates = machine
			status = "Settings checked at " + time.Now().Format("15:04:05") + "    •    " + snap.AC
			if before > len(selected) {
				status = "Values changed outside NVME. Review the remaining selection."
			}
		})
	}()
}
