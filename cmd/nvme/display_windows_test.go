package main

import "testing"

func TestMinimumSizeFitsWorkArea(t *testing.T) {
	for _, scale := range []int{96, 120, 144, 168, 192, 216, 240} {
		frame := rect{-8, -31, 8, 8}
		frame.R = frame.L + int32(16*scale/96)
		frame.B = frame.T + int32(39*scale/96)
		for _, area := range []rect{
			{0, 0, 1920, 996},       // bottom taskbar
			{84, 0, 1920, 1080},     // left taskbar
			{0, 84, 1920, 1080},     // top
			{0, 0, 1836, 1080},      // right
			{-1920, -180, -84, 900}, // secondary monitor to the left
			{1920, 124, 3200, 800},  // reduced work area
			{0, -728, 1024, 0},
		} {
			s := fittedDPI(area, frame, scale)
			w, h := minimumSize(area, frame, s)
			if w > area.width() || h > area.height() || w <= 0 || h <= 0 {
				t.Fatalf("min %d x %d, %+v", w, h, area)
			}
			if (w-frame.width())*96/int32(s) < 720 || (h-frame.height())*96/int32(s) < 525 {
				t.Fatalf("client too small for compact layout, %v at %d", area, s)
			}
			start := initialBounds(area, frame, s)
			if dx, dy := (area.L+area.R)-(start.L+start.R), (area.T+area.B)-(start.T+start.B); dx < 0 || dx > 1 || dy < 0 || dy > 1 {
				t.Fatal("not centered", area, start)
			}
			for _, r := range []rect{start, {-3000, -1500, 3800, 2500}, {-321, -55, 1020, 943}, {3500, 201, 3800, 1800}, {}} {
				got := fitWindow(r, area, frame, s)
				if got.width() < w || got.height() < h || got.L < area.L || got.T < area.T || got.R > area.R || got.B > area.B || fitWindow(got, area, frame, s) != got {
					t.Fatalf("work=%v input=%v result=%v", area, r, got)
				}
			}
		}
	}
	t.Log("Tested 49 work area and scaling combinations including 1080p at 175%")
}
func TestMonitorWorkArea(t *testing.T) {
	if !workArea(0, nil).valid() {
		t.Fatal("primary work area invalid")
	}
	if !workArea(0, &rect{10, 10, 400, 400}).valid() {
		t.Fatal("monitor lookup invalid")
	}
}

func TestZoomFollowsSnappedClient(t *testing.T) {
	frame := rect{-8, -31, 8, 8}
	for _, area := range []rect{{0, 0, 1920, 1040}, {-1920, -100, 0, 940}} {
		for _, percent := range []int{100, 150, 225} {
			preferred := fittedDPI(area, frame, scaledDPI(96, percent))
			r := rect{area.L, area.T, area.L + 960, area.B}
			if got := fitWindow(r, area, frame, trackingDPI(area, frame)); got != r {
				t.Fatalf("half-screen resized %v to %v", r, got)
			}
			client := rect{0, 0, r.width() - frame.width(), r.height() - frame.height()}
			got := clientDPI(client, preferred)
			if int(client.width())*96/got < 720 || int(client.height())*96/got < 525 || got > preferred {
				t.Fatalf("snapped scale %d at %d%%", got, percent)
			}
			full := rect{0, 0, area.width() - frame.width(), area.height() - frame.height()}
			if clientDPI(full, preferred) != preferred {
				t.Fatal("zoom did not return on expansion")
			}
			t.Logf("text %d%%, half-screen %d DPI, expanded %d DPI", percent, got, preferred)
		}
	}
}
