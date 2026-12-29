package main

import (
	"nvme/internal/engine"
	"nvme/internal/platform"
	"strings"
	"testing"
)

func TestSemanticsDisabledQueuedAndRescan(t *testing.T) {
	oldSnap, oldSelected, oldStale, oldBusy, oldPage := snap, selected, stale, busy, page
	oldCur, oldFocus, oldTrail := cur, focus, trail
	defer func() {
		resetHits()
		snap, selected, stale, busy, page = oldSnap, oldSelected, oldStale, oldBusy, oldPage
		cur, focus, trail = oldCur, oldFocus, oldTrail
	}()
	stale, busy, page, trail = false, false, "Optimize", tabTrail{}
	selected = map[string]bool{}
	snap = platform.Snapshot{Live: map[string]string{}, States: map[string]engine.State{
		"hover": {Value: "400"}, "game": {Value: engine.Missing},
	}}
	frame := func(ids ...string) {
		resetHits()
		for _, id := range ids {
			i := engine.Lookup(id)
			scope = id
			describeTweak(i)
			if canPick(i) {
				nextAction = "queue"
				add(0, 0, 10, 10, func() { pick(id) }, "")
			}
		}
		scope = ""
	}
	key := func(id string) string { return page + "\x00" + id + "\x00queue" }
	meta := func(id string) semantic {
		for _, s := range semantics {
			if s.id == key(id) {
				return s
			}
		}
		t.Fatal("no metadata", id)
		return semantic{}
	}

	selected["hover"] = true
	frame("hover")
	m := meta("hover")
	if !m.selected || !m.enabled || !strings.HasPrefix(m.name, "Remove ") || !strings.Contains(m.description, "400") {
		t.Fatal("queued metadata", m)
	}
	cur, focus = key("hover"), find(hits, key("hover"))
	if focus < 0 {
		t.Fatal("fixture has no hover button")
	}

	// A rescan restricts hover while another button takes its place.
	delete(selected, "hover")
	snap.States["hover"] = engine.State{Value: "400", Reason: "policy"}
	frame("hover", "game")
	restoreFocus()
	activate()
	if focus != -1 || cur != "" || selected["game"] || selected["hover"] {
		t.Fatal("focus or activation moved to another target", cur, selected)
	}
	if meta("hover").enabled || find(hits, key("hover")) != -1 {
		t.Fatal("disabled control is reachable")
	}
	if find(hits, key("game")) < 0 {
		t.Fatal("fixture has no replacement button")
	}
}

// The real frame is the source of truth, including modal isolation and
// disabled controls with no keyboard or pointer hit.
func checkSemantics(t *testing.T) {
	t.Helper()
	seen := make(map[string]bool)
	for _, m := range semantics {
		if m.name == "" || m.role == "" || seen[m.id] {
			t.Fatalf("incomplete or duplicate metadata %+v", m)
		}
		seen[m.id] = true
		j, ok := byID[m.id]
		if m.enabled != ok || (ok && (hits[j].skip || hits[j].fn == nil || hits[j].id != m.id)) {
			t.Fatalf("wrong action state on %s for %+v", page, m)
		}
		if detail != "" && !strings.HasPrefix(m.id, page+"\x00modal:"+detail+"\x00") {
			t.Fatal("modal metadata leaked", m)
		}
	}
}
func semanticAt(t *testing.T, suffix string) semantic {
	t.Helper()
	for _, m := range semantics {
		if m.id == page+"\x00"+suffix {
			return m
		}
	}
	t.Fatalf("no metadata for %q on %s", suffix, page)
	return semantic{}
}

func testDrawnRescan(t *testing.T, frame func(), set func(string), key func(H, bool)) {
	t.Helper()
	prev, oldSelected, oldFilter := snap, selected, filter
	defer func() { snap, selected, filter = prev, oldSelected, oldFilter; trail.clear(); cur, focus = "", -1 }()
	selected = map[string]bool{}
	snapshot := func(reason string) platform.Snapshot {
		return platform.Snapshot{
			States: map[string]engine.State{"hover": {Value: "400", Reason: reason}, "game": {Value: engine.Missing}},
			Live:   map[string]string{"hover": "200"},
		}
	}
	acceptSnapshot(snapshot(""))
	frame()
	if !semanticAt(t, "\x00chip:All").selected || semanticAt(t, "\x00chip:Applied").selected || semanticAt(t, "\x00search").role != "edit" {
		t.Fatal("wrong filter or search metadata")
	}
	set("hover\x00queue")
	key(32, false)
	proc(0, 0x101, 32, 0)
	frame()
	m := semanticAt(t, "hover\x00queue")
	if !m.enabled || !m.selected || !strings.HasPrefix(m.name, "Remove Mouse hover delay") || !strings.Contains(m.description, "200 ms") || !strings.Contains(m.description, "400 ms") || !strings.Contains(m.description, "Queued  0 ms") || semanticAt(t, "head\x00review").description != "1 queued" {
		t.Fatal("drawn queue metadata", m)
	}
	acceptSnapshot(snapshot("policy detected or access restricted"))
	frame()
	m = semanticAt(t, "hover\x00queue")
	if m.enabled || m.selected || find(hits, m.id) != -1 || focus != -1 || cur != "" || !semanticAt(t, "game\x00queue").enabled || semanticAt(t, "head\x00review").description != "0 queued" {
		t.Fatal("restricted control retained after scan", m, cur)
	}
	key(13, false)
	proc(0, 0x101, 13, 0)
	if len(selected) != 0 || detail != "" {
		t.Fatal("Enter reached a different control")
	}
	acceptSnapshot(snapshot(""))
	filter = "Available"
	frame()
	set("hover\x00queue")
	acceptSnapshot(snapshot("policy detected or access restricted"))
	frame()
	key(13, false)
	proc(0, 0x101, 13, 0)
	if len(selected) != 0 || focus != -1 || detail != "" || find(hits, m.id) != -1 {
		t.Fatal("filter removal inherited focus")
	}
	for _, m := range semantics {
		if strings.Contains(m.id, "\x00hover\x00") {
			t.Fatal("removed metadata", m)
		}
	}
	t.Log("Drawn filter, card, queue, header and disabled controls agree after accepted scan results")
}

func TestMetadataOmitsStaleAndPlanIDs(t *testing.T) {
	before, old := snap, stale
	defer func() { snap, stale = before, old }()
	snap = platform.Snapshot{States: map[string]engine.State{"plan": {Value: "private-plan-id"}, "hover": {Value: "400"}}, Live: map[string]string{"hover": "200"}}
	stale = false
	if got := valueText(engine.Lookup("plan")); strings.Contains(got, "private-plan-id") {
		t.Fatal("exposed plan ID")
	}
	stale = true
	if got := valueText(engine.Lookup("hover")); strings.Contains(got, "400") || strings.Contains(got, "200") || !strings.Contains(got, "Rescan") {
		t.Fatal(got)
	}
}

func testTipPaging(t *testing.T) {
	t.Helper()
	saved := tipView
	defer func() { tipView = saved }()
	for _, sample := range []string{strings.Repeat("page through this message ", 14) + "end", strings.Repeat("📂分段abcdef", 13), strings.Repeat("1234567890\n", 18) + "End"} {
		tipView = tipPages{}
		oldID, oldPage := cur, page
		for n := 0; ; n++ {
			shown, h, hint := tipView.layout(sample, 185, 96)
			if n >= 60 || hint == "" || h+24 > 96 || !strings.HasPrefix(sample[tipView.offset:], strings.TrimSuffix(shown, "…")) {
				t.Fatal("tooltip paging", n, shown, h, hint)
			}
			next := tipView.next
			if next == 0 && shown != sample[tipView.offset:] {
				t.Fatal("lost text at end", shown)
			}
			if next > 0 && strings.HasPrefix(sample, "page through") && sample[next-1] != ' ' {
				t.Fatal("split a short word", shown)
			}
			if next > 0 && strings.TrimSpace(sample[tipView.offset:next]) != strings.TrimSuffix(shown, "…") {
				t.Fatal("dropped characters on page", n)
			}
			if next != 0 && next <= tipView.offset {
				t.Fatal("stalled paging")
			}
			proc(0, 0x100, 0x70, 0)
			proc(0, 0x100, 0x70, 1<<30)
			if tipView.offset != next || cur != oldID || page != oldPage {
				t.Fatal("F1 changed focus or skipped a page")
			}
			if next == 0 {
				break
			}
		}
		tipView.offset = 2
		shown, _, hint := tipView.layout("New tip", 185, 96)
		if shown != "New tip" || hint != "" || tipView.offset != 0 {
			t.Fatal("kept previous tooltip position")
		}
	}
}
func testReadingWrap(t *testing.T) {
	t.Helper()
	previous, oldSnap, oldStale := contrast, snap, stale
	defer func() { setContrast(previous); snap, stale = oldSnap, oldStale }()
	stale = false
	setContrast(contrastPalette{true, 0, 0xffffff, 0xffff00, 0, 0x888888})
	snap = platform.Snapshot{States: map[string]engine.State{"hover": {Value: "400"}}, Live: map[string]string{"hover": "200"}}
	for _, width := range []int{340, 460} {
		status := statusFor(engine.Lookup("hover"), width)
		h, fit := measureFontWrap(width-36, 14, 600, "Segoe UI Semibold", status.value)
		if !fit || h > status.height || !strings.Contains(status.value, "Differs") || !strings.Contains(status.value, "Live  200 ms") || !strings.Contains(status.value, "Saved  400 ms") {
			t.Fatal("narrow contrast value", width, h, status)
		}
	}
	if readingHeight(304, strings.Repeat("Saved value ", 6)) <= 27 {
		t.Fatal("long value did not reflow")
	}
}
