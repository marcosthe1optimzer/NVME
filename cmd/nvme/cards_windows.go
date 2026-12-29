package main

import "nvme/internal/engine"

var cardHeights = map[string]int{}
var cardLayoutWidth, cardLayoutDPI int

func cardTextHeight(w int, s string) int {
	if w != cardLayoutWidth || dpi != cardLayoutDPI {
		clear(cardHeights)
		cardLayoutWidth, cardLayoutDPI = w, dpi
	}
	if h := cardHeights[s]; h != 0 {
		return h
	}
	h := wrappedHeight(w, 15, s)
	cardHeights[s] = h
	return h
}

// Use the same semibold metrics as the status line. Render a full second
// line when an explicit contrast label or a second reading needs room.
func readingHeight(w int, value string) int {
	if len([]rune(value))*15 < w {
		return 27
	}
	h, _ := measureFontWrap(w-3, 14, 600, "Segoe UI Semibold", value)
	return max(27, h+3)
}

type cardStatus struct {
	value          string
	accent, height int
}

func statusFor(i engine.Item, width int) cardStatus {
	value, accent := cardReading(i)
	return cardStatus{value, accent, readingHeight(width-36, value)}
}

func drawTweak(i engine.Item, x, y, w, h int, status cardStatus) {
	queued := selected[i.ID]
	scope, quiet = i.ID, true
	defer func() { scope, quiet = "", false }()
	body, border := card, edge
	if over(x, y, w, h) {
		body, border = raised, 0x586994
	}
	if queued {
		body, border = 0x252341, 0xba558a
	}
	box(x, y, w, h, 17, body, border)
	nextAction = "card"
	add(x, y, w, h, func() { detail = i.ID }, "")
	undo, pickable := describeTweak(i)
	if visible(y, h) {
		tone, tile := blue, 0x253860
		switch i.Group {
		case "Privacy", "Search", "AI":
			tone, tile = green, 0x173c43
		case "Input", "Gaming", "Graphics":
			tone, tile = 0xc6b3ff, 0x342e5b
		case "Power":
			tone, tile = gold, 0x403044
		}
		box(x+17, y+15, 37, 37, 12, tile, tile)
		icon(i.Group, x+25, y+23, tone)
		if len([]rune(i.Title))*10 <= w-80 {
			label(x+66, y+11, w-80, 45, 17, 700, white, i.Title)
		} else {
			text(x+66, y+13, w-80, 45, 17, 700, white, 16, i.Title)
		}
		lineY := y + h - 56 - status.height
		wrap(x+18, y+63, w-36, lineY-y-64, 15, light, i.Info)
		if status.height == 27 {
			label(x+18, lineY, w-36, 27, 14, 600, status.accent, status.value)
		} else {
			text(x+18, lineY, w-36, status.height, 14, 600, status.accent, 16, status.value)
		}
		add(x+16, lineY, w-32, status.height, nil, status.value+"    /    Target  "+targetText(i))
		fill(x+17, y+h-52, w-34, 1, mix(body, white, 10, 100))
		flags(i, x+18, y+h-35)
	}
	right := x + w - 16
	if undo {
		button(right-133, y+h-42, 133, 32, "Undo 200 ms", false, func() { restoreID(i.ID) })
	} else if pickable {
		target := targetText(i)
		caption := "Set to " + target
		if i.Kind == "Plan" {
			caption = "Activate"
		} else if i.Kind == "Create" {
			caption = "Create copy"
		}
		if queued {
			caption = "Queued  ·  Remove"
		}
		bw := min(w-152, max(105, len(caption)*7+29))
		nextAction = "queue"
		button(right-bw, y+h-42, bw, 32, caption, queued, func() { pick(i.ID) })
		add(right-bw, y+h-42, bw, 32, nil, "Target  "+target+"    /    Review before applying")
	} else if visible(y, h) {
		text(x+138, y+h-43, w-154, 34, 14, 600, status.accent, 38, stateLabel(i))
		if why := snap.States[i.ID].Reason; why != "" {
			add(x+138, y+h-43, w-154, 34, nil, why)
		}
	}
}
