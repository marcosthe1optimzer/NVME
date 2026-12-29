package main

import (
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Rasterize the small vector symbols once at the actual display DPI.
// The cache contains premultiplied BGRA, so edges blend into every card color.
type symbolKey struct {
	name        string
	color, size int
}

var symbols = map[symbolKey]H{}
var blend = windows.NewLazySystemDLL("msimg32.dll").NewProc("AlphaBlend")

func freeSymbols() {
	for k, b := range symbols {
		g("DeleteObject", b)
		delete(symbols, k)
	}
}
func drawSymbol(id string, paths [][]int, x, y, c int) {
	if clipped && !visible(y-2, 44) {
		return
	}
	size := 24
	if id == "Brand" {
		size = 42
	} else {
		x -= 2
		y -= 2
	}
	n := int(px(size))
	if n < 1 || n > 512 {
		return
	}
	c = ink(c)
	key := symbolKey{id, c, n}
	b := symbols[key]
	if b == 0 {
		var info [11]uint32
		info[0] = 40
		info[1] = uint32(n)
		info[2] = uint32(-n)
		info[3] = 1 | 32<<16
		var ptr unsafe.Pointer
		b = g("CreateDIBSection", dc, addr(&info), 0, addr(&ptr), 0, 0)
		if b == 0 {
			return
		}
		pixels := unsafe.Slice((*uint32)(ptr), n*n)
		const samples = 6
		scale := float64(size) / float64(n*samples)
		for py := range n {
			for px := range n {
				var r, gr, bl, count int
				for sy := range samples {
					for sx := range samples {
						x := (float64(px*samples+sx)+.5)*scale - 2
						y := (float64(py*samples+sy)+.5)*scale - 2
						value := symbolPixel(id, x, y, c, paths)
						if value >= 0 {
							r += (value >> 16) & 255
							gr += (value >> 8) & 255
							bl += value & 255
							count++
						}
					}
				}
				const m = samples * samples
				pixels[py*n+px] = uint32((255*count/m)<<24 | (r/m)<<16 | (gr/m)<<8 | bl/m)
			}
		}
		symbols[key] = b
	}
	src := g("CreateCompatibleDC", dc)
	old := g("SelectObject", src, b)
	blend.Call(dc, px(x), px(y), H(n), H(n), src, 0, 0, H(n), H(n), 0x01ff0000)
	g("SelectObject", src, old)
	g("DeleteDC", src)
}
func stroke(x, y, a, b, u, v, w float64) bool {
	dx, dy := u-a, v-b
	t := max(0, min(1, ((x-a)*dx+(y-b)*dy)/max(.0001, dx*dx+dy*dy)))
	x -= a + t*dx
	y -= b + t*dy
	return x*x+y*y <= w*w
}
func symbolPixel(id string, x, y float64, color int, paths [][]int) int {
	oval := func(a, b, w, h float64) float64 { return math.Pow((x-a)/w, 2) + math.Pow((y-b)/h, 2) }
	shade := func(a, b int, t float64) int { return mix(a, b, int(255*max(0, min(1, t))), 255) }
	switch id {
	case "Timers", "Clock":
		d := oval(10, 10, 9, 9)
		if d > 1 {
			return -1
		}
		if d > .63 || stroke(x, y, 10, 5, 10, 10, 1) || stroke(x, y, 10, 10, 14, 12, 1) {
			return color
		}
		return -1
	case "Knob":
		if oval(9.5, 9.5, 9.5, 9.5) < 1 {
			return color
		}
		return -1
	case "Eyes":
		for _, left := range []float64{4.25, 15.75} {
			d := oval(left, 10, 5.55, 9.1)
			if d > 1 {
				continue
			}
			if contrast.active {
				if oval(left-1.4, 10.7, 3.45, 5.45) < 1 && oval(left-2.65, 8.1, 1, 1.35) >= 1 {
					return contrast.window
				}
				return color
			}
			if oval(left-2.65, 8.1, 1, 1.35) < 1 {
				return white
			}
			if iris := oval(left-1.4, 10.7, 3.45, 5.45); iris < 1 {
				if iris < .62 {
					return 0x181422
				}
				return shade(0x2a1925, 0xab7046, (y-6)/10)
			}
			return shade(0xffffff, 0xaab7d3, .6*d*d+.3*(y-6)/10)
		}
		return -1
	case "Brand":
		if stroke(x, y, 4, 32, 13, 6, 3.45) || stroke(x, y, 13, 6, 26, 32, 3.45) || stroke(x, y, 26, 32, 35, 6, 3.45) {
			if contrast.active {
				return color
			}
			if x > 23 {
				return shade(0xbf83ff, 0xff388f, (x-23)/10)
			}
			return shade(0x4df2dc, 0x9284ff, (x-4)/20)
		}
		return -1
	case "Warn":
		if stroke(x, y, 10, 7, 10, 12, 1.23) || oval(10, 15.1, 1.3, 1.3) < 1 {
			if contrast.active {
				return contrast.window
			}
			return 0x50351c
		}
		if (y <= 17.2 && y >= 2 && math.Abs(x-10) <= (y-2)*.58+1.4) || stroke(x, y, 1.6, 17, 18.4, 17, 1.6) || oval(10, 2.7, 1.6, 1.6) < 1 {
			if contrast.active {
				return color
			}
			return shade(0xffeb82, 0xff9e17, (y-5)/14)
		}
		return -1
	case "Temp":
		if oval(9, 15, 3.1, 3.1) < 1 || stroke(x, y, 9, 7, 9, 15, 1.25) {
			if contrast.active {
				return contrast.window
			}
			if color == muted {
				return 0x638dc4
			}
			return shade(0xff943a, 0xf03845, (y-6)/10)
		}
		if stroke(x, y, 9, 3, 9, 15, 3.2) || oval(9, 15, 5, 5) < 1 {
			if contrast.active {
				return color
			}
			return shade(0xffffff, 0xb6cce6, (x-7)/6)
		}
		if x > 13 && x < 17 && y > 1 && y < 11 && math.Mod(y-1, 3.5) < 1.4 {
			return color
		}
		return -1
	}
	for _, p := range paths {
		for j := 2; j < len(p); j += 2 {
			if stroke(x, y, float64(p[j-2]), float64(p[j-1]), float64(p[j]), float64(p[j+1]), .94) {
				return color
			}
		}
	}
	return -1
}

// At low pixel densities a small font can otherwise lose thin strokes on
// dark backgrounds. Rasterize its coverage at higher resolution and cache
// only currently visible lines. High-DPI windows use native text directly.
type glyphKey struct {
	text, face                            string
	size, weight, color, flags, w, h, dpi int
}
type glyph struct {
	bmp  H
	used bool
}

var glyphs = map[glyphKey]glyph{}

func sweepText() {
	for k, t := range glyphs {
		if !t.used {
			g("DeleteObject", t.bmp)
			delete(glyphs, k)
		} else {
			t.used = false
			glyphs[k] = t
		}
	}
}
func textScale() int {
	if dpi >= 192 {
		return 1
	}
	if dpi >= 144 {
		return 2
	}
	if dpi >= 120 {
		return 3
	}
	return 4
}
func smoothText(x, y, w, h, size, weight, c, flags int, s, face string) bool {
	if textScale() == 1 || w > 2200 || h > 160 || len(s) > 700 || len(glyphs) > 450 {
		return false
	}
	if x >= W || x+w <= 0 || y >= Height || y+h <= 0 || clipped && (y >= bottom || y+h <= top) {
		return true
	}
	ww, hh := int(px(x+w)-px(x)), int(px(y+h)-px(y))
	if ww <= 0 || hh <= 0 {
		return true
	}
	key := glyphKey{s, face, size, weight, c, flags, ww, hh, dpi}
	t := glyphs[key]
	buffer := g("CreateCompatibleDC", dc)
	if buffer == 0 {
		return false
	}
	defer g("DeleteDC", buffer)
	if t.bmp == 0 {
		scale := textScale()
		dib := func(width, height int) (H, []uint32) {
			var ptr unsafe.Pointer
			var desc [11]uint32
			desc[0] = 40
			desc[1] = uint32(width)
			desc[2] = uint32(-height)
			desc[3] = 1 | 32<<16
			handle := g("CreateDIBSection", dc, addr(&desc), 0, addr(&ptr), 0, 0)
			if handle == 0 {
				return 0, nil
			}
			return handle, unsafe.Slice((*uint32)(ptr), width*height)
		}
		width, height := ww*scale, hh*scale
		src, mask := dib(width, height)
		if src == 0 {
			return false
		}
		defer g("DeleteObject", src)
		old := g("SelectObject", buffer, src)
		g("PatBlt", buffer, 0, 0, H(width), H(height), 0x42)
		g("SetTextColor", buffer, 0xffffff)
		g("SetBkMode", buffer, 1)
		g("SelectObject", buffer, font(size*scale, weight, face))
		rc := rect{0, 0, int32(width), int32(height)}
		u("DrawTextW", buffer, str(s), ^H(0), addr(&rc), H(flags|2048|32768))
		g("GdiFlush")
		g("SelectObject", buffer, old)
		dst, pixels := dib(ww, hh)
		if dst == 0 {
			return false
		}
		clear(pixels)
		for row := range hh {
			for col := range ww {
				i := (row*width + col) * scale
				alpha := uint32(0)
				for j := range scale {
					off := i + j*width
					for k := range scale {
						m := mask[off+k]
						alpha += (m & 255) + 2*((m>>8)&255) + ((m >> 16) & 255)
					}
				}
				if alpha == 0 {
					continue
				}
				samples := uint32(4 * scale * scale)
				alpha = min(255, (alpha+samples/2)/samples)
				alpha += alpha * (255 - alpha) / 740
				r, gr, b := uint32(c>>16), uint32((c>>8)&255), uint32(c&255)
				pixels[row*ww+col] = alpha<<24 | (r*alpha/255)<<16 | (gr*alpha/255)<<8 | (b * alpha / 255)
			}
		}
		t.bmp = dst
	}
	t.used = true
	glyphs[key] = t
	old := g("SelectObject", buffer, t.bmp)
	ok, _, _ := blend.Call(dc, px(x), px(y), H(ww), H(hh), buffer, 0, 0, H(ww), H(hh), 0x01ff0000)
	g("SelectObject", buffer, old)
	return ok != 0
}
