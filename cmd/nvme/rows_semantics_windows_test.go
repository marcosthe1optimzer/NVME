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
	t.Logf("Measured %.2f allocations per named single driver row with preallocated metadata storage", got)
	if got > 3 {
		t.Fatal("allocations per row", got)
	}
}

// Use the production GDI renderer with synthetic data. The fixture in
// TestKeyboardLayout owns the device context and validates each frame.
func testDrawnInventoryRows(t *testing.T, open func(string), frame func()) {
	t.Helper()
	savedData, savedDrivers := data, drivers
	defer func() { data = savedData; setDrivers(savedDrivers) }()
	startupPath := `C:\Users\sample\demo.exe`
	data = map[string][]string{
		"Windows":        {"Test OS"},
		"Startup":        {"Sample startup", startupPath},
		"Windows Update": {"Sample package"},
	}
	lookup := func(name, desc string) semantic {
		t.Helper()
		for _, m := range semantics {
			if m.name == name {
				if m.role != "button" || !m.enabled || find(hits, m.id) < 0 || !strings.Contains(m.description, desc) {
					t.Fatalf("wrong reading for %s: %+v", name, m)
				}
				return m
			}
		}
		t.Fatalf("missing %q on %s", name, page)
		return semantic{}
	}
	open("Diagnostics")
	lookup("Windows", "Test OS")
	lookup("Startup, 1 of 2", "Sample startup")
	m := lookup("Startup, 2 of 2", startupPath)
	cur, focus = m.id, find(hits, m.id)
	frame()
	data["Startup"] = []string{"Replacement"}
	frame()
	if focus != -1 || cur != "" {
		t.Fatal("removed startup item retained focus")
	}
	lookup("Startup", "Replacement")
	t.Log("Drawn Diagnostics readings matched controls, hid the path in the name, and cleared focus on replacement")
	adapter := platform.Driver{Name: "Example adapter", Class: "Net", Status: "OK", Code: "0", Version: "1.2", ID: "PCI-01"}
	unnamed := platform.Driver{Class: "USB", Status: "OK", Code: "0", ID: `USB\VID_0011`, INF: `C:\Users\sample\oem19.inf`}
	setDrivers([]platform.Driver{adapter, adapter, unnamed})
	open("Drivers")
	lookup("Windows Update", "Sample package")
	lookup("Unnamed device oem19.inf, USB", "No matching driver")
	m = lookup("Example adapter, Net, 2 identical records", "2 identical records")
	cur, focus = m.id, find(hits, m.id)
	frame()
	setDrivers([]platform.Driver{unnamed, adapter})
	frame()
	if lookup("Example adapter, Net", "1.2").id != m.id || cur != m.id {
		t.Fatal("reorder or duplicate count changed identity")
	}
	setDrivers(nil)
	frame()
	if focus != -1 || cur != "" {
		t.Fatal("empty inventory left a driver selected")
	}
	for _, m := range semantics {
		if strings.HasPrefix(m.id, "Drivers\x00device:") {
			t.Fatal("metadata remained after removal")
		}
	}
	t.Log("Drawn Drivers and Windows Update rows, INF basename, duplicate count, focus on reorder and empty inventory passed")
}
