package main

import (
	"nvme/internal/platform"
	"strings"
)

var defender platform.DefenderSnapshot
var gameRules platform.QoSView

func adminAction(arg string) func() {
	if busy || scanning || stale || looking || importing || session != "" || timerCancel != nil || platform.Elevated || platform.Build < 19045 {
		return nil
	}
	return func() { runMachine(arg) }
}

func statusHue(s string) int {
	switch s {
	case "On", "Already set", "NVME applied", "Normal", "Current", "Tagged · DSCP 46":
		return green
	case "Off", "Partly set", "Target absent", "Changed outside", "Audit", "Warn", "Out of date", "Policy conflict", "Record conflict":
		return gold
	}
	return muted
}

func securityPage() {
	d := defender
	mode := d.Text("AMRunningMode")
	if scanning {
		mode = "Checking…"
	}
	h := 156
	cols := 3
	if B < 710 {
		cols = 2
		h = 206
	}
	box(X, Y, B, h, 15, card, edge)
	icon("Security", X+18, Y+16, blue)
	label(X+49, Y+9, B-202, 32, 18, 700, white, "Microsoft Defender")
	center(X+B-155, Y+10, 140, 29, 14, 600, statusHue(mode), mode)
	section := []struct{ key, label string }{
		{"RealTimeProtectionEnabled", "Real-time"}, {"BehaviorMonitorEnabled", "Behavior monitor"}, {"IsTamperProtected", "Tamper protection"},
		{"IoavProtectionEnabled", "Downloads"}, {"NISEnabled", "Intrusion prevention"}, {"DefenderSignaturesOutOfDate", "Signatures"},
	}
	for j, v := range section {
		state := d.Text(v.key)
		if v.key == "DefenderSignaturesOutOfDate" {
			switch state {
			case "On":
				state = "Out of date"
			case "Off":
				state = "Current"
			}
		}
		w := (B - 28) / cols
		x, y := X+18+j%cols*w, Y+46+j/cols*50
		label(x, y, w-9, 20, 13, 500, muted, v.label)
		label(x, y+19, w-9, 23, 15, 650, statusHue(state), state)
		if v.key == "DefenderSignaturesOutOfDate" {
			add(x, y, w-9, 41, nil, "Signature version • "+d.Text("AntivirusSignatureVersion"))
		}
	}
	Y += h + 13
	if !scanning && mode == "Unknown" {
		note("Windows did not return live Defender status. Refresh to retry. Unknown values are never treated as off.")
	} else if !scanning && !d.Active() {
		note("Defender did not report active antivirus mode. Security controls are read-only.")
	}
	if d.Active() {
		button(X, Y, 125, 36, "Quick scan", false, adminAction("--defender-quick"))
		button(X+136, Y, 125, 36, "Full scan", false, adminAction("--defender-full"))
		button(X+272, Y, 170, 36, "Update signatures", true, adminAction("--defender-update"))
		Y += 50
	}
	title("Defender preferences")
	note("Schedule and CPU preferences can be switched both ways. Protection controls are enable-only. Each change requires administrator review.")
	chips([]string{"All", "Protection", "Scanning", "Network", "Schedule"}, &filter)
	if filter == "All" || filter == "Schedule" {
		for _, o := range platform.ScanOptions() {
			value := d.ScanValue(o)
			arg, caption := "", ""
			if d.Active() && value != "Unknown" {
				arg = "--scan-" + o.ID + "-on"
				caption = "Turn on"
				if value == "On" {
					arg = "--scan-" + o.ID + "-off"
					caption = "Turn off"
				}
			}
			adminCard(o.Title, o.Info, o.Risk, value, caption, arg, "Running scans can increase CPU use and heat.", "No measured latency reduction.")
		}
	}
	if filter == "All" {
		title("Protection settings")
	}
	for _, p := range platform.DefenderSettings() {
		if p.ID == "fresh" {
			continue
		}
		if filter != "All" && filter != p.Group {
			continue
		}
		v := d.Preference(p)
		action := ""
		if d.Ready(p) {
			action = "--protect-" + p.ID
		}
		if v == "Unknown" && d.Active() {
			action = "--protect-" + p.ID
		}
		if key := map[string]string{"realtime": "RealTimeProtectionEnabled", "behavior": "BehaviorMonitorEnabled", "downloads": "IoavProtectionEnabled"}[p.ID]; key != "" {
			live := d.Text(key)
			if live != v {
				p.Info += "   Live status is " + live + ". The saved preference is " + v + "."
				v = "Saved " + v
			}
		}
		if v == "Off" && action == "" && d.Active() {
			p.Info += "   Prerequisites could not be confirmed."
		}
		caption := "Enable"
		if d.Preference(p) == "Unknown" {
			caption = "Check & enable"
		}
		adminCard(p.Title, p.Info, p.Warning, v, caption, action, "Scanning and monitoring may increase CPU use and heat.", "No verified delay reduction.")
	}
}

func adminCard(name, info, risk, state, caption, arg, heat, delay string, privacy ...bool) {
	prev := scope
	scope = "admin:" + name
	defer func() { scope = prev }()
	w := B - 216
	base := max(120, wrappedHeight(w, 14, info)+78)
	offset := 113
	if len(privacy) > 0 && privacy[0] {
		offset = 145
	}
	riskWidth := B - offset - 17
	riskHeight := wrappedHeight(riskWidth, 13, risk)
	h := base + max(0, riskHeight-21)
	box(X, Y, B, h, 13, card, edge)
	label(X+18, Y+8, w+3, 30, 17, 700, white, name)
	wrap(X+18, Y+40, w, base-72, 14, light, info)
	center(X+B-176, Y+10, 154, 28, 14, 600, statusHue(state), state)
	if arg != "" {
		nextAction = "command:" + arg
		button(X+B-176, Y+46, 154, 37, caption, true, adminAction(arg))
	}
	icon("Warn", X+18, Y+base-29, gold)
	add(X+13, Y+base-35, 31, 32, nil, risk)
	heatColor := muted
	if page == "Security" || strings.HasPrefix(arg, "--optimize-drive-") {
		heatColor = gold
	}
	icon("Temp", X+49, Y+base-29, heatColor)
	add(X+44, Y+base-35, 29, 32, nil, heat)
	delayIcon(false, delay, X+80, Y+base-29)
	if len(privacy) > 0 && privacy[0] {
		drawSymbol("Eyes", nil, X+111, Y+base-29, white)
		add(X+107, Y+base-33, 32, 29, nil, "Privacy boost")
	}
	wrap(X+offset, Y+base-28, riskWidth, riskHeight, 13, muted, risk)
	// The warning icon already provides a keyboard stop for this text.
	if over(X+offset, Y+base-30, riskWidth, riskHeight+2) {
		tooltip = risk
	}
	Y += 12 + h
}

func gameQoS() {
	title("Game traffic priority")
	note("Mark outbound TCP and UDP packets with DSCP 46. Your router or ISP may ignore the tag. Lower ping and packet loss are not guaranteed.")
	note("Each rule covers all users and network profiles until restart. It matches the executable name even if you install the game later. Remove a verified rule here at any time.")
	for _, g := range platform.GamesQoS() {
		s := gameRules[g.ID]
		if s.Status == "" {
			s.Status = "Checking…"
			if !scanning {
				s.Status = "Unknown"
			}
		}
		risk := "Other apps using the same filename also match. Traffic priority can affect other devices."
		if strings.Contains(strings.ToLower(s.Status), "conflict") {
			risk = "Overlapping or changed rule found. NVME leaves it untouched."
		}
		arg, caption := "", ""
		if s.Action != "" {
			arg = "--qos-" + s.Action + "-" + g.ID
			caption = "Add priority"
			if s.Action == "remove" {
				caption = "Remove priority"
			}
			if s.Status == "Unverified" {
				caption = "Check & add"
				if s.Action == "remove" {
					caption = "Check & remove"
				}
				risk = "Administrator review will check the current policy before any change."
			}
		}
		adminCard(g.Name, "Match "+g.Exe+" on all network profiles.", risk, s.Status, caption, arg, "No additional heat expected.", "Latency depends on network congestion and router support.")
	}
}
