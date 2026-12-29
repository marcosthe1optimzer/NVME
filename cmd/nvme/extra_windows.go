package main

import (
	"context"
	"fmt"
	"nvme/internal/engine"
	"nvme/internal/platform"
	"regexp"
	"strings"
	"time"
)

var drivers []platform.Driver
var driverRows []driverRow

type driverRow struct {
	record platform.Driver
	key    string
	count  int
}

// The backend keeps every report. Build a display projection once per
// inventory, outside the render loop. Only fully identical records coalesce.
func setDrivers(records []platform.Driver) {
	drivers = records
	driverRows = make([]driverRow, 0, len(records))
	seen := make(map[platform.Driver]int, len(records))
	for _, d := range records {
		if index, ok := seen[d]; ok {
			driverRows[index].count++
			continue
		}
		seen[d] = len(driverRows)
		// An INF may have no device ID. Quote all fields so embedded
		// separators cannot turn distinct reports into the same control.
		driverRows = append(driverRows, driverRow{record: d, key: "device:" + fmt.Sprintf("%q", d), count: 1})
	}
}

var vendors = map[string]bool{}
var previousGPU string
var changedGPU string

func inventory(ctx context.Context) {
	ready := make(chan struct{}, 2)
	go func() { d := platform.ReadDefender(ctx); post(func() { defender = d }); ready <- struct{}{} }()
	go func() { q := platform.ReadQoS(ctx); post(func() { gameRules = q }); ready <- struct{}{} }()
	m := platform.ReadSystemChoices()
	drives := platform.FixedDrives()
	post(func() { systemStates = m; driveLetters = drives })
	scanExperiments()
	out := func(k string, a []string) { post(func() { data[k] = a }) }
	out("CPU sets", []string{platform.CPUClasses()})
	done := make(chan bool, 1)
	go func() {
		if v, ok := platform.SampleGPU(); ok {
			out("GPU activity", []string{fmt.Sprintf("%.1f%% busiest GPU engine • PDH sample", v)})
		} else {
			out("GPU activity", []string{"No supported GPU engine counters"})
		}
		done <- true
	}()
	platform.Inventory(ctx, out, func(a []platform.Driver) { post(func() { setDrivers(a) }) })
	<-done
	<-ready
	<-ready
	post(func() {
		data["Graphics"], vendors = platform.DisplayAdapters(drivers, data["Graphics"])
		gpu := strings.Join(data["Graphics"], ", ")
		if ctx.Err() == nil && gpu != "" && previousGPU != "" && gpu != previousGPU {
			changedGPU = "Display adapters changed. Review settings again. Previous • " + previousGPU
			selected = map[string]bool{}
			goPage("Diagnostics")
		}
		if ctx.Err() == nil && gpu != "" {
			previousGPU = gpu
		}
	})
}
func other() {
	switch page {
	case "Cleanup":
		if filter == "All" {
			filter = "Temporary files"
		}
		chips([]string{"Temporary files", "Drives & storage"}, &filter)
		if filter == "Drives & storage" {
			diskTools()
		} else {
			cleanup()
		}
	case "Drivers":
		driverPage()
	case "Games":
		games()
	case "Benchmarks":
		benchmarks()
	case "Network":
		network()
	case "Diagnostics":
		button(X, Y, 162, 40, "Redacted ZIP", true, diagnosticZip)
		button(X+173, Y, 147, 40, "Startup apps", false, func() { goPage("Optimize"); filter = "Startup" })
		button(X+331, Y, 176, 40, "Refresh activity", false, scan)
		Y += 57
		row("Check security as administrator", "Read-only check of system security settings. Your current window remains open.", func() {
			if err := platform.AdminCheck(); err != nil {
				notice(err.Error())
			}
		})
		if changedGPU != "" {
			note(changedGPU)
		}
		note("Activity is sampled on scan. Sensor temperatures and thermal limits are unavailable through this scan. Orange thermometers indicate potential heating.")
		sections([]string{"Windows", "Restart", "Security", "Firewall", "Hyper-V feature", "Hypervisor runtime", "Drivers", "Driver packages", "Processor", "CPU topology", "CPU sets", "Board", "Memory", "Memory modules", "Graphics", "Displays", "Video drivers", "GPU activity", "GPU memory", "Drives", "Free space", "Paging", "Activity", "Startup", "Services", "Audio & USB", "Recent events", "SystemResponsiveness", "NetworkThrottlingIndex", "MMCSS"})
	}
}
func sections(keys []string) {
	for _, k := range keys {
		if k == "Firewall" {
			note("Windows Firewall profiles at scan time. In use identifies the network type. Select Rescan after changing a setting.")
		}
		title(k)
		values := data[k]
		if len(values) == 0 {
			values = []string{value(k)}
		}
		for j, v := range values {
			scope = "reading:" + k
			nextAction = fmt.Sprintf("%d:%s", j, v)
			describeReading(nextAction, k, v, j, len(values))
			box(X, Y, B, 42, 8, card, edge)
			label(X+13, Y, B-27, 42, 14, 400, light, v)
			add(X, Y, B, 42, func() { notice(v) }, "")
			scope = ""
			Y += 47
		}
		Y += 16
	}
}
func or(s string) string {
	if s == "" {
		return "Unknown"
	}
	return s
}

var checkingDrivers bool

func updateCheck() {
	if checkingDrivers || !confirm("Contact Windows Update to search for applicable driver packages? This only lists Windows matches. Review the device IDs and PC manufacturer's instructions before installing anything separately.") {
		return
	}
	checkingDrivers = true
	data["Windows Update"] = []string{"Checking Windows Update…"}
	go func() {
		a, e := platform.CheckUpdates()
		post(func() {
			checkingDrivers = false
			if e != nil {
				a = []string{e.Error()}
			}
			data["Windows Update"] = a
		})
	}()
}
func driverPage() {
	search(X, Y, B-187, "Search by device, provider, ID or INF")
	button(X+B-175, Y, 175, 40, "Check for updates", true, updateCheck)
	Y += 55
	chips([]string{"All", "Problems", "Display", "Network", "Input", "USB", "Inactive"}, &filter)
	for _, vendor := range []string{"amd", "nvidia", "intel"} {
		if vendors[vendor] && (filter == "All" || filter == "Display") && query == "" {
			row(map[string]string{"amd": "AMD Radeon", "nvidia": "NVIDIA", "intel": "Intel Graphics"}[vendor], "Detected on this PC   •   View relevant graphics options", func() { goPage("Optimize"); filter = "Graphics" })
		}
	}
	if len(data["Windows Update"]) > 0 {
		sections([]string{"Windows Update"})
	}
	for _, k := range []string{"Drivers", "Driver packages"} {
		if strings.HasPrefix(value(k), "Unavailable") {
			note(k + " • " + value(k) + ". Some records may be incomplete.")
		}
	}
	if len(drivers) == 0 {
		note(value("Drivers"))
		return
	}
	count := 0
	for _, entry := range driverRows {
		d := entry.record
		duplicates := entry.count
		inactive := strings.EqualFold(d.Present, "false") || d.Code == "45" || d.Code == "24" || d.Present == "" && d.Status == "" && d.Code == ""
		if inactive != (filter == "Inactive") {
			continue
		}
		name := or(d.Name)
		if d.Name == "" {
			name = or(d.ID)
		}
		if !matches(name + " " + d.ID + " " + d.Hardware + " " + d.Class + " " + d.Provider + " " + d.INF) {
			continue
		}
		switch filter {
		case "Problems":
			if d.Code == "0" && d.Status == "OK" && d.Version != "" {
				continue
			}
		case "Display":
			if !strings.EqualFold(d.Class, "Display") {
				continue
			}
		case "Network":
			if !strings.EqualFold(d.Class, "Net") {
				continue
			}
		case "Input":
			if !strings.Contains(" keyboard hidclass mouse ", " "+strings.ToLower(d.Class)+" ") {
				continue
			}
		case "USB":
			if !strings.EqualFold(d.Class, "USB") {
				continue
			}
		}
		count++
		scope = entry.key
		sub := or(d.Provider) + "    •    " + or(d.Version) + "    •    " + or(d.Status) + "    •    code " + or(d.Code)
		if d.Present == "" && d.Status == "" && d.Code == "" && d.Version != "" {
			sub = strings.Join([]string{or(d.INF), d.Version, or(d.Provider), or(d.Date)}, "   •   ")
		} else if d.Version == "" {
			sub = "No matching driver record   •   " + sub
		}
		if duplicates > 1 {
			sub = fmt.Sprintf("%d identical records    •    %s", duplicates, sub)
		}
		title := name + "    /    " + or(d.Class)
		describeDriver(d, title, sub, duplicates)
		row(title, sub, func() {
			notice(name + "\n" + sub + "\n\nPresent    " + or(d.Present) + "\nDriver date    " + or(d.Date) + "\nSignature reported    " + or(d.Signature) + "\nINF    " + or(d.INF) + "    •    " + or(d.Origin) + "\n\n" + d.ID + "\n" + d.Hardware)
		})
		scope = ""
	}
	if count == 0 {
		note("No matching devices.")
	}
}

var localPing, remotePing string
var measuring bool

func network() {
	if filter == "All" {
		filter = "Connection"
	}
	chips([]string{"Connection", "Game QoS", "Peer sharing"}, &filter)
	if filter == "Peer sharing" {
		systemCards("Network")
		return
	}
	if filter == "Game QoS" {
		gameQoS()
		return
	}
	connectionPage()
}
func connectionPage() {
	button(X, Y, 185, 39, "Measure latency", true, func() {
		if measuring || !confirm("Send eight ICMP requests each to the best reported IPv4 gateway and 1.1.1.1 (Cloudflare)? No settings will change.") {
			return
		}
		gw := value("Gateway")
		measuring = true
		localPing = "Checking…"
		remotePing = localPing
		go func() {
			a := platform.Ping(gw)
			post(func() { localPing = a })
			b := platform.Ping("1.1.1.1")
			post(func() { remotePing = b; measuring = false })
		}()
	})
	button(X+197, Y, 170, 39, "Refresh links", false, scan)
	Y += 57
	row("Local gateway   /   "+value("Gateway"), or(localPing), nil)
	row("Remote   /   1.1.1.1", or(remotePing), nil)
	note("ICMP can be filtered. Jitter is mean absolute variation between consecutive replies. These samples do not measure game-server ping. Avoid changing network settings during play.")
	links := "Network links"
	if len(data[links]) == 0 || strings.HasPrefix(value(links), "Unavailable") || strings.Contains(value(links), "timed out") {
		links = "Interfaces"
	}
	sections([]string{links, "Wi-Fi link"})
	if strings.Contains(value("Wi-Fi link"), "unavailable") {
		note("Windows privacy settings can limit wireless details.")
	}
	sections([]string{"Gateway", "DNS", "QoS", "Adapter properties"})
}

var titles = []string{"Fortnite", "Roblox", "Counter-Strike 2", "Valorant", "Call of Duty", "Minecraft Bedrock"}
var exe = map[string][]string{
	"Fortnite":          {"FortniteClient-Win64-Shipping.exe"},
	"Roblox":            {"RobloxPlayerBeta.exe"},
	"Counter-Strike 2":  {"cs2.exe"},
	"Valorant":          {"VALORANT-Win64-Shipping.exe"},
	"Call of Duty":      {"cod.exe"},
	"Minecraft Bedrock": {"Minecraft.Windows.exe"},
}
var chosen = map[string]bool{"Fortnite": true}
var customPattern = regexp.MustCompile(`(?i)^[a-z0-9_ .-]{1,80}\.exe$`)
var targets []string
var seenGame, checking bool
var gone time.Time

func games() {
	title("Optimize for Fortnite")
	note("Keep your current resolution, scaling, window mode, frame cap and V-Sync. Test a single change on the same Creative route before combining settings.")
	row(value("Displays"), value("Graphics")+"   •   "+value("GPU activity"), func() { goPage("Diagnostics") })
	row("Power   /   "+snap.Plan, "Background recording   •   "+engine.Lookup("history").Label(snap.States["history"].Value)+"    /    Click to inspect", func() { detail = "history" })
	button(X, Y, 166, 40, "Review gaming", true, func() { preset(0) })
	button(X+177, Y, 161, 40, "Recording only", false, func() { stage("Recording comparison", []string{"history"}) })
	button(X+348, Y, 173, 40, "Compare captures", false, func() { goPage("Benchmarks") })
	Y += 61
	title("Use only while gaming")
	note("Create the NVME plan first. Start a session on AC while a game is running. NVME switches plans until 15 seconds after all selected games exit. Keep this window open.")
	if session != "" {
		row("Session active • click to restore", session, endSession)
		return
	}
	for _, s := range titles {
		box(X, Y, B, 49, 10, card, edge)
		label(X+15, Y, B/3, 49, 15, 600, white, s)
		label(X+B/3+16, Y, B*2/3-175, 49, 14, 400, muted, strings.Join(exe[s], ", "))
		scope = s
		label(X+B-150, Y, 82, 49, 13, 600, light, map[bool]string{true: "Watching", false: "Ignored"}[chosen[s]])
		hint := "Watch " + s + " during power sessions"
		if chosen[s] {
			hint = "Ignore " + s + " during power sessions"
		}
		toggle(X+B-65, Y+12, chosen[s], hint, func() { chosen[s] = !chosen[s] })
		scope = ""
		Y += 56
	}
	search(X, Y, B, "Additional game process name, e.g. GameClient.exe")
	Y += 56
	button(X, Y, 205, 40, "Start power session", true, startSession)
	Y += 61
	note("Detection uses executable names only. Minecraft uses the Windows edition. A custom javaw.exe match also includes other Java apps. NVME never launches games or changes game files.")
}
func startSession() {
	if busy || scanning || stale || snap.History.Pending() {
		notice("Complete a fresh scan and resolve outstanding recovery first.")
		return
	}
	if snap.States["create"].Value != "owned" || snap.Active == snap.Scheme.ID || snap.AC != "Plugged in" {
		notice("Create the NVME plan, select your normal plan and connect AC power first.")
		return
	}
	targets = nil
	for _, s := range titles {
		if chosen[s] {
			targets = append(targets, exe[s]...)
		}
	}
	if query != "" {
		if !customPattern.MatchString(query) {
			notice("Enter a process name ending in .exe with no folder path.")
			return
		}
		targets = append(targets, query)
	}
	if len(targets) == 0 {
		return
	}
	live, e := platform.Running(targets)
	if e != nil || !live {
		notice("Open a selected game first, then start the session. No process matched.")
		return
	}
	b, e := engine.Preview("Game session", []string{"plan"}, snap.Scheme, snap.States)
	if e != nil {
		notice(e.Error())
		return
	}
	b.Session = true
	if !confirm("Switch from " + snap.Plan + " to " + engine.PlanName + "?\n\n⚠ The CPU, GPU, SSD and motherboard may run hotter. Your current plan will be restored after the games exit. Use Recovery after an interruption.") {
		return
	}
	transaction(func() error { return database.Apply(b) }, func(e error) {
		if e == nil {
			session = strings.Join(targets, ", ")
			seenGame = true
			gone = time.Time{}
			status = "Temporary session active • Games to end"
		}
	})
}
func endSession() {
	if busy || scanning || importing || session == "" {
		return
	}
	n := snap.History.LiveSession()
	if n < 0 {
		session = ""
		goPage("Recovery")
		notice("No active game session record was found. Check the current plan before continuing.")
		return
	}
	session = ""
	transaction(func() error { return database.Undo(n, "plan") }, func(e error) { goPage("Recovery") })
}
func tick() {
	if session == "" || !seenGame || busy || scanning || checking {
		return
	}
	checking = true
	names := append([]string{}, targets...)
	expected := snap.Scheme.ID
	go func() {
		live, e := platform.Running(names)
		a, err := platform.Active()
		ac := platform.PowerStatus()
		post(func() {
			checking = false
			if session == "" {
				return
			}
			if err == nil && a != expected {
				endSession()
				return
			}
			if ac == "On battery" {
				endSession()
				return
			}
			if e != nil {
				status = "Game detection unavailable • end the session manually"
				return
			}
			if live {
				gone = time.Time{}
			} else if gone.IsZero() {
				gone = time.Now()
			} else if time.Since(gone) >= 15*time.Second {
				endSession()
			}
		})
	}()
}
