package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"nvme/internal/bench"
	"nvme/internal/engine"
	"nvme/internal/platform"
	"nvme/internal/profiles"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

type dialog struct {
	Size                           uint32
	Owner, Instance                H
	Filter, Custom                 *uint16
	MaxCustom, Index               uint32
	File                           *uint16
	Length                         uint32
	FileTitle                      *uint16
	MaxTitle                       uint32
	Dir, Caption                   *uint16
	Flags                          uint32
	Offset, Extension              uint16
	Default                        *uint16
	Data, Hook, Template, Reserved H
	Reserved2, FlagsEx             uint32
}

func choose(save bool, ext string) string {
	var name [32768]uint16
	filter := []uint16{}
	for _, s := range []string{"NVME • " + strings.ToUpper(ext), "*." + ext, ""} {
		a, _ := windows.UTF16FromString(s)
		filter = append(filter, a...)
	}
	of := dialog{Owner: hwnd, File: &name[0], Length: 32768, Filter: &filter[0], Index: 1, Default: ptr(ext), Flags: 0x80000 | 0x800 | 8}
	of.Size = uint32(unsafe.Sizeof(of))
	method := "GetOpenFileNameW"
	if save {
		method = "GetSaveFileNameW"
		of.Flags |= 2
	} else {
		of.Flags |= 0x1000
	}
	p := windows.NewLazySystemDLL("comdlg32.dll").NewProc(method)
	ok, _, _ := p.Call(uintptr(unsafe.Pointer(&of)))
	runtime.KeepAlive(of)
	if ok == 0 {
		return ""
	}
	path := windows.UTF16ToString(name[:])
	if !strings.EqualFold(filepath.Ext(path), "."+ext) || strings.HasPrefix(strings.ToLower(path), strings.ToLower(dir+"\\")) {
		notice("Choose the matching extension outside NVME's recovery folder.")
		return ""
	}
	return path
}
func finishFile(e error, s string) {
	post(func() {
		if e != nil {
			notice(e.Error())
			return
		}
		status = s
	})
}
func exportProfile() {
	list := ids()
	if len(list) == 0 {
		notice("Stage at least one setting first.")
		return
	}
	p := choose(true, "json")
	if p == "" {
		return
	}
	name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	if len(name) > 125 {
		notice("Choose a shorter name.")
		return
	}
	go func() {
		finishFile(engine.Save(p, profiles.File{Version: 1, Name: name, IDs: list}), "Profile saved • "+name)
	}()
}
func importProfile() {
	p := choose(false, "json")
	if p == "" {
		return
	}
	go func() {
		info, e := os.Stat(p)
		if e != nil || !info.Mode().IsRegular() || info.Size() > 16384 {
			finishFile(errors.New("expected a local profile under 16 KiB"), "")
			return
		}
		raw, e := os.ReadFile(p)
		if e != nil {
			finishFile(e, "")
			return
		}
		f, e := profiles.Parse(raw)
		if e != nil {
			finishFile(e, "")
			return
		}
		post(func() { stage(f.Name, f.IDs) })
	}()
}
func diagnosticZip() {
	p := choose(true, "zip")
	if p == "" {
		return
	}
	// Whitelist only numerical counts and built-in action IDs, never raw machine data.
	s := fmt.Sprintf("NVME 1.5.4\nScan %s\nDevice records %d\nPower plans %d\n", lastScan, len(drivers), len(snap.Plans))
	for _, i := range engine.Catalog {
		if i.Auto() {
			s += i.ID + "   " + stateLabel(i) + "\n"
		}
	}
	go func() {
		f, e := os.CreateTemp(filepath.Dir(p), "report-")
		if e != nil {
			finishFile(e, "")
			return
		}
		defer os.Remove(f.Name())
		z := zip.NewWriter(f)
		w, e := z.Create("summary.txt")
		if e == nil {
			_, e = w.Write([]byte(s))
		}
		e = errors.Join(e, z.Close(), f.Close())
		if e == nil {
			e = os.Rename(f.Name(), p)
		}
		finishFile(e, "Redacted diagnostics saved")
	}()
}

var runs []bench.Run
var group = "A"
var capChoice = "240 FPS"
var importing bool

func capValue() int { var v int; fmt.Sscanf(capChoice, "%d", &v); return v }
func importRun() {
	if importing || loadingRuns || runsBlocked || dir == "" {
		return
	}
	p := choose(false, "csv")
	if p == "" {
		return
	}
	analyzeRun(p, "")
}

var captureGame = "Fortnite"

func analyzeRun(p, game string) {
	if loadingRuns || importing || runsBlocked || dir == "" {
		notice("Wait for saved benchmarks to load or archive unreadable results first.")
		return
	}
	tag := group
	cap := capValue()
	notes := query
	plan := snap.Plan
	display, driver := value("Displays"), value("Video drivers")
	importing = true
	status = "Reading PresentMon capture…"
	if game != "" {
		status = "PresentMon • 10 second lead-in, then a 60 second capture"
	}
	old := runs
	go func() {
		if game != "" {
			dest, err := platform.Capture(dir, game)
			if err != nil {
				post(func() { importing = false; status = "Capture unavailable"; notice(err.Error()) })
				return
			}
			p = dest
		}
		f, e := os.Open(p)
		var r bench.Run
		if e == nil {
			var info os.FileInfo
			info, e = f.Stat()
			if e == nil && (!info.Mode().IsRegular() || info.Size() > 512<<20) {
				e = errors.New("select a CSV up to 512 MiB")
			}
			if e == nil {
				r, e = bench.Analyze(f, cap)
			}
			f.Close()
		}
		if e == nil {
			r.Display = display
			r.Driver = driver
			r.Plan = plan
			r.Group = tag
			r.Notes = notes
			e = bench.SaveRun(dir, old, r)
			if e == nil {
				old = append(old, r)
			}
		}
		post(func() {
			importing = false
			if e != nil {
				status = "Import failed"
				notice(e.Error())
				return
			}
			runs = old
			status = "Imported at " + time.Now().Format("15:04:05")
		})
	}()
}

var loadingRuns = true
var runsBlocked bool

func loadRuns() {
	list, e := bench.LoadRuns(dir)
	post(func() {
		loadingRuns = false
		runsBlocked = e != nil
		runs = list
	})
}
func newComparison() {
	if importing || loadingRuns || dir == "" {
		return
	}
	prompt := "Archive the current results locally and start a new comparison?"
	if runsBlocked {
		prompt = "The saved file could not be read. Move it intact to a separate local archive and start a new comparison? The old data will be preserved."
	}
	if !confirm(prompt) {
		return
	}
	importing = true
	go func() {
		p, e := bench.ArchiveRuns(dir)
		post(func() {
			importing = false
			if e != nil {
				notice(e.Error())
				return
			}
			runs = nil
			runsBlocked = false
			runNotes = ""
			if page == "Benchmarks" {
				query = ""
			}
			if p != "" {
				notice("Previous benchmark file saved at " + p)
			}
		})
	}()
}
func pair() (a, b bench.Run) {
	for _, r := range runs {
		if r.Group == "A" {
			a = r
		} else if r.Group == "B" {
			b = r
		}
	}
	return
}
func lastBench() string {
	if loadingRuns {
		return "Loading benchmark history…"
	}
	if runsBlocked {
		return "Benchmark history unavailable • open Benchmarks"
	}
	a, b := pair()
	if a.N == 0 || b.N == 0 {
		return "Import an A and B capture to compare frame times."
	}
	return bench.Compare(a, b)
}
func benchmarks() {
	if loadingRuns {
		note("Loading benchmark history…")
		return
	}
	if dir == "" {
		note("Local storage is unavailable. Benchmark imports are paused.")
		return
	}
	if runsBlocked {
		title("Saved results need attention")
		note("NVME could not read runs.json. Your file is unchanged. Archive it to a separate folder before starting a new comparison.")
		button(X, Y, 175, 40, "Archive and reset", true, newComparison)
		Y += 54
		return
	}
	search(X, Y, B, "Matching notes • game version, route, mode, resolution, scale, temperature")
	Y += 49
	chips([]string{"A", "B", "Warm-up"}, &group)
	chips([]string{"240 FPS", "300 FPS", "165 FPS", "144 FPS", "120 FPS", "60 FPS", "Uncapped"}, &capChoice)
	button(X, Y, 194, 39, "Import PresentMon CSV", true, importRun)
	button(X+205, Y, 142, 39, "Revert last batch", false, func() { undo(snap.History.Last(), "") })
	button(X+357, Y, 146, 39, "New comparison", false, newComparison)
	Y += 53
	nextAction = "game"
	button(X, Y, 172, 36, captureGame, false, func() {
		for n, s := range titles {
			if s == captureGame {
				captureGame = titles[(n+1)%len(titles)]
				return
			}
		}
	})
	button(X+184, Y, 172, 36, "Capture 60 seconds", false, func() {
		if !importing && confirm("Use the separately installed PresentMon console for "+captureGame+"? Return to the game within 10 seconds. One minute of frame data will be saved locally. Do not change plans during capture.") {
			analyzeRun("", exe[captureGame][0])
		}
	})
	button(X+368, Y, 112, 36, "Keep", false, func() { notice("Current settings are retained. You can still undo them from Recovery.") })
	Y += 52
	note(lastBench())
	note(bench.Verdict(runs))
	for _, g := range []string{"A", "B"} {
		if s := bench.Spread(runs, g); s != "" {
			note(s)
		}
	}
	note("Import one process and swap chain per CSV. Match three alternating runs per side. Keep leaves current settings in place. Revert restores the last NVME batch.")
	note("The plan, driver and display are sampled at import. Comparisons need a known app, driver and display. New captures count frames over budget and those more than 10% over. Legacy results use the exact budget only.")
	for j := len(runs) - 1; j >= 0; j-- {
		r := runs[j]
		if visible(Y, 300) {
			box(X, Y, B, 296, 13, card, edge)
			label(X+18, Y+8, B-34, 26, 16, 700, white, r.Group+"    /    "+r.App+"    •    "+r.When+"    •    "+r.Plan)
			label(X+18, Y+35, B-34, 25, 15, 600, blue, fmt.Sprintf("%.2f FPS average     •     %.2f FPS 1%% low     •     %.2f / %.2f / %.2f ms median / p95 / p99", r.Average, r.Low, r.Median, r.P95, r.P99))
			label(X+18, Y+63, B-34, 23, 14, 400, light, fmt.Sprintf("%d frames   •   %.2f s   •   %d >16.67 ms   •   %d skipped", r.N, r.Duration, r.Long, r.Skipped))
			label(X+18, Y+87, B-34, 23, 14, 400, light, r.BudgetLabel())
			peak := 1.
			for _, v := range r.Plot {
				peak = max(peak, v)
			}
			label(X+18, Y+112, B-34, 23, 13, 500, muted, fmt.Sprintf("Peak frame time per interval   •   0 – %.2f ms", peak))
			fill(X+18, Y+141, B-36, 62, bg)
			for n, v := range r.Plot {
				h := int(60 * v / peak)
				fill(X+18+(B-36)*n/len(r.Plot), Y+202-h, max(1, (B-36)/len(r.Plot)-1), max(1, h), blue)
			}
		}
		scope = fmt.Sprintf("run:%d:%s", j, r.When)
		for n, s := range []string{r.Driver, r.Display, r.Notes} {
			nextAction = []string{"driver", "display", "notes"}[n]
			label(X+17, Y+209+24*n, B-34, 23, 13, 400, light, s)
			add(X+17, Y+209+24*n, B-34, 23, nil, s)
		}
		scope = ""
		Y += 310
	}
}
