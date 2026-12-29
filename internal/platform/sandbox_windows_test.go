package platform

import (
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"nvme/internal/engine"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Only disposable user-registry fixtures. Never touches a real preference.
func TestIsolatedWindowsRegistry(t *testing.T) {
	if os.Getenv("NVME_FIXTURE") != "1" {
		t.Skip("isolated fixture not requested")
	}
	path := `Software\NVME-Fixture-` + engine.NewScheme("").Token
	key, existing, e := registry.CreateKey(registry.CURRENT_USER, path, registry.ALL_ACCESS)
	if e != nil || existing {
		t.Fatal(e)
	}
	defer registry.DeleteKey(registry.CURRENT_USER, path)
	defer key.Close()
	if e = key.SetStringValue("Repeat", "17"); e != nil {
		t.Fatal(e)
	}
	orig, build, admin := engine.Catalog, Build, Elevated
	defer func() { engine.Catalog = orig; Build = build; Elevated = admin }()
	Build = 22621
	Elevated = false
	engine.Catalog = []engine.Item{engine.Lookup("game"), engine.Lookup("rate"), engine.Lookup("glass")}
	for j := range engine.Catalog {
		engine.Catalog[j].Path = path
	}
	engine.Catalog[1].Name = "Repeat"
	m := Native{}
	d := engine.Load(filepath.Join(t.TempDir(), "state.json"), m)
	b, e := engine.Preview("fixture", []string{"game", "rate"}, engine.Scheme{}, d.Inspect(engine.Scheme{}))
	if e != nil {
		t.Fatal(e)
	}
	if e = d.Apply(b); e != nil {
		t.Fatal(e)
	}
	a, _, e := key.GetIntegerValue("AutoGameModeEnabled")
	if e != nil || a != 1 {
		t.Fatal(a, e)
	}
	v, _, e := key.GetStringValue("Repeat")
	if e != nil || v != "31" {
		t.Fatal(v, e)
	}
	d = engine.Load(d.Path, m)
	if e = d.UndoAll(); e != nil {
		t.Fatal(e)
	}
	v, _, e = key.GetStringValue("Repeat")
	if e != nil || v != "17" {
		t.Fatal(v, e)
	}
	if _, _, e = key.GetIntegerValue("AutoGameModeEnabled"); e != registry.ErrNotExist {
		t.Fatal("new value persisted")
	}
}
func TestAdminReadOnly(t *testing.T) {
	old, build := Elevated, Build
	defer func() { Elevated = old; Build = build }()
	Build = 22621
	Elevated = true
	for _, i := range engine.Catalog {
		if (Native{}).Allow(i) == nil {
			t.Fatal(i.ID)
		}
	}
}
func TestOldBuild(t *testing.T) {
	old := Build
	defer func() { Build = old }()
	Build = 19044
	if (Native{}).Allow(engine.Lookup("game")) == nil {
		t.Fatal()
	}
}
func TestTempQuarantine(t *testing.T) {
	old := Elevated
	Elevated = false
	defer func() { Elevated = old }()
	base := t.TempDir()
	dest := filepath.Join(base, "hold")
	src := filepath.Join(base, "old.tmp")
	if err := os.WriteFile(src, []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(base, "new.tmp"), []byte("more"), 0600)
	stamp := time.Now().Add(-9 * 24 * time.Hour)
	if err := os.Chtimes(src, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	a, e := ReadTemps(base, dest)
	if e != nil || len(a) != 1 || a[0].Size != 4 {
		t.Fatal(a, e)
	}
	if e = MoveTemp(base, dest, a[0]); e != nil {
		t.Fatal(e)
	}
	a, e = ReadTemps(base, dest)
	if e != nil || len(a) != 1 || !a[0].Held {
		t.Fatal(a, e)
	}
	if e = os.WriteFile(src, []byte("conflict"), 0600); e != nil {
		t.Fatal(e)
	}
	if MoveTemp(base, dest, a[0]) == nil {
		t.Fatal("overwrite")
	}
	if e = os.Remove(src); e != nil {
		t.Fatal(e)
	}
	if e = MoveTemp(base, dest, a[0]); e != nil {
		t.Fatal(e)
	}
}
func TestCancelAdministratorCheck(t *testing.T) {
	called := 0
	err := launchReport(`C:\Program Files\NVME\NVME.exe`, `C:\Windows\System32`, func(h windows.Handle, verb, file, args, cwd *uint16, show int32) error {
		called++
		if windows.UTF16PtrToString(verb) != "runas" || windows.UTF16PtrToString(args) != "--security-status" || windows.UTF16PtrToString(file) != `C:\Program Files\NVME\NVME.exe` {
			t.Fatal("unexpected UAC target")
		}
		return windows.ERROR_CANCELLED
	})
	if err == nil || called != 1 || err.Error() != "Administrator check canceled. No settings changed." {
		t.Fatal(err)
	}
}

// Redirect every per-user control to its own disposable key. Use the native
// writer and a fresh journal on reload, with no changes to Windows preferences.
func TestAllUserValues(t *testing.T) {
	if os.Getenv("NVME_FIXTURE") != "1" {
		t.Skip("needs isolated Windows fixture")
	}
	orig, build, admin := engine.Catalog, Build, Elevated
	defer func() { engine.Catalog = orig; Build = build; Elevated = admin }()
	Build = 22631
	Elevated = false
	root := `Software\NVME-Fixture-` + engine.NewScheme("").Token
	count := 0
	for _, i := range orig {
		if i.Kind != "DWORD" && i.Kind != "String" && i.Kind != "Hotkey" && i.Kind != "DX" {
			continue
		}
		count++
		t.Run(i.ID, func(t *testing.T) {
			path := root + "-" + i.ID
			test := i
			test.Path = path
			engine.Catalog = []Item{test}
			defer registry.DeleteKey(registry.CURRENT_USER, path)
			if i.Kind == "Hotkey" || i.Kind == "DX" {
				k, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.ALL_ACCESS)
				if err != nil {
					t.Fatal(err)
				}
				if i.Kind == "Hotkey" {
					err = k.SetStringValue("Flags", "511")
				} else {
					err = k.SetStringValue("DirectXUserGlobalSettings", "OtherOption=2;")
				}
				k.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			m := Native{}
			var scheme engine.Scheme
			before, err := m.Read(test, scheme)
			if err != nil {
				t.Fatal(err)
			}
			if before != engine.Missing && i.Kind != "Hotkey" {
				t.Fatal("expected missing", before)
			}
			db := engine.Load(filepath.Join(t.TempDir(), "journal.json"), m)
			b, err := engine.Preview("fixture", []string{i.ID}, scheme, db.Inspect(scheme))
			if err != nil {
				t.Fatal(err)
			}
			if err = db.Apply(b); err != nil {
				t.Fatal(err)
			}
			k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			switch i.Kind {
			case "DWORD":
				n, typ, e := k.GetIntegerValue(i.Name)
				if e != nil || typ != registry.DWORD || fmt.Sprint(n) != i.Target {
					t.Fatal(n, e)
				}
			case "String":
				n, typ, e := k.GetStringValue(i.Name)
				if e != nil || typ != registry.SZ || n != i.Target {
					t.Fatal(n, e)
				}
			case "Hotkey":
				n, _, _ := k.GetStringValue("Flags")
				if n != "507" {
					t.Fatal(n)
				}
			case "DX":
				n, _, _ := k.GetStringValue("DirectXUserGlobalSettings")
				if n != "OtherOption=2;"+i.Name+"=1;" {
					t.Fatal(n)
				}
			}
			db = engine.Load(db.Path, m)
			if err = db.UndoAll(); err != nil {
				t.Fatal(err)
			}
			if after, e := m.Read(test, scheme); e != nil || after != before {
				t.Fatal(before, after, e)
			}
			if i.Kind == "DX" {
				n, _, _ := k.GetStringValue("DirectXUserGlobalSettings")
				if n != "OtherOption=2;" {
					t.Fatal(n)
				}
			}
		})
	}
	if count != 124 {
		t.Fatal("review new user controls", count)
	}
}

func TestNestedFiles(t *testing.T) {
	old := Elevated
	Elevated = false
	defer func() { Elevated = old }()
	base := t.TempDir()
	src, dst := filepath.Join(base, "Temp"), filepath.Join(base, "quarantine")
	if err := os.MkdirAll(filepath.Join(src, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(src, "nested", "game.log")
	if err := os.WriteFile(file, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	stamp := time.Now().Add(-50 * time.Hour)
	if err := os.Chtimes(file, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	for _, days := range []int{7, 1} {
		var r TempReport
		if e := r.scan(src, dst, days, false); e != nil {
			t.Fatal(e)
		}
		if r.Scanned != 1 {
			t.Fatal(r)
		}
		if days == 7 {
			if r.Recent != 1 || len(r.Files) != 0 {
				t.Fatal(r)
			}
			continue
		}
		if len(r.Files) != 1 {
			t.Fatal(r)
		}
		if e := MoveTemp(src, dst, r.Files[0]); e != nil {
			t.Fatal(e)
		}
		held, e := ReadTemps(src, dst)
		if e != nil || len(held) != 1 || !held[0].Held {
			t.Fatal(held, e)
		}
		if e := MoveTemp(src, dst, held[0]); e != nil {
			t.Fatal(e)
		}
		content, e := os.ReadFile(file)
		if string(content) != "fixture" || e != nil {
			t.Fatal(e)
		}
		if _, valid := eligible(src, `..\other.tmp`, false, 1); valid {
			t.Fatal("unsafe relative path")
		}
	}
}

// Synthetic discovery pins an executable or startup command. Registry I/O,
// authorization, persisted recovery and read-back all use the Windows backend.
type fixtureApp struct{ Native }

func (f fixtureApp) Resolve(i Item) (string, error) {
	if i.Game() {
		return `D:\Fixture games\` + i.Name, nil
	}
	return fmt.Sprintf("%064x", 42), nil
}
func TestAppActionLifecycle(t *testing.T) {
	if os.Getenv("NVME_FIXTURE") != "1" {
		t.Skip("needs isolated Windows fixture")
	}
	orig, build, admin := engine.Catalog, Build, Elevated
	defer func() { engine.Catalog = orig; Build = build; Elevated = admin }()
	Build = 26100
	Elevated = false
	tested := 0
	for _, it := range orig {
		if !it.Dynamic() {
			continue
		}
		tested++
		t.Run(it.ID, func(t *testing.T) {
			i := it
			i.Path = `Software\NVME-Fixture-` + engine.NewScheme("").Token
			engine.Catalog = []Item{i}
			k, exists, err := registry.CreateKey(registry.CURRENT_USER, i.Path, registry.ALL_ACCESS)
			if exists || err != nil {
				t.Fatal(err)
			}
			defer registry.DeleteKey(registry.CURRENT_USER, i.Path)
			defer k.Close()
			backend := fixtureApp{}
			binding, _ := backend.Resolve(i)
			bound, err := i.Bind(binding)
			if err != nil {
				t.Fatal(err)
			}
			var scheme Scheme
			db := engine.Load(filepath.Join(t.TempDir(), "changes.json"), backend)
			roundtrip := func(before string) {
				t.Helper()
				snap := db.Inspect(scheme)
				if snap[i.ID].Value != before {
					t.Fatal(snap)
				}
				batch, e := engine.Preview("apps", []string{i.ID}, scheme, snap)
				if e != nil {
					t.Fatal(e)
				}
				if e = db.Apply(batch); e != nil {
					t.Fatal(e)
				}
				switch i.Kind {
				case "GameGPU":
					v, _, _ := k.GetStringValue(bound.Name)
					if v != "GpuPreference=2;" && v != "Other=1;GpuPreference=2;Extra=0;" {
						t.Fatal(v)
					}
				case "GameFS":
					v, _, _ := k.GetStringValue(bound.Name)
					if v != "~ DISABLEDXMAXIMIZEDWINDOWEDMODE" {
						t.Fatal(v)
					}
				case "Startup":
					v, _, _ := k.GetBinaryValue(bound.Name)
					if len(v) != 12 || v[0] != 3 || v[11] == 0 {
						t.Fatal(v)
					}
				}
				db = engine.Load(db.Path, backend)
				if e = db.UndoAll(); e != nil {
					t.Fatal(e)
				}
				if got, e := backend.Read(bound, scheme); e != nil || got != before {
					t.Fatal(got, e)
				}
			}
			roundtrip(engine.Missing)
			switch i.Kind {
			case "GameGPU":
				const raw = "Other=1;GpuPreference=1;Extra=0;"
				if err = k.SetStringValue(bound.Name, raw); err != nil {
					t.Fatal(err)
				}
				roundtrip("1")
				if restored, _, _ := k.GetStringValue(bound.Name); restored != raw {
					t.Fatal(restored)
				}
				err = k.SetStringValue(bound.Name, "GpuPreference=1;GpuPreference=2;")
			case "Startup":
				if err = k.SetBinaryValue(i.Name, []byte{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}); err != nil {
					t.Fatal(err)
				}
				roundtrip("1")
				err = k.SetBinaryValue(i.Name, []byte{2, 1, 0, 0})
			case "GameFS":
				err = k.SetStringValue(bound.Name, "~ RUNASADMIN")
			}
			if err != nil {
				t.Fatal(err)
			}
			if db.Inspect(scheme)[i.ID].Reason == "" {
				t.Fatal("conflicting value not blocked")
			}
			if err = backend.Write(bound, scheme, i.Target); err == nil {
				t.Fatal("unsupported state overwritten")
			}
		})
	}
	if tested != 17 {
		t.Fatal(tested)
	}
}
func TestApplicationGuards(t *testing.T) {
	for app, cmd := range map[string]string{"Steam": `"D:\Program Files\Steam\steam.exe" -silent`, "Discord": `"C:\Apps\Discord\Update.exe" --processStart Discord.exe`, "EpicGamesLauncher": `D:\Games\EpicGamesLauncher.exe`, "Spotify": `D:\Music\Spotify.exe /minimized`, "Battle.net": `"C:\Apps\Battle.net.exe"`,
		"RiotClient": `"C:\Riot Games\Riot Client\RiotClientServices.exe" --launch-product=riot-client`,
		"GOG Galaxy": `"C:\Apps\GalaxyClient.exe" /launchViaAutoStart`,
		"EADesktop":  `C:\Apps\EADesktop.exe -silent`,
		"Zoom":       `C:\Apps\Zoom.exe --silent`} {
		a, e := startupIdentity(app, cmd)
		if e != nil || len(a) != 64 {
			t.Fatal(app, e)
		}
		b, e := startupIdentity(app, cmd+" /other")
		if e != nil || a == b {
			t.Fatal("unbound command")
		}
		if _, e = startupIdentity(app, `C:\Windows\cmd.exe`); e == nil {
			t.Fatal("wrong command accepted")
		}
	}
	for _, arg := range []string{"--restore-point extra", "--restore-point=evil", "--restore", "-command", ""} {
		if IsMachineAction(arg) {
			t.Error(arg)
		}
	}
	if !IsMachineAction("--restore-point") || IsExperiment("--restore-point") {
		t.Fatal("invalid machine dispatcher")
	}
}

func TestExecutableDetection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cs2.exe")
	if err := os.WriteFile(path, make([]byte, 1024), 0600); err != nil {
		t.Fatal(err)
	}
	if localGame(path) {
		t.Fatal("non-executable accepted")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, source, 0600); err != nil {
		t.Fatal(err)
	}
	if windows.GetDriveType(ptr(filepath.VolumeName(path)+`\`)) == windows.DRIVE_FIXED && !localGame(path) {
		t.Fatal("executable rejected")
	}
	seen := false
	runningImages(filepath.Base(self), func(p string) {
		if filepath.Base(p) == filepath.Base(self) {
			seen = true
		}
	})
	if !seen {
		t.Fatal("current process not detected")
	}
}

func TestDriveArgument(t *testing.T) {
	for _, arg := range []string{"--optimize-drive-", "--optimize-drive-aa", "--optimize-drive-C:", "--optimize-drive-1", "--optimize-drive-D /X", "--optimize-drive-!"} {
		if IsMachineAction(arg) {
			t.Fatal(arg)
		}
	}
	for _, arg := range []string{"--optimize-drive-C", "--system-set-ssdp", "--system-undo-activity"} {
		if !IsMachineAction(arg) {
			t.Fatal(arg)
		}
	}
}

func TestExistingLocationPermission(t *testing.T) {
	if os.Getenv("NVME_FIXTURE") != "1" {
		t.Skip("isolated fixture not requested")
	}
	orig, build, admin := engine.Catalog, Build, Elevated
	defer func() { engine.Catalog = orig; Build = build; Elevated = admin }()
	Build = 22631
	Elevated = false
	item := engine.Lookup("app-location")
	item.Path = `Software\NVME-Fixture-` + engine.NewScheme("").Token
	engine.Catalog = []Item{item}
	key, exists, e := registry.CreateKey(registry.CURRENT_USER, item.Path, registry.ALL_ACCESS)
	if e != nil || exists {
		t.Fatal(e)
	}
	defer registry.DeleteKey(registry.CURRENT_USER, item.Path)
	defer key.Close()
	for _, original := range []string{"Allow", "Prompt", "Unsupported"} {
		if e = key.SetStringValue(item.Name, original); e != nil {
			t.Fatal(e)
		}
		db := engine.Load(filepath.Join(t.TempDir(), "journal.json"), Native{})
		scheme := engine.Scheme{}
		batch, e := engine.Preview("fixture", []string{item.ID}, scheme, db.Inspect(scheme))
		if original == "Unsupported" {
			if e == nil {
				t.Fatal("unrecognized consent value accepted")
			}
		} else {
			if e != nil {
				t.Fatal(e)
			}
			if e = db.Apply(batch); e != nil {
				t.Fatal(e)
			}
			if v, _, e := key.GetStringValue(item.Name); e != nil || v != "Deny" {
				t.Fatal("readback", v, e)
			}
			db = engine.Load(db.Path, Native{})
			if e = db.UndoAll(); e != nil {
				t.Fatal(e)
			}
		}
		if v, _, e := key.GetStringValue(item.Name); e != nil || v != original {
			t.Fatal("unexpected value after restore", v, e)
		}
	}
}
