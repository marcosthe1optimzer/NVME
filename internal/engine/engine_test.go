package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type memory struct {
	m                       map[string]string
	deny, fail, skip, crash string
	writes                  []string
}

func (m *memory) Read(i Item, s Scheme) (string, error) {
	v := m.m[i.ID]
	if v == "" {
		v = Missing
	}
	return v, nil
}
func (m *memory) Allow(i Item) error {
	if m.deny == i.ID {
		return fmt.Errorf("policy")
	}
	return nil
}
func (m *memory) Write(i Item, s Scheme, v string) error {
	if m.fail == i.ID {
		return fmt.Errorf("device missing")
	}
	m.writes = append(m.writes, i.ID)
	if i.ID != m.skip {
		m.m[i.ID] = v
	}
	if i.ID == m.crash {
		panic("interrupted")
	}
	return nil
}
func createDB(t *testing.T) (*DB, *memory, Scheme) {
	t.Helper()
	m := &memory{m: map[string]string{"plan": "custom", "max": "90", "boost": "0", "epp": "55"}}
	for _, i := range Catalog {
		if i.Kind == "AC" && m.m[i.ID] == "" {
			m.m[i.ID] = "1"
			if i.Target == "1" {
				m.m[i.ID] = "0"
			}
		}
		if i.Kind == "Hotkey" {
			m.m[i.ID] = "1"
		}
	}
	return Load(filepath.Join(t.TempDir(), "history.json"), m), m, NewScheme("custom")
}
func selectBatch(t *testing.T, d *DB, s Scheme, list string) Batch {
	b, e := Preview("test", strings.Fields(list), s, d.Inspect(s))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestCatalog(t *testing.T) {
	unique := map[string]bool{}
	count := 0
	for _, i := range Catalog {
		if unique[i.ID] || i.Warning == "" || i.Info == "" || i.Title == "" || i.Mechanism() == "" {
			t.Fatal("invalid item", i)
		}
		unique[i.ID] = true
		if i.Auto() {
			count++
			if i.Target == "" || i.Kind == "AC" && i.Heat == "" {
				t.Fatal(i)
			}
		}
	}
	if count != len(Catalog) {
		t.Fatal("non-executable catalog entry")
	}
}
func TestPlanLifecycle(t *testing.T) {
	d, m, s := createDB(t)
	list := "plan max epp boost create"
	b := selectBatch(t, d, s, list)
	if len(m.writes) != 0 {
		t.Fatal("preview wrote")
	}
	if e := d.Apply(b); e != nil {
		t.Fatal(e)
	}
	if m.m["plan"] != s.ID || d.H.Owner != s || m.m["max"] != "100" {
		t.Fatal(m)
	}
	d = Load(d.Path, m)
	if d.H.Owner != s || len(selectBatch(t, d, s, list).Changes) != 0 {
		t.Fatal("duplicate")
	}
	if e := d.Undo(0, "plan"); e != nil || m.m["plan"] != "custom" {
		t.Fatal(e, m)
	}
	if e := d.UndoAll(); e != nil || d.H.Owner.ID != "" || m.m["create"] != Missing || m.m["boost"] != "0" {
		t.Fatal(e, m)
	}
}
func TestNoPowerOrUserWritesWithoutConsent(t *testing.T) {
	d, m, s := createDB(t)
	selectBatch(t, d, s, "game")
	if len(m.writes) != 0 {
		t.Fatal()
	}
	if _, e := Preview("a", []string{"plan"}, s, d.Inspect(s)); e == nil {
		t.Fatal("no owner")
	}
}
func TestAllCatalogRoundTrips(t *testing.T) {
	for _, i := range Catalog {
		if !i.Auto() {
			continue
		}
		t.Run(i.ID, func(t *testing.T) {
			d, m, s := createDB(t)
			list := i.ID
			if i.Kind == "AC" || i.ID == "plan" {
				list = "create " + list
			}
			orig, _ := m.Read(i, s)
			b := selectBatch(t, d, s, list)
			if e := d.Apply(b); e != nil {
				t.Fatal(e)
			}
			if e := Load(d.Path, m).UndoAll(); e != nil {
				t.Fatal(e)
			}
			v, _ := m.Read(i, s)
			if v != orig {
				t.Fatal(v, orig)
			}
		})
	}
}
func TestRollBackReverse(t *testing.T) {
	d, m, s := createDB(t)
	b := selectBatch(t, d, s, "game capture history")
	m.fail = "history"
	if d.Apply(b) == nil || !slices.Equal(m.writes, []string{"game", "capture", "capture", "game"}) || d.H.Pending() {
		t.Fatal(m.writes)
	}
}
func TestVerifyAndRollback(t *testing.T) {
	d, m, s := createDB(t)
	m.skip = "capture"
	if d.Apply(selectBatch(t, d, s, "game capture")) == nil || m.m["game"] != Missing {
		t.Fatal(m)
	}
}
func TestPowerSessionAndManualChoice(t *testing.T) {
	d, m, s := createDB(t)
	if e := d.Apply(selectBatch(t, d, s, "create max")); e != nil {
		t.Fatal(e)
	}
	b := selectBatch(t, d, s, "plan")
	b.Session = true
	if e := d.Apply(b); e != nil {
		t.Fatal(e)
	}
	m.m["plan"] = "new"
	d = Load(d.Path, m)
	if !d.H.Pending() || d.Undo(1, "plan") == nil || m.m["plan"] != "new" {
		t.Fatal(m)
	}
	m.m["plan"] = "custom"
	if e := d.UndoAll(); e != nil {
		t.Fatal(e)
	}
}
func TestInterrupted(t *testing.T) {
	d, m, s := createDB(t)
	m.crash = "capture"
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected interruption")
			}
		}()
		_ = d.Apply(selectBatch(t, d, s, "game capture"))
	}()
	d = Load(d.Path, m)
	if !d.H.Pending() || d.Apply(selectBatch(t, d, s, "history")) == nil {
		t.Fatal("lost pending status")
	}
	m.crash = ""
	if e := d.UndoAll(); e != nil || m.m["capture"] != Missing || m.m["game"] != Missing {
		t.Fatal(e, m)
	}
}
func TestExternalEditAndPolicy(t *testing.T) {
	d, m, s := createDB(t)
	b := selectBatch(t, d, s, "game")
	m.deny = "game"
	if d.Apply(b) == nil || len(m.writes) > 0 {
		t.Fatal()
	}
	m.deny = ""
	m.m["game"] = "0"
	if d.Apply(b) == nil {
		t.Fatal("stale preview")
	}
	b = selectBatch(t, d, s, "game")
	if e := d.Apply(b); e != nil {
		t.Fatal(e)
	}
	m.m["game"] = "7"
	if d.UndoAll() == nil || m.m["game"] != "7" || !d.H.Pending() {
		t.Fatal(m)
	}
}
func TestDamagedHistory(t *testing.T) {
	d, m, s := createDB(t)
	if e := os.WriteFile(d.Path, []byte("{"), 0600); e != nil {
		t.Fatal(e)
	}
	d = Load(d.Path, m)
	if d.Apply(selectBatch(t, d, s, "history")) == nil || len(m.writes) != 0 {
		t.Fatal("unprotected write")
	}
}
func TestExistingMatchNotClaimed(t *testing.T) {
	d, m, s := createDB(t)
	m.m["game"] = "1"
	if e := d.Apply(selectBatch(t, d, s, "game history")); e != nil || d.H.Owned("game") {
		t.Fatal(e)
	}
}
func TestProfiles(t *testing.T) {
	if Validate([]string{"boost", "aggressive"}) == nil || Validate([]string{"qos"}) == nil || Validate([]string{"cmd"}) == nil {
		t.Fatal("invalid profile accepted")
	}
}
func TestKeepManualPlan(t *testing.T) {
	d, m, s := createDB(t)
	if e := d.Apply(selectBatch(t, d, s, "create plan")); e != nil {
		t.Fatal(e)
	}
	if d.KeepCurrent(0, "plan", s.ID) == nil {
		t.Fatal("still active")
	}
	m.m["plan"] = "new"
	if d.KeepCurrent(0, "plan", "old") == nil {
		t.Fatal("stale")
	}
	if e := d.KeepCurrent(0, "plan", "new"); e != nil || d.H.Owned("plan") || m.m["plan"] != "new" {
		t.Fatal(e)
	}
}

func TestScreenshotSearch(t *testing.T) {
	for id := range synonyms {
		if Lookup(id).ID == "" {
			t.Errorf("missing card %s", id)
		}
	}
	for q, id := range map[string]string{"TUNE PowerPlan for lower USB latency": "usb", "1:1 Pixel Mouse": "accel", "Fortnite GPU": "gpu-fortnite", "HIPM Parking": "sata", "Discord": "start-discord", "Voice Activation": "voice-off"} {
		if !Lookup(id).Matches(q) {
			t.Error(q, id)
		}
	}
}
func TestKeepAfterInterruption(t *testing.T) {
	d, m, s := createDB(t)
	if e := d.Apply(selectBatch(t, d, s, "create max plan")); e != nil {
		t.Fatal(e)
	}
	d.H.Batches[0].Status = "Pending"
	m.m["plan"] = "other"
	if e := d.KeepCurrent(0, "plan", "other"); e != nil || !d.H.Pending() {
		t.Fatal("pending changes must remain visible", e)
	}
}

// Lock the desired values separately from the catalog so changes need explicit review.
func TestExpectedTargets(t *testing.T) {
	groups := map[string]string{
		"Deny": "app-location", "110": "text-size", "-1": "caret-steady", "owned": "create", "active": "plan", "100": "max min park menus wallpaper-quality",
		"1": "wer search-web copilot-pane shake boost game thumb expand checks status compact home ink typingdata autoplay launch pane screenclip window vrr fs-fortnite fs-cs2 fs-roblox fs-valorant show-hidden show-path compressed-color last-window clock-detail taskbar-center locate-cursor title-accent",
		"2": "rocket aggressive hidden mousescroll gpu-fortnite gpu-cs2 gpu-roblox gpu-valorant caret-wide", "10": "pointer", "3": "wheel alttab wheel-side", "500": "double", "31": "rate",
		"0": "hover park-auto sense game-dvr spotlight preinstall start-offers settings-offers contact-learning sync-credentials legacy-copilot instant signinapps peek folders epp pcie disk sata usb wifi sleep screenoff capture history mic audio pad hints accel trails snap delay glass animate drag shadow taskanim apps system accent ext fullpath sync recent freq info align view seconds badges multi search combine ads personal suggest welcome locktips silent settings start clip typing cloud searchmsa searchaad speech widgets searchlocal searchhistory jump recommend flash driveletters gamecursor sticky filterkeys togglekeys sync-language sync-theme sync-access sync-windows sync-browser lock-notify voice-off feedback-off start-spotify start-steam start-epic start-discord start-battle start-riot start-gog start-ea start-zoom drive-empty no-previews no-type-icons show-desktop visible-cursor",
	}
	want := map[string]string{}
	for value, ids := range groups {
		for _, id := range strings.Fields(ids) {
			if _, ok := want[id]; ok {
				t.Fatal("duplicate target", id)
			}
			want[id] = value
		}
	}
	for _, i := range Catalog {
		if !i.Auto() {
			t.Fatal("non-executable item", i.ID)
		}
		if value, ok := want[i.ID]; !ok || value != i.Target {
			t.Errorf("%s has target %q, expected %q", i.ID, i.Target, value)
		}
		delete(want, i.ID)
	}
	if len(want) > 0 {
		t.Errorf("missing targets %v", want)
	}
}

func TestTargetLabels(t *testing.T) {
	for id, want := range map[string]string{
		"copilot-pane": "Off", "wer": "Off", "search-web": "Off", "app-location": "Deny", "hover": "0 ms", "instant": "0 ms", "shake": "Off", "rocket": "Rocket", "autoplay": "Off", "ext": "Show", "hidden": "Hide", "ink": "Restricted", "sleep": "Never",
		"window": "On", "vrr": "On", "sticky": "Off", "sata": "Active", "max": "100%", "wifi": "Max performance",
		"driveletters": "After name", "mousescroll": "Under pointer", "alttab": "Windows only",
	} {
		item := Lookup(id)
		if got := item.Label(item.Target); got != want {
			t.Errorf("%s shows %q, expected %q", id, got, want)
		}
	}
}

func TestRejectMalformedRecovery(t *testing.T) {
	for id, before := range map[string]string{"capture": "4294967296", "menus": "broken", "window": "3", "sticky": Missing, "max": "-1", "create": "other", "hpet": "1"} {
		d, m, s := createDB(t)
		c := Change{ID: id, Before: before, After: Target(Lookup(id), s)}
		d.H.Batches = []Batch{{Scheme: s, Changes: []Change{c}}}
		if e := d.save(); e != nil {
			t.Fatal(e)
		}
		if d = Load(d.Path, m); d.Fault == nil || d.UndoAll() == nil || len(m.writes) > 0 {
			t.Fatal(id)
		}
	}
}
func (m *memory) Resolve(i Item) (string, error) {
	if i.Game() {
		return `C:\Games\` + m.m["gamefolder"] + i.Name, nil
	}
	return strings.Repeat("a", 64), nil
}
func TestPinnedApplication(t *testing.T) {
	d, m, s := createDB(t)
	q, err := Preview("games", []string{"gpu-fortnite", "fs-fortnite", "start-discord"}, s, d.Inspect(s))
	if err != nil {
		t.Fatal(err)
	}
	m.m["gamefolder"] = `Other\`
	if d.Apply(q) == nil || len(m.writes) != 0 {
		t.Fatal("stale install accepted")
	}
	m.m["gamefolder"] = ""
	if err = d.Apply(q); err != nil {
		t.Fatal(err)
	}
	m.m["gamefolder"] = `Other\`
	d = Load(d.Path, m)
	if d.Inspect(s)["gpu-fortnite"].Binding != `C:\Games\FortniteClient-Win64-Shipping.exe` {
		t.Fatal("lost saved binding")
	}
	if err = d.UndoAll(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", `\\host\game\cs2.exe`, `D:\..\cs2.exe`, `C:\cs2.exe:other`, `C:\cmd.exe`, `C:\bad/dir\cs2.exe`} {
		if _, err := Lookup("gpu-cs2").Bind(bad); err == nil {
			t.Fatal(bad)
		}
	}
	for _, id := range []string{"startup", "secure", "gpu", "svchost", "tmp"} {
		if Validate([]string{id}) == nil {
			t.Error(id)
		}
	}
	if (Item{ID: "unsupported", Kind: "Unknown", Target: "1"}).Auto() {
		t.Fatal("no action handler")
	}
}

func TestKeepCurrentPreference(t *testing.T) {
	d, m, s := createDB(t)
	if err := d.Apply(selectBatch(t, d, s, "game capture")); err != nil {
		t.Fatal(err)
	}
	m.m["game"] = "0"
	if err := d.KeepCurrent(0, "game", "2"); err == nil {
		t.Fatal("stale decision")
	}
	if err := d.KeepCurrent(0, "game", "0"); err != nil {
		t.Fatal(err)
	}
	d = Load(d.Path, m)
	if d.H.Owned("game") || !d.H.Owned("capture") || len(m.writes) != 2 || m.m["game"] != "0" {
		t.Fatal("unexpected conflict write")
	}
	if err := d.UndoAll(); err != nil || m.m["game"] != "0" {
		t.Fatal(err)
	}
}

type planFixture struct {
	*memory
	missing map[string]bool
}

func (f planFixture) PlanMissing(id string) (bool, error) { return f.missing[id], nil }
func TestMissingSourceFallback(t *testing.T) {
	d, m, s := createDB(t)
	f := planFixture{m, map[string]bool{}}
	d.Backend = f
	if err := d.Apply(selectBatch(t, d, s, "create plan")); err != nil {
		t.Fatal(err)
	}
	if d.RecoverBalanced(0) == nil {
		t.Fatal("existing source skipped")
	}
	f.missing["custom"] = true
	f.missing[Balanced] = true
	if d.RecoverBalanced(0) == nil {
		t.Fatal("missing fallback used")
	}
	f.missing[Balanced] = false
	m.m["plan"] = "other"
	if d.RecoverBalanced(0) == nil {
		t.Fatal("external plan overwritten")
	}
	m.m["plan"] = s.ID
	if err := d.RecoverBalanced(0); err != nil || m.m["plan"] != Balanced || d.H.Owned("plan") || !d.H.Owned("create") {
		t.Fatal(err)
	}
}

type changedStartup struct{ *memory }

func (m changedStartup) Resolve(i Item) (string, error) {
	if i.Kind == "Startup" {
		return strings.Repeat("b", 64), nil
	}
	return m.memory.Resolve(i)
}
func TestChangedStartupCommand(t *testing.T) {
	d, m, s := createDB(t)
	b := selectBatch(t, d, s, "start-steam")
	d.Backend = changedStartup{m}
	if d.Apply(b) == nil || len(m.writes) != 0 {
		t.Fatal("replacement startup accepted")
	}
	d.Backend = m
	if err := d.Apply(b); err != nil {
		t.Fatal(err)
	}
	d.Backend = changedStartup{m}
	state := d.Inspect(s)["start-steam"]
	if state.Reason == "" || d.UndoAll() == nil || len(m.writes) != 1 {
		t.Fatal("replacement command changed")
	}
	d.Backend = m
	if err := d.UndoAll(); err != nil {
		t.Fatal(err)
	}
}
func TestChoiceIntegrity(t *testing.T) {
	seen := map[string]Item{}
	for _, i := range Catalog {
		key := i.Kind + "|" + i.Path + "|" + i.Name
		if len(i.Info) < 20 || len(i.Warning) < 12 || i.Label(i.Target) == "" || strings.Contains(i.Info, " for your account.") {
			t.Errorf("check wording: %s", i.ID)
		}
		if other, ok := seen[key]; ok {
			if i.Target == other.Target || Alternative(other.ID) != i.ID || Alternative(i.ID) != other.ID || Validate([]string{i.ID, other.ID}) == nil || Validate([]string{other.ID, i.ID}) == nil {
				t.Errorf("conflicting action %s / %s", other.ID, i.ID)
			}
		}
		seen[key] = i
	}
	if Lookup("show-hidden").Label("1") != "Show" || Lookup("hidden").Target != "2" {
		t.Fatal("hidden file behavior")
	}
}

func TestSessionOwner(t *testing.T) {
	live := Batch{Session: true, Changes: []Change{{ID: "plan"}}}
	closed := Batch{Session: true, Changes: []Change{{ID: "plan", Restored: true}}}
	unrelated := Batch{Changes: []Change{{ID: "other"}}}
	h := History{Batches: []Batch{live, closed, unrelated}}
	if h.LiveSession() != 0 || h.Last() != 2 {
		t.Fatal("wrong batch")
	}
	h.Batches[0] = closed
	if h.LiveSession() != -1 {
		t.Fatal("no open session expected")
	}
}
