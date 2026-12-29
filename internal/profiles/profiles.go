package profiles

import (
	"errors"
	"nvme/internal/engine"
	"strings"
)

type Profile struct {
	ID, Name, Goal string
	IDs            []string
}

var Presets = []Profile{
	{"maximum-gaming-performance", "Maximum Gaming Performance", "Favor steady 1% lows. Check p99 against your usual cap.", strings.Fields("create max epp boost plan game history hints glass")},
	{"lowest-input-latency", "Lowest Input Latency", "Review pointer response and recording. Raw input may ignore Windows.", strings.Fields("accel pointer history capture pad")},
	{"maximum-fps", "Maximum FPS", "Compare uncapped throughput separately. Your in-game cap stays intact.", strings.Fields("create max epp boost plan game capture history glass taskanim animate")},
	{"balanced-performance", "Balanced Performance", "Keep power policy and background capture preferences intact.", strings.Fields("game hints glass")},
	{"maximum-system-responsiveness", "Maximum System Responsiveness", "Review startup load and reduce desktop animation and suggestion overhead.", strings.Fields("menus taskanim animate drag suggest welcome silent")},
	{"custom", "Custom Profile", "Build a selection in Optimize. Export a named copy to reuse or share.", nil},
}

type File struct {
	Version int
	Name    string
	IDs     []string
}

func Parse(b []byte) (File, error) {
	var f File
	if len(b) > 16384 || engine.Decode(b, &f) != nil || f.Version != 1 || strings.TrimSpace(f.Name) == "" || len(f.Name) > 128 || strings.ContainsAny(f.Name, "\x00\r\n") || len(f.IDs) == 0 {
		return f, errors.New("unsupported or invalid NVME profile")
	}
	return f, engine.Validate(f.IDs)
}
