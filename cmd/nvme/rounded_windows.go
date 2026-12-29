package main

import (
	"math"
	"unsafe"
)

// Cached, premultiplied surfaces at the physical pixel size. Solid centers
// are copied as spans. Only edge pixels need a coverage calculation.
type surfaceKey struct{ w, h, r, b, fill, stroke int }

var surfaces = map[surfaceKey]glyph{}
var surfacePixels int

func sweepSurfaces(all bool) {
	for key, v := range surfaces {
		if all || !v.used {
			g("DeleteObject", v.bmp)
			delete(surfaces, key)
			surfacePixels -= key.w * key.h
		} else {
			v.used = false
			surfaces[key] = v
		}
	}
}
func coverage(distance float64) int { return int(max(0., min(1., distance+.5))*255 + .5) }

// A hollow surface draws the antialiased focus outline without covering
// the text or fill below it. Negative values are outside the RGB palette.
const hollow = -1

func edgePixel(d float64, k surfaceKey) uint32 {
	a := coverage(d)
	if a == 0 {
		return 0
	}
	f := coverage(d - float64(k.b))
	if k.fill == hollow {
		a -= f
		f = 0
	}
	if f == 255 {
		return uint32(k.fill) | 0xff000000
	}
	v := uint32(a) << 24
	for shift := 0; shift <= 16; shift += 8 {
		v |= uint32((((k.stroke>>shift)&255)*(a-f)+((k.fill>>shift)&255)*f+127)/255) << shift
	}
	return v
}
func rasterSurface(k surfaceKey, p []uint32) {
	w, h, r := k.w, k.h, k.r
	for y := 0; y < (h+1)/2; y++ {
		line := p[y*w : (y+1)*w]
		if y > r {
			copy(line, p[(y-1)*w:y*w])
		} else {
			c := edgePixel(float64(y)+.5, k)
			for j := r; j < w-r; j++ {
				line[j] = c
			}
			for x := 0; x < r; x++ {
				dx, dy := float64(r-x)-.5, max(0., float64(r-y)-.5)
				v := edgePixel(float64(r)-math.Hypot(dx, dy), k)
				line[x], line[w-1-x] = v, v
			}
		}
		if y != h-1-y {
			copy(p[(h-1-y)*w:], line)
		}
	}
}
func rounded(x, y, w, h, r, fill, stroke int) bool {
	if x >= W || x+w <= 0 || y >= Height || y+h <= 0 || clipped && (y >= bottom || y+h <= top) {
		return true
	}
	ww, hh := int(px(x+w)-px(x)), int(px(y+h)-px(y))
	if ww < 2 || hh < 2 {
		return false
	}
	radius := min(int(px(r)), ww/2, hh/2)
	k := surfaceKey{ww, hh, radius, max(1, (dpi+48)/96), fill, stroke}
	if fill == hollow {
		k.b = max(2, int(px(2)))
	}
	t := surfaces[k]
	if t.bmp == 0 {
		if ww*hh > 3000000 || surfacePixels+ww*hh > 12000000 || len(surfaces) > 360 {
			return false
		}
		info := [11]uint32{40, uint32(ww), uint32(-hh), 1 | 32<<16}
		var ptr unsafe.Pointer
		t.bmp = g("CreateDIBSection", dc, addr(&info), 0, addr(&ptr), 0, 0)
		if t.bmp == 0 {
			return false
		}
		rasterSurface(k, unsafe.Slice((*uint32)(ptr), ww*hh))
		surfacePixels += ww * hh
	}
	t.used = true
	surfaces[k] = t
	buf := g("CreateCompatibleDC", dc)
	if buf == 0 {
		return false
	}
	old := g("SelectObject", buf, t.bmp)
	ok, _, _ := blend.Call(dc, px(x), px(y), H(ww), H(hh), buf, 0, 0, H(ww), H(hh), 0x01ff0000)
	g("SelectObject", buf, old)
	g("DeleteDC", buf)
	return ok != 0
}
