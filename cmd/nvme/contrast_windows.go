package main

import "unsafe"

// Contrast themes are read-only. Keep system colour roles separate from the
// app's RGB literals, even when a user's palette happens to match one.
type contrastPalette struct {
	active                                        bool
	window, ink, selection, selectedInk, disabled int
}

var contrast contrastPalette

const (
	selectedSurface = -2
	selectedText    = -3
	disabledText    = -4
	indicator       = -5
)

func syncContrast() {
	// HIGHCONTRASTW, SPI_GETHIGHCONTRAST, HCF_HIGHCONTRASTON
	var hc struct {
		size, flags uint32
		scheme      H
	}
	hc.size = uint32(unsafe.Sizeof(hc))
	if u("SystemParametersInfoW", 0x42, H(hc.size), addr(&hc), 0) == 0 {
		return
	}
	var colors contrastPalette
	if hc.flags&1 != 0 {
		color := func(id H) int { return int(rgb(int(u("GetSysColor", id)))) }
		colors = contrastPalette{active: true, window: color(5), ink: color(8), selection: color(13), selectedInk: color(14), disabled: color(17)}
	}
	setContrast(colors)
}
func setContrast(next contrastPalette) {
	if contrast == next {
		return
	}
	contrast = next
	freeSymbols()
	sweepSurfaces(true)
	for k, glyph := range glyphs {
		g("DeleteObject", glyph.bmp)
		delete(glyphs, k)
	}
	redraw()
}
func ink(c int) int {
	if !contrast.active {
		return c
	}
	switch c {
	case selectedText:
		return contrast.selectedInk
	case disabledText:
		return contrast.disabled
	}
	return contrast.ink
}
func surfaceColors(fill, border int) (int, int) {
	if !contrast.active {
		return fill, border
	}
	switch fill {
	case selectedSurface:
		return contrast.selection, contrast.ink
	case indicator:
		return contrast.ink, contrast.ink
	}
	if fill == border {
		return contrast.window, contrast.window
	}
	if border == disabledText {
		return contrast.window, contrast.disabled
	}
	return contrast.window, contrast.ink
}
func markColor(c int) int {
	if contrast.active {
		return indicator
	}
	return c
}
