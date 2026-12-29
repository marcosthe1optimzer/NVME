package main

import (
	"fmt"
	"nvme/internal/engine"
	"strings"
)

const (
	bg           = 0x101323
	side         = 0x15192d
	card         = 0x1b213b
	raised       = 0x222b4d
	edge         = 0x30395e
	white        = 0xf4f6ff
	light        = 0xcdd6ef
	muted        = 0xaab7da
	blue         = 0x8ec6ff
	pink         = 0xef2687
	primaryFill  = 0xc91a70
	primaryHover = 0xd01a72
	rose         = 0xff70af
	green        = 0x63e1bf
	gold         = 0xffbf70
)

var shape = map[string][][]int{
	"Extreme": {{2, 16, 10, 9, 18, 16}, {2, 10, 10, 3, 18, 10}},
	"Timers":  {}, "Clock": {},
	"Cleanup":      {{2, 5, 18, 5}, {7, 5, 7, 2, 13, 2, 13, 5}, {4, 6, 5, 18, 15, 18, 16, 6}, {8, 9, 8, 14}, {12, 9, 12, 14}},
	"Home":         {{1, 10, 10, 2, 19, 10}, {4, 8, 4, 18, 8, 18, 8, 12, 12, 12, 12, 18, 16, 18, 16, 8}},
	"Optimize":     {{2, 5, 6, 5}, {10, 5, 18, 5}, {2, 14, 11, 14}, {15, 14, 18, 14}, {6, 3, 10, 3, 10, 7, 6, 7, 6, 3}, {11, 12, 15, 12, 15, 16, 11, 16, 11, 12}},
	"Power":        {{12, 1, 3, 12, 9, 12, 8, 19, 18, 7, 11, 7, 12, 1}},
	"Drivers":      {{4, 4, 16, 4, 16, 16, 4, 16, 4, 4}, {7, 1, 7, 4}, {13, 1, 13, 4}, {7, 16, 7, 19}, {13, 16, 13, 19}, {1, 7, 4, 7}, {1, 13, 4, 13}, {16, 7, 19, 7}, {16, 13, 19, 13}, {8, 8, 12, 8, 12, 12, 8, 12, 8, 8}},
	"Games":        {{3, 6, 6, 4, 14, 4, 17, 6, 19, 15, 17, 17, 13, 13, 7, 13, 3, 17, 1, 15, 3, 6}, {5, 9, 9, 9}, {7, 7, 7, 11}, {13, 10, 14, 10}, {15, 8, 16, 8}},
	"Conveniences": {{2, 3, 8, 3, 8, 9, 2, 9, 2, 3}, {12, 3, 18, 3, 18, 9, 12, 9, 12, 3}, {2, 12, 8, 12, 8, 18, 2, 18, 2, 12}, {15, 12, 15, 18}, {12, 15, 18, 15}},
	"Security":     {{10, 1, 18, 4, 18, 10, 16, 14, 10, 19, 4, 14, 2, 10, 2, 4, 10, 1}, {6, 9, 9, 12, 14, 7}},
	"Network":      {{1, 7, 5, 4, 10, 3, 15, 4, 19, 7}, {4, 11, 7, 9, 13, 9, 16, 11}, {7, 15, 10, 13, 13, 15}, {10, 17, 10, 18}},
	"Benchmarks":   {{2, 17, 2, 3}, {2, 17, 19, 17}, {5, 12, 9, 7, 12, 10, 18, 4}},
	"Recovery":     {{2, 8, 4, 4, 10, 2, 16, 4, 18, 10, 16, 16, 10, 18, 5, 16}, {2, 3, 2, 8, 7, 8}, {10, 6, 10, 11, 14, 13}},
	"Diagnostics":  {{1, 11, 5, 11, 8, 4, 12, 17, 15, 10, 19, 10}},
	"Graphics":     {{2, 3, 18, 3, 18, 14, 2, 14, 2, 3}, {10, 14, 10, 18}, {6, 18, 14, 18}},
	"Privacy":      {{3, 4, 10, 2, 17, 4, 17, 10, 15, 14, 10, 18, 5, 14, 3, 10, 3, 4}, {7, 9, 9, 11, 13, 7}},
	"Input":        {{1, 5, 19, 5, 19, 16, 1, 16, 1, 5}, {4, 9, 5, 9}, {8, 9, 9, 9}, {12, 9, 13, 9}, {15, 9, 16, 9}, {6, 13, 14, 13}},
	"Warn":         {{10, 2, 19, 18, 1, 18, 10, 2}, {10, 7, 10, 12}, {10, 14, 10, 16}},
	"Temp":         {{8, 12, 8, 4, 10, 2, 12, 4, 12, 12, 14, 15, 12, 18, 8, 18, 6, 15, 8, 12}, {10, 10, 10, 16}},
}

func icon(id string, x, y, c int) {
	if clipped && !visible(y-2, 24) {
		return
	}
	k := id
	switch k {
	case "Gaming":
		k = "Games"
	case "Visuals", "Taskbar", "Apps":
		k = "Graphics"
	case "Explorer":
		k = "Conveniences"
	case "Memory", "System", "Storage":
		k = "Drivers"
	}
	a := shape[k]
	if a == nil {
		a = shape["Optimize"]
	}
	drawSymbol(k, a, x, y, c)
}
func button(x, y, w, h int, s string, primary bool, fn func()) {
	a, b, c := raised, edge, white
	if primary {
		a, b = primaryFill, 0xff4b9c
	}
	if over(x, y, w, h) {
		if primary {
			a = primaryHover
		} else {
			a, b = 0x2b3963, 0x657fbd
		}
	}
	if fn == nil {
		a, b, c = card, edge, muted
		if contrast.active {
			b, c = disabledText, disabledText
		}
	} else if contrast.active && (primary || over(x, y, w, h)) {
		a, c = selectedSurface, selectedText
	}
	box(x, y, w, h, 9, a, b)
	center(x+3, y, w-6, h, 14, 600, c, s)
	if nextAction == "" {
		nextAction = "button:" + s
	}
	// Card actions and the review header already include values and counts.
	if nextAction != "queue" && nextAction != "review" {
		describe(nextAction, "button", s, "", fn != nil, false)
	}
	add(x, y, w, h, fn, "")
}
func toggle(x, y int, on bool, hint string, fn func()) {
	a := 0x414c72
	p := x + 4
	if on {
		a = pink
		p = x + 23
	}
	border, knob := a, white
	if contrast.active {
		border = white
		if on {
			a, knob = selectedSurface, selectedText
		}
	}
	box(x, y, 46, 25, 13, a, border)
	drawSymbol("Knob", nil, p, y+3, knob)
	nextAction = "toggle"
	add(x-4, y-5, 54, 35, fn, hint)
}
func flags(i engine.Item, x, y int) {
	icon("Warn", x, y, gold)
	add(x-3, y-4, 25, 28, nil, i.Warning)
	x += 30
	c := muted
	s := "No extra heat expected"
	if i.Heat != "" {
		c = 0xff855f
		s = "May increase temperature • " + i.Heat
	}
	icon("Temp", x, y, c)
	add(x-3, y-4, 25, 28, nil, s)
	if i.Privacy {
		x += 30
		drawSymbol("Eyes", nil, x, y, white)
		add(x-5, y-6, 34, 33, nil, "Privacy boost")
	}
	ok, message := detectedDelay(i)
	delayIcon(ok, message, x+30, y)
}
func delayIcon(ok bool, message string, x, y int) {
	c := muted
	if ok {
		c = green
	}
	icon("Clock", x, y, c)
	add(x-4, y-4, 28, 28, nil, message)
}
func thermal(i engine.Item) string {
	if i.Heat != "" {
		return "May raise temperature • " + i.Heat
	}
	return "No extra heat expected"
}
func search(x, y, w int, hint string) {
	b := edge
	if editing {
		b = blue
	}
	box(x, y, w, 40, 10, card, b)
	box(x+13, y+11, 15, 15, 8, card, light)
	line(x+25, y+23, x+30, y+28, light, 2)
	s, c := query, white
	if editing {
		s += "│"
	} else if s == "" {
		s = hint
		c = muted
	}
	label(x+40, y, w-80, 40, 15, 400, c, s)
	describe("search", "edit", hint, "", true, false)
	nextAction = "search"
	add(x, y, w, 40, func() { editing = true }, "")
	if query != "" {
		center(x+w-36, y, 32, 40, 21, 500, muted, "×")
		describe("clear", "button", "Clear text", "", true, false)
		nextAction = "clear"
		add(x+w-36, y, 36, 40, func() { query = ""; focusSearch() }, "Clear")
	}
}
func title(s string) { label(X, Y, B, 28, 18, 700, white, s); Y += 39 }
func note(s string)  { h := wrappedHeight(B, 15, s); wrap(X, Y, B, h, 15, light, s); Y += h + 17 }
func wrappedHeight(w, size int, s string) int {
	h, _ := measureWrap(w, size, s)
	return h
}
func measureWrap(w, size int, s string) (int, bool) {
	return measureFontWrap(w, size, 400, "Segoe UI", s)
}
func measureFontWrap(w, size, weight int, face, s string) (int, bool) {
	scale := textScale()
	g("SelectObject", dc, font(size*scale, weight, face))
	rc := rect{0, 0, int32(px(max(w, 1))) * int32(scale), 0}
	width := rc.R
	u("DrawTextW", dc, str(s), ^H(0), addr(&rc), 16|1024|2048)
	// DT_CALCRECT can grow the width for long tokens such as file paths.
	return max(size+5, dp(rc.B)/scale+3), rc.R <= width
}

// Keep the full string on the hit. Only shorten the visible bubble and
// measure the ellipsis too, since it can wrap onto a new line.
func fitTooltip(s string, width, maxHeight int) (string, int) {
	if h, fits := measureWrap(width, 14, s); fits && h <= maxHeight {
		return s, h
	}
	r := []rune(s)
	lo, hi := 0, len(r)
	for lo+1 < hi {
		mid := lo + (hi-lo)/2
		test := strings.TrimRight(string(r[:mid]), " \r\n\t") + "…"
		if h, fits := measureWrap(width, 14, test); fits && h <= maxHeight {
			lo = mid
		} else {
			hi = mid
		}
	}
	// Prefer an intact word. A long device ID has no spaces and must
	// still make progress, so fall back to the measured rune boundary.
	if lo > 0 && lo < len(r) && !strings.ContainsRune(" \r\n\t", r[lo]) {
		for j := lo - 1; j > max(0, lo-32); j-- {
			if strings.ContainsRune(" \r\n\t", r[j]) {
				lo = j
				break
			}
		}
	}
	out := strings.TrimRight(string(r[:lo]), " \r\n\t") + "…"
	return out, min(maxHeight, wrappedHeight(width, 14, out))
}

// F1 pages through clipped tips without activating the underlying control.
// Offsets refer to the original UTF-8 string. A different tip starts at zero.
type tipPages struct {
	full         string
	offset, next int
}

var tipView tipPages

func (p *tipPages) layout(full string, width, height int) (string, int, string) {
	if p.full != full {
		*p = tipPages{full: full}
	}
	remaining := full[p.offset:]
	if p.offset == 0 {
		if h, fits := measureWrap(width, 14, remaining); fits && h <= height {
			p.next = 0
			return remaining, h, ""
		}
	}
	shown, h := fitTooltip(remaining, width, height-24)
	if shown == remaining {
		p.next = 0
		return shown, h, "F1  ·  Back to start"
	}
	rest := strings.TrimLeft(remaining[len(strings.TrimSuffix(shown, "…")):], " \t\r\n")
	p.next = len(full) - len(rest)
	if p.next <= p.offset || rest == "" {
		p.next = 0
		return shown, h, "F1  ·  Back to start"
	}
	return shown, h, "F1  ·  More"
}

func row(a, b string, fn func()) {
	col := card
	if fn != nil && over(X, Y, B, 66) {
		col = raised
	}
	box(X, Y, B, 66, 10, col, edge)
	if contrast.active && col == raised {
		fill(X+6, Y+10, 3, 46, indicator)
	}
	label(X+18, Y+6, B-52, 26, 16, 600, white, a)
	label(X+18, Y+32, B-52, 24, 14, 400, light, b)
	if fn != nil {
		center(X+B-42, Y, 32, 66, 24, 400, blue, "›")
	}
	nextAction = "row:" + a
	add(X, Y, B, 66, fn, b)
	Y += 76
}
func chips(options []string, value *string) {
	x := X
	for _, s := range options {
		w := len(s)*7 + 30
		if x+w > X+B {
			Y += 41
			x = X
		}
		col, txt, b := side, light, edge
		if *value == s {
			col, txt, b = 0x263962, blue, 0x506ba3
			if contrast.active {
				col, txt = selectedSurface, selectedText
			}
		} else if over(x, Y, w, 32) {
			col = raised
		}
		box(x, Y, w, 32, 9, col, b)
		if contrast.active && col == raised {
			fill(x+10, Y+27, w-20, 2, indicator)
		}
		center(x, Y, w, 32, 13, 600, txt, s)
		describe("chip:"+s, "radio button", s+" filter", "", true, *value == s)
		nextAction = "chip:" + s
		add(x, Y, w, 32, func() { *value = s; scroll = 0 }, "")
		x += w + 7
	}
	Y += 50
}

var nav = []string{"Home", "Optimize", "Conveniences", "Extreme", "Timers", "Power", "Games", "Drivers", "Network", "Security", "Benchmarks", "Cleanup", "Diagnostics", "Recovery"}
var subtitles = map[string]string{
	"Extreme":      "Opt-in experiments. Test one change at a time.",
	"Timers":       "Timer resolution and 1 ms wake-up test",
	"Cleanup":      "Quarantine temporary files or optimize a drive.",
	"Home":         "Your computer at a glance",
	"Optimize":     "Check saved values and queue changes for review.",
	"Power":        "Compare AC policies and manage your NVME plan.",
	"Games":        "Optimize for Fortnite or prepare a temporary power session.",
	"Drivers":      "Installed packages and device status reported by Windows.",
	"Network":      "Check latency, game traffic priority and update sharing.",
	"Security":     "Microsoft Defender settings and protection status.",
	"Conveniences": "Everyday settings for files, input, appearance and the taskbar.",
	"Benchmarks":   "Measure frame pacing with real PresentMon captures.",
	"Recovery":     "Restore exactly what NVME changed, newest first.",
	"Diagnostics":  "Read-only system inventory and activity samples.",
	"Review":       "Check original values, warnings and heat impact before applying.",
	"Profiles":     "Choose a starting point. Review each difference before applying.",
}
var X, Y, B, scroll, limit int

func screen() {
	resetHits()
	clipped = false
	sw = 204
	if W < 1030 {
		sw = 168
	}
	if W < 835 {
		sw = 68
	}
	top = 100
	bottom = Height - 40
	X = sw + 28
	B = W - X - 28
	Y = top + 8 - scroll
	fill(0, 0, W+2, Height+2, bg)
	fill(0, 0, sw, Height, side)
	fill(sw, 0, 1, Height, 0x272e49)
	drawSymbol("Brand", nil, 15, 23, white)
	if sw > 100 {
		label(64, 19, sw-68, 49, 25, 800, white, "NVME")
	}
	ny := 95
	step := min(50, (Height-193)/len(nav))
	for _, n := range nav {
		sel := n == page || page == "Review" && n == "Optimize"
		col := muted
		if sel {
			fill := 0x28345a
			col = white
			if contrast.active {
				fill, col = selectedSurface, selectedText
			}
			box(12, ny, sw-24, step-4, 10, fill, 0x374873)
			if !contrast.active {
				box(12, ny+9, 4, step-22, 2, rose, rose)
			}
		} else if over(12, ny, sw-24, step-4) {
			border := raised
			if contrast.active {
				border = edge
			}
			box(12, ny, sw-24, step-4, 10, raised, border)
			col = white
		}
		icon(n, 24, ny+(step-24)/2, col)
		if sw > 100 {
			label(55, ny-2, sw-64, step, 15, 600, col, n)
		}
		tip := ""
		if sw <= 100 {
			tip = n
		}
		scope, nextAction = "nav", n
		describe(n, "button", n, "", true, sel)
		add(12, ny, sw-24, step-4, func() { goPage(n) }, tip)
		ny += step
	}
	scope = ""
	if sw > 100 {
		box(14, Height-85, sw-28, 66, 12, card, edge)
		label(27, Height-79, sw-52, 26, 14, 600, white, role)
		label(27, Height-53, sw-52, 23, 12, 400, muted, "NVME   •   v1.5.4")
	}
	label(X, 16, B-295, 39, 29, 700, white, page)
	label(X, 59, B-5, 24, 15, 400, muted, subtitles[page])
	scope = "head"
	if page == "Security" || page == "Network" && (filter == "Game QoS" || filter == "Peer sharing") {
		var refresh func()
		caption := "Refresh status"
		if !busy && !scanning {
			refresh = scan
		} else if scanning {
			caption = "Checking…"
		}
		button(W-187, 16, 160, 41, caption, false, refresh)
	} else if page == "Timers" {
		button(W-187, 16, 160, 41, "Benchmarks", false, func() { goPage("Benchmarks") })
	} else {
		describe("review", "button", "Review changes", fmt.Sprintf("%d queued", len(selected)), true, false)
		nextAction = "review"
		button(W-187, 16, 160, 41, fmt.Sprintf("Review changes  %d", len(selected)), true, func() { goPage("Review") })
		if page != "Review" {
			button(W-300, 16, 101, 41, "Profiles", false, func() { goPage("Profiles") })
		}
	}
	fill(sw+1, top-9, W-sw, 1, 0x252d49)
	clip(sw+1, top, W-sw-1, bottom-top)
	clipped = true
	scope = ""
	content()
	unclip()
	clipped = false
	limit = max(0, Y+scroll-bottom+18)
	if scroll > limit {
		scroll = limit
		redraw()
	}
	if limit > 0 {
		pos, h, _ := grip()
		c := 0x6477ab
		if dragging || scrollRail(mx, my) {
			c = blue
			pointer = true
		}
		box(W-15, top, 8, bottom-top, 4, side, side)
		c = markColor(c)
		box(W-15, pos, 8, h, 4, c, c)
		// The sidebar edge is a second, draggable position indicator.
		box(sw-3, pos, 5, h, 3, c, c)
	}
	fill(sw+1, bottom, W-sw, 41, side)
	c := green
	if scanning || busy || stale || snap.Error != "" || snap.History.Pending() {
		c = gold
	}
	c = markColor(c)
	box(sw+22, bottom+16, 9, 9, 5, c, c)
	s := status
	if page != "Cleanup" && strings.HasPrefix(s, "Temporary file") {
		s = "Last system check   •   " + lastScan
	}
	if snap.Error != "" {
		s = snap.Error
	} else if session != "" {
		s = "Temporary game session active • Games to restore"
	} else if !busy && snap.History.Pending() {
		s = "Recovery required • check unresolved changes"
	} else if stale {
		s = "Hardware changed • rescan before applying"
	}
	label(sw+42, bottom, W-sw-200, 40, 13, 500, light, s)
	scope, nextAction = "footer", "status"
	add(sw+35, bottom, W-sw-200, 40, nil, s)
	act := "Rescan"
	if timerCancel != nil {
		act = "Cancel test"
	}
	if scanning {
		act = "Cancel scan"
	}
	center(W-141, bottom, 125, 40, 14, 600, blue, act)
	nextAction = act
	add(W-141, bottom, 125, 40, func() {
		if timerCancel != nil {
			timerCancel()
		} else if scanning {
			cancelScan()
		} else if !busy {
			scan()
		}
	}, "")
	scope = ""
	if detail != "" {
		resetHits()
		scope = "modal:" + detail
		dimBackground()
		nextAction = "backdrop"
		add(0, 0, W, Height, func() { detail = "" }, "")
		hits[len(hits)-1].skip = true
		nextAction = "panel"
		add((W-min(706, W-42))/2, (Height-min(484, Height-22))/2, min(706, W-42), min(484, Height-22), func() {}, "")
		hits[len(hits)-1].skip = true
		modal(engine.Lookup(detail))
	}
	scope = ""
	restoreFocus()
	tx, ty := mx, my
	if focus >= 0 {
		a := hits[focus]
		if a.body {
			clip(sw+1, top, W-sw-1, bottom-top)
		}
		focusOutline(a)
		if a.body {
			unclip()
		}
		if keyboardMode {
			tooltip = ""
		}
		if keyboardMode && a.tip != "" && (!a.body || inView(a)) {
			tooltip, tx, ty = a.tip, a.x, a.y+a.h-18
		}
	}
	if tooltip == "" {
		tipView = tipPages{}
	} else {
		w := min(W-30, max(65, min(505, 24+len([]rune(tooltip))*8)))
		x := max(10, min(W-w-10, tx+12))
		y := ty + 21
		shown, contentHeight, hint := tipView.layout(tooltip, w-20, Height-36)
		h := contentHeight + 16
		if hint != "" {
			h += 24
		}
		if y+h > Height {
			y = max(10, ty-h-12)
			if keyboardMode && focus >= 0 {
				y = max(10, hits[focus].y-h-8)
			}
		}
		y = max(10, min(Height-h-10, y))
		box(x, y, w, h, 9, 0x374472, 0x6378b4)
		wrap(x+10, y+8, w-20, contentHeight, 14, white, shown)
		if hint != "" {
			label(x+10, y+h-30, w-20, 22, 13, 600, white, hint)
		}
	}
}
func modal(i engine.Item) {
	w := min(706, W-42)
	h := min(484, Height-22)
	x := (W - w) / 2
	y := (Height - h) / 2
	box(x-4, y-4, w+8, h+8, 23, 0x0b0d20, 0x0b0d20)
	box(x, y, w, h, 20, 0x233059, 0x6b82bf)
	icon(i.Group, x+27, y+34, 0xc3dbff)
	label(x+64, y+15, w-124, 35, 22, 700, white, i.Title)
	label(x+65, y+49, w-115, 22, 14, 600, 0xcadaff, i.Group)
	center(x+w-56, y+17, 42, 40, 26, 500, white, "×")
	describe("close", "button", "Close details for "+i.Title, valueText(i), true, false)
	nextAction = "close"
	add(x+w-60, y+12, 50, 50, func() { detail = "" }, "")
	wrap(x+25, y+85, w-48, 48, 16, white, i.Info)
	fill(x+26, y+134, w-52, 1, 0x435988)
	box(x+24, y+149, w-48, 64, 10, 0x1b2546, 0x52659b)
	icon("Warn", x+37, y+169, gold)
	wrap(x+70, y+160, w-106, 47, 15, white, i.Warning)
	label(x+25, y+219, w-50, 25, 15, 600, white, thermal(i))
	label(x+25, y+245, w-50, 25, 14, 500, 0xdce4ff, i.Scope())
	state := snap.States[i.ID]
	mechanism := i.Mechanism()
	if i.Game() {
		mechanism = state.Binding
	}
	wrap(x+25, y+275, w-50, 46, 13, 0xdce4ff, mechanism)
	add(x+25, y+275, w-50, 42, nil, mechanism)
	summary := reading(i) + "    /    Target  " + targetText(i)
	if state.Reason != "" {
		summary = state.Reason
	}
	if i.Auto() && state.Reason == "" && (i.Kind == "AC" || i.Kind == "Plan") && snap.States["create"].Reason != "" {
		summary = snap.States["create"].Reason
	}
	if state.Reason != "" {
		wrap(x+25, y+319, w-50, 52, 15, white, summary)
	} else {
		label(x+25, y+319, w-50, 26, 15, 600, white, summary)
	}
	if i.Auto() && state.Value != "" && state.Reason == "" {
		undo := undoLabel(i, state.Value)
		if state.Value == engine.Target(i, snap.Scheme) || liveDefault(i) {
			undo = "Already configured. NVME has no change to undo."
		}
		if snap.History.Owned(i.ID) {
			for _, b := range snap.History.Batches {
				for _, c := range b.Changes {
					if c.ID == i.ID && !c.Restored {
						undo = undoLabel(i, c.Before)
					}
				}
			}
			if legacyHover(i) {
				undo = "Restore the earlier 200 ms change before setting 0 ms."
			} else if state.Value != engine.Target(i, snap.Scheme) {
				undo = "Changed outside NVME. Review the conflict in Recovery."
			}
		}
		label(x+25, y+347, w-48, 25, 14, 400, white, undo)
	}
	ok, msg := detectedDelay(i)
	clr := 0xdce4ff
	if ok {
		clr = green
	}
	wrap(x+25, y+378, w-52, 42, 14, clr, msg)
	flags(i, x+26, y+h-42)
	if legacyHover(i) {
		button(x+w-175, y+h-52, 150, 37, "Undo 200 ms", false, func() { detail = ""; restoreID("hover") })
	} else if canPick(i) {
		label(x+w-204, y+h-52, 117, 37, 14, 600, white, map[bool]string{true: "Queued", false: "Not queued"}[selected[i.ID]])
		hint := "Queue this setting for review"
		if selected[i.ID] {
			hint = "Remove this setting from review"
		}
		describeQueueToggle(i)
		toggle(x+w-72, y+h-45, selected[i.ID], hint, func() { pick(i.ID) })
	} else {
		label(x+w-161, y+h-51, 144, 36, 14, 600, white, stateLabel(i))
	}
}
