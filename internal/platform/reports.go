package platform

import (
	"fmt"
	"strings"
)

// Mirror/virtual outputs can repeat one card once per possible monitor.
// Only use the fallback when the present PnP device list is unavailable.
func UniqueNames(names []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if name != "" && !seen[key] {
			seen[key] = true
			out = append(out, name)
		}
	}
	return out
}
func DisplayAdapters(drivers []Driver, fallback []string) ([]string, map[string]bool) {
	var names []string
	vendors := map[string]bool{}
	seen := map[string]bool{}
	add := func(model, hardware string) {
		s := strings.ToLower(model)
		id := strings.ToLower(hardware)
		switch {
		case strings.Contains(id, "ven_1002"):
			vendors["amd"] = true
		case strings.Contains(id, "ven_10de"):
			vendors["nvidia"] = true
		case strings.Contains(id, "ven_8086"):
			vendors["intel"] = true
		case strings.Contains(s, "radeon") || strings.Contains(s, "amd "):
			vendors["amd"] = true
		case strings.Contains(s, "nvidia") || strings.Contains(s, "geforce"):
			vendors["nvidia"] = true
		case strings.Contains(s, "intel"):
			vendors["intel"] = true
		}
	}
	for _, d := range drivers {
		if !strings.EqualFold(d.Class, "display") || strings.EqualFold(d.Present, "false") || d.Code == "45" || d.Code == "24" || d.Code == "22" {
			continue
		}
		if !strings.EqualFold(d.Present, "true") && !(d.Code == "0" && strings.EqualFold(d.Status, "OK")) {
			continue
		}
		key := strings.ToLower(d.ID)
		if key == "" {
			key = strings.ToLower(d.Name)
		}
		if seen[key] || key == "" {
			continue
		}
		seen[key] = true
		name := strings.TrimSpace(d.Name)
		if name == "" {
			name = d.ID
		}
		names = append(names, name)
		add(name, d.ID+" "+d.Hardware)
	}
	if len(names) == 0 {
		names = UniqueNames(fallback)
		for _, n := range names {
			add(n, "")
		}
	}
	return names, vendors
}

type FirewallProfile struct{ Name, Policy, Runtime, Active, Service string }

func onOff(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "1", "on":
		return "On"
	case "false", "0", "off":
		return "Off"
	}
	return "Unknown"
}
func FirewallLine(f FirewallProfile) string {
	a, b := onOff(f.Policy), onOff(f.Runtime)
	state, extra := b, ""
	switch {
	case strings.EqualFold(f.Service, "Stopped"):
		state = "Unknown"
		extra = " • firewall service stopped"
	case a != "Unknown" && b != "Unknown" && a != b:
		state = "Unknown"
		extra = fmt.Sprintf(" • active policy %s, Windows API %s", a, b)
	case b == "Unknown":
		state = "Unknown"
		if a != "Unknown" {
			extra = " • policy " + a + ", runtime unavailable"
		}
	case !strings.EqualFold(f.Service, "Running"):
		state = "Unknown"
		extra = " • Windows API " + b + ", service unverified"
	case a == "Unknown":
		extra = " • Windows API only"
	}
	active := map[string]string{"On": "in use", "Off": "not in use", "Unknown": "network status unknown"}[onOff(f.Active)]
	return f.Name + " firewall   •   " + state + "   •   " + active + extra
}
func WiFiLines(lines []string) []string {
	// Never display arbitrary console text, addresses, network IDs or shell instructions.
	var out []string
	for _, s := range lines {
		k, v, ok := strings.Cut(s, ":")
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if !ok || v == "" || len(v) > 90 {
			continue
		}
		switch strings.ToLower(k) {
		case "state", "band", "channel", "radio type", "signal", "receive rate (mbps)", "transmit rate (mbps)", "rssi", "authentication", "cipher":
			out = append(out, k+"   •   "+v)
		}
	}
	if len(out) == 0 {
		return []string{"Link details unavailable • check Wi-Fi access in Windows Settings."}
	}
	return out
}
