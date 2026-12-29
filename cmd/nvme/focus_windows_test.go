package main

import (
	"fmt"
	"math"
	"nvme/internal/engine"
	"nvme/internal/platform"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestTraversal(t *testing.T) {
	l := []hit{{skip: true}, {id: "a"}, {id: "b"}}
	if step(l, -1, false) != 1 || step(l, -1, true) != 2 || step(l, 2, false) != 1 || step(nil, -1, true) != -1 {
		t.Fatal("order")
	}
	if reveal(700, 100, 100, 600, 0, 1000) != 204 || reveal(20, 50, 100, 600, 300, 1000) != 216 {
		t.Fatal("reveal")
	}
}
func TestStaleAndReturn(t *testing.T) {
	oh, of, oc, od, oo := hits, focus, cur, detail, opener
	defer func() { hits, focus, cur, detail, opener = oh, of, oc, od, oo }()
	n := 0
	hits, focus, cur, detail = []hit{{id: "other", fn: func() { n++ }}}, 0, "gone", ""
	activate()
	if n != 0 || find(hits, "gone") != -1 {
		t.Fatal("stale action ran")
	}
	run(hit{id: "card", fn: func() { detail = "x" }})
	run(hit{id: "close", fn: func() { detail = "" }})
	if cur != "card" {
		t.Fatal("modal return", cur)
	}
}
func TestActivationChar(t *testing.T) {
	old := swallow
	defer func() { swallow = old }()
	swallow = 32
	if !eat(32) || eat(32) {
		t.Fatal("space leaked or typing blocked")
	}
}

func TestPrimaryContrastAndOutline(t *testing.T) {
	luminance := func(c int) float64 {
		component := func(x int) float64 {
			v := float64(x&255) / 255
			if v <= .04045 {
				return v / 12.92
			}
			return math.Pow((v+.055)/1.055, 2.4)
		}
		return .2126*component(c>>16) + .7152*component(c>>8) + .0722*component(c)
	}
	for _, bg := range []int{primaryFill, primaryHover} {
		ratio := (luminance(white) + .05) / (luminance(bg) + .05)
		if ratio < 4.5 {
			t.Fatalf("%06x contrast %.3f", bg, ratio)
		}
		t.Logf("%06x contrast %.3f", bg, ratio)
	}
	for _, scale := range []int{1, 2, 3} {
		k := surfaceKey{64 * scale, 38 * scale, 8 * scale, 2 * scale, hollow, white}
		p := make([]uint32, k.w*k.h)
		rasterSurface(k, p)
		if p[0] != 0 || p[k.w/2]>>24 != 255 || p[k.w*(k.h/2)+k.w/2] != 0 {
			t.Fatal("outline covered control or lost border")
		}
	}
}

func TestRevealBoundaries(t *testing.T) {
	if reveal(-44, 800, 100, 600, 300, 1000) != 152 || reveal(-44, 20, 100, 600, 10, 1000) != 0 || reveal(880, 35, 100, 600, 920, 1000) != 1000 {
		t.Fatal("unreachable or out-of-bounds scroll")
	}
}

func TestAmbiguousActions(t *testing.T) {
	oldHits, oldIndex := hits, byID
	defer func() { hits, byID = oldHits, oldIndex }()
	hits, byID = nil, make(map[string]int)
	for range 2 {
		nextAction = "same"
		add(0, 0, 0, 0, func() { t.Fatal("ambiguous action") }, "")
	}
	if find(hits, hits[0].id) != -1 || step(hits, -1, false) != -1 {
		t.Fatal("duplicate action acquired keyboard focus")
	}
}

// Use the production GDI layout and window message handler in memory. No
// discovery, storage access, shell operation or system change is involved.
func TestKeyboardLayout(t *testing.T) {
	if os.Getenv("NVME_FIXTURE") != "1" {
		t.Skip("set NVME_FIXTURE=1 for the Windows drawing fixture")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldPage, oldFilter, oldQuery, oldDetail, oldDir := page, filter, query, detail, dir
	oldSnap, oldSelected, oldSystems, oldReport, oldDrivers := snap, selected, systemStates, report, drivers
	oldDPI, oldWidth, oldHeight, oldScanned, oldLoading := dpi, W, Height, scanned, loadingRuns
	oldFile, oldExpanded := focusedFile, expandedPlan
	oldGame, oldTrail := captureGame, trail
	oldRows := driverRows
	defer func() { driverRows = oldRows }()
	trail = tabTrail{}
	defer func() { captureGame, trail = oldGame, oldTrail }()
	oldContrast := contrast
	defer func() { setContrast(oldContrast) }()
	oldStatus := status
	status = "Read-only fixture"
	defer func() { status = oldStatus }()
	defer func() {
		resetHits()
		page, filter, query, detail, dir = oldPage, oldFilter, oldQuery, oldDetail, oldDir
		snap, selected, systemStates, report, drivers = oldSnap, oldSelected, oldSystems, oldReport, oldDrivers
		dpi, W, Height, scanned, loadingRuns = oldDPI, oldWidth, oldHeight, oldScanned, oldLoading
		focusedFile, expandedPlan = oldFile, oldExpanded
		scroll, limit, focus, cur, opener, keyboardMode, editing = 0, 0, -1, "", "", false, false
		swallow, heldAction = 0, 0
	}()
	dir, loadingRuns, scanned = "fixture", false, true
	setDrivers(nil)
	report = platform.TempReport{}
	snap = platform.Snapshot{States: map[string]engine.State{}, Live: map[string]string{}}
	snap.Plans = []platform.Plan{{ID: "one", Name: "Same"}, {ID: "two", Name: "Same"}}
	selected = map[string]bool{}
	systemStates = platform.SystemSnapshot{}
	for _, i := range engine.Catalog {
		snap.States[i.ID] = engine.State{Value: engine.Missing}
	}
	for _, c := range platform.SystemChoices() {
		systemStates[c.ID] = platform.SystemView{Status: "Ready", Arg: "--system-set-" + c.ID}
	}
	snap.States["hover"] = engine.State{Value: "400"}
	for j := range 500 {
		drivers = append(drivers, platform.Driver{ID: fmt.Sprintf("pci-%04d", j), Name: "Adapter", Class: "Display", Present: "true", Code: "0", Status: "OK"})
	}
	for j := range 10000 {
		report.Files = append(report.Files, platform.TempFile{Name: fmt.Sprintf("item-%04d.tmp", j), Source: "C:\\Temp", Size: int64(j)})
	}
	setDrivers(drivers)
	W, Height, dpi = 1112, 717, 96
	dc = g("CreateCompatibleDC", 0)
	bmp := g("CreateBitmap", 2600, 1700, 1, 32, 0)
	old := g("SelectObject", dc, bmp)
	if dc == 0 || bmp == 0 || old == 0 {
		t.Fatal("GDI setup failed")
	}
	g("SetBkMode", dc, 1)
	defer func() {
		g("SelectObject", dc, old)
		g("DeleteObject", bmp)
		g("DeleteDC", dc)
		dc = 0
		sweepSurfaces(true)
		sweepText()
		sweepText()
		freeSymbols()
		for k, f := range fonts {
			g("DeleteObject", f)
			delete(fonts, k)
		}
	}()
	frame := func() {
		t.Helper()
		for pass := 0; pass < 3; pass++ {
			previous := scroll
			base := len(live)
			screen()
			sweepSurfaces(false)
			sweepText()
			clear(live[base:])
			live = live[:base]
			if scroll == previous {
				break
			}
			if pass == 2 {
				t.Fatalf("scroll did not settle on %s", page)
			}
		}
		checkSemantics(t)
		for _, a := range hits {
			if a.skip && detail == "" {
				t.Fatalf("ambiguous %s control %q", page, a.id)
			}
			if detail != "" && !strings.Contains(a.id, "\x00modal:"+detail+"\x00") {
				t.Fatalf("modal leaked %q", a.id)
			}
		}
		if focus >= 0 && hits[focus].body && !inView(hits[focus]) {
			t.Fatalf("hidden focus %q on %s at %d, offset %d", cur, page, hits[focus].y, scroll)
		}
	}
	open := func(s string) {
		trail.clear()
		page, filter, scroll, query, detail, focus, cur, opener, editing = s, "All", 0, "", "", -1, "", "", false
		frame()
	}
	for _, s := range append(append([]string{}, nav...), "Profiles", "Review") {
		open(s)
	}
	t.Log("All pages rendered with unique controls")
	for _, pal := range []contrastPalette{
		{true, 0, 0xffffff, 0xffff00, 0, 0x888888},
		{true, 0xffffff, 0, 0x113366, 0xffffff, 0x565656},
	} {
		setContrast(pal)
		if len(glyphs)+len(symbols)+len(surfaces) != 0 {
			t.Fatal("obsolete palette cache")
		}
		open("Optimize")
		// Read the actual pixels from the offscreen Windows DC.
		for _, sample := range []struct{ x, y, want int }{
			{5, 5, pal.window}, {W - 170, 35, pal.selection}, {X + 12, 127, pal.window},
		} {
			if v := g("GetPixel", dc, px(sample.x), px(sample.y)); v != rgb(sample.want) {
				t.Fatalf("pixel %d,%d = %x want %x", sample.x, sample.y, v, rgb(sample.want))
			}
		}
		if ink(blue) != pal.ink || ink(selectedText) != pal.selectedInk || ink(disabledText) != pal.disabled {
			t.Fatal("incorrect system text roles")
		}
		// Compare hovered controls against the palette itself, so neither
		// white-on-white nor black-on-black regressions can pass.
		func() {
			oldX, oldY := mx, my
			defer func() { mx, my = oldX, oldY }()
			for _, suffix := range []string{"\x00nav\x00Home", "\x00chip:Available"} {
				found := false
				for _, a := range hits {
					if !strings.HasSuffix(a.id, suffix) {
						continue
					}
					found = true
					mx, my = a.x+a.w/2, a.y+a.h/2
					frame()
					probeY := a.y
					if strings.HasSuffix(suffix, "Available") {
						probeY += 27
					}
					if got := g("GetPixel", dc, px(mx), px(probeY)); got != rgb(pal.ink) {
						t.Fatalf("hover %q at %d,%d is %x, expected %x", suffix, mx, probeY, got, rgb(pal.ink))
					}
					break
				}
				if !found {
					t.Fatalf("missing hover test control %q", suffix)
				}
			}
			oldYPos := Y
			Y = 300
			mx, my = X+8, Y+30
			row("Item", "Details", func() {})
			if got := g("GetPixel", dc, px(X+7), px(my)); got != rgb(pal.ink) {
				t.Fatal("missing row hover mark", got)
			}
			Y = oldYPos
		}()
		detail = "hover"
		frame()
		open("Games")
	}
	setContrast(contrastPalette{})
	if ink(blue) != blue {
		t.Fatal("contrast palette remained active")
	}
	t.Log("Dark and light contrast palette fixtures and cache resets passed")

	move := func(back bool) { t.Helper(); tab(back); frame() }
	key := func(k H, repeat bool) {
		f := H(0)
		if repeat {
			f = 1 << 30
		}
		proc(0, 0x100, k, f)
		proc(0, 0x102, k, 0)
	}
	set := func(key string) {
		t.Helper()
		j := find(hits, page+"\x00"+key)
		if j < 0 {
			t.Fatalf("missing %q on %s", key, page)
		}
		focus, cur = j, hits[j].id
		frame()
	}
	testDrawnInventoryRows(t, open, frame)
	open("Optimize")
	testDrawnRescan(t, frame, set, key)
	open("Drivers")
	for range 3 {
		move(true)
	}
	if !strings.Contains(cur, "pci-0499") || scroll == 0 {
		t.Fatal("reverse traversal missed last device", cur)
	}
	setDrivers(drivers[1:])
	frame()
	if !strings.Contains(cur, "pci-0499") {
		t.Fatal("identity changed after rescan")
	}
	setDrivers(drivers[:len(drivers)-1])
	frame()
	if cur != "" || focus != -1 {
		t.Fatal("removed device retained focus")
	}
	move(true)
	if !strings.Contains(cur, "pci-0498") {
		t.Fatal("Shift+Tab skipped the surviving neighbour", cur)
	}
	// Remove the focused device and a sibling, including a paint with
	// empty inventory. An Enter press during this gap must do nothing.
	original := drivers
	setDrivers(nil)
	frame()
	key(13, false)
	setDrivers(original[:len(original)-2])
	frame()
	move(true)
	if !strings.Contains(cur, "pci-0496") {
		t.Fatal("rescan lost the list position", cur)
	}
	setDrivers(original)
	frame()
	setDrivers(append(append([]platform.Driver{}, original[:495]...), original[496:]...))
	frame()
	if cur != "" {
		t.Fatal("unexpected target after removal")
	}
	move(false)
	if !strings.Contains(cur, "pci-0497") {
		t.Fatal("Tab restarted after row vanished", cur)
	}
	a := platform.Driver{Name: "Adapter", Class: "Net", INF: "oem42.inf", Version: "1.0", Provider: "Adapter Group", Date: "2025-01-01"}
	b, c, d, e := a, a, a, a
	b.INF = "oem99.inf"
	c.Version = "2.0"
	d.Provider = "Other"
	e.Date = "2025-09-01"
	setDrivers(platform.JoinDrivers(nil, []platform.Driver{a, a, b, c, d, e}))
	if len(drivers) != 6 {
		t.Fatal("backend duplicate fixture changed")
	}
	open("Drivers")
	filter = "Inactive"
	frame()
	var entries []hit
	for _, h := range hits {
		if strings.Contains(h.id, "\x00device:") {
			entries = append(entries, h)
		}
	}
	if len(entries) != 5 || !strings.Contains(entries[0].tip, "2 identical records") {
		t.Fatal("distinct packages or exact duplicates lost", len(entries))
	}
	for j := len(entries) - 1; j >= 0; j-- {
		if j == len(entries)-1 {
			move(true)
			move(true)
		}
		move(true)
		if cur != entries[j].id {
			t.Fatal("unreachable package", j, cur)
		}
	}
	originalID := cur
	drivers[0], drivers[2] = drivers[2], drivers[0]
	setDrivers(drivers)
	frame()
	if cur != originalID {
		t.Fatal("package changed on reorder")
	}
	open("Benchmarks")
	set("\x00game")
	previous := captureGame
	for range len(titles) {
		prior := captureGame
		key(13, false)
		frame()
		if prior == captureGame || focus < 0 || cur != "Benchmarks\x00\x00game" {
			t.Fatal("game selector lost focus")
		}
	}
	if captureGame != previous {
		t.Fatal("game selector did not cycle")
	}
	open("Cleanup")
	for range 3 {
		move(true)
	}
	if focusedFile == nil || focusedFile.Name != "item-9999.tmp" || len(hits) > 100 {
		t.Fatalf("file list tail %v, %d controls", focusedFile, len(hits))
	}
	for range 3 {
		move(true)
	}
	if focusedFile == nil || focusedFile.Name != "item-9998.tmp" {
		t.Fatal("skipped file")
	}
	report.Files = report.Files[4000:]
	frame()
	if focusedFile == nil || focusedFile.Name != "item-9998.tmp" {
		t.Fatal("file identity lost after rescan")
	}
	report.Files[len(report.Files)-2].Modified++
	frame()
	if focus != -1 {
		t.Fatal("replacement file retained focus")
	}
	t.Log("Reached last of 500 drivers and 10000 temp files. Removal, reorder and replacement checks passed")
	open("Games")
	focusSearch()
	frame()
	if !editing || scroll == 0 || focus < 0 || !hits[focus].field {
		t.Fatal("lower text field not revealed")
	}
	open("Optimize")
	focusSearch()
	frame()
	editing = false
	key(32, false)
	key(32, true)
	proc(0, 0x101, 32, 0)
	if query != "" || !editing {
		t.Fatal("activating space leaked into search")
	}
	key(13, false)
	key(13, true)
	proc(0, 0x101, 13, 0)
	for _, r := range "mouse hover" {
		key(H(r), false)
	}
	frame()
	if query != "mouse hover" || !editing {
		t.Fatal("typing failed", query)
	}
	set("hover\x00card")
	editing = false
	key(13, false)
	frame()
	if m := semanticAt(t, "modal:hover\x00toggle"); m.selected || !strings.Contains(m.name, "Mouse hover delay") {
		t.Fatal("missing modal queue label", m)
	}
	if detail != "hover" || focus != -1 {
		t.Fatal("open details")
	}
	move(false)
	if !strings.HasSuffix(cur, "\x00close") {
		t.Fatal("backdrop selected", cur)
	}
	key(13, true)
	frame()
	if detail == "" {
		t.Fatal("repeat closed details")
	}
	move(true)
	if !strings.HasSuffix(cur, "\x00toggle") {
		t.Fatal("toggle not reachable")
	}
	key(32, false)
	key(32, true)
	frame()
	if !selected["hover"] {
		t.Fatal("held Space did not queue exactly once")
	}
	key(27, false)
	key(27, true)
	frame()
	if detail != "" || !strings.HasSuffix(cur, "\x00card") || query != "mouse hover" {
		t.Fatal("escape return failed")
	}
	move(false)
	if !strings.HasSuffix(cur, "\x00queue") {
		t.Fatal("queue button")
	}
	key(32, false)
	frame()
	if selected["hover"] || !strings.HasSuffix(cur, "\x00queue") {
		t.Fatal("action width changed focus")
	}
	snap.States["hover"] = engine.State{Value: "0"}
	frame()
	key(13, false)
	if focus != -1 || len(selected) != 0 || detail != "" {
		t.Fatal("stale action")
	}
	open("Optimize")
	query = ""
	frame()
	set("hover\x00card")
	for _, scale := range []int{96, 120, 144, 192, 216} {
		dpi = scale
		testTipPaging(t)
		testReadingWrap(t)
		short := "Privacy boost"
		if got, _ := fitTooltip(short, 180, 96); got != short {
			t.Fatalf("unexpected tooltip truncation at %d DPI: %s", scale, got)
		}
		for _, long := range []string{strings.Repeat("Long tip with 漢字 and digits 0123\\r\\n", 80), strings.Repeat("abcdef", 150)} {
			got, h := fitTooltip(long, 180, 96)
			m, fits := measureWrap(180, 14, got)
			if !strings.HasSuffix(got, "…") || len(got) <= len("…") || !strings.HasPrefix(long, strings.TrimSuffix(got, "…")) || h > 96 || m > h || !fits {
				t.Fatalf("tooltip overflow at %d DPI (%d/%d) %.90q", scale, m, h, got)
			}
		}
		for _, size := range [][2]int{{720, 525}, {842, 576}, {1112, 717}} {
			W, Height = size[0], size[1]
			frame()
			if !strings.HasSuffix(cur, "\x00hover\x00card") {
				t.Fatal("identity lost on reflow")
			}
		}
	}
	t.Log("GDI reflow retained the focused card at 100%, 125%, 150%, 200%, 225%")
	wheel(-limit)
	frame()
	if scroll != 0 || cur != "" {
		t.Fatal("manual scroll snapped back")
	}
	open("Review")
	selected = map[string]bool{"hover": true, "history": true}
	frame()
	if m := semanticAt(t, "hover\x00toggle"); !m.selected || !strings.HasPrefix(m.name, "Remove Mouse hover delay") {
		t.Fatal("wrong review toggle description", m)
	}
	set("hover\x00toggle")
	key(32, false)
	frame()
	if focus != -1 || !selected["history"] || selected["hover"] {
		t.Fatal("a different action inherited focus after removal")
	}
	key(13, false)
	if !selected["history"] || detail != "" {
		t.Fatal("activation leaked after queued item removal")
	}
	move(false)
	if strings.Contains(cur, "\x00nav\x00") {
		t.Fatal("review restarted after removal")
	}
	open("Power")
	set("plan:two\x00expand")
	key(13, false)
	frame()
	snap.Active = "two"
	frame()
	if expandedPlan != "two" || !strings.HasSuffix(cur, "plan:two\x00expand") {
		t.Fatal("expanded wrong plan after resort")
	}
}
