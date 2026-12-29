package platform

import (
	"strings"
	"testing"
)

func TestHardwareVisibility(t *testing.T) {
	a := Driver{Class: "Display", ID: "PCI\\VEN_1002", Name: "AMD Radeon(TM) Graphics", Present: "True"}
	n := Driver{Class: "Display", ID: "PCI\\VEN_10DE", Name: "RTX", Present: "False"}
	wifi := Driver{Class: "Net", ID: "PCI\\VEN_8086", Name: "Intel Wi-Fi", Present: "True"}
	stale := Driver{Class: "DISPLAY", Name: "Intel graphics", Version: "5"}
	names, v := DisplayAdapters([]Driver{a, n, wifi, stale, a}, []string{"NVIDIA"})
	if len(names) != 1 || !v["amd"] || len(v) != 1 {
		t.Fatal(names, v)
	}
	n.Present = "True"
	names, v = DisplayAdapters([]Driver{n, a}, nil)
	if len(names) != 2 || !v["nvidia"] || !v["amd"] {
		t.Fatal(names, v)
	}
	names, v = DisplayAdapters(nil, []string{"Radeon", "radeon", "Radeon"})
	if len(names) != 1 || !v["amd"] {
		t.Fatal(names, v)
	}
}
func TestFirewallTruth(t *testing.T) {
	for _, x := range []struct{ policy, runtime, service, want string }{
		{"False", "False", "Running", "Off"}, {"True", "False", "Running", "Unknown"}, {"NotConfigured", "", "", "Unknown"}, {"", "0", "Running", "Off"}, {"1", "True", "Running", "On"}, {"True", "True", "Stopped", "Unknown"}, {"True", "", "Running", "Unknown"}, {"False", "", "Running", "Unknown"}, {"False", "True", "Running", "Unknown"}, {"True", "True", "", "Unknown"}} {
		s := FirewallLine(FirewallProfile{"Private", x.policy, x.runtime, "False", x.service})
		if !strings.Contains(s, "•   "+x.want+"   •   not in use") {
			t.Fatal(s)
		}
	}
}
func TestFilteredWireless(t *testing.T) {
	lines := []string{"There is 1 interface on the system:", "start ms-settings:privacy-location", "SSID : private", "BSSID : 11:22:33", "Function WlanQueryInterface returns error 5:"}
	if r := WiFiLines(lines); len(r) != 1 || !strings.Contains(r[0], "unavailable") {
		t.Fatal(r)
	}
	if r := WiFiLines(append(lines, "Band : 6 GHz", "Radio type : 802.11be")); len(r) != 2 {
		t.Fatal(r)
	}
}
