package main

import (
	"fmt"
	"nvme/internal/engine"
	"nvme/internal/platform"
	"strings"
)

var expandedPlan string

func ratePlans() {
	title("Power plan rater")
	note("100 requires all 13 plugged-in settings to match the NVME profile. Expand a plan to see every deduction. Use Benchmarks to measure game performance.")
	plans := append([]platform.Plan(nil), snap.Plans...)
	for n, p := range plans {
		if strings.EqualFold(p.ID, snap.Active) {
			plans[0], plans[n] = plans[n], plans[0]
			break
		}
	}
	if len(plans) == 0 {
		row("No readable plans", "Windows returned no AC settings. Click to check again.", scan)
	}
	for _, p := range plans {
		scope = "plan:" + strings.ToLower(p.ID)
		r := p.Rating
		active := strings.EqualFold(p.ID, snap.Active)
		border, accent := edge, blue
		if active {
			border, accent = 0x356574, green
		}
		open := expandedPlan == p.ID
		box(X, Y, B, 122, 16, card, border)
		x := X + 18
		if active {
			box(x, Y+15, 62, 24, 9, 0x163c43, 0x266256)
			center(x, Y+15, 62, 24, 12, 650, green, "ACTIVE")
			x += 73
		}
		name := p.Name
		if name == "" {
			name = p.ID
		}
		label(x, Y+10, X+B-x-155, 32, 17, 700, white, name)
		score := "Incomplete"
		summary := fmt.Sprintf("%d of 13 match", r.Matches)
		if r.Points != nil {
			score = fmt.Sprintf("%d / 100", *r.Points)
			if r.Matches == 13 {
				summary += "    •    Exact match"
			} else {
				summary += fmt.Sprintf("    •    %d points lost", 100-*r.Points)
			}
		} else {
			summary += fmt.Sprintf("    •    %d unverified", len(r.Unknown))
		}
		center(X+B-152, Y+7, 141, 39, 18, 700, accent, score)
		label(X+18, Y+47, B-204, 30, 14, 500, light, summary)
		caption := "Show settings"
		if open {
			caption = "Hide settings"
		}
		nextAction = "expand"
		button(X+B-161, Y+47, 143, 32, caption, false, func() {
			if open {
				expandedPlan = ""
			} else {
				expandedPlan = p.ID
			}
		})
		box(X+18, Y+95, B-36, 7, 4, 0x323950, 0x323950)
		if r.Points != nil && *r.Points > 0 {
			box(X+18, Y+95, (B-36)*(*r.Points)/100, 7, 4, markColor(accent), markColor(accent))
		}
		add(X+15, Y+9, B-173, 33, nil, name+" • "+p.ID)
		Y += 128
		if open {
			col := B - 298
			box(X, Y, B, 39, 10, raised, edge)
			label(X+16, Y, col-18, 39, 14, 600, white, "AC setting")
			for j, h := range []string{"Read", "Target", "Points"} {
				center(X+col+j*96, Y, 96, 39, 14, 600, light, h)
			}
			Y += 43
			for n, row := range engine.ReferencePolicies() {
				if n%2 == 0 {
					box(X, Y, B, 35, 8, side, side)
				}
				v := p.Values[row.ID]
				earned := fmt.Sprintf("−%d", row.Weight)
				tone := gold
				if !row.Valid(v) {
					v = "Unknown"
					earned = "—"
					tone = muted
				} else if v == row.Target {
					tone = green
					earned = fmt.Sprintf("+%d", row.Weight)
				}
				label(X+16, Y, col-18, 35, 14, 500, light, row.Label)
				center(X+col, Y, 96, 35, 14, 600, tone, v)
				center(X+col+96, Y, 96, 35, 14, 600, white, row.Target)
				center(X+col+192, Y, 96, 35, 14, 600, tone, earned)
				nextAction = row.ID
				add(X, Y, B, 35, nil, engine.Lookup(row.Action).Info)
				Y += 36
			}
			Y += 9
		}
		Y += 9
		scope = ""
	}
}
