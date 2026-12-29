// Package platform contains the only Windows setting writers in the project.
package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"nvme/internal/engine"
)

type Item = engine.Item
type Scheme = engine.Scheme
type Native struct{}

var Build = windows.RtlGetVersion().BuildNumber
var Elevated = windows.GetCurrentProcessToken().IsElevated()
var kernel = windows.NewLazySystemDLL("kernel32.dll")
var power = windows.NewLazySystemDLL("powrprof.dll")

func ptr(v string) *uint16 { p, _ := windows.UTF16PtrFromString(v); return p }
func UserDir() (string, error) {
	p, e := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if e != nil {
		return "", e
	}
	p = filepath.Join(p, "NVME")
	return p, os.MkdirAll(p, 0700)
}
func command(ctx context.Context, file string, args ...string) ([]byte, error) {
	dir, e := windows.GetSystemDirectory()
	if e != nil {
		return nil, e
	}
	c := exec.CommandContext(ctx, filepath.Join(dir, file), args...)
	c.Dir = dir
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c.Output()
}
func guid(v string) (windows.GUID, error) {
	if len(v) != 36 || strings.ContainsRune(v, 0) {
		return windows.GUID{}, errors.New("invalid power scheme ID")
	}
	return windows.GUIDFromString("{" + v + "}")
}
func code(r uintptr) error {
	if r != 0 {
		return windows.Errno(r)
	}
	return nil
}
func Active() (string, error) {
	var p *windows.GUID
	proc := power.NewProc("PowerGetActiveScheme")
	if e := proc.Find(); e != nil {
		return "", e
	}
	r, _, _ := proc.Call(0, uintptr(unsafe.Pointer(&p)))
	if r != 0 || p == nil {
		return "", errors.New("power scheme provider unavailable")
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(p)))
	return strings.ToLower(strings.Trim(p.String(), "{}")), nil
}
func planText(id, fn string) (string, error) {
	g, e := guid(id)
	if e != nil {
		return "", e
	}
	var buf [2048]uint16
	size := uint32(len(buf) * 2)
	p := power.NewProc(fn)
	if e = p.Find(); e != nil {
		return "", e
	}
	r, _, _ := p.Call(0, uintptr(unsafe.Pointer(&g)), 0, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return "", code(r)
	}
	return windows.UTF16ToString(buf[:]), nil
}
func PlanName(id string) string {
	s, e := planText(id, "PowerReadFriendlyName")
	if e != nil || s == "" {
		return id
	}
	return s
}
func checkOwner(s Scheme) error {
	if len(s.Token) < 20 || s.ID == s.Base || s.ID == engine.Balanced {
		return errors.New("untrusted plan identity")
	}
	desc, e := planText(s.ID, "PowerReadDescription")
	if e != nil {
		return e
	}
	if desc != "NVME-"+s.Token || PlanName(s.ID) != engine.PlanName {
		return errors.New("plan ownership mismatch • original preserved")
	}
	return nil
}
func setActive(id string) error {
	g, e := guid(id)
	if e != nil {
		return e
	}
	p := power.NewProc("PowerSetActiveScheme")
	if e = p.Find(); e != nil {
		return e
	}
	r, _, _ := p.Call(0, uintptr(unsafe.Pointer(&g)))
	return code(r)
}
func AC(i Item, id string) (string, error) {
	g, e := guid(id)
	if e != nil {
		return "", e
	}
	sub, _ := guid(i.Path)
	key, _ := guid(i.Name)
	var v uint32
	p := power.NewProc("PowerReadACValueIndex")
	if e = p.Find(); e != nil {
		return "", e
	}
	r, _, _ := p.Call(0, uintptr(unsafe.Pointer(&g)), uintptr(unsafe.Pointer(&sub)), uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&v)))
	if r != 0 {
		return "", code(r)
	}
	return strconv.FormatUint(uint64(v), 10), nil
}

type Plan struct {
	ID, Name string
	Values   map[string]string
	Rating   engine.PlanRating
}

func Plans() []Plan {
	out := []Plan{}
	p := power.NewProc("PowerEnumerate")
	if p.Find() != nil {
		return out
	}
	for n := 0; n < 256; n++ {
		var g windows.GUID
		size := uint32(16)
		r, _, _ := p.Call(0, 0, 0, 16, uintptr(n), uintptr(unsafe.Pointer(&g)), uintptr(unsafe.Pointer(&size)))
		if r != 0 {
			break
		}
		id := strings.ToLower(strings.Trim(g.String(), "{}"))
		t := Plan{ID: id, Name: PlanName(id), Values: map[string]string{}}
		for _, row := range engine.ReferencePolicies() {
			t.Values[row.ID], _ = AC(engine.Lookup(row.ID), id)
		}
		t.Rating = engine.RatePlan(t.Values)
		out = append(out, t)
	}
	return out
}
func PowerStatus() string {
	var b [12]byte
	r, _, _ := kernel.NewProc("GetSystemPowerStatus").Call(uintptr(unsafe.Pointer(&b[0])))
	if r != 0 {
		if b[0] == 1 {
			return "Plugged in"
		}
		if b[0] == 0 {
			return "On battery"
		}
	}
	return "Power source unknown"
}
func has(root registry.Key, path, name string) bool {
	k, e := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if e != nil {
		return !isAbsent(e)
	}
	defer k.Close()
	if name == "" {
		return true
	}
	_, _, e = k.GetValue(name, nil)
	return !isAbsent(e)
}
func (n Native) Allow(i Item) error {
	if Build < 19045 || (i.Win11 && Build < 22000) || ((i.ID == "window" || i.ID == "recommend") && Build < 22621) || ((i.ID == "seconds" || i.ID == "clock-detail" || i.ID == "combine") && Build >= 22000 && Build < 22621) {
		return errors.New("unsupported Windows build")
	}
	if i.ID == "legacy-copilot" && (Build < 22621 || Build >= 26100) {
		return errors.New("unsupported Windows build")
	}
	if !i.Auto() {
		return errors.New("unsupported action")
	}
	if Elevated {
		return errors.New("administrator diagnostics only • reopen normally")
	}
	p := `SOFTWARE\Policies\Microsoft\`
	if strings.HasPrefix(strings.ToLower(i.Path), strings.ToLower(p)) {
		device := localSystem()
		if !device.personal {
			return errors.New("policy access restricted")
		}
		// This check applies only to a new policy. Permit removal of
		// an owned setting after an OS upgrade removes its template.
		if i.ID == "copilot-pane" && !has(registry.CURRENT_USER, i.Path, i.Name) && !device.legacyCopilot() {
			return errors.New("legacy Copilot policy not supported")
		}
	}
	for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		var controlled bool
		switch i.Kind {
		case "Create", "Plan", "AC":
			controlled = has(root, p+`Power\PowerSettings`, "ActivePowerScheme")
			if i.Kind == "AC" {
				controlled = controlled || has(root, p+`Power\PowerSettings\`+i.Name, "ACSettingIndex")
			}
		default:
			controlled = has(root, p+`Windows\Explorer`, i.Name) || has(root, p+`Windows\System`, i.Name)
			if i.ID == "copilot-pane" {
				controlled = controlled || has(root, p+`Windows\WindowsCopilot`, i.Name) && (root != registry.CURRENT_USER || ReadReg(root, i.Path, i.Name) != "1")
			}
			if i.ID == "search-web" && root == registry.CURRENT_USER {
				controlled = has(root, p+`Windows\System`, i.Name) || has(root, i.Path, i.Name) && ReadReg(root, i.Path, i.Name) != "1"
			}
			rules := map[string][]string{
				"app-location": {`Windows\AppPrivacy|LetAppsAccessLocation`, `Windows\LocationAndSensors|DisableLocation`},
				"sense":        {`Windows\StorageSense|AllowStorageSenseGlobal`},
				"wer":          {`Windows\Windows Error Reporting|Disabled`},

				"ads":         {`Windows\AdvertisingInfo|DisabledByGroupPolicy`},
				"clip":        {`Windows\System|AllowClipboardHistory`},
				"cloud":       {`Windows\System|AllowCrossDeviceClipboard`, `Windows\System|AllowClipboardHistory`},
				"searchaad":   {`Windows\Windows Search|AllowCloudSearch`},
				"searchmsa":   {`Windows\Windows Search|AllowCloudSearch`},
				"searchlocal": {`Windows\Windows Search|EnableDynamicContentInWSB`},
				"personal":    {`Windows\CloudContent|DisableTailoredExperiencesWithDiagnosticData`},
				"widgets":     {`Dsh|AllowNewsAndInterests`},
				"ink":         {`InputPersonalization|RestrictImplicitInkCollection`},
				"typingdata":  {`InputPersonalization|RestrictImplicitTextCollection`},
				"speech":      {`InputPersonalization|AllowInputPersonalization`},
			}
			keys := rules[i.ID]
			if strings.HasPrefix(i.ID, "sync-") {
				keys = []string{`Windows\SettingSync|DisableSettingSync`, `Windows\SettingSync|Disable` + filepath.Base(i.Path) + "SettingSync"}
			}
			if i.Kind == "Startup" {
				keys = []string{`Windows\Explorer|DisableCurrentUserRun`}
			}
			if i.Kind == "GameFS" {
				keys = []string{`Windows\AppCompat|DisableEngine`, `Windows\AppCompat|DisablePropPage`}
			}
			switch i.ID {
			case "voice-off":
				keys = []string{`Windows\AppPrivacy|LetAppsActivateWithVoice`}
			case "feedback-off":
				keys = []string{`Windows\DataCollection|DoNotShowFeedbackNotifications`}
			case "lock-notify":
				keys = []string{`Windows\CurrentVersion\PushNotifications|NoToastApplicationNotificationOnLockScreen`}
			case "spotlight", "settings-offers", "start-offers", "preinstall", "silent", "settings", "locktips", "welcome", "suggest", "recommend":
				keys = []string{`Windows\CloudContent|DisableWindowsConsumerFeatures`, `Windows\CloudContent|DisableWindowsSpotlightFeatures`, `Windows\CloudContent|DisableSoftLanding`}
			case "game-dvr", "capture", "history", "audio", "mic", "gamecursor":
				keys = []string{`Windows\GameDVR|AllowGameDVR`}
			}
			for _, rule := range keys {
				path, name, _ := strings.Cut(rule, "|")
				controlled = controlled || has(root, p+path, name)
			}
		}
		if controlled {
			return errors.New("policy detected or access restricted")
		}
	}
	// Probe permission without creating a key or changing any value.
	if i.Kind == "String" || i.Kind == "DWORD" || i.Kind == "DX" || i.Kind == "Hotkey" || i.Dynamic() {
		path := i.Path
		access := uint32(registry.SET_VALUE | registry.QUERY_VALUE)
		for {
			k, e := registry.OpenKey(registry.CURRENT_USER, path, access)
			if e == nil {
				k.Close()
				break
			}
			if !isAbsent(e) {
				return errors.New("preference access restricted by Windows")
			}
			j := strings.LastIndexByte(path, '\\')
			if j < 0 {
				break
			}
			path = path[:j]
			access = registry.CREATE_SUB_KEY
		}
	}
	return nil
}
func ReadReg(root registry.Key, path, name string) string {
	k, e := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if e != nil {
		return ""
	}
	defer k.Close()
	if s, _, e := k.GetStringValue(name); e == nil {
		return strings.TrimSpace(s)
	}
	if n, _, e := k.GetIntegerValue(name); e == nil {
		return fmt.Sprint(n)
	}
	return ""
}
func (n Native) Read(i Item, s Scheme) (string, error) {
	switch i.Kind {
	case "Plan":
		return Active()
	case "Create", "AC":
		_, e := planText(s.ID, "PowerReadFriendlyName")
		id := s.ID
		if errors.Is(e, windows.ERROR_FILE_NOT_FOUND) || errors.Is(e, windows.ERROR_PATH_NOT_FOUND) || errors.Is(e, windows.ERROR_NOT_FOUND) {
			if i.ID == "create" {
				return engine.Missing, nil
			}
			id = s.Base
		} else if e != nil {
			if errors.Is(e, windows.ERROR_CALL_NOT_IMPLEMENTED) {
				return "", errors.New("Windows power plan API unavailable")
			}
			return "", e
		} else if e = checkOwner(s); e != nil {
			return "", e
		}
		if i.ID == "create" {
			return "owned", nil
		}
		return AC(i, id)
	case "String", "DWORD", "Hotkey", "DX", "GameGPU", "GameFS", "Startup":
		k, e := registry.OpenKey(registry.CURRENT_USER, i.Path, registry.QUERY_VALUE)
		if e != nil {
			if isAbsent(e) && i.Kind != "Hotkey" {
				return engine.Missing, nil
			}
			if isAbsent(e) {
				return "", errors.New("no accessibility shortcut flags detected")
			}
			return "", fmt.Errorf("preference access restricted • %w", e)
		}
		defer k.Close()
		if i.Dynamic() {
			return readApp(k, i)
		}
		if i.Kind == "DX" || i.Kind == "Hotkey" {
			v, _, e := editField(k, i, "")
			return v, e
		}
		var typ uint32
		var v string
		if i.Kind == "DWORD" {
			var x uint64
			x, typ, e = k.GetIntegerValue(i.Name)
			v = fmt.Sprint(x)
		} else {
			v, typ, e = k.GetStringValue(i.Name)
		}
		if errors.Is(e, registry.ErrNotExist) {
			return engine.Missing, nil
		}
		if e != nil || i.Kind == "DWORD" && typ != registry.DWORD || i.Kind == "String" && typ != registry.SZ {
			return "", errors.New("incompatible registry type")
		}
		if i.ID == "app-location" {
			if v == "Allow" || v == "Deny" || v == "Prompt" {
				return v, nil
			}
			return "", errors.New("unrecognized location permission")
		}
		if _, e = strconv.ParseInt(v, 10, 64); e != nil {
			return "", errors.New("unrecognized value • preserved")
		}
		return v, nil
	}
	return "", errors.New("read only")
}
func (n Native) Write(i Item, s Scheme, v string) error {
	known := engine.Lookup(i.ID)
	if known.Game() {
		known, _ = known.Bind(i.Name)
	}
	if i.ID == "" || known != i {
		return errors.New("unknown action")
	}
	if e := n.Allow(i); e != nil {
		return e
	}
	switch i.Kind {
	case "Plan", "Create", "AC":
		g, e := guid(s.ID)
		if e != nil {
			return e
		}
		a, e := Active()
		if e != nil {
			return e
		}
		if i.ID == "create" && v == "owned" {
			if _, e = guid(s.Base); e != nil || s.Base != a || len(s.Token) < 20 || len(s.Token) > 64 {
				return errors.New("source plan changed")
			}
			current, e := n.Read(i, s)
			if e != nil || current != engine.Missing {
				return errors.New("plan already exists or unavailable")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if _, e = command(ctx, "powercfg.exe", "/duplicatescheme", s.Base, s.ID); e != nil {
				return fmt.Errorf("Windows refused to duplicate the source plan • %w", e)
			}
			if _, e = command(ctx, "powercfg.exe", "/changename", s.ID, engine.PlanName, "NVME-"+s.Token); e != nil {
				return fmt.Errorf("clone %s lacks a verified ownership tag • preserved", s.ID)
			}
			return checkOwner(s)
		}
		if e = checkOwner(s); e != nil {
			return e
		}
		if i.ID == "plan" {
			if v == s.ID && PowerStatus() != "Plugged in" {
				return errors.New("connect AC power first")
			}
			if v != s.ID && a != s.ID {
				return errors.New("active plan changed • review in Recovery")
			}
			if _, e = planText(v, "PowerReadFriendlyName"); e != nil {
				return errors.New("prior plan unavailable • rescan for recovery options")
			}
			return setActive(v)
		}
		if i.ID == "create" {
			if v != engine.Missing || a == s.ID {
				return errors.New("switch to another plan before removal")
			}
			p := power.NewProc("PowerDeleteScheme")
			if e = p.Find(); e != nil {
				return e
			}
			r, _, _ := p.Call(0, uintptr(unsafe.Pointer(&g)))
			return code(r)
		}
		sub, _ := guid(i.Path)
		key, _ := guid(i.Name)
		x, e := strconv.ParseUint(v, 10, 32)
		if e != nil {
			return e
		}
		p := power.NewProc("PowerWriteACValueIndex")
		if e = p.Find(); e != nil {
			return e
		}
		r, _, _ := p.Call(0, uintptr(unsafe.Pointer(&g)), uintptr(unsafe.Pointer(&sub)), uintptr(unsafe.Pointer(&key)), uintptr(x))
		if r != 0 {
			return code(r)
		}
		if a == s.ID {
			now, e := Active()
			if e != nil || now != a {
				return errors.New("active plan changed")
			}
			return setActive(a)
		}
		return nil
	case "DWORD", "String", "DX", "Hotkey", "GameGPU", "GameFS", "Startup":
		access := uint32(registry.SET_VALUE | registry.QUERY_VALUE)
		k, e := registry.OpenKey(registry.CURRENT_USER, i.Path, access)
		if isAbsent(e) && v != engine.Missing && i.Kind != "Hotkey" {
			k, _, e = registry.CreateKey(registry.CURRENT_USER, i.Path, access)
		}
		if e != nil {
			return e
		}
		defer k.Close()
		if i.Dynamic() {
			return writeApp(k, i, v)
		}
		if i.Kind == "DX" || i.Kind == "Hotkey" {
			_, next, err := editField(k, i, v)
			if err != nil {
				return err
			}
			name := i.Name
			if i.Kind == "DX" {
				name = "DirectXUserGlobalSettings"
				if next == "" {
					return k.DeleteValue(name)
				}
			}
			return k.SetStringValue(name, next)
		}
		if v == engine.Missing {
			return k.DeleteValue(i.Name)
		}
		if i.Kind == "String" {
			if i.ID == "app-location" {
				if v != "Allow" && v != "Prompt" && v != "Deny" {
					return errors.New("unexpected location setting")
				}
				return k.SetStringValue(i.Name, v)
			}
			if _, e = strconv.ParseInt(v, 10, 64); e != nil {
				return e
			}
			return k.SetStringValue(i.Name, v)
		}
		x, e := strconv.ParseUint(v, 10, 32)
		if e != nil {
			return e
		}
		return k.SetDWordValue(i.Name, uint32(x))
	}
	return errors.New("unsupported action")
}

type Snapshot struct {
	Plan, Active, AC string
	Scheme           Scheme
	Plans            []Plan
	States           map[string]engine.State
	Live             map[string]string
	History          engine.History
	Error            string
}

func Scan(d *engine.DB) Snapshot {
	a, _ := Active()
	s := d.H.Owner
	if s.ID == "" {
		s = engine.NewScheme(a)
	}
	t := Snapshot{Plan: PlanName(a), Active: a, AC: PowerStatus(), Scheme: s, Plans: Plans(), States: d.Inspect(s), Live: liveDesktop()}
	if d.Fault != nil {
		t.Error = d.Fault.Error()
	}
	if a == "" {
		t.Plan = "Unavailable"
	}
	if t.States["create"].Value == engine.Missing && (d.H.Owner.ID != "" || a == "") {
		t.States["create"] = engine.State{Reason: "scheme missing • plan editing suspended"}
	}
	if t.AC != "Plugged in" {
		v := t.States["plan"]
		v.Reason = "requires AC power"
		t.States["plan"] = v
	}
	// Copy the slice data so a running transaction never mutates the visible snapshot.
	t.History = d.H
	t.History.Batches = append([]engine.Batch(nil), d.H.Batches...)
	for j, b := range t.History.Batches {
		t.History.Batches[j].Changes = append([]engine.Change(nil), b.Changes...)
	}
	return t
}

func isAbsent(e error) bool {
	return errors.Is(e, registry.ErrNotExist) || errors.Is(e, windows.ERROR_PATH_NOT_FOUND)
}
func editField(k registry.Key, i Item, to string) (string, string, error) {
	key := i.Name
	if i.Kind == "DX" {
		key = "DirectXUserGlobalSettings"
	}
	raw, kind, e := k.GetStringValue(key)
	if i.Kind == "DX" && isAbsent(e) {
		return dxEdit("", i.Name, to)
	}
	if e != nil || kind != registry.SZ {
		return "", "", errors.New("missing or incompatible flags • original preserved")
	}
	if i.Kind == "DX" {
		return dxEdit(raw, i.Name, to)
	}
	return shortcutEdit(raw, to)
}

func (Native) PlanMissing(id string) (bool, error) {
	_, err := planText(id, "PowerReadFriendlyName")
	if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND) || errors.Is(err, windows.ERROR_NOT_FOUND) {
		return true, nil
	}
	return false, err
}
