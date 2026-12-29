package main

import (
	"fmt"
	"nvme/internal/engine"
	"nvme/internal/platform"

	"nvme/internal/profiles"
	"strings"
)

func content() {
	switch page {
	case "Home":
		home()
	case "Profiles":
		profilesPage()
	case "Extreme":
		extremePage()
	case "Timers":
		timerPage()
	case "Optimize":
		optimize()
	case "Conveniences":
		conveniencePage()
	case "Security":
		securityPage()
	case "Review":
		review()
	case "Recovery":
		recovery()
	case "Power":
		powerPage()
	default:
		other()
	}
}
func home() {
	a := B * 61 / 100
	box(X, Y, a, 176, 16, 0x26377a, 0x4055a1)
	clip(X+2, Y+3, a-4, 170)
	for dx := 0; dx < 13; dx++ {
		xx := X + a - 175 + dx*18
		line(xx, Y+175, xx+94, Y, mix(0x26377a, 0x475cb9, dx, 13), 8)
	}
	unclip()
	label(X+23, Y+17, a-45, 25, 13, 700, 0xaedbff, "GAME PROFILE")
	label(X+22, Y+43, a-37, 38, 26, 700, white, "Optimize for Fortnite")
	label(X+23, Y+83, a-34, 22, 14, 400, 0xdce5ff, "Keep your resolution, window mode and frame cap.")
	button(X+22, Y+118, 155, 39, "Review settings", true, func() { goPage("Games") })
	x := X + a + 15
	w := B - a - 15
	box(x, Y, w, 176, 16, card, edge)
	icon("Power", x+20, Y+19, blue)
	label(x+50, Y+14, w-59, 31, 15, 600, light, "Active power plan")
	label(x+20, Y+52, w-32, 28, 20, 700, white, snap.Plan)
	label(x+20, Y+82, w-31, 24, 14, 400, muted, snap.AC)
	button(x+19, Y+118, min(157, w-32), 38, "Compare plans", false, func() { goPage("Power") })
	Y += 198
	title("Your system")
	w = (B - 24) / 3
	for n, t := range []string{"Processor", "Graphics", "Memory"} {
		x := X + (w+12)*n
		box(x, Y, w, 113, 13, card, edge)
		icon([]string{"Drivers", "Graphics", "Diagnostics"}[n], x+17, Y+17, blue)
		label(x+46, Y+11, w-60, 32, 14, 600, muted, t)
		wrap(x+17, Y+51, w-34, 48, 16, white, value(t))
		nextAction = "inspect:" + t
		add(x, Y, w, 113, func() { goPage("Diagnostics") }, value(t))
	}
	Y += 134
	title("Activity")
	summary := "No active tuning batches"
	last := snap.History.Last()
	if last >= 0 {
		b := snap.History.Batches[last]
		summary = b.Name + "  •  " + b.Status
	}
	label(X, Y, B-185, 26, 16, 600, white, summary)
	label(X, Y+27, B-180, 23, 14, 400, muted, "Last scan  "+lastScan+"     /     Restart  "+value("Restart"))
	button(X+B-159, Y+5, 159, 38, "Undo last batch", false, func() { undo(last, "") })
	Y += 68
	row("Timer resolution", "Compare 1 ms wake times and choose a temporary request for NVME.", func() { goPage("Timers") })
	if savedExperiment["HPET"] || savedExperiment["Hyper-V"] {
		row("System recovery", "Review HPET and Hyper-V recovery records.", func() { goPage("Extreme") })
	}
	row("Benchmark comparison", lastBench(), func() { goPage("Benchmarks") })
	row("Maximum Gaming Performance", "Review AC power, Game Mode, background recording and desktop effects.", func() { preset(0) })
}
func profilesPage() {
	button(X, Y, 143, 38, "Import profile", false, importProfile)
	button(X+154, Y, 158, 38, "Export selection", false, exportProfile)
	Y += 60
	for n, p := range profiles.Presets {
		box(X, Y, B, 118, 13, card, edge)
		label(X+20, Y+10, B-161, 29, 18, 700, white, p.Name)
		label(X+20, Y+41, B-174, 26, 14, 400, light, p.Goal)
		var labels []string
		for _, id := range p.IDs {
			labels = append(labels, engine.Lookup(id).Title)
		}
		wrap(X+20, Y+73, B-168, 41, 13, muted, strings.Join(labels, "  •  "))
		nextAction = "profile:" + p.Name
		button(X+B-132, Y+36, 112, 39, "Select", n == 0, func() { preset(n) })
		Y += 130
	}
}
func optimize() {
	search(X, Y, B-183, "Search optimizations or categories")
	button(X+B-168, Y, 168, 40, "Clear selection", false, func() { selected = map[string]bool{}; results = nil })
	Y += 54
	chips([]string{"All", "Available", "Recommended", "Applied", "Graphics", "Delay", "NVME", "Startup", "Privacy", "Games", "AI", "Search", "Input", "Storage", "Services"}, &filter)
	q := strings.ToLower(strings.ReplaceAll(query, "-", ""))
	if strings.Contains(q, "temp") || strings.Contains(q, "cleanup") {
		row("Temporary files", "Scan and quarantine eligible files.", func() { goPage("Cleanup"); temps(nil) })
	}
	if strings.Contains(q, "restore point") {
		row("Create a restore point", "Request and verify a new Windows restore point.", func() { runMachine("--restore-point") })
	}
	if strings.Contains(q, "timer") || strings.Contains(q, "resolution") {
		row("Timer resolution", "Test supported intervals and compare wake times.", func() { goPage("Timers") })
	}
	if strings.Contains(q, "hpet") || strings.Contains(q, "hyperv") {
		row("System experiments", "Review HPET and Hyper-V in Extreme.", func() { goPage("Extreme") })
	}
	if filter == "Storage" || strings.Contains(q, "optimize drive") {
		row("Optimize drives", "Use Windows drive maintenance on a selected fixed volume.", func() { goPage("Cleanup"); filter = "Drives & storage" })
	}
	if filter != "Services" {
		renderGrid(filter)
	}
	systemCards(filter)
}
func conveniencePage() {
	search(X, Y, B-182, "Search everyday preferences")
	button(X+B-168, Y, 168, 40, "Clear selection", false, func() { selected = map[string]bool{}; results = nil })
	Y += 54
	chips([]string{"All", "Explorer", "Taskbar", "Input", "Visuals", "Applied"}, &filter)
	renderGrid(filter)
	systemCards(filter)
}
func renderGrid(filter string) {
	list := map[string][]engine.Item{}
	var groups []string
	items := engine.Catalog
	if page == "Conveniences" {
		items = nil
		for _, group := range []string{"Explorer", "Taskbar", "Input", "Visuals"} {
			if filter != "All" && filter != "Applied" && filter != group {
				continue
			}
			for _, i := range engine.Catalog {
				if i.Group != group || i.Trial {
					continue
				}
				if i.ID == "show-hidden" {
					items = append([]engine.Item{i}, items...)
				} else {
					items = append(items, i)
				}
			}
		}
	}
	for _, i := range items {
		state := snap.States[i.ID]
		// Keep readable but locked preferences visible. An unsupported OS or a
		// missing game is different from a policy override on an installed feature.
		locked := state.Value != "" && (strings.Contains(state.Reason, "restricted") || state.Reason == "policy detected or access restricted")
		if !i.Auto() || (!snap.History.Owned(i.ID) && !locked && (state.Reason != "" || state.Value == "" || (i.Kind == "AC" || i.Kind == "Plan") && snap.States["create"].Reason != "")) {
			continue
		}
		if !i.Matches(query) {
			continue
		}
		switch filter {
		case "Storage", "Input", "AI":
			if i.Group != filter {
				continue
			}
		case "Search":
			if i.Group != "Search" && !strings.HasPrefix(i.ID, "search") {
				continue
			}
		case "Graphics":
			if i.Group != "Graphics" && i.ID != "glass" && !strings.HasPrefix(i.ID, "fs-") {
				continue
			}
		case "Available":
			if !canPick(i) {
				continue
			}
		case "Recommended":
			if !canPick(i) || !strings.Contains(" game glass hints history max epp boost ", " "+i.ID+" ") {
				continue
			}
		case "Applied":
			if !matchesTarget(i) {
				continue
			}
		case "Delay":
			if ok, _ := detectedDelay(i); !ok {
				continue
			}
		case "Experiments":
			if !i.Trial {
				continue
			}
		case "NVME":
			if !snap.History.Owned(i.ID) {
				continue
			}
		case "Startup":
			if i.Group != "Startup" {
				continue
			}
		case "Games":
			if !i.Game() && i.Group != "Gaming" {
				continue
			}
		case "Privacy":
			if !i.Privacy {
				continue
			}
		}
		if list[i.Group] == nil {
			groups = append(groups, i.Group)
		}
		list[i.Group] = append(list[i.Group], i)
	}
	if filter == "Graphics" {
		note("Graphics options for " + value("Graphics") + ". Game preferences appear for detected installations.")
	}
	if len(groups) == 0 && (page == "Optimize" || page == "Conveniences" || page == "Cleanup") {
		for _, c := range platform.SystemChoices() {
			if matchesSystem(c, filter) {
				return
			}
		}
	}
	if len(groups) == 0 {
		if scanning {
			note("Checking your hardware and settings…")
		} else {
			if filter == "Startup" && query == "" {
				note("No supported startup entries detected for this account. NVME checks nine supported app registrations.")
			} else if filter == "Delay" {
				note("No settings with a confirmed shorter delay match your current values and search.")
			} else {
				note("No matching settings for this PC. Try All or clear your search.")
			}
		}
	}
	cols := max(1, min(4, (B+16)/356))
	width := (B - (cols-1)*16) / cols
	for _, group := range groups {
		title(group)
		items := list[group]
		for n := 0; n < len(items); n += cols {
			row := items[n:min(n+cols, len(items))]
			height := 191
			var readings [4]cardStatus
			for j, i := range row {
				readings[j] = statusFor(i, width)
				height = max(height, 120+cardTextHeight(width-36, i.Info)+readings[j].height)
			}
			for j, i := range row {
				drawTweak(i, X+j*(width+16), Y, width, height, readings[j])
			}
			Y += height + 15
		}
		Y += 10
	}
}
func review() {
	title(profile)
	if len(selected) == 0 {
		note("No pending changes. Choose a profile or stage settings in Optimize.")
	}
	for _, id := range ids() {
		i := engine.Lookup(id)
		s := snap.States[id]
		scope = id
		ok, why := detectedDelay(i)
		warnH := max(48, wrappedHeight(B-34, 14, i.Warning))
		delayH := max(42, wrappedHeight(B-168, 13, why))
		h := 105 + warnH + delayH
		box(X, Y, B, h, 12, card, edge)
		label(X+17, Y+8, B-154, 30, 17, 700, white, i.Title)
		flags(i, X+17, Y+110+warnH)
		clr := muted
		if ok {
			clr = green
		}
		wrap(X+151, Y+101+warnH, B-168, delayH, 13, clr, why)
		path := ""
		if i.Game() {
			path = s.Binding
		}
		describe("details", "button", i.Title, valueText(i), true, false)
		describeQueueToggle(i)
		nextAction = "details"
		add(X, Y, B, h, func() { detail = i.ID }, path)
		toggle(X+B-61, Y+12, true, "Remove this setting from review", func() { pick(i.ID) })
		label(X+B-125, Y+12, 60, 25, 13, 600, rose, "Queued")
		before, after := i.Label(s.Value), i.Label(engine.Target(i, snap.Scheme))
		if sessionDiffers(i) {
			before = reading(i)
		}
		if id == "create" {
			before = "No copy"
			after = engine.PlanName + " from " + snap.Plan
		}
		label(X+17, Y+42, B-32, 24, 14, 600, blue, before+"   →   "+after)
		label(X+17, Y+69, B-32, 21, 14, 400, light, i.Scope()+"   /   "+thermal(i))
		wrap(X+17, Y+99, B-34, warnH, 14, gold, i.Warning)
		Y += h + 12
		scope = ""
	}
	for _, s := range results {
		label(X, Y, B, 30, 14, 400, muted, s)
		Y += 32
	}
	Y += 14
	button(X, Y, 160, 42, "Edit selection", false, func() { goPage("Optimize") })
	if len(selected) > 0 {
		button(X+171, Y, 177, 42, "Save a copy", false, exportProfile)
		button(X+B-202, Y, 202, 42, "Apply reviewed changes", true, apply)
	}
	Y += 65
}
func hasPlan(id string) bool {
	for _, p := range snap.Plans {
		if strings.EqualFold(p.ID, id) {
			return true
		}
	}
	return false
}
func recovery() {
	button(X, Y, 160, 40, "Undo last batch", true, func() { undo(snap.History.Last(), "") })
	button(X+171, Y, 126, 40, "Undo batches", false, func() { undo(-2, "") })
	button(X+308, Y, 153, 40, "Restore point", false, func() { runMachine("--restore-point") })
	Y += 59
	for _, v := range systemStates {
		if strings.HasPrefix(v.Arg, "--system-undo-") {
			row("System settings", "Review saved service, policy and storage changes.", func() { goPage("Optimize"); filter = "NVME" })
			break
		}
	}
	if savedExperiment["HPET"] || savedExperiment["Hyper-V"] {
		row("System recovery", "Review machine changes and restore HPET or Hyper-V in Extreme.", func() { goPage("Extreme") })
	}
	note("NVME checks for conflicts before restoring. Creating a Windows restore point requires administrator approval. NVME verifies the new checkpoint.")
	if snap.History.Last() < 0 {
		title("No active tuning batches")
	}
	for n := len(snap.History.Batches) - 1; n >= 0; n-- {
		j := n
		b := snap.History.Batches[j]
		label(X, Y, B-140, 30, 17, 700, white, b.Name+"   /   "+b.Status)
		label(X, Y+28, B-140, 22, 13, 400, muted, b.Time)
		batchID := fmt.Sprintf("batch:%d:%s", j, b.Time)
		if b.Live() > 0 {
			nextAction = "undo:" + batchID
			button(X+B-125, Y, 125, 37, "Undo batch", false, func() { undo(j, "") })
		}
		Y += 60
		for _, c := range b.Changes {
			i := engine.Lookup(c.ID)
			scope = batchID + ":" + c.ID
			box(X, Y, B, 71, 11, card, edge)
			label(X+16, Y+8, B-147, 25, 15, 600, white, i.Title+"   •   "+i.Label(c.Before)+"  →  "+i.Label(c.After))
			state := snap.States[c.ID]
			current := state.Value
			s := "Verified • " + i.Scope()
			if c.Kept != "" {
				s = "Kept external choice • " + c.Kept
			} else if c.Restored {
				s = "Restored"
			} else if current == "" {
				s = "Cannot verify • " + state.Reason
			} else if current != c.After {
				s = "Changed outside NVME • " + i.Label(current)
			} else if b.Status != "Verified" {
				s = "Check recovery • " + i.Scope()
			}
			label(X+16, Y+36, B-135, 24, 13, 400, muted, s)
			if !c.Restored {
				if c.ID != "create" && current != "" && current != c.After && current != c.Before && (i.Kind != "Startup" || state.Binding == c.Binding) {
					button(X+B-142, Y+16, 127, 37, "Keep current", false, func() {
						if confirm("Keep the current value of " + i.Title + " and close its recovery entry? NVME will leave the setting unchanged.") {
							transaction(func() error { return database.KeepCurrent(j, c.ID, current) }, func(error) { goPage("Recovery") })
						}
					})
				} else if c.ID == "plan" && current == c.After && !hasPlan(c.Before) && hasPlan(engine.Balanced) && session == "" {
					button(X+B-142, Y+16, 127, 37, "Use Balanced", false, func() {
						if confirm("The previous plan is missing. Switch to Windows Balanced and close this activation record? NVME will verify the original plan is missing before switching.") {
							transaction(func() error { return database.RecoverBalanced(j) }, func(error) { goPage("Recovery") })
						}
					})
				} else {
					button(X+B-113, Y+16, 96, 37, "Restore", false, func() { undo(j, i.ID) })
				}
			}
			Y += 80
			scope = ""
		}
		Y += 17
	}
}
func restoreID(id string) {
	for n := len(snap.History.Batches) - 1; n >= 0; n-- {
		for _, c := range snap.History.Batches[n].Changes {
			if c.ID == id && !c.Restored {
				undo(n, id)
				return
			}
		}
	}
	notice("No active NVME change for this operation.")
}
func removePlan() {
	if snap.History.Owned("plan") {
		notice("Restore your previous plan first. Then use Recovery to restore any AC changes before removing the copy.")
		goPage("Recovery")
		return
	}
	for _, i := range engine.Catalog {
		if i.Kind == "AC" && snap.History.Owned(i.ID) {
			notice("Restore outstanding AC changes in Recovery before removing the plan.")
			goPage("Recovery")
			return
		}
	}
	restoreID("create")
}
func powerPage() {
	title(engine.PlanName)
	note("Match the 13 AC targets on an NVME copy. This can raise heat and power use, disable idle sleep and keep the display on. Review first, then activate separately.")
	button(X, Y, 158, 40, "Review max plan", true, func() { stage("NVME max performance", engine.MaxPlanActions()) })
	button(X+169, Y, 119, 40, "Activate", false, func() { stage("Activate NVME plan", []string{"plan"}) })
	button(X+299, Y, 192, 40, "Use only while gaming", false, func() { goPage("Games") })
	Y += 51
	button(X, Y, 179, 38, "Restore previous plan", false, func() { restoreID("plan") })
	button(X+189, Y, 158, 38, "Remove NVME plan", false, removePlan)
	button(X+357, Y, 157, 38, "Refresh plans", false, scan)
	Y += 60
	for _, old := range []string{"boost", "park"} {
		if snap.History.Owned(old) {
			row("Restore "+engine.Lookup(old).Title, "Undo this previous choice before switching to the reference value.", func() { restoreID(old) })
		}
	}
	ratePlans()
	row("More AC experiments", "Review parking, PCIe, storage, USB and CPU options.", func() { goPage("Extreme") })
	row("Compare measured runs", "Use the same PresentMon route and settings for each plan.", func() { goPage("Benchmarks") })
}
