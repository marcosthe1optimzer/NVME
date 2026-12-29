package main

import (
	"nvme/internal/engine"
	"nvme/internal/platform"
	"strings"
	"testing"
)

func TestReportedVsQueued(t *testing.T) {
	old, oldQ, wasStale := snap, selected, stale
	defer func() { snap = old; selected = oldQ; stale = wasStale }()
	stale = false
	selected = map[string]bool{}
	snap = platform.Snapshot{States: map[string]engine.State{}, Live: map[string]string{}}
	for _, i := range engine.Catalog {
		if i.Kind == "Plan" || i.Kind == "Create" {
			continue
		}
		snap.States[i.ID] = engine.State{Value: i.Target}
		if !matchesTarget(i) || canPick(i) {
			t.Fatal(i.ID)
		}
		before := reading(i)
		selected[i.ID] = true
		if reading(i) != before {
			t.Fatal("queued state changed reading", i.ID)
		}
		delete(selected, i.ID)
		snap.States[i.ID] = engine.State{Value: i.Target, Reason: "policy"}
		if matchesTarget(i) || canPick(i) || stateLabel(i) != "Policy restricted" {
			t.Fatal(i.ID)
		}
		snap.States[i.ID] = engine.State{}
		if matchesTarget(i) || canPick(i) || reading(i) != "Unknown" {
			t.Fatal(i.ID)
		}
	}
	i := engine.Lookup("hover")
	snap.States["hover"] = engine.State{Value: "0"}
	snap.Live["hover"] = "400"
	if !strings.Contains(reading(i), "400 ms") || matchesTarget(i) || stateLabel(i) != "Saved • pending" {
		t.Fatal(reading(i))
	}
	if ok, _ := detectedDelay(i); ok {
		t.Fatal("unverified change")
	}
	snap.Live["hover"] = "0"
	if !matchesTarget(i) {
		t.Fatal("matched live and saved")
	}
	snap.States["hover"] = engine.State{Value: engine.Missing}
	if !matchesTarget(i) || canPick(i) || stateLabel(i) != "Live default" {
		t.Fatal("missed effective Windows default")
	}
	stale = true
	if matchesTarget(i) || reading(i) != "Rescan needed" {
		t.Fatal("stale matches")
	}
}
func TestRescanInvalidation(t *testing.T) {
	old, oldQ := snap, selected
	defer func() { snap = old; selected = oldQ }()
	snap = platform.Snapshot{Active: "a", States: map[string]engine.State{"game": {Value: "0"}}, Live: map[string]string{"hover": "400"}}
	selected = map[string]bool{"max": true, "hover": true, "capture": true, "game": true}
	acceptSnapshot(platform.Snapshot{Active: "b", States: map[string]engine.State{"game": {Value: "1"}}, Live: map[string]string{"hover": "200"}})
	if len(selected) != 1 || !selected["capture"] {
		t.Fatal(selected)
	}
}
func TestSurfaceCoverage(t *testing.T) {
	for _, k := range []surfaceKey{{320, 165, 17, 1, 0x1b213b, 0x30395e}, {105, 35, 11, 2, 0xff2288, 0xee4488}, {24, 24, 12, 1, 0x777777, 0x777777}} {
		p := make([]uint32, k.w*k.h)
		rasterSurface(k, p)
		partial := 0
		for y := 0; y < k.h; y++ {
			for x := 0; x < k.w; x++ {
				v := p[y*k.w+x]
				a := v >> 24
				if v != p[y*k.w+k.w-1-x] || v != p[(k.h-1-y)*k.w+x] {
					t.Fatal("asymmetric")
				}
				if a != 0 && a != 255 {
					partial++
				}
				if v&255 > a || (v>>8)&255 > a || (v>>16)&255 > a {
					t.Fatal("invalid alpha")
				}
			}
		}
		if partial < 4 || p[0] != 0 || p[k.h/2*k.w+k.w/2] != uint32(k.fill)|0xff000000 {
			t.Fatal(k, partial)
		}
	}
}
