package bench

import (
	"math"
	"strings"
	"testing"
)

func TestIntervals(t *testing.T) {
	raw := "\ufeffApplication,MsBetweenPresents\n" + strings.Repeat("x,4\n", 99) + "x,20\nx,NaN\nx,0\n"
	r, e := Analyze(strings.NewReader(raw), 240)
	if e != nil || math.Abs(r.Average-100000./416) > .0001 || r.Low != 50 || r.N != 100 || r.Skipped != 2 || r.P99 != 4 || r.Missed != 1 || r.Long != 1 {
		t.Fatal(e, r)
	}
}
func TestCapJitterAndMatching(t *testing.T) {
	raw := "FrameTime\n" + strings.Repeat("4.12\n4.21\n", 100)
	r, e := Analyze(strings.NewReader(raw), 240)
	if e != nil || r.Missed != 0 {
		t.Fatal(e, r.Missed)
	}
	if r.StrictMissed == nil || *r.StrictMissed != 100 || Matched(r, r) {
		t.Fatal("exact count or missing application")
	}
	r.App, r.Display, r.Driver = "test.exe", "screen", "gpu"
	other := r
	other.App = "different"
	if !Matched(r, r) || Matched(r, other) {
		t.Fatal("matching")
	}
}
func TestBadCSV(t *testing.T) {
	for _, s := range []string{"Application,FrameTime\nx,4\ny,4\n", "FPS\n25\n", "FrameTime\n0\n", "FrameTime\n5\n"} {
		if _, e := Analyze(strings.NewReader(s), 240); e == nil {
			t.Fatal(s)
		}
	}
}
func TestVerdict(t *testing.T) {
	a := Run{App: "game.exe", Display: "screen", Driver: "gpu", Group: "A", N: 200, Duration: 1, Average: 200, P99: 7, Low: 120}
	b := a
	b.Group = "B"
	if !strings.HasPrefix(Verdict([]Run{a, b, a, b, a, b}), "Inconclusive") {
		t.Fatal("tie")
	}
	b.P99 = 6
	b.Low = 155
	if !strings.HasPrefix(Verdict([]Run{a, b, a, b, a, b}), "B has") {
		t.Fatal("consistency")
	}
	b.Average = 180
	if !strings.HasPrefix(Verdict([]Run{a, b, a, b, a, b}), "Inconclusive") {
		t.Fatal("mixed")
	}
}
func TestSpreadAndWarmup(t *testing.T) {
	r := []Run{{N: 110, Group: "A", Average: 231, Low: 165, P99: 6.7}, {N: 120, Group: "Warm-up", Average: 50, Low: 22, P99: 19.4}, {N: 130, Group: "A", Average: 240, Low: 164, P99: 7.2}}
	got := Spread(r, "A")
	for _, s := range []string{"2 runs", "231.0–240.0", "164.0–165.0", "6.70–7.20"} {
		if !strings.Contains(got, s) {
			t.Error(got)
		}
	}
	if Spread(r, "B") != "" {
		t.Error("empty group")
	}
}
