package main

import (
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

const windowStyle = 0xcf0000

// All coordinates, including negative virtual-screen origins, are physical
// pixels. rcWork already excludes the taskbar and any reserved desktop bars.
type monitorInfo struct {
	size          uint32
	monitor, work rect
	flags         uint32
}

func workArea(h H, target *rect) rect {
	var mon H
	if target != nil {
		mon = u("MonitorFromRect", addr(target), 2) // MONITOR_DEFAULTTONEAREST
	} else if h != 0 {
		mon = u("MonitorFromWindow", h, 2)
	}
	if mon != 0 {
		var mi monitorInfo
		mi.size = uint32(unsafe.Sizeof(mi))
		if u("GetMonitorInfoW", mon, addr(&mi)) != 0 && mi.work.valid() {
			return mi.work
		}
	}
	var primary rect
	if u("SystemParametersInfoW", 0x30, 0, addr(&primary), 0) != 0 && primary.valid() {
		return primary
	}
	return rect{0, 0, int32(u("GetSystemMetrics", 0)), int32(u("GetSystemMetrics", 1))}
}

func (r rect) valid() bool   { return r.R > r.L && r.B > r.T }
func (r rect) width() int32  { return r.R - r.L }
func (r rect) height() int32 { return r.B - r.T }

func minimumSize(area, frame rect, scale int) (int32, int32) {
	// Very small screens may fit the content only at reduced rendering DPI.
	// The non-client frame still uses the monitor's full DPI.
	w := max(int32(850*scale/96), frame.width()+int32((720*scale+95)/96))
	h := max(int32(610*scale/96), frame.height()+int32((525*scale+95)/96))
	return min(area.width(), w), min(area.height(), h)
}
func fitWindow(requested, area, frame rect, scale int) rect {
	mw, mh := minimumSize(area, frame, scale)
	w, h := min(area.width(), max(mw, requested.width())), min(area.height(), max(mh, requested.height()))
	x, y := max(area.L, min(requested.L, area.R-w)), max(area.T, min(requested.T, area.B-h))
	return rect{x, y, x + w, y + h}
}
func initialBounds(area, frame rect, scale int) rect {
	w, h := min(area.width(), int32(1190*scale/96)), min(area.height(), int32(790*scale/96))
	x, y := area.L+(area.width()-w)/2, area.T+(area.height()-h)/2
	return fitWindow(rect{x, y, x + w, y + h}, area, frame, scale)
}

// Windows "Text size" does not reach GDI fonts, so it zooms the whole layout.
// The fitted DPI still limits the zoom to what the work area can hold.
var textPercent = 100

func readTextPercent(root registry.Key, path string) int {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return 100
	}
	defer k.Close()
	v, typ, err := k.GetIntegerValue("TextScaleFactor")
	if err != nil || typ != registry.DWORD {
		return 100
	}
	return int(max(100, min(225, v)))
}

func syncTextScale() bool {
	next := readTextPercent(registry.CURRENT_USER, `Software\Microsoft\Accessibility`)
	changed := next != textPercent
	textPercent = next
	return changed
}
func scaledDPI(native, percent int) int { return native * percent / 100 }

// Refit after leaving the minimized or maximized state, where work area or
// text size changes could not be applied to the window. WM_SIZE values:
// 0 restored, 1 minimized, 2 maximized.
var sizeState H

func needsRefit(previous, now H) bool {
	return (now == 0 || now == 2) && previous != now && (previous == 1 || previous == 2)
}

// Reserve the actual non-client frame at the monitor's native scale before
// fitting the app's compact layout. Keep the native DPI separate so the
// layout can grow back when moved to a larger work area at the same DPI.
var monitorDPI = 96
var preferredDPI = 96

// Keep the resize limit independent from the accessibility zoom. A normal
// 960 px snap zone can hold the compact layout on a 1920 px display.
func trackingDPI(area, frame rect) int {
	return fittedDPI(area, frame, 96)
}
func clientDPI(client rect, preferred int) int {
	return fittedDPI(client, rect{}, preferred)
}

var windowFrame rect

func fittedDPI(area rect, frame rect, scale int) int {
	w, h := int(area.width()-frame.width()), int(area.height()-frame.height())
	return max(48, min(scale, w*96/720, h*96/525))
}
func updateDPI(area rect, native int) {
	if native > 0 {
		monitorDPI = native
	}
	var frame rect
	if u("AdjustWindowRectExForDpi", addr(&frame), windowStyle, 0, 0, H(monitorDPI)) == 0 {
		frame = rect{0, 0, int32(16 * monitorDPI / 96), int32(42 * monitorDPI / 96)}
	}
	windowFrame = frame
	preferredDPI = fittedDPI(area, frame, scaledDPI(monitorDPI, textPercent))
	if hwnd == 0 {
		setRenderDPI(preferredDPI)
	} else {
		redraw()
	}
}

// A snapped window can be smaller than the monitor. Recompute from the
// original preference on each resize so expanding restores the full scale.
func setRenderDPI(next int) {
	if dpi == next {
		return
	}
	dpi = next
	freeSymbols()
	sweepSurfaces(true)
	for id, f := range fonts {
		g("DeleteObject", f)
		delete(fonts, id)
	}
}
func placeWindow(h H, suggested *rect, scale int) {
	if h == 0 || u("IsIconic", h) != 0 {
		return
	}
	var r rect
	if suggested != nil {
		r = *suggested
	} else if u("GetWindowRect", h, addr(&r)) == 0 {
		return
	}
	area := workArea(h, suggested)
	updateDPI(area, scale)
	// The shell owns maximized bounds, including invisible resize borders.
	if u("IsZoomed", h) != 0 && suggested == nil {
		return
	}
	fit := fitWindow(r, area, windowFrame, trackingDPI(area, windowFrame))
	if suggested != nil || fit != r {
		u("SetWindowPos", h, 0, H(fit.L), H(fit.T), H(fit.width()), H(fit.height()), 0x14)
	}
}
