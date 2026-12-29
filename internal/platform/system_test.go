package platform

import (
	"errors"
	"maps"
	"strings"
	"testing"
)

type fakeSystem struct {
	denied bool
	data   map[settingPart]string
	record string
	fail   fieldFailure
	writes int
}
type fieldFailure struct {
	key            string
	onSave, ignore bool
}

func (b *fakeSystem) canRestore(c SystemChoice) bool            { return !b.denied }
func (b *fakeSystem) allowed(c SystemChoice) bool               { return !b.denied }
func (b *fakeSystem) loadSystem(c SystemChoice) (string, error) { return b.record, nil }
func (b *fakeSystem) saveSystem(c SystemChoice, v string) error {
	if b.fail.onSave {
		return errors.New("not saved")
	}
	b.record = v
	return nil
}
func (b *fakeSystem) currentPart(p settingPart) (string, error) {
	if s, ok := b.data[p]; ok {
		return s, nil
	}
	return "", errors.New("missing")
}
func (b *fakeSystem) writePart(p settingPart, to string) error {
	b.writes++
	if b.fail.key == p.field {
		if b.fail.ignore {
			return nil
		}
		return errors.New("access denied")
	}
	b.data[p] = to
	return nil
}
func systemFixture(c SystemChoice) *fakeSystem {
	b := &fakeSystem{data: map[settingPart]string{}}
	for j, p := range c.parts {
		switch {
		case c.Services():
			b.data[p] = []string{"delayed", "manual", "auto"}[j%3]
		case c.Group == "Storage":
			b.data[p] = "2"
		default:
			b.data[p] = "absent"
		}
	}
	return b
}
func TestSystemControls(t *testing.T) {
	seen := map[string]bool{}
	if len(SystemChoices()) != 37 {
		t.Fatal(len(SystemChoices()))
	}
	for _, c := range SystemChoices() {
		if c.ID == "" || seen[c.ID] || len(c.Risk) < 15 || len(c.Info) < 20 || len(c.parts) == 0 {
			t.Fatal(c)
		}
		seen[c.ID] = true
		t.Run(c.ID, func(t *testing.T) {
			set, undo := "--system-set-"+c.ID, "--system-undo-"+c.ID
			b := systemFixture(c)
			orig := maps.Clone(b.data)
			run := func(arg string, confirm func(string) bool, success bool) {
				t.Helper()
				_, e := reviewSystem(arg, confirm, b)
				if (e == nil) != success {
					t.Fatalf("result mismatch %s %v %+v", arg, e, b)
				}
			}
			if inspectSystem(b, c).view.Arg != set {
				t.Fatal(c.ID)
			}
			run(undo, permit, false)
			run(set, decline, true)
			b.denied = true
			run(set, permit, false)
			b.denied = false
			b.fail.onSave = true
			run(set, permit, false)
			b.fail.onSave = false
			if b.writes != 0 || b.record != "" {
				t.Fatal("unexpected write")
			}
			b.fail.key = c.parts[len(c.parts)-1].field
			for _, ignore := range []bool{false, true} {
				b.fail.ignore = ignore
				run(set, permit, false)
				if !maps.Equal(orig, b.data) || b.record != "" {
					t.Fatal("failed rollback")
				}
			}
			b.fail = fieldFailure{}
			run(set, permit, true)
			run(set, permit, false)
			if inspectSystem(b, c).view.Arg != undo || b.record == "" {
				t.Fatal("no recovery")
			}
			for _, p := range c.parts {
				if b.data[p] != p.target {
					t.Fatal("unapplied")
				}
			}
			saved := b.record
			b.record = "untrusted"
			run(undo, permit, false)
			b.record = saved
			b.data[c.parts[0]] = "outside"
			run(undo, permit, false)
			b.data[c.parts[0]] = c.parts[0].target
			run(undo, decline, true)
			run(undo, permit, true)
			if !maps.Equal(orig, b.data) || b.record != "" {
				t.Fatal("unexpected restore")
			}
			run(set, func(string) bool { delete(b.data, c.parts[0]); return true }, false)
			if b.record != "" {
				t.Fatal("stale request saved")
			}
		})
	}
}
func TestServiceConstraints(t *testing.T) {
	for _, arg := range []string{"--system-set-", "--system-set-ssdp;", "--system-set-WaaSMedicSvc", "--system-set-wuauserv", "--system-undo-system", "--system-undo-ssdp extra"} {
		if _, _, ok := systemAction(arg); ok {
			t.Fatal(arg)
		}
	}
	for _, c := range SystemChoices() {
		if c.Services() {
			for _, p := range c.parts {
				if p.path != "" || p.target != "disabled" || strings.ContainsAny(p.field, " /\\:;") {
					t.Fatal(p)
				}
				switch strings.ToLower(p.field) {
				case "dosvc", "wuauserv", "waasmedicsvc", "windefend", "bits", "mpssvc", "securityhealthservice":
					t.Fatal(p)
				}
			}
		}
	}
	c, _, _ := systemAction("--system-set-indexing")
	b := systemFixture(c)
	b.data[c.parts[0]] = "disabled"
	if _, e := reviewSystem("--system-set-indexing", permit, b); e != nil {
		t.Fatal(e)
	}
	if _, e := reviewSystem("--system-undo-indexing", permit, b); e != nil || b.data[c.parts[0]] != "disabled" || b.writes != 2 {
		t.Fatal("changed disabled service")
	}
	c, _, _ = systemAction("--system-set-diagnostic-data")
	b = systemFixture(c)
	b.data[c.parts[0]] = "0"
	if _, e := reviewSystem("--system-set-diagnostic-data", permit, b); e == nil || b.writes != 0 {
		t.Fatal("changed existing system policy")
	}
}

func TestPhotoNames(t *testing.T) {
	for id, q := range map[string]string{
		"widgets-panel": "Turn off Windows Widgets", "telemetry-services": "Disable Telemetry Service Group",
		"xbox": "Disable Xbox Background Services", "peer": "Block Delivery Optimization Peer Sharing",
		"pca": "Disable PcaSvc (App Compatibility Assistant)", "web-results": "Disable Bing Web Results in Search",
		"ntfs-short": "Apply NTFS Performance Tweaks", "edge-compose": "Disable Edge Compose AI",
		"aihost": "Disable AI Service Auto-Start", "paint": "Disable Paint AI Features (Cocreator)", "search-location": "Search location",
		"diagtrack": "Disable DiagTrack (Telemetry Collector)", "indexing": "Disable Search Indexing Service Group",
	} {
		c, _, ok := systemAction("--system-set-" + id)
		if !ok || !c.Matches(q) || c.Matches("nonexistent control") {
			t.Error(id, q)
		}
	}
}

func TestGroupRecovery(t *testing.T) {
	c, _, _ := systemAction("--system-set-diagnostics")
	b := systemFixture(c)
	orig := maps.Clone(b.data)
	if _, e := reviewSystem("--system-set-diagnostics", permit, b); e != nil {
		t.Fatal(e)
	}
	b.fail.key = c.parts[2].field
	if _, e := reviewSystem("--system-undo-diagnostics", permit, b); e == nil || b.record == "" {
		t.Fatal("lost the backup during failed restore")
	}
	for _, p := range c.parts {
		if b.data[p] != p.target {
			t.Fatal("partial restore", p)
		}
	}
	b.fail = fieldFailure{}
	b.denied = true
	if _, e := reviewSystem("--system-undo-diagnostics", permit, b); e == nil {
		t.Fatal("managed device override")
	}
	b.denied = false
	if _, e := reviewSystem("--system-undo-diagnostics", permit, b); e != nil || !maps.Equal(b.data, orig) || b.record != "" {
		t.Fatal("recovery failed", e)
	}
}

func TestSeparateAndGroupRestore(t *testing.T) {
	c, _, _ := systemAction("--system-set-indexing")
	b := systemFixture(c)
	b.data[c.parts[0]] = "disabled"
	if _, e := reviewSystem("--system-set-indexing", permit, b); e != nil {
		t.Fatal(e)
	}
	// The individual change is restored first. The group owns only SysMain.
	b.data[c.parts[0]] = "auto"
	if _, e := reviewSystem("--system-undo-indexing", permit, b); e != nil || b.data[c.parts[0]] != "auto" || b.data[c.parts[1]] != "manual" || b.writes != 2 {
		t.Fatal(e, b)
	}
}

func TestCurrentGroupStatusWinsOverReceipt(t *testing.T) {
	c, _, _ := systemAction("--system-set-indexing")
	b := systemFixture(c)
	if _, err := reviewSystem("--system-set-indexing", permit, b); err != nil {
		t.Fatal(err)
	}
	if v := inspectSystem(b, c).view; v.Status != "NVME applied" {
		t.Fatal(v)
	}
	b.data[c.parts[0]] = "delayed"
	if v := inspectSystem(b, c).view; v.Status != "Partly set" || v.Arg != "--system-undo-indexing" {
		t.Fatal(v)
	}
	b.data[c.parts[1]] = "manual"
	if v := inspectSystem(b, c).view; v.Status != "Target absent" {
		t.Fatal(v)
	}
	b.record = ""
	b.data[c.parts[1]] = "disabled"
	if v := inspectSystem(b, c).view; v.Status != "Partly set" {
		t.Fatal(v)
	}
}

func TestRunningServiceWithDisabledStartup(t *testing.T) {
	c, _, _ := systemAction("--system-set-indexing")
	result := serviceDetails(c, []string{"disabled", "manual"}, map[string]string{c.parts[0].field: "running"})
	if !strings.Contains(result, "Startup disabled   ·   Now running") || !strings.Contains(result, "Startup manual   ·   Now unknown") {
		t.Fatal(result)
	}
}
