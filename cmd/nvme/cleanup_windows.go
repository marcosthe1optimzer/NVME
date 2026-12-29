package main

import (
	"fmt"
	"nvme/internal/platform"
	"path/filepath"
	"strings"
)

var report platform.TempReport
var looking, scanned bool
var age = 7

func bytesLabel(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	if n < 1<<20 {
		return fmt.Sprintf("%.1f KiB", float64(n)/1024)
	}
	if n < 1<<30 {
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%.2f GiB", float64(n)/(1<<30))
}
func temps(f *platform.TempFile) {
	if dir == "" || busy || looking {
		return
	}
	if f != nil {
		action := "Quarantine"
		if f.Held {
			action = "Restore"
		}
		if !confirm(fmt.Sprintf("%s %s (%s)?\n\nClose the owning app first. Moving a file could interrupt setup or remove a diagnostic log. This action frees no disk space.", action, filepath.Join(f.Source, f.Name), bytesLabel(f.Size))) {
			return
		}
	}
	looking = true
	days := age
	status = "Checking temporary files…"
	go func() {
		var err error
		if f != nil {
			err = platform.MoveTemp(f.Source, f.Destination, *f)
		}
		result := platform.ScanTemps(dir, days)
		post(func() {
			looking = false
			scanned = true
			report = result
			if page == "Cleanup" {
				status = fmt.Sprintf("Temporary files   •   %d files scanned", result.Scanned)
				if f == nil {
					scroll = 0
				}
			}
			if err != nil {
				notice(err.Error())
			}
		})
	}()
}
func cleanup() {
	button(X, Y, 154, 39, "Scan temp files", true, func() { temps(nil) })
	if scanned && !looking {
		for j, held := range []bool{false, true} {
			total := 0
			for _, f := range report.Files {
				if f.Held == held && matches(f.Name) {
					total++
				}
			}
			if total == 0 {
				continue
			}
			action := "Quarantine"
			if held {
				action = "Restore"
			}
			button(X+167+178*j, Y, 166, 39, fmt.Sprintf("%s (%d)", action, total), false, func() { bulkFiles(held, action) })
		}
	}
	Y += 53
	x := X
	for _, days := range []int{1, 7, 30} {
		text := fmt.Sprintf("%d+ days", days)
		if days == 1 {
			text = "24+ hours"
		}
		button(x, Y, 112, 35, text, age == days, func() {
			if !looking && !busy && dir != "" {
				age = days
				temps(nil)
			}
		})
		x += 123
	}
	Y += 53
	if looking {
		title("Scanning temporary folders…")
		return
	}
	if !scanned {
		note("Scan user Temp folders and subfolders for old .tmp, .temp, .log, .etl, .dmp and .cache files. Choose a minimum age above.")
		note("Nothing moves until you confirm. Quarantine keeps the files for restoration and frees no disk space.")
		return
	}
	var count, held int
	var a, b int64
	for _, f := range report.Files {
		if f.Held {
			held++
			b += f.Size
		} else {
			count++
			a += f.Size
		}
	}
	title(fmt.Sprintf("%d eligible  •  %s      /      %d held  •  %s", count, bytesLabel(a), held, bytesLabel(b)))
	note(fmt.Sprintf("%d files checked   •   %d recent matches   •   %d skipped   •   %s", report.Scanned, report.Recent, report.Skipped, strings.Join(report.Roots, "   /   ")))
	for _, s := range report.Issues {
		note("Partial scan   •   " + s)
	}
	if count == 0 && held == 0 {
		title("No eligible files found")
		note("Only temporary, log, trace, dump and cache files older than the selected limit qualify.")
		return
	}
	note("Quarantine moves files without deleting them. Use Restore here to put them back. Close affected apps first.")
	search(X, Y, B, "Filter files by name or folder")
	Y += 55
	// An unbounded temp directory should not allocate controls for every
	// file on every mouse move. Include the endpoints and the focused file
	// with its neighbours, even after a rescan reorders the results.
	rows := make([]int, 0, len(report.Files))
	anchor := -2
	for _, held := range []bool{true, false} {
		for j := range report.Files {
			f := &report.Files[j]
			if f.Held != held || !matches(f.Name) {
				continue
			}
			if focusedFile != nil && *focusedFile == *f {
				anchor = len(rows)
			}
			rows = append(rows, j)
		}
	}
	for index, j := range rows {
		if fileRowNeeded(index, len(rows), anchor) || visible(Y, 68) {
			f := report.Files[j]
			scope = fmt.Sprintf("file:%t:%d:%d:%s", f.Held, f.Size, f.Modified, filepath.Join(f.Source, f.Name))
			start := len(hits)
			box(X, Y, B, 68, 12, card, edge)
			label(X+16, Y+8, B-191, 23, 15, 600, white, filepath.Base(f.Name))
			label(X+16, Y+32, B-191, 24, 14, 400, muted, bytesLabel(f.Size)+"   •   "+filepath.Dir(filepath.Join(f.Source, f.Name)))
			add(X, Y, B-185, 68, nil, filepath.Join(f.Source, f.Name))
			icon("Warn", X+B-170, Y+24, gold)
			add(X+B-174, Y+20, 32, 30, nil, "Moving temporary files can interrupt open applications.")
			s := "Quarantine"
			if f.Held {
				s = "Restore"
			}
			button(X+B-130, Y+15, 113, 38, s, false, func() { temps(&f) })
			for n := start; n < len(hits); n++ {
				hits[n].file = &f
			}
			scope = ""
		}
		Y += 79
	}
}

var focusedFile *platform.TempFile

func fileRowNeeded(index, count, anchor int) bool {
	return index == 0 || index == count-1 || (index >= anchor-1 && index <= anchor+1)
}

// Use the exact filtered snapshot from review. Files created afterwards never
// enter this operation. MoveTemp checks every file again before moving it.
func bulkFiles(held bool, action string) {
	if dir == "" || busy || looking || !scanned {
		return
	}
	var files []platform.TempFile
	var size int64
	for _, f := range report.Files {
		if f.Held == held && matches(f.Name) {
			files = append(files, f)
			size += f.Size
		}
	}
	if len(files) == 0 || !confirm(fmt.Sprintf("%s %d matching files (%s)?\n\nClose affected apps first. Moving logs or temporary files can interrupt an installation. Files stay on disk and existing destinations are never overwritten.", action, len(files), bytesLabel(size))) {
		return
	}
	days := age
	looking = true
	status = action + " in progress…"
	go func() {
		moved := 0
		first := ""
		for _, file := range files {
			if err := platform.MoveTemp(file.Source, file.Destination, file); err == nil {
				moved++
			} else if first == "" {
				first = err.Error()
			}
		}
		result := platform.ScanTemps(dir, days)
		post(func() {
			report = result
			looking = false
			if page == "Cleanup" {
				scroll = 0
			}
			status = fmt.Sprintf("%s   •   %d moved   /   %d skipped", action, moved, len(files)-moved)
			if first != "" {
				notice(status + "\n\n" + first)
			}
		})
	}()
}
