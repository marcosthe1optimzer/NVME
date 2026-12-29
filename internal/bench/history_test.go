package bench

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testRun() Run {
	return Run{Group: "A", App: "abc.exe", N: 120, Duration: 60, Driver: "gpu", Display: "screen", Cap: 240, Missed: 9}
}

func TestComparisonConditions(t *testing.T) {
	a := testRun()
	b := a
	b.Duration = 63
	if !Matched(a, b) || !Matched(b, a) {
		t.Fatal("5 percent boundary")
	}
	for _, edit := range []func(*Run){
		func(b *Run) { b.Driver = "different" },
		func(b *Run) { b.Display = "different" },
		func(b *Run) { b.App = "different" },
		func(b *Run) { b.Notes = "another route" },
		func(b *Run) { b.Cap = 120 },
		func(b *Run) { b.Duration = 63.1 },
	} {
		b = a
		edit(&b)
		if Matched(a, b) || Matched(b, a) || !strings.Contains(Compare(a, b), "Inconclusive") {
			t.Fatalf("bad comparison %+v", b)
		}
	}
	b = a
	b.Group = "B"
	b.Average = 200
	b.Low = 150
	b.P99 = 4
	a.P99 = 10
	late := a
	late.Duration = 63
	early := a
	early.Duration = 57
	for _, r := range [][]Run{{a, a, a, b, b, b}, {a, b, early, b, late, b}} {
		if !strings.HasPrefix(Verdict(r), "Inconclusive") {
			t.Error("invalid series")
		}
	}
}
func TestBudgetAccounting(t *testing.T) {
	r, e := Analyze(strings.NewReader("Application,FrameTime\n"+strings.Repeat("abc,10\nabc,10.01\nabc,11\nabc,11.01\n", 25)), 100)
	if e != nil || r.StrictMissed == nil || *r.StrictMissed != 75 || r.Missed != 25 {
		t.Fatal(r, e)
	}
	if !strings.Contains(r.BudgetLabel(), "75 over budget") || !strings.Contains(r.BudgetLabel(), "25 over by >10%") {
		t.Fatal(r.BudgetLabel())
	}
}
func TestHistoryRoundTrip(t *testing.T) {
	d := t.TempDir()
	if e := SaveRun(d, nil, testRun()); e != nil {
		t.Fatal(e)
	}
	old, e := LoadRuns(d)
	if e != nil || len(old) != 1 || !strings.Contains(old[0].BudgetLabel(), "legacy") {
		t.Fatal(e, old)
	}
	r := testRun()
	r.StrictMissed = new(int)
	r.Missed = 0
	if e = SaveRun(d, old, r); e != nil {
		t.Fatal(e)
	}
	if e = SaveRun(d, old, r); !errors.Is(e, ErrChanged) {
		t.Fatal(e)
	}
	current, e := LoadRuns(d)
	if e != nil || len(current) != 2 || current[1].StrictMissed == nil || !strings.Contains(current[0].BudgetLabel(), "legacy") {
		t.Fatal(e, current)
	}
}
func TestUnreadableHistory(t *testing.T) {
	d := t.TempDir()
	path := filepath.Join(d, "runs.json")
	for _, bad := range []string{"{", "null", "{}", "[{}]", `[{"future":1}]`, "[]{}"} {
		if e := os.WriteFile(path, []byte(bad), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e := LoadRuns(d); e == nil {
			t.Fatal("bad list accepted", bad)
		}
		if e := SaveRun(d, nil, testRun()); e == nil {
			t.Fatal("overwrote invalid history")
		}
		b, e := os.ReadFile(path)
		if e != nil || string(b) != bad {
			t.Fatal("lost data")
		}
		archive, e := ArchiveRuns(d)
		if e != nil {
			t.Fatal(e)
		}
		b, e = os.ReadFile(archive)
		if e != nil || string(b) != bad {
			t.Fatal("archive mismatch")
		}
	}
	entries, _ := os.ReadDir(d)
	if len(entries) != 6 {
		t.Fatal("colliding backups")
	}
	if _, e := LoadRuns(""); e == nil {
		t.Fatal("no data directory")
	}
	if e := os.Mkdir(path, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := ArchiveRuns(d); e == nil {
		t.Fatal("moved a directory")
	}
}
