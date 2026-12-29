package main

import (
	"nvme/internal/platform"
	"strings"
	"testing"
)

func TestDriverRowMetadata(t *testing.T) {
	oldDrivers, oldRows, oldPage, oldCur, oldFocus, oldTrail := drivers, driverRows, page, cur, focus, trail
	defer func() {
		resetHits()
		drivers, driverRows, page, cur, focus, trail = oldDrivers, oldRows, oldPage, oldCur, oldFocus, oldTrail
	}()
	page, trail = "Drivers", tabTrail{}
	opened := ""
	// Models driverPage and row without drawing.
	frame := func(records ...platform.Driver) {
		resetHits()
		setDrivers(records)
		for _, e := range driverRows {
			d := e.record
			title := d.Name + d.ID + "    /    " + d.Class
			scope = e.key
			describeDriver(d, title, "summary", e.count)
			nextAction = "row:" + title
			add(0, 0, 10, 10, func() { opened = d.INF }, "summary")
			scope = ""
		}
	}
	a := platform.Driver{Name: "Adapter", Class: "Net", INF: "a.inf"}
	b := platform.Driver{ID: `PCI\VEN_1234`, Class: "Net", INF: "b.inf"}

	frame(a, b)
	id := semantics[0].id
	if strings.Contains(semantics[1].name, "VEN_") || !strings.Contains(semantics[1].name, "b.inf") {
		t.Fatal("unsafe or vague name", semantics[1].name)
	}
	cur, focus = id, find(hits, id)

	// A rescan adds a duplicate: same row, new count, focus kept.
	frame(a, a, b)
	restoreFocus()
	if semantics[0].id != id || !strings.Contains(semantics[0].name, "2 identical") || cur != id {
		t.Fatal("duplicate count changed identity", semantics[0])
	}

	// The row disappears: Enter does nothing until Tab picks another row.
	frame(b)
	restoreFocus()
	activate()
	if opened != "" || focus != -1 || len(semantics) != 1 || semantics[0].id == id {
		t.Fatal("removed row stayed active", opened, cur)
	}
	tab(false)
	activate()
	if opened != "b.inf" {
		t.Fatal("Tab did not reach the remaining row", opened)
	}
}

func TestReadingNamesHideValues(t *testing.T) {
	old := semantics
	defer func() { semantics = old }()
	semantics = nil
	describeReading("k", "Startup", `C:\Users\someone\app.exe`, 1, 3)
	if m := semantics[0]; m.name != "Startup, 2 of 3" {
		t.Fatal(m.name)
	}
}

func TestDriverMetadataAllocations(t *testing.T) {
	old := semantics
	defer func() { semantics = old }()
	semantics = make([]semantic, 0, 1)
	d := platform.Driver{Name: "Adapter", Class: "Net"}
	got := testing.AllocsPerRun(100, func() {
		semantics = semantics[:0]
		describeDriver(d, "Adapter    /    Net", "summary", 1)
	})
	if got > 3 {
		t.Fatal("allocations per row", got)
	}
}
