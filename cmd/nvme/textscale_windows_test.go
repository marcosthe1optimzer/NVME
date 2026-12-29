package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"
	"nvme/internal/engine"
	"nvme/internal/platform"
)

func TestTextScaleZoomStaysInsideWorkArea(t *testing.T) {
	frame := rect{-8, -31, 8, 8}
	left := rect{-2560, -200, 0, 1240} // monitor with negative origin
	if got := fittedDPI(left, frame, scaledDPI(96, 150)); got != 144 {
		t.Fatal("text size not applied", got)
	}
	small := rect{0, 0, 1366, 728}
	got := fittedDPI(small, frame, scaledDPI(120, 225))
	if 525*got/96 > int(small.height()-frame.height()) || 720*got/96 > int(small.width()-frame.width()) {
		t.Fatal("zoom exceeds the work area", got)
	}
}
func TestRefitAfterMinimizeOrMaximize(t *testing.T) {
	for _, c := range []struct {
		previous, now H
		want          bool
	}{{0, 0, false}, {0, 2, false}, {2, 1, false}, {1, 0, true}, {1, 2, true}, {2, 0, true}, {2, 3, false}, {1, 4, false}} {
		if needsRefit(c.previous, c.now) != c.want {
			t.Fatal(c)
		}
	}
}

func TestSizeMessageKeepsTimerCancel(t *testing.T) {
	old, cancel, window := sizeState, timerCancel, hwnd
	defer func() { sizeState, timerCancel, hwnd = old, cancel, window }()
	calls := 0
	sizeState, hwnd = 0, 0
	timerCancel = func() { calls++ }
	for _, e := range []struct {
		msg, state H
		calls      int
	}{{2, 2, 0}, {1, 1, 1}, {3, 1, 1}, {4, 1, 1}, {2, 2, 1}, {0, 0, 1}} {
		proc(0, 5, e.msg, 0)
		if calls != e.calls || sizeState != e.state {
			t.Fatalf("WM_SIZE %v, state %d, cancellations %d", e, sizeState, calls)
		}
	}
}

func TestReadTextPercent(t *testing.T) {
	if os.Getenv("NVME_FIXTURE") != "1" {
		t.Skip("requires disposable registry fixture")
	}
	path := fmt.Sprintf(`Software\NVME-TextScale-Fixture-%d`, os.Getpid())
	k, exists, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		k.Close()
		t.Fatal("test key already exists")
	}
	defer func() {
		k.Close()
		if err := registry.DeleteKey(registry.CURRENT_USER, path); err != nil {
			t.Error(err)
		}
	}()
	check := func(want int) {
		t.Helper()
		if got := readTextPercent(registry.CURRENT_USER, path); got != want {
			t.Fatalf("read %d, want %d", got, want)
		}
	}
	check(100)
	for v, want := range map[uint32]int{0: 100, 90: 100, 100: 100, 150: 150, 225: 225, 250: 225, ^uint32(0): 225} {
		if err := k.SetDWordValue("TextScaleFactor", v); err != nil {
			t.Fatal(err)
		}
		check(want)
	}
	if err := k.SetQWordValue("TextScaleFactor", 150); err != nil {
		t.Fatal(err)
	}
	check(100)
	if err := k.SetStringValue("TextScaleFactor", "225"); err != nil {
		t.Fatal(err)
	}
	check(100)
}

func TestContrastReadings(t *testing.T) {
	before, oldStale, palette := snap, stale, contrast
	defer func() { snap, stale, contrast = before, oldStale, palette }()
	snap = platform.Snapshot{States: map[string]engine.State{}, Live: map[string]string{}}
	i := engine.Item{ID: "hover", Target: "0"}
	contrast.active = true
	for _, c := range []struct {
		saved, live, reason string
		expired             bool
		color               int
		prefix              string
	}{
		{"0", "0", "", false, green, "At target"},
		{"0", "400", "", false, gold, "Differs"},
		{engine.Missing, "400", "", false, muted, "Live"},
		{engine.Missing, "0", "", false, green, "At target"},
		{"0", "400", "", true, muted, "Rescan"},
		{"0", "400", "restricted", false, muted, "Saved"},
		{"", "400", "", false, muted, ""},
	} {
		stale = c.expired
		snap.States[i.ID] = engine.State{Value: c.saved, Reason: c.reason}
		snap.Live[i.ID] = c.live
		s, col := cardReading(i)
		if !strings.HasPrefix(s, c.prefix) || col != c.color {
			t.Fatalf("case %+v got %q %x", c, s, col)
		}
	}
	contrast.active = false
	snap.States[i.ID] = engine.State{Value: "0"}
	if s, col := cardReading(i); s != reading(i) || col != gold {
		t.Fatal("normal mismatch label", s, col)
	}
}
