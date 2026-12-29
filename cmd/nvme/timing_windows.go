package main

import (
	"context"
	"errors"
	"fmt"
	"nvme/internal/platform"
	"nvme/internal/timing"
)

var clock timing.WindowsClock
var clockErr error
var snapshot float64
var timerResult timing.Result
var timerCancel context.CancelFunc
var timerDone, timerTotal int
var activePeriod uint32
var timerMessage string
var timerValid, closeWhenReady bool
var machineChecks = map[string]string{}
var savedExperiment = map[string]bool{}

func refreshTimer() { snapshot = timing.Snapshot() }
func initTimer() {
	clock, clockErr = timing.Open()
	snapshot = timing.Snapshot()
}
func resetTimer() {
	if activePeriod != 0 {
		if err := clock.End(activePeriod); err != nil {
			notice("The request could not be released. Close NVME before testing again.")
			return
		}
		activePeriod = 0
	}
	snapshot = timing.Snapshot()
	timerMessage = "Default restored. NVME has no active request."
}
func runTimer() {
	if timerCancel != nil {
		timerCancel()
		return
	}
	if clockErr != nil || activePeriod != 0 || busy || scanning || looking || importing || measuring {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	timerCancel = cancel
	timerDone = 0
	timerTotal = 1
	timerValid = false
	timerResult = timing.Result{}
	timerMessage = ""
	go func() {
		result, err := timing.Run(ctx, clock, clock.Min, clock.Max, func(done, total int) { post(func() { timerDone = done; timerTotal = total }) })
		post(func() {
			defer cancel()
			defer func() {
				if closeWhenReady {
					closeWhenReady = false
					u("PostMessageW", hwnd, 0x10, 0, 0)
				}
			}()
			timerCancel = nil
			snapshot = timing.Snapshot()
			switch {
			case err == context.Canceled || err == nil && ctx.Err() != nil:
				timerDone = 0
				timerMessage = "Test canceled. Run again while NVME stays visible."
				return
			case err != nil:
				timerDone = 0
				if errors.Is(err, timing.ErrRelease) {
					clockErr = err
				}
				timerMessage = err.Error()
			default:
				timerValid = true
				timerMessage = "Best in this test • " + timing.Name(result.Best)
			}
			timerResult = result
		})
	}()
}
func selectBest() {
	if !timerValid || timerCancel != nil || activePeriod != 0 {
		return
	}
	p := timerResult.Best
	if p == 0 {
		timerMessage = "Default selected. A finer request did not clearly improve this test."
		return
	}
	if !confirm("Request " + timing.Name(p) + " in NVME until reset or exit?\n\nThis can increase CPU wakeups, heat and battery use. Other processes and games may be unaffected. Windows can ignore a request when minimized.") {
		return
	}
	if e := clock.Begin(p); e != nil {
		notice(e.Error())
		return
	}
	activePeriod = p
	snapshot = timing.Snapshot()
	timerMessage = "Using " + timing.Name(p) + " in NVME until reset or exit."
}
func timerPage() {
	if clockErr != nil {
		note(clockErr.Error())
		return
	}
	// Keep the clock sample, process request and measured wake times distinct.
	w := (B - 24) / 3
	reported := "Unknown"
	if snapshot > 0 {
		reported = fmt.Sprintf("%.4f ms", snapshot)
	}
	best := "Run a test"
	if timerValid {
		best = timing.Name(timerResult.Best)
	}
	for j, pair := range [][2]string{{"System snapshot", reported}, {"NVME request", timing.Name(activePeriod)}, {"Best in test", best}} {
		x := X + (w+12)*j
		bgc, c := card, white
		if j == 2 && timerValid {
			bgc = 0x153538
			c = green
		}
		box(x, Y, w, 84, 13, bgc, edge)
		label(x+16, Y+10, w-30, 24, 14, 600, muted, pair[0])
		label(x+16, Y+35, w-30, 36, 21, 700, c, pair[1])
	}
	Y += 98
	box(X, Y, B, 124, 13, card, edge)
	info := "Compare Windows default with supported 1, 2 and 4 ms requests."
	if timerMessage != "" {
		info = timerMessage
	}
	var test, choose, reset, refresh func()
	action := "Test resolution"
	if timerCancel != nil {
		action = "Cancel test"
		test = runTimer
		info = fmt.Sprintf("Testing • %d of %d blocks. Keep this window visible.", timerDone, timerTotal)
	} else {
		refresh = refreshTimer
		if activePeriod != 0 {
			reset = resetTimer
		} else if !busy && !scanning && !looking && !importing && !measuring {
			test = runTimer
			if timerValid {
				choose = selectBest
			}
		} else {
			info = "Wait for the system scan or current operation to finish."
		}
	}
	label(X+16, Y+7, B-32, 29, 15, 600, light, info)
	button(X+16, Y+45, 146, 38, action, true, test)
	button(X+171, Y+45, 119, 38, "Select best", false, choose)
	button(X+299, Y+45, 93, 38, "Reset", false, reset)
	button(X+401, Y+45, 104, 38, "Refresh", false, refresh)
	label(X+16, Y+89, B-36, 22, 13, 400, muted, "NVME only   •   Higher timer precision may increase CPU power use.")
	fill(X+16, Y+116, B-32, 3, edge)
	if timerDone > 0 {
		fill(X+16, Y+116, (B-32)*timerDone/timerTotal, 3, green)
	}
	Y += 144
	if len(timerResult.Rows) > 0 {
		title("Wake times for a 1 ms wait")
		cw := (B - 24) / 4
		for j, s := range []string{"Request", "Median", "95th percentile", "P95 absolute error"} {
			label(X+14+j*cw, Y, cw-6, 22, 13, 600, muted, s)
		}
		Y += 28
		for _, r := range timerResult.Rows {
			c, bg := light, card
			if timerValid && timerResult.Best == r.Period {
				c = green
				bg = 0x153538
			}
			box(X, Y, B, 40, 8, bg, edge)
			label(X+14, Y, cw-3, 40, 14, 600, c, timing.Name(r.Period))
			if r.Issue != "" {
				label(X+14+cw, Y, B-cw-25, 40, 14, 400, gold, r.Issue)
			} else {
				for j, v := range []float64{r.Median, r.P95, r.Error95} {
					label(X+14+(j+1)*cw, Y, cw-4, 40, 14, 600, c, fmt.Sprintf("%.3f ms", v))
				}
			}
			Y += 46
		}
		Y += 9
	}
	note("Each setting gets 96 samples in four rounds. Best uses the lowest 95th-percentile absolute error. Ties within 0.05 ms favor Default, then the coarsest request.")
	note("Default uses no extra request from NVME. The snapshot is a system reading. This test measures NVME wake times only. It cannot measure game input lag or FPS.")
}
func scanExperiments() {
	s, e := platform.HPETState()
	if e != nil {
		s.State = "Unknown"
	}
	records := map[string]bool{}
	for _, key := range []string{platform.HPET, platform.HyperV} {
		id, err := platform.MachineReceipt(key)
		records[key] = id != "" || err != nil
	}
	post(func() { machineChecks[platform.HPET] = s.State; savedExperiment = records })
}
func launchExperiment(k string, restore bool) {
	arg := "--hpet"
	if k == platform.HyperV {
		arg = "--hyperv"
	}
	if restore {
		arg += "-restore"
	} else {
		arg += "-off"
	}
	runMachine(arg)
}
func runMachine(arg string) {
	if busy || scanning || session != "" || timerCancel != nil || looking || importing || stale {
		notice("Finish current work and rescan before reviewing a machine change.")
		return
	}
	busy = true
	status = "Waiting for administrator review…"
	go func() {
		err := platform.LaunchMachine(arg)
		post(func() {
			busy = false
			if err != nil {
				notice(err.Error())
			}
			scan()
		})
	}()
}
func extremePage() {
	title("System experiments")
	note("These settings affect all users and need administrator approval. A restart may be required. Neither has a proven game latency benefit.")
	for _, k := range []string{platform.HPET, platform.HyperV} {
		v := machineChecks[k]
		name := "HPET device"
		details := "Disables the ACPI high precision event timer device. Audio, timing or stability can regress. Boot settings stay untouched."
		if k == platform.HyperV {
			v = value("Hyper-V feature")
			if v != "On" && v != "Off" && v != "Not installed" {
				v = "Needs admin check"
			}
			name = "Hyper-V hypervisor feature"
			details = "Can interrupt VMs, WSL 2, Sandbox and Docker. Blocked when virtualization security or its status prevents a safe change."
		}
		if v == "" {
			v = "Unknown"
		}
		if scanning {
			v = "Checking…"
		}
		h := max(119, wrappedHeight(B-240, 14, details)+75)
		box(X, Y, B, h, 12, card, edge)
		label(X+17, Y+8, B-201, 28, 17, 700, white, name)
		wrap(X+17, Y+40, B-219, h-68, 14, light, details)
		label(X+B-176, Y+11, 157, 25, 14, 600, blue, v)
		saved := savedExperiment[k]
		caption := "Review disable"
		var action func()
		if saved {
			caption = "Review restore"
		}
		if !busy && !scanning && !stale && timerCancel == nil && session == "" && (saved || v == "On" || k == platform.HyperV && v != "Off" && v != "Not installed") {
			action = func() { launchExperiment(k, saved) }
		}
		scope = "experiment:" + k
		button(X+B-176, Y+46, 156, 39, caption, false, action)
		icon("Warn", X+17, Y+h-29, gold)
		add(X+14, Y+h-33, 28, 29, nil, details)
		icon("Temp", X+48, Y+h-29, muted)
		add(X+44, Y+h-33, 28, 29, nil, "Temperature effect varies by workload.")
		delayIcon(false, "No verified game delay reduction.", X+78, Y+h-29)
		label(X+110, Y+h-32, B-131, 25, 13, 500, muted, "Machine-wide   •   Restore here after testing")
		Y += h + 12
		scope = ""
	}
	if s := data["Hypervisor runtime"]; len(s) > 0 && (s[0] == "Present" || s[0] == "Not detected") {
		note("Hypervisor runtime   •   " + s[0] + ". Other Windows features can keep a hypervisor active.")
	}
	title("Advanced settings")
	note("Stage a change, then select Review changes to check its original value. Use Recovery to undo.")
	renderGrid("Experiments")
}
