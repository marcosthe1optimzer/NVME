package engine

import (
	"maps"
	"strings"
	"testing"
)

func referenceFixture() map[string]string {
	return map[string]string{"max": "100", "epp": "0", "boost": "2", "rocket": "2", "min": "100", "park": "0", "pcie": "0", "disk": "0", "sata": "0", "usb": "0", "wifi": "0", "sleep": "0", "screenoff": "0"}
}
func TestRatingExactMatch(t *testing.T) {
	v := referenceFixture()
	if got := RatePlan(v); got.Points == nil || *got.Points != 100 || got.Matches != 13 {
		t.Fatal(got)
	}
	if err := Validate(MaxPlanActions()); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, p := range ReferencePolicies() {
		a, b := Lookup(p.ID), Lookup(p.Action)
		if a.Kind != "AC" || a.Path != b.Path || a.Name != b.Name || b.Target != p.Target || seen[a.Name] || p.Weight == 0 {
			t.Fatal(p)
		}
		seen[a.Name] = true
		for _, val := range []string{"", " 0", "-1", "x", "1.0", "4294967296", "01"} {
			bad := maps.Clone(v)
			bad[p.ID] = val
			if r := RatePlan(bad); r.Points != nil || len(r.Unknown) != 1 || r.Matches != 12 {
				t.Fatal(p, val, r)
			}
		}
		bad := maps.Clone(v)
		bad[p.ID] = "1"
		if r := RatePlan(bad); r.Points == nil || *r.Points != 100-int(p.Weight) || r.Matches != 12 {
			t.Fatal(p, r)
		}
	}
	if len(seen) != 13 {
		t.Fatal(seen)
	}
	v["boost"] = "1"
	v["park"] = "100"
	v["rocket"] = "0"
	v["screenoff"] = "900"
	if r := RatePlan(v); r.Points == nil || *r.Points != 64 || r.Matches != 9 {
		t.Fatal(r)
	}
	if RatePlan(map[string]string{"max": "100", "epp": "0", "boost": "2"}).Points != nil {
		t.Fatal("incomplete score")
	}
	for k, x := range map[string]string{"wifi": "4", "usb": "2", "pcie": "3", "min": "101", "boost": "7", "epp": "101", "rocket": "4", "sata": "5"} {
		b := maps.Clone(v)
		b[k] = x
		if RatePlan(b).Points != nil {
			t.Fatal(k)
		}
	}
}
func TestMaxPlanAndRestore(t *testing.T) {
	d, m, s := createDB(t)
	before := maps.Clone(m.m)
	b := selectBatch(t, d, s, strings.Join(MaxPlanActions(), " "))
	if e := d.Apply(b); e != nil {
		t.Fatal(e)
	}
	for _, p := range ReferencePolicies() {
		if m.m[p.Action] != p.Target {
			t.Fatal(p)
		}
	}
	if e := d.UndoAll(); e != nil {
		t.Fatal(e)
	}
	for k, v := range before {
		if m.m[k] != v {
			t.Fatal(k)
		}
	}
}
func TestLegacyHoverUndo(t *testing.T) {
	d, m, s := createDB(t)
	c := Change{ID: "hover", Before: "400", After: "200"}
	m.m["hover"] = "200"
	if validChange(c, s) {
		t.Fatal("legacy target still writable")
	}
	if err := Save(d.Path, History{Version: 1, Batches: []Batch{{Name: "old", Status: "Verified", Changes: []Change{c}}}}); err != nil {
		t.Fatal(err)
	}
	d = Load(d.Path, m)
	if d.Fault != nil || d.UndoAll() != nil || m.m["hover"] != "400" {
		t.Fatal(d.Fault, m.m)
	}
	if err := d.Apply(selectBatch(t, d, s, "hover")); err != nil || m.m["hover"] != "0" {
		t.Fatal(err)
	}
	if d.UndoAll() != nil || m.m["hover"] != "400" {
		t.Fatal("original lost")
	}
}
