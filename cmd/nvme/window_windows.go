package main

import (
	"fmt"
	"golang.org/x/sys/windows"
	"nvme/internal/platform"
	"os"
	"runtime"
	"strings"
	"unsafe"
)

type H = uintptr
type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }
type msg struct {
	Hwnd    H
	Msg     uint32
	W, L    H
	Time    uint32
	Pt      point
	Private uint32
}
type wc struct {
	Style                              uint32
	Proc                               H
	Class, Window                      int32
	Instance, Icon, Cursor, Background H
	Menu, Name                         *uint16
}
type paint struct {
	DC           H
	Erase        int32
	Rect         rect
	Restore, Inc int32
	Reserved     [32]byte
}

var user = windows.NewLazySystemDLL("user32.dll")
var gdi = windows.NewLazySystemDLL("gdi32.dll")
var kernel = windows.NewLazySystemDLL("kernel32.dll")
var calls = map[string]*windows.LazyProc{}

func call(d *windows.LazyDLL, s string, args ...H) H {
	p := calls[s]
	if p == nil {
		p = d.NewProc(s)
		calls[s] = p
	}
	r, _, _ := p.Call(args...)
	return r
}
func u(s string, a ...H) H { return call(user, s, a...) }
func g(s string, a ...H) H { return call(gdi, s, a...) }
func ptr(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", " "))
	return p
}

// Keep arguments of synchronous Win32 calls alive across Go stack growth
// and reentrant window messages on the locked UI thread.
var live []any

func addr[T any](p *T) H { live = append(live, p); return uintptr(unsafe.Pointer(p)) }
func str(s string) H     { return addr(ptr(s)) }

var hwnd, dc, arrow, hand, instance H
var dpi = 96
var W, Height, sw, top, bottom, mx, my int
var fonts = map[string]H{}
var queue = make(chan func(), 256)
var send = user.NewProc("PostMessageW")

func post(fn func()) { queue <- fn; send.Call(hwnd, 0x8001, 0, 0) }
func redraw() {
	if hwnd != 0 {
		u("InvalidateRect", hwnd, 0, 0)
	}
}
func px(v int) H     { return H(v * dpi / 96) }
func dp(v int32) int { return int(v) * 96 / dpi }
func rgb(c int) H    { return H((c&255)<<16 | c&0xff00 | c>>16&255) }
func mix(a, b, n, m int) int {
	res := 0
	for k := 0; k <= 16; k += 8 {
		res |= (((a>>k&255)*(m-n) + (b>>k&255)*n) / m) << k
	}
	return res
}
func box(x, y, w, h, r, fill, edge int) {
	if w <= 0 || h <= 0 || clipped && !visible(y, h) {
		return
	}
	fill, edge = surfaceColors(fill, edge)
	if r > 0 && rounded(x, y, w, h, r, fill, edge) {
		return
	}
	brush := g("CreateSolidBrush", rgb(fill))
	if r == 0 && fill == edge {
		rc := rect{int32(px(x)), int32(px(y)), int32(px(x + w)), int32(px(y + h))}
		u("FillRect", dc, addr(&rc), brush)
		g("DeleteObject", brush)
		return
	}
	old := g("SelectObject", dc, brush)
	pen := g("CreatePen", 0, px(1), rgb(edge))
	po := g("SelectObject", dc, pen)
	g("RoundRect", dc, px(x), px(y), px(x+w), px(y+h), px(2*r), px(2*r))
	g("SelectObject", dc, po)
	g("SelectObject", dc, old)
	g("DeleteObject", brush)
	g("DeleteObject", pen)
}
func fill(x, y, w, h, c int) {
	if contrast.active && c != side && c != bg && c != edge {
		c = indicator
	}
	box(x, y, w, h, 0, c, c)
}
func line(x, y, x2, y2, c, t int) {
	p := g("CreatePen", 0, px(t), rgb(ink(c)))
	o := g("SelectObject", dc, p)
	g("MoveToEx", dc, px(x), px(y), 0)
	g("LineTo", dc, px(x2), px(y2))
	g("SelectObject", dc, o)
	g("DeleteObject", p)
}
func font(size, weight int, face string) H {
	id := fmt.Sprintf("%s-%d-%d-%d", face, dpi, size, weight)
	if f := fonts[id]; f != 0 {
		return f
	}
	f := g("CreateFontW", px(-size), 0, 0, 0, H(weight), 0, 0, 0, 1, 0, 0, 4, 0, str(face))
	fonts[id] = f
	return f
}
func text(x, y, w, h, size, weight, c, flags int, s string) {
	if w <= 0 || h <= 0 || clipped && !visible(y, h) || s == "" {
		return
	}
	c = ink(c)
	face := "Segoe UI"
	if s == "👀" {
		face = "Segoe UI Emoji"
	} else if weight == 600 {
		face = "Segoe UI Semibold"
	}
	if smoothText(x, y, w, h, size, weight, c, flags, s, face) {
		return
	}
	g("SelectObject", dc, font(size, weight, face))
	g("SetTextColor", dc, rgb(c))
	rc := &rect{int32(px(x)), int32(px(y)), int32(px(x + w)), int32(px(y + h))}
	p := ptr(s)
	u("DrawTextW", dc, addr(p), ^H(0), addr(rc), H(flags|2048|32768))
	runtime.KeepAlive(p)
}
func label(x, y, w, h, size, b, c int, s string) {
	text(x, y, w, h, size, b, c, 36, s)
}
func center(x, y, w, h, size, b, c int, s string) { text(x, y, w, h, size, b, c, 37, s) }
func wrap(x, y, w, h, size, c int, s string)      { text(x, y, w, h, size, 400, c, 16, s) }
func clip(x, y, w, h int) {
	g("SaveDC", dc)
	g("IntersectClipRect", dc, px(x), px(y), px(x+w), px(y+h))
}
func unclip() { g("RestoreDC", dc, H(^uint(0))) }
func draw() {
	var ps paint
	actual := u("BeginPaint", hwnd, addr(&ps))
	var r rect
	u("GetClientRect", hwnd, addr(&r))
	if r.valid() {
		setRenderDPI(clientDPI(r, preferredDPI))
	}
	W = dp(r.R)
	Height = dp(r.B)
	if W > 0 && Height > 0 {
		dc = g("CreateCompatibleDC", actual)
		bmp := g("CreateCompatibleBitmap", actual, H(r.R), H(r.B))
		old := g("SelectObject", dc, bmp)
		g("SetBkMode", dc, 1)
		screen()
		sweepText()
		sweepSurfaces(false)
		g("BitBlt", actual, 0, 0, H(r.R), H(r.B), dc, 0, 0, 0xcc0020)
		g("SelectObject", dc, old)
		g("DeleteObject", bmp)
		g("DeleteDC", dc)
	}
	u("EndPaint", hwnd, addr(&ps))
}

type hit struct {
	x, y, w, h        int
	fn                func()
	tip               string
	id                string
	body, skip, field bool
	file              *platform.TempFile
}

var cur, opener, scope, nextAction string
var quiet bool
var swallow, heldAction H

var hits []hit
var clipped bool
var focus = -1
var tooltip string
var pointer, trackingPointer bool

func over(x, y, w, h int) bool {
	return mx >= x && mx < x+w && my >= y && my < y+h && (!clipped || my >= top && my < bottom)
}
func add(x, y, w, h int, fn func(), tip string) {
	n := nextAction
	nextAction = ""
	if over(x, y, w, h) {
		if tip != "" {
			tooltip = tip
		}
		if fn != nil {
			pointer = true
		}
	}
	if fn == nil && (tip == "" || quiet) {
		return
	}
	if n == "" {
		n = tip
	}
	if fn == nil {
		n = "info:" + n
	}
	id := controlID(n)
	a := hit{x: x, y: y, w: w, h: h, fn: fn, tip: tip, id: id, body: clipped, field: n == "search"}
	// An ambiguous command must never inherit focus from a different row.
	if j, ok := byID[id]; ok {
		a.skip = true
		if fn != nil {
			hits[j].skip = true
		}
	} else {
		byID[id] = len(hits)
	}
	hits = append(hits, a)
}
func run(a hit) {
	was := detail
	editing = false
	if a.field {
		cur = a.id
	}
	if a.fn != nil {
		a.fn()
	} else {
		notice(a.tip)
	}
	if was == "" && detail != "" {
		opener, cur, focus = a.id, "", -1
	} else if was != "" && detail == "" {
		cur, opener, focus = opener, "", -1
	}
}
func activate() {
	if focus < 0 || focus >= len(hits) || cur == "" || hits[focus].skip || hits[focus].id != cur {
		return
	}
	a := hits[focus]
	// Never act on a control that is scrolled out of view.
	if a.body && !inView(a) {
		scroll = reveal(a.y, a.h, top, bottom, scroll, limit)
		return
	}
	run(a)
}
func tab(back bool) {
	keyboardMode = true
	j := nextTab(back)
	if j < 0 {
		return
	}
	a := hits[j]
	focus, cur, editing = j, a.id, false
	focusedFile = a.file
	if a.body {
		scroll = reveal(a.y, a.h, top, bottom, scroll, limit)
	}
	redraw()
}
func wheel(n int) {
	if detail != "" {
		return
	}
	trail.clear()
	scroll = max(0, min(limit, scroll+n))
	focus, cur, editing, keyboardMode = -1, "", false, false
	redraw()
}

var dragging bool
var gripOffset int

func scrollRail(x, y int) bool {
	return limit > 0 && detail == "" && y >= top && y < bottom && (x >= W-21 || x >= sw-9 && x < sw+11)
}
func grip() (pos, height, travel int) {
	track := max(1, bottom-top)
	height = min(track, max(34, track*track/(limit+track)))
	travel = track - height
	return top + travel*scroll/max(1, limit), height, travel
}
func dragTo(y int) {
	_, _, travel := grip()
	if travel <= 0 {
		return
	}
	trail.clear()
	scroll = (max(0, min(travel, y-top-gripOffset))*limit + travel/2) / travel
	focus, cur, editing, keyboardMode = -1, "", false, false
	redraw()
}
func startDrag() {
	pos, h, _ := grip()
	gripOffset = my - pos
	if gripOffset < 0 || gripOffset >= h {
		gripOffset = h / 2
	}
	dragging = true
	editing = false
	u("SetCapture", hwnd)
	dragTo(my)
}
func stopDrag() {
	if dragging {
		dragging = false
		u("ReleaseCapture")
		redraw()
	}
}
func click() {
	trail.clear()
	keyboardMode = false
	focus, cur = -1, ""
	for j := len(hits) - 1; j >= 0; j-- {
		a := hits[j]
		if a.fn != nil && over(a.x, a.y, a.w, a.h) && (!a.body || my >= top && my < bottom) {
			run(a)
			redraw()
			return
		}
	}
	editing = false
	redraw()
}
func proc(h H, m uint32, w, l H) H {
	n := len(live)
	defer func() { clear(live[n:]); live = live[:n] }()
	switch m {
	case 0x24: // minimum size
		var p [10]int32
		call(kernel, "RtlMoveMemory", addr(&p), l, 40)
		area := workArea(h, nil)
		p[6], p[7] = minimumSize(area, windowFrame, trackingDPI(area, windowFrame))
		call(kernel, "RtlMoveMemory", l, addr(&p), 40)
		return 0
	case 0x2e0: // WM_DPICHANGED
		var r rect
		call(kernel, "RtlMoveMemory", addr(&r), l, 16)
		placeWindow(h, &r, int(w&65535))
		return 0
	case 0x7e, 0x232: // WM_DISPLAYCHANGE, WM_EXITSIZEMOVE
		if hwnd != 0 {
			placeWindow(h, nil, int(u("GetDpiForWindow", h)))
		}
	case 0x8001:
		select {
		case fn := <-queue:
			fn()
		default:
		}
		redraw()
		return 0
	case 0x1c: // WM_ACTIVATEAPP
		if w == 0 {
			heldAction, swallow = 0, 0
			away = true
		} else if away {
			away = false
			if hwnd != 0 && syncTextScale() {
				placeWindow(h, nil, int(u("GetDpiForWindow", h)))
			}
			if hwnd != 0 && lastScan != "" {
				queueCheck(h)
			}
		}
	case 0x15, 0x31a: // WM_SYSCOLORCHANGE, WM_THEMECHANGED
		syncContrast()
	case 0x1a: // WM_SETTINGCHANGE
		syncContrast()
		if (syncTextScale() || w == 0x2f) && hwnd != 0 {
			placeWindow(h, nil, int(u("GetDpiForWindow", h)))
		}
		if hwnd != 0 && !away && lastScan != "" {
			queueCheck(h)
		}
	case 0x219:
		if w == 7 || w == 0x8000 || w == 0x8004 {
			stale = true
			redraw()
		}
	case 0x14:
		return 1
	case 0xf:
		if hwnd != 0 {
			draw()
			return 0
		}
	case 5: // WM_SIZE
		// SIZE_MAXSHOW and SIZE_MAXHIDE refer to another window.
		if w > 2 {
			return 0
		}
		previous := sizeState
		sizeState = w
		if w == 1 && timerCancel != nil {
			timerCancel()
		}
		if hwnd != 0 {
			if needsRefit(previous, w) {
				placeWindow(h, nil, int(u("GetDpiForWindow", h)))
			}
			redraw()
		}
		return 0
	case 0x2a3: // WM_MOUSELEAVE
		trackingPointer = false
		if !dragging {
			mx, my = -1, -1
			pointer = false
			redraw()
		}
		return 0
	case 0x200:
		if !trackingPointer {
			track := struct {
				Size, Flags uint32
				Window      H
				Hover       uint32
			}{Flags: 2, Window: h}
			track.Size = uint32(unsafe.Sizeof(track))
			trackingPointer = u("TrackMouseEvent", addr(&track)) != 0
		}
		x, y := dp(int32(int16(l))), dp(int32(int16(l>>16)))
		if dragging {
			mx = x
			my = y
			dragTo(y)
			return 0
		}
		if x != mx || y != my {
			keyboardMode = false
			mx = x
			my = y
			redraw()
		}
		if pointer || scrollRail(x, y) {
			u("SetCursor", hand)
		}
		return 0
	case 0x201:
		flushPaint()
		mx = dp(int32(int16(l)))
		my = dp(int32(int16(l >> 16)))
		if scrollRail(mx, my) {
			startDrag()
			return 0
		}
		click()
		return 0
	case 0x202:
		if dragging {
			dragTo(dp(int32(int16(l >> 16))))
			stopDrag()
		}
		return 0
	case 0x215, 0x1f:
		stopDrag()
		return 0
	case 0x20a:
		if detail == "" {
			wheel(-int(int16(w>>16)) * 70 / 120)
		}
		return 0
	case 0x101: // WM_KEYUP
		if heldAction == w {
			heldAction = 0
			return 0
		}
	case 0x100:
		flushPaint()
		repeat := l&(1<<30) != 0
		swallow = 0
		switch w {
		case 0x70: // VK_F1
			if !repeat && (tipView.next > 0 || tipView.offset > 0) {
				tipView.offset = tipView.next
				redraw()
			}
			return 0
		case 9:
			tab(u("GetKeyState", 16)&0x8000 != 0)
			return 0
		case 13, 32:
			if repeat && heldAction == w {
				swallow = w
				return 0
			}
			if w == 32 && editing {
				return 0
			}
			heldAction, swallow = w, w
			if !repeat {
				keyboardMode = true
				activate()
				redraw()
			}
			return 0
		case 27:
			if repeat {
				return 0
			}
			if dragging {
				stopDrag()
				return 0
			}
			if detail != "" {
				keyboardMode = true
				detail = ""
				cur, opener, focus = opener, "", -1
			} else if query != "" && (editing || page != "Games" && page != "Benchmarks") {
				query = ""
				scroll = 0
			} else if page == "Review" {
				goPage("Optimize")
			}
			editing = false
			redraw()
			return 0
		case 33:
			wheel(-350)
			return 0
		case 34:
			wheel(350)
			return 0
		case 38:
			wheel(-72)
			return 0
		case 40:
			wheel(72)
			return 0
		case 36:
			wheel(-limit)
			return 0
		case 35:
			wheel(limit)
			return 0
		case 70:
			if u("GetKeyState", 17)&0x8000 != 0 {
				focusSearch()
				redraw()
			}
			return 0
		}
	case 0x102:
		if eat(w) {
			return 0
		}
		if editing && detail == "" {
			if w == 8 && len(query) > 0 {
				r := []rune(query)
				query = string(r[:len(r)-1])
			} else if w >= 32 && len(query) < 110 {
				query += string(rune(w))
			}
			// The field can appear below the fold on Cleanup and Games.
			focusSearch()
			redraw()
		}
		return 0
	case 0x113:
		if w == 2 {
			u("KillTimer", h, 2)
			if !away {
				checkOnReturn()
			}
			return 0
		}
		tick()
		return 0
	case 0x10:
		if timerCancel != nil {
			timerCancel()
			closeWhenReady = true
			status = "Canceling timer test…"
			return 0
		}
		if activePeriod != 0 {
			resetTimer()
		}
		if busy || importing || looking {
			notice("Wait for the current operation to finish.")
			return 0
		}
		if session != "" {
			endSession()
			return 0
		}
		u("DestroyWindow", h)
		return 0
	case 2:
		sweepSurfaces(true)
		u("PostQuitMessage", 0)
		return 0
	}
	return u("DefWindowProcW", h, H(m), w, l)
}
func notice(s string) {
	windows.MessageBox(windows.HWND(hwnd), ptr(s), ptr("NVME"), windows.MB_OK|windows.MB_ICONINFORMATION)
}
func confirm(s string) bool {
	v, _ := windows.MessageBox(windows.HWND(hwnd), ptr(s), ptr("NVME  •  Review"), windows.MB_YESNO|windows.MB_ICONWARNING|windows.MB_DEFBUTTON2)
	return v == 6
}
func main() {
	runtime.LockOSThread()
	defer freeSymbols()
	if len(os.Args) == 2 && platform.IsMachineAction(os.Args[1]) {
		notice(platform.ReviewMachine(os.Args[1], confirm))
		return
	}
	if platform.Elevated || len(os.Args) > 1 && os.Args[1] == "--security-status" {
		notice(platform.SecurityStatus())
		return
	}
	mutex, err := windows.CreateMutex(nil, false, ptr(`Local\NVME_Desktop_v1`))
	if err != nil {
		notice("NVME may already be running. Close the existing window before opening another.")
		return
	}
	defer windows.CloseHandle(mutex)
	instance = call(kernel, "GetModuleHandleW", 0)
	arrow = u("LoadCursorW", 0, 32512)
	hand = u("LoadCursorW", 0, 32649)
	if p := user.NewProc("GetDpiForSystem"); p.Find() == nil {
		monitorDPI = int(u("GetDpiForSystem"))
	}
	syncContrast()
	syncTextScale()
	area := workArea(0, nil)
	updateDPI(area, monitorDPI)
	initState()
	initTimer()
	cls := wc{Style: 3, Proc: windows.NewCallback(proc), Instance: instance, Cursor: arrow, Icon: u("LoadIconW", instance, str("APP")), Name: ptr("NVME.Window")}
	if u("RegisterClassW", addr(&cls)) == 0 {
		notice("Cannot register NVME window.")
		return
	}
	start := initialBounds(area, windowFrame, dpi)
	hwnd = u("CreateWindowExW", 0, addr(cls.Name), str("NVME 1.5.4    /    Windows Optimizer"), windowStyle, H(start.L), H(start.T), H(start.width()), H(start.height()), 0, 0, instance, 0)
	if hwnd == 0 {
		notice("Windows could not create the NVME window.")
		return
	}
	color := int32(1)
	dwm := windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if dwm.Find() == nil {
		dwm.Call(hwnd, 20, addr(&color), 4)
	}
	go loadRuns()
	u("ShowWindow", hwnd, 1)
	u("SetTimer", hwnd, 1, 2500, 0)
	scan()
	if len(os.Args) > 1 && os.Args[1] == "--recovery" {
		goPage("Recovery")
	}
	var m msg
	msgp := addr(&m)
	for int32(u("GetMessageW", msgp, 0, 0, 0)) > 0 {
		u("TranslateMessage", msgp)
		u("DispatchMessageW", msgp)
	}
}

// Dim the page under the dialog without resampling its text or icons.
func dimBackground() {
	if contrast.active {
		return
	}
	if blend.Find() != nil {
		return
	}
	back := g("CreateCompatibleDC", dc)
	if back == 0 {
		return
	}
	defer g("DeleteDC", back)
	bmp := g("CreateCompatibleBitmap", dc, 1, 1)
	if bmp == 0 {
		return
	}
	defer g("DeleteObject", bmp)
	old := g("SelectObject", back, bmp)
	g("PatBlt", back, 0, 0, 1, 1, 0x42)
	blend.Call(dc, 0, 0, px(W), px(Height), back, 0, 0, 1, 1, 159<<16)
	g("SelectObject", back, old)
}
