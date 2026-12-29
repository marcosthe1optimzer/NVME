package main

// The hit list is rebuilt on every paint. Only the logical key persists.
var byID = make(map[string]int)

func resetHits() {
	clear(hits)
	hits = hits[:0]
	clear(byID)
	clear(semantics)
	semantics = semantics[:0]
	scope, nextAction, tooltip = "", "", ""
	quiet, pointer = false, false
}
func visible(y, h int) bool { return y < bottom && y+h > top }
func inView(a hit) bool {
	if a.h > bottom-top-8 {
		return a.y >= top && a.y <= top+4
	}
	return a.y >= top && a.y+a.h <= bottom
}

func flushPaint() {
	if hwnd != 0 {
		u("UpdateWindow", hwnd)
	}
}
func focusSearch() {
	keyboardMode = true
	for j, a := range hits {
		if a.field && !a.skip {
			cur, focus, editing = a.id, j, true
			scroll = reveal(a.y, a.h, top, bottom, scroll, limit)
			return
		}
	}
}
func restoreFocus() {
	if trail.page != page || trail.dialog != detail {
		trail.clear()
	}
	focusedFile = nil
	focus = find(hits, cur)
	if focus < 0 {
		cur, editing = "", false
		return
	}
	trail.record(hits, focus)
	a := hits[focus]
	focusedFile = a.file
	if a.body && !inView(a) {
		dest := reveal(a.y, a.h, top, bottom, scroll, limit)
		if dest != scroll {
			scroll = dest
			redraw()
		}
	}
}

func find(list []hit, id string) int {
	for j := range list {
		if id != "" && !list[j].skip && list[j].id == id {
			return j
		}
	}
	return -1
}

func step(list []hit, j int, back bool) int {
	n, d := len(list), 1
	if back {
		d = -1
		j = max(j, 0)
	}
	for range n {
		j = (j + d + n) % n
		if !list[j].skip {
			return j
		}
	}
	return -1
}

func reveal(y, h, top, bottom, scroll, limit int) int {
	if h > bottom-top-8 || y < top+4 {
		scroll -= top + 4 - y
	} else if y+h > bottom-4 {
		scroll += min(y+h-bottom+4, y-top-4)
	}
	return max(0, min(limit, scroll))
}

// eat consumes the character that follows an Enter or Space activation.
func eat(w H) bool {
	if swallow != 0 && w == swallow {
		swallow = 0
		return true
	}
	return false
}

var keyboardMode bool

func focusOutline(a hit) {
	// Keep a small gap around each control and the entire ring on screen.
	r := 11
	if a.h > 100 {
		r = 18
	}
	if a.w < 56 {
		r = min(a.w, a.h) / 2
	}
	x, y := max(1, a.x-3), max(1, a.y-3)
	w, h := min(W-1, a.x+a.w+3)-x, min(Height-1, a.y+a.h+3)-y
	if rounded(x, y, w, h, r, hollow, ink(white)) {
		return
	}
	// Fallback for resource pressure or a missing AlphaBlend.
	line(x, y, x+w, y, white, 2)
	line(x+w, y, x+w, y+h, white, 2)
	line(x+w, y+h, x, y+h, white, 2)
	line(x, y+h, x, y, white, 2)
}

// Remember only the last traversal order. If a row disappears, Enter has
// no target. The next Tab searches for a surviving neighbour in the chosen
// direction, even if the deleted row had several child controls.
type tabTrail struct {
	page, dialog string
	keys         []string
	index        int
}

var trail tabTrail

func (t *tabTrail) clear() {
	clear(t.keys)
	t.keys = t.keys[:0]
	t.page, t.dialog = "", ""
}
func (t *tabTrail) record(list []hit, index int) {
	t.clear()
	t.page, t.dialog, t.index = page, detail, index
	for _, a := range list {
		key := a.id
		if a.skip {
			key = ""
		}
		t.keys = append(t.keys, key)
	}
}
func nextTab(back bool) int {
	if cur == "" && trail.page == page && trail.dialog == detail {
		delta := 1
		if back {
			delta = -1
		}
		n := len(trail.keys)
		for i := 1; i < n; i++ {
			k := trail.keys[(trail.index+delta*i+n)%n]
			if j, ok := byID[k]; ok && !hits[j].skip {
				return j
			}
		}
	}
	return step(hits, find(hits, cur), back)
}
