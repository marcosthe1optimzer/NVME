package platform

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Empty paths mean Service Control Manager entries. No service executable,
// credentials or parameters can be configured by these actions.
type settingPart struct{ path, field, target string }
type SystemChoice struct {
	ID, Group, Name, Info, Risk string
	Privacy                     bool
	parts                       []settingPart
}
type SystemView struct{ Status, Arg, Details string }
type SystemSnapshot map[string]SystemView

func configurable() []SystemChoice {
	const pol = `SOFTWARE\Policies\Microsoft\Windows\`
	const ai = pol + "WindowsAI"
	const paint = `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Paint`
	const search = pol + "Windows Search"
	const system = pol + "System"
	var out []SystemChoice
	policy := func(id, group, name, info, risk string, privacy bool, parts ...settingPart) {
		out = append(out, SystemChoice{id, group, name, info, risk, privacy, parts})
	}
	service := func(id, group, name, info, risk string, fields ...string) {
		var parts []settingPart
		for _, f := range fields {
			parts = append(parts, settingPart{"", f, "disabled"})
		}
		policy(id, group, name, info, risk, id == "diagtrack" || id == "telemetry-services", parts...)
	}
	policy("widgets-panel", "Taskbar", "Windows Widgets panel", "Turn off the entire Widgets experience, including the taskbar feed and Win + W.", "This applies to everyone. News, weather and other widgets will be unavailable.", true, settingPart{`SOFTWARE\Policies\Microsoft\Dsh`, "AllowNewsAndInterests", "0"})
	policy("activity", "Privacy", "Activity history", "Disable Windows activity feed, publication and activity uploads for all users.", "Timeline and cross-device history can stop. Existing history is not erased.", true, settingPart{system, "EnableActivityFeed", "0"}, settingPart{system, "PublishUserActivities", "0"}, settingPart{system, "UploadUserActivities", "0"})
	policy("background", "Privacy", "Background app access", "Deny background permission to supported Windows apps. Desktop programs are separate.", "Messaging, alarms and live notifications can be delayed or lost.", true, settingPart{pol + "AppPrivacy", "LetAppsRunInBackground", "2"})
	policy("diagnostic-data", "Privacy", "Optional diagnostic data", "Limit Windows diagnostic data to the required level on supported editions.", "Required diagnostics continue. Insider builds may require optional data.", true, settingPart{pol + "DataCollection", "AllowTelemetry", "1"})
	policy("peer", "Network", "Delivery Optimization peers", "Use HTTP downloads without exchanging Windows update files with other PCs.", "Downloads continue and may consume more internet bandwidth.", true, settingPart{pol + "DeliveryOptimization", "DODownloadMode", "0"})
	policy("web-results", "Search", "Bing web results", "Prevent Windows Search from querying the web on supported Enterprise and Education PCs.", "Online suggestions and some online results disappear.", true, settingPart{search, "ConnectedSearchUseWeb", "0"})
	policy("search-location", "Search", "Search location access", "Prevent Windows Search from using location for personalized results.", "Nearby search results can be less relevant.", true, settingPart{search, "AllowSearchToUseLocation", "0"})
	policy("cortana", "Search", "Cortana policy", "Disallow legacy Cortana on Windows 10. Local search remains available.", "Cortana has been retired. The policy has no effect if it is absent.", true, settingPart{search, "AllowCortana", "0"})
	policy("recall", "AI", "Windows Recall snapshots", "Prevent Recall from saving snapshots on supported Copilot+ systems.", "Windows can delete existing snapshots permanently. Restore cannot recover those images.", true, settingPart{ai, "DisableAIDataAnalysis", "1"})
	policy("clicktodo", "AI", "Click to Do", "Disable Click to Do actions on builds with this Windows AI policy.", "Screen-based text and image actions become unavailable.", true, settingPart{ai, "DisableClickToDo", "1"})
	policy("paint", "AI", "Paint AI features", "Disable Cocreator, Image Creator and Generative Fill in supported Paint versions.", "Requires a compatible Paint build. Existing images are unchanged.", true, settingPart{paint, "DisableCocreator", "1"}, settingPart{paint, "DisableGenerativeFill", "1"}, settingPart{paint, "DisableImageCreator", "1"})
	policy("notepad", "AI", "Notepad AI features", "Turn off AI writing features in versions of Microsoft Notepad that honor this policy.", "Summaries and rewriting tools may disappear after restarting Notepad.", true, settingPart{`SOFTWARE\Policies\WindowsNotepad`, "DisableAIFeatures", "1"})
	policy("edge-compose", "AI", "Edge inline composition", "Turn off inline writing assistance in supported Edge versions.", "Availability depends on browser version and account. This leaves the browser installed.", true, settingPart{`SOFTWARE\Policies\Microsoft\Edge`, "ComposeInlineEnabled", "0"})
	service("xbox", "Gaming", "Xbox background services", "Disable Xbox Live networking and game-save service startup.", "Online sign-in, multiplayer and save sync may fail. Finish syncing and close games first.", "XboxNetApiSvc", "XblGameSave")
	service("telemetry-services", "Services", "Telemetry service group", "Disable startup for the connected experiences and WAP push routing services.", "Diagnostics and mobile device management can fail. Only available on unmanaged PCs.", "DiagTrack", "dmwappushservice")
	service("indexing", "Services", "Search indexing group", "Disable launch of Windows Search and SysMain at startup or on demand.", "Search, Outlook and app launches may become slower. Avoid on hard disks.", "WSearch", "SysMain")
	service("diagnostics", "Services", "Diagnostics service group", "Disable the diagnostic policy service and its two troubleshooting hosts.", "Automatic network repair and Windows troubleshooters may stop working.", "DPS", "WdiServiceHost", "WdiSystemHost")
	service("diagtrack", "Services", "DiagTrack", "Disable the Connected User Experiences and Telemetry service at next boot.", "May affect diagnostic reports and compatibility assessments.", "DiagTrack")
	service("wap", "Services", "WAP push routing", "Disable the device management push routing service on unmanaged PCs.", "Can interfere with future device enrollment or configuration.", "dmwappushservice")
	service("pca", "Services", "Program Compatibility Assistant", "Disable automatic checks for application compatibility problems.", "Older games and installers may lose compatibility fixes.", "PcaSvc")
	service("sysmain", "Services", "SysMain preloading", "Disable automatic memory preloading of frequently used apps.", "Can increase loading times, particularly on hard drives.", "SysMain")
	service("wsearch", "Services", "Windows Search indexer", "Disable the indexing service for file and email search.", "Searching can become slow or incomplete, including in Outlook.", "WSearch")
	service("dps", "Services", "Diagnostic Policy Service", "Prevent the Windows problem-detection service from starting.", "Windows may no longer identify or fix network problems.", "DPS")
	service("wdi", "Services", "Diagnostic Service Host", "Prevent the local service diagnostics host from starting.", "Some troubleshooters may fail.", "WdiServiceHost")
	service("wdisystem", "Services", "Diagnostic System Host", "Prevent the local system diagnostics host from starting.", "System troubleshooting scenarios may fail.", "WdiSystemHost")
	service("maps", "Services", "Offline maps", "Disable startup of the downloaded maps manager.", "Offline map applications can lose access to saved maps.", "MapsBroker")
	service("printnotify", "Services", "Printer notifications", "Disable the printer notifications and extension service.", "Printer-specific dialogs may no longer work.", "PrintNotify")
	service("qwave", "Services", "Streaming quality service", "Disable the quality service used by some audio and video streaming applications.", "Streaming quality and app-managed traffic priority can suffer.", "QWAVE")
	service("sharing", "Services", "Internet Connection Sharing", "Disable startup of the Windows connection-sharing service.", "Breaks mobile hotspots and may disrupt virtual networks. Avoid if sharing this connection.", "SharedAccess")
	service("ssdp", "Services", "SSDP network discovery", "Disable discovery of UPnP devices on the local network.", "Casting, network discovery and UPnP hosting can fail.", "SSDPSRV")
	service("upnp", "Services", "UPnP device host", "Disable hosting of local Universal Plug and Play devices.", "Media devices may no longer discover this computer.", "upnphost")
	service("insider", "Services", "Windows Insider service", "Disable the service used for Windows Insider enrollment.", "Can interfere with preview builds. Leave unchanged if enrolled.", "wisvc")
	service("fax", "Services", "Fax service", "Disable Windows fax sending and receiving services.", "Windows fax features will stop working.", "Fax")
	service("tablet", "Services", "Touch keyboard service", "Disable legacy touch keyboard and handwriting service startup.", "Touch and pen input can fail. Requires a working physical keyboard.", "TabletInputService")
	service("aihost", "AI", "AI service startup", "Disable startup of the AIHost service only if it is installed.", "Apps using this host may lose AI functions.", "AIHost")
	const ntfs = `SYSTEM\CurrentControlSet\Control\FileSystem`
	policy("ntfs-short", "Storage", "NTFS short names", "Stop generating new 8.3 aliases on NTFS volumes. Existing names remain.", "Older programs and uninstallers may fail. Restoring cannot create missing aliases.", false, settingPart{ntfs, "NtfsDisable8dot3NameCreation", "1"})
	policy("ntfs-access", "Storage", "NTFS last-access updates", "Use the NTFS manual mode that suppresses last-access timestamp updates.", "Backup and cleanup tools may rely on these timestamps. Restart may be required.", false, settingPart{ntfs, "NtfsDisableLastAccessUpdate", "1"})
	return out
}

var systemList = configurable()

func SystemChoices() []SystemChoice   { return slices.Clone(systemList) }
func (c SystemChoice) Services() bool { return c.parts[0].path == "" }

var systemSearchTerms = map[string]string{
	"activity": "history tracking", "background": "block apps running in background", "diagnostic-data": "block microsoft telemetry data collection",
	"peer": "block delivery optimization peer sharing download p2p", "xbox": "disable xbox background services",
	"telemetry-services": "service group", "indexing": "search indexing service group",
	"pca": "app compatibility assistant", "sysmain": "superfetch pre loader", "diagtrack": "telemetry collector",
	"maps": "offline maps sync", "wsearch": "file indexing service", "qwave": "audio video quality service",
	"wdi": "diagnostic service host", "wdisystem": "diagnostic system host",
	"tablet": "touch keyboard", "aihost": "ai service auto start", "recall": "windows recall",
	"edge-compose": "edge compose ai", "notepad": "notepad ai features", "paint": "paint ai features cocreator",
	"ntfs-access": "apply ntfs performance tweaks", "ntfs-short": "apply ntfs performance tweaks",
}

func (c SystemChoice) Matches(query string) bool {
	if query == "" {
		return true
	}
	text := strings.ToLower("disable turn off block " + c.Name + " " + c.Group + " " + c.Detail() + " " + c.ID + " " + systemSearchTerms[c.ID])
	for _, word := range strings.FieldsFunc(strings.ToLower(query), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}
func (c SystemChoice) Detail() string {
	if !c.Services() {
		return c.Info
	}
	var parts []string
	for _, p := range c.parts {
		parts = append(parts, p.field)
	}
	return c.Info + "  •  " + strings.Join(parts, ", ")
}
func systemAction(arg string) (SystemChoice, bool, bool) {
	for _, c := range systemList {
		if arg == "--system-set-"+c.ID {
			return c, false, true
		}
		if arg == "--system-undo-"+c.ID {
			return c, true, true
		}
	}
	return SystemChoice{}, false, false
}
func validOriginal(p settingPart, v string) bool {
	switch {
	case p.path == "":
		return v == "auto" || v == "manual" || v == "delayed"
	case strings.HasPrefix(p.field, "Ntfs"):
		return v == "0" || v == "2" || v == "3"
	default:
		return v == "absent"
	}
}

type sysBackend interface {
	allowed(SystemChoice) bool
	canRestore(SystemChoice) bool
	loadSystem(SystemChoice) (string, error)
	saveSystem(SystemChoice, string) error
	currentPart(settingPart) (string, error)
	writePart(settingPart, string) error
}
type inspection struct {
	view          SystemView
	before, after []string
	record        string
}

// Support restoring owned values after an application or ADMX template
// disappears. Administration and management restrictions still apply.
func systemAccess(b sysBackend, c SystemChoice, restore bool) bool {
	if restore {
		return b.canRestore(c)
	}
	return b.allowed(c)
}
func inspectSystem(b sysBackend, c SystemChoice) inspection {
	invalid := func(why string) inspection { return inspection{view: SystemView{Status: why}} }
	receipt, e := b.loadSystem(c)
	if e != nil {
		return invalid("Record error")
	}
	allowed := systemAccess(b, c, receipt != "")
	if !allowed && receipt == "" {
		return invalid("")
	}
	r := inspection{record: receipt}
	if receipt != "" {
		r.after = strings.Split(receipt, ",")
		if len(r.after) != len(c.parts) {
			return invalid("Record error")
		}
	}
	changed := false
	matched := 0
	for j, p := range c.parts {
		v, e := b.currentPart(p)
		if e != nil {
			if receipt != "" {
				return invalid("Check required")
			}
			return invalid("")
		}
		r.before = append(r.before, v)
		if v == p.target {
			matched++
		}
		if receipt == "" {
			if v != p.target && !validOriginal(p, v) {
				return invalid("Existing policy")
			}
			r.after = append(r.after, p.target)
			changed = changed || v != p.target
		} else {
			prev := r.after[j]
			if prev != p.target && !validOriginal(p, prev) {
				return invalid("Record error")
			}
			// This group never owned fields that already matched. A separate
			// operation can restore its own setting in either order.
			if prev == p.target {
				r.after[j] = v
				continue
			}
			if v != prev && v != p.target {
				return invalid("Changed outside")
			}
		}
	}
	if !allowed {
		return invalid("Restricted")
	}
	switch {
	case receipt != "":
		state := "NVME applied"
		if matched == 0 {
			state = "Target absent"
		} else if matched < len(c.parts) {
			state = "Partly set"
		}
		r.view = SystemView{Status: state, Arg: "--system-undo-" + c.ID}
	case !changed:
		r.view = SystemView{Status: "Already set"}
	default:
		state := "Ready"
		if matched > 0 {
			state = "Partly set"
		}
		if len(c.parts) == 1 && c.Services() {
			state = r.before[0]
		}
		r.view = SystemView{Status: state, Arg: "--system-set-" + c.ID}
	}
	return r
}
func reviewSystem(arg string, confirm func(string) bool, b sysBackend) (string, error) {
	c, undo, ok := systemAction(arg)
	if !ok {
		return "", errors.New("Unknown system action.")
	}
	start := inspectSystem(b, c)
	if start.view.Arg != arg {
		return "", errors.New("An existing setting, provider or policy prevents this request. Nothing was changed.")
	}
	action := "Apply"
	if undo {
		action = "Restore"
	}
	prompt := action + " " + c.Name + " for all users?\n\n" + c.Detail() + "\n\n" + c.Risk + "\n"
	for j, p := range c.parts {
		prompt += fmt.Sprintf("\n%s   %s → %s", p.field, start.before[j], start.after[j])
	}
	if c.Services() {
		prompt += "\n\nOnly startup mode changes. Running services continue until shutdown."
	}
	if !confirm(prompt + "\n\nRestore from the same category in NVME. A restart may be required.") {
		return "Canceled.", nil
	}
	now := inspectSystem(b, c)
	if now.view.Arg != arg || now.record != start.record || !slices.Equal(now.before, start.before) {
		return "", errors.New("Values changed during review. No changes applied.")
	}
	if !undo {
		if e := b.saveSystem(c, strings.Join(start.before, ",")); e != nil {
			return "", errors.New("Unable to save the original values. No system change attempted.")
		}
	}
	var modified []int
	for j, p := range c.parts {
		if start.before[j] == start.after[j] {
			continue
		}
		current, e := b.currentPart(p)
		if e == nil && current == start.before[j] && systemAccess(b, c, undo) {
			e = b.writePart(p, start.after[j])
			modified = append(modified, j)
			if v, check := b.currentPart(p); e == nil && check == nil && v == start.after[j] {
				continue
			}
		}
		for _, k := range slices.Backward(modified) {
			p := c.parts[k]
			if v, e := b.currentPart(p); e == nil && v == start.after[k] && systemAccess(b, c, undo) {
				_ = b.writePart(p, start.before[k])
			}
		}
		for k, p := range c.parts {
			if v, e := b.currentPart(p); e != nil || v != start.before[k] {
				return "", errors.New("Partial result. NVME kept the recovery record. Refresh this category and review the current settings.")
			}
		}
		if !undo {
			_ = b.saveSystem(c, "")
		}
		return "", errors.New("Change failed. Original values verified.")
	}
	for j, p := range c.parts {
		if v, e := b.currentPart(p); e != nil || v != start.after[j] {
			return "", errors.New("Final verification failed. Recovery record kept.")
		}
	}
	if undo {
		if e := b.saveSystem(c, ""); e != nil {
			return "", errors.New("Restored. Could not clear the recovery record.")
		}
	}
	return c.Name + " • Stored values verified. Windows may need a restart.", nil
}

func serviceDetails(c SystemChoice, startup []string, live map[string]string) string {
	var rows []string
	for j, p := range c.parts {
		status := live[p.field]
		if status == "" {
			status = "unknown"
		}
		rows = append(rows, p.field+"   ·   Startup "+startup[j]+"   ·   Now "+status)
	}
	return strings.Join(rows, "\n")
}
