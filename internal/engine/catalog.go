package engine

import (
	"strings"
)

const (
	Missing  = "unset"
	PlanName = "NVME // MAX PERFORMANCE"
	Balanced = "381b4222-f694-41f0-9685-ff5bb260df2e"
	cpu      = "54533251-82be-4824-96c1-47b60b740d00"
	heat     = "CPU • motherboard"
)

type Item struct {
	ID, Group, Title, Info, Warning, Kind, Path, Name, Target, Heat string
	Privacy, Trial, Win11                                           bool
}

func (i Item) Scope() string {
	switch i.Kind {
	case "AC":
		return "NVME plan only • plugged in"
	case "Plan", "Create":
		return "PC power policy • plugged in"
	case "GameGPU", "GameFS":
		return "Current user • next game launch"
	case "Startup":
		return "Current user • next sign-in"
	}
	return "Current user • sign out and back in"
}
func (i Item) Label(v string) string {
	if v == Missing {
		return "Not configured"
	}
	if v == "" {
		return "Unavailable"
	}
	if i.Kind == "Create" && v == "owned" {
		return "NVME copy"
	}
	switch i.ID {
	case "double":
		return v + " ms"
	case "wheel":
		if v == "-1" {
			return "Page"
		}
		return v + " lines"
	case "clock-detail", "seconds":
		if v == "1" {
			return "Shown"
		}
		if v == "0" {
			return "Hidden"
		}
	case "show-path", "fullpath":
		if v == "1" {
			return "Shown"
		}
		if v == "0" {
			return "Hidden"
		}
	case "feedback-off":
		if v == "0" {
			return "Never"
		}
	case "app-location":
		return v
	case "wer", "search-web", "copilot-pane":
		if v == "1" {
			return "Off"
		}
		if v == "0" {
			return "On"
		}
	case "show-hidden":
		i.ID = "hidden"
	case "drive-empty", "show-desktop":
		if v == "0" {
			return "Show"
		}
		if v == "1" {
			return "Hide"
		}
	case "taskbar-center":
		i.ID = "align"
	case "caret-wide":
		return v + " px"
	case "caret-steady":
		if v == "-1" {
			return "Steady"
		}
		return v + " ms"
	case "text-size", "wallpaper-quality":
		return v + "%"
	case "wheel-side":
		if v == "-1" {
			return "Page"
		}
		return v + " chars"
	case "visible-cursor":
		if v == "0" {
			return "Visible"
		}
		if v == "1" {
			return "Hide"
		}
	case "locate-cursor":
		if v == "1" {
			return "On"
		}
		if v == "0" {
			return "Off"
		}
	}
	if i.Kind == "GameGPU" {
		return map[string]string{"0": "Windows decides", "1": "Power saving", "2": "High performance"}[v]
	}
	if i.Kind == "GameFS" {
		return "Optimizations off"
	}
	if i.Kind == "Hotkey" || i.Kind == "DX" || i.Kind == "Startup" {
		if v == "1" {
			return "On"
		}
		if v == "0" {
			return "Off"
		}
	}
	if i.ID == "menus" || i.ID == "instant" || i.ID == "hover" {
		return v + " ms"
	}
	if i.ID == "shake" && (v == "0" || v == "1") {
		if v == "1" {
			return "Off"
		}
		return "On"
	}
	if i.ID == "rocket" {
		switch v {
		case "0":
			return "Ideal"
		case "1":
			return "Single"
		case "2":
			return "Rocket"
		case "3":
			return "Ideal aggressive"
		}
	}
	if i.Kind == "AC" {
		if i.ID == "max" || i.ID == "min" || i.ID == "park" || i.ID == "park-auto" || i.ID == "epp" {
			return v + "%"
		}
		if v == "0" {
			switch i.ID {
			case "wifi":
				return "Max performance"
			case "screenoff", "sleep", "disk":
				return "Never"
			case "sata":
				return "Active"
			default:
				return "Disabled"
			}
		}
		if i.ID == "disk" || i.ID == "sleep" || i.ID == "screenoff" {
			return v + " seconds"
		}
		if i.ID == "boost" || i.ID == "aggressive" {
			if v == "1" {
				return "Enabled"
			}
			if v == "2" {
				return "Aggressive"
			}
		}
	}
	if labels := map[string][]string{
		"apps": {"Dark", "Light"}, "system": {"Dark", "Light"}, "align": {"Left", "Center"}, "ext": {"Show", "Hide"},
		"hidden": {"Default", "Show", "Hide"}, "home": {"Default", "This PC", "Home"}, "thumb": {"Previews", "Icons"},
		"delay":    {"Shortest", "Short", "Long", "Longest"},
		"autoplay": {"On", "Off"}, "ink": {"Allowed", "Restricted"}, "typingdata": {"Allowed", "Restricted"},
		"driveletters": {"After name", "Network first", "Hidden", "Before name"},
		"mousescroll":  {"Focused window", "System routing", "Under pointer"},
		"trails":       {"Off"}, "snap": {"Off", "On"}, "animate": {"Off", "On"}, "drag": {"Off", "On"},
		"combine": {"Always", "When full", "Never"}, "alttab": {"All or up to 20 tabs", "5 tabs", "3 tabs", "Windows only"}, "search": {"Hidden", "Icon", "Box", "Icon and label"}, "accel": {"Off", "On"},
	}[i.ID]; len(labels) > 0 && len(v) == 1 && v[0] >= '0' && int(v[0]-'0') < len(labels) {
		return labels[v[0]-'0']
	}
	if i.Kind == "DWORD" && (v == "0" || v == "1") {
		if v == "0" {
			return "Off"
		}
		return "On"
	}
	return v
}
func (i Item) Mechanism() string {
	switch i.Kind {
	case "Create":
		return "PowerCfg • duplicate active GUID with an ownership tag"
	case "Plan":
		return "PowerSetActiveScheme • verify active GUID"
	case "GameGPU":
		return "Windows graphics preference • " + i.Name
	case "GameFS":
		return "Fullscreen compatibility • " + i.Name
	case "Startup":
		return "Windows startup approval • " + i.Name
	case "DX":
		return "DirectXUserGlobalSettings • " + i.Name + " (current user)"
	case "Hotkey":
		return "HKCU\\" + i.Path + " • Flags (shortcut bit only)"
	case "AC":
		return "PowerWriteACValueIndex • " + i.Name
	}
	return "HKCU\\" + i.Path + " • " + i.Name + " (" + i.Kind + ")"
}
func (i Item) Auto() bool {
	if i.ID == "" || i.Target == "" {
		return false
	}
	switch i.Kind {
	case "Create", "Plan", "AC", "DX", "Hotkey", "String", "DWORD", "GameGPU", "GameFS", "Startup":
		return true
	}
	return false
}
func Lookup(id string) Item {
	for _, v := range Catalog {
		if v.ID == id {
			return v
		}
	}
	return Item{}
}

var Catalog = items()

func items() []Item {
	l := []Item{
		{"create", "Power", "Create NVME plan", "Duplicate the active plan without changing any existing scheme.", "Creates a persistent copy. Review other optimizers’ settings first.", "Create", "", "", "owned", "", false, false, false},
		{"plan", "Power", "Activate NVME plan", "Switch Windows to the NVME power scheme.", "A previous custom plan can have different sleep and battery settings. Use on AC.", "Plan", "", "", "active", heat + " • GPU • SSD", false, false, false},
	}
	ac := func(id, title, desc, warn, sub, key, v, h string, trial bool) {
		l = append(l, Item{id, "Power", title, desc, warn, "AC", sub, key, v, h, false, trial, false})
	}
	ac("max", "Maximum processor state", "Allow 100% performance requests.", "Can increase fan noise and compete with integrated graphics for power.", cpu, "bc5038f7-23e0-4960-96da-33abaf5935ec", "100", heat, false)
	ac("epp", "Energy performance preference", "Request performance over efficiency with EPP 0.", "Requires autonomous CPPC or HWP. The firmware can ignore this hint.", cpu, "36687f9e-e3a5-4dbf-b1dc-15eb381c6863", "0", heat, false)
	ac("boost", "Enable CPU boost", "Allow Windows to request boost under load.", "Mode 1 can be less aggressive than a vendor default. No clock guarantees.", cpu, "be337238-0d82-4146-a960-4f3749d470c7", "1", heat, false)
	ac("aggressive", "Aggressive boost experiment", "Request boost mode 2 on compatible systems.", "May have no effect on autonomous processors. Can hurt iGPU frame times.", cpu, "be337238-0d82-4146-a960-4f3749d470c7", "2", heat, true)
	ac("rocket", "CPU ramp-up policy", "Request the highest performance state when Windows raises CPU performance on AC.", "Raises heat and power use. Hardware-managed processors can ignore this policy.", cpu, "465e1f50-b610-473a-ab58-00d1077dc418", "2", heat, true)
	ac("min", "Minimum processor state", "Set the AC performance floor to 100%.", "Higher idle power. Can reduce thermal headroom.", cpu, "893dee8e-2bef-41e0-89c6-b55d0929964c", "100", heat, true)
	ac("park", "Core parking minimum", "Request 100% unparked cores on AC.", "May increase idle power or hurt scheduling on hybrid CPUs.", cpu, "0cc5b647-c1df-4637-891a-dec35c318583", "100", heat, true)
	ac("park-auto", "Windows core parking", "Set the minimum unparked core percentage to 0 on AC. Windows decides how many cores stay active.", "Cores may park during light workloads. Wake times and performance depend on the CPU.", cpu, "0cc5b647-c1df-4637-891a-dec35c318583", "0", heat, true)
	ac("pcie", "Disable PCIe ASPM", "Turn PCIe link power savings off.", "Can increase idle power. Does not lock GPU clocks.", "501a4d13-42af-4429-9fd1-a8218c268e20", "ee12f906-d277-404b-b6da-e5fa1a576df5", "0", "GPU • SSD • motherboard", true)
	ac("disk", "Disable storage idle timeout", "Set disk idle timeout to never on AC.", "Hard drives may spin continuously. Some SSDs ignore this.", "0012ee47-9041-4b5d-9b77-535fba8b1442", "6738e2c4-e8a5-4a42-b16a-e040e769756e", "0", "HDD • SSD", true)
	ac("sata", "Disable HIPM / DIPM", "Keep compatible SATA links active. Includes the HDD parking label.", "Does not control physical head parking or NVMe drives.", "0012ee47-9041-4b5d-9b77-535fba8b1442", "0b2d69d7-a2a1-449c-9680-f91c70521c60", "0", "SSD • motherboard", true)
	ac("usb", "Disable USB selective suspend", "Reduce USB port sleep on the NVME AC plan.", "Affects all compatible ports on this plan. Test only for disconnects. No hub driver edits.", "2a737441-1930-4402-8d77-b2bebba308a3", "48e6b7a6-50f5-4782-a5d4-53bb8f07e226", "0", "Motherboard • USB", true)
	ac("wifi", "Wi-Fi power saving", "Choose maximum wireless performance on AC.", "Your driver may ignore this. Test outside a match. Battery mode stays unchanged.", "19cbb8fa-5279-450e-9fac-8a3d5fedd0c1", "12bbebe6-58d6-4636-95bb-3217ef867c1a", "0", "Wireless adapter", true)
	ac("sleep", "AC sleep timeout", "Prevent automatic idle sleep while plugged in.", "The computer can stay awake unattended. Hibernate and battery settings stay unchanged.", "238c9fa8-0aad-41ed-83f4-97be242c8f20", "29f6c1db-86da-48c5-9fdb-f2b67b1f44da", "0", "CPU • GPU", true)
	ac("screenoff", "Display idle timeout", "Keep the screen awake while plugged in.", "Can increase burn-in risk on OLED screens. Lock your PC when you step away.", "7516b95f-f776-4464-8c53-06167f40cc99", "3c0bc021-c8a8-4e07-a973-6b14cbcb2b7e", "0", "Display", true)
	const (
		desktop  = `Control Panel\Desktop`
		explorer = `Software\Microsoft\Windows\CurrentVersion\Explorer`
		adv      = explorer + `\Advanced`
		content  = `Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager`
		bar      = `Software\Microsoft\GameBar`
		dvr      = `Software\Microsoft\Windows\CurrentVersion\GameDVR`
		mouse    = `Control Panel\Mouse`
		keys     = `Control Panel\Keyboard`
	)

	group := "Gaming"
	add := func(id, title, info, warn, kind, path, key, opts string) {
		v, _, _ := strings.Cut(opts, ":")
		switch id {
		case "game", "compact", "checks", "status", "expand":
			v = "1"
		case "thumb":
			v = "1"
		case "pointer":
			v = "10"
		case "wheel":
			v = "3"
		case "double":
			v = "500"
		case "rate":
			v = "31"
		case "hidden":
			v = "2"
		}
		h := ""
		if id == "game" {
			h = "CPU • GPU"
		}
		priv := strings.Contains(" ads clip start typing personal recent freq thumb mic history capture audio ", " "+id+" ")
		l = append(l, Item{id, group, title, info, warn, kind, path, key, v, h, priv, false, false})
	}
	win11 := func() { l[len(l)-1].Win11 = true }
	toggle := func(id, title, info, warn, path, name string) {
		add(id, title, info, warn, "DWORD", path, name, "0:Off|1:On")
	}
	str := func(id, title, info, warn, path, name, opts string) {
		add(id, title, info, warn, "String", path, name, opts)
	}
	group = "Gaming"
	add("game", "Game Mode", "Let Windows prioritize games while you play.", "May leave less CPU time for recording or other apps.", "DWORD", bar, "AutoGameModeEnabled", "0:Off|1:On:CPU · GPU")
	add("capture", "Game recording", "Allow Windows game capture for clips and screenshots.", "Turning this off can stop Game Bar recording.", "DWORD", dvr, "AppCaptureEnabled", "0:Off|1:On:CPU · GPU · SSD")
	add("history", "Background recording", "Keep recent gameplay ready to save as a clip.", "Requires recording support. Continuous capture uses disk space and GPU time.", "DWORD", dvr, "HistoricalCaptureEnabled", "0:Off|1:On:CPU · GPU · SSD")
	toggle("mic", "Microphone in clips", "Set the default mic state for Game Bar recording.", "Enabling this can record voices around you.", dvr, "MicrophoneCaptureEnabled")
	toggle("audio", "Game audio in clips", "Include sound when recording through Game Bar.", "Check the audio source before sharing clips.", dvr, "AudioCaptureEnabled")
	toggle("pad", "Controller shortcut", "Open Game Bar with the controller’s dedicated button.", "May conflict with other game launchers.", bar, "UseNexusForGameBarEnabled")
	toggle("hints", "Game Bar tips", "Show Game Bar tips when starting a game.", "Tips depend on the installed Game Bar version.", bar, "ShowStartupPanel")
	group = "Input"
	str("pointer", "Pointer speed", "Set the desktop mouse speed. 10 is the middle Windows slider position.", "Changes aiming in games that use the desktop pointer.", mouse, "MouseSensitivity", "6:6|8:8|10:10|12:12|14:14")
	str("accel", "Pointer acceleration", "Control Enhanced Pointer Precision for the Windows cursor.", "Can change muscle memory. Raw input games may ignore this.", mouse, "MouseSpeed", "0:Off|1:On")
	str("trails", "Pointer trails", "Show a short trail behind the desktop pointer.", "Some users rely on trails for visibility.", mouse, "MouseTrails", "0:Off|3:Short|6:Long")
	str("snap", "Snap to default button", "Move the pointer to a dialog’s suggested action.", "Can lead to unintended clicks.", mouse, "SnapToDefaultButton", "0:Off|1:On")
	str("wheel", "Vertical scroll", "Change the number of lines per mouse wheel step.", "Apps with custom scrolling may ignore this.", desktop, "WheelScrollLines", "1:1 line|3:3 lines|5:5 lines|8:8 lines")
	str("double", "Double-click interval", "Set the time window for two clicks to count as one double-click.", "Short windows can make double-clicking harder.", mouse, "DoubleClickSpeed", "300:300 ms|500:500 ms|700:700 ms")
	str("hover", "Mouse hover delay", "Request a 0 ms hover interval. Apps may enforce a minimum.", "Hover actions may appear sooner than intended. Mouse clicks and aim are unchanged.", mouse, "MouseHoverTime", "0:0 ms")
	str("delay", "Key repeat delay", "Adjust the pause before a held key starts repeating.", "Short delays can cause accidental repeats.", keys, "KeyboardDelay", "0:Shortest|1:Short|2:Long|3:Longest")
	str("rate", "Key repeat speed", "Set the repeat rate of a held key. This does not change input polling.", "Fast repeats may make typing harder.", keys, "KeyboardSpeed", "10:Slow|20:Medium|31:Fast")
	group = "Visuals"
	add("glass", "Transparency effects", "Use translucent surfaces in Windows.", "Can add rendering work on slower graphics hardware.", "DWORD", `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "EnableTransparency", "0:Off|1:On:GPU")
	str("animate", "Window animations", "Animate minimizing and restoring windows.", "Turning animations off makes transitions abrupt.", desktop+`\WindowMetrics`, "MinAnimate", "0:Off|1:On:GPU")
	str("drag", "Window contents while dragging", "Draw the full window as you move it.", "Off shows an outline on supported desktops.", desktop, "DragFullWindows", "0:Off|1:On:GPU")
	str("menus", "Menu opening delay", "Change how quickly classic submenus appear on hover.", "Short delays can open menus accidentally.", desktop, "MenuShowDelay", "100:100 ms|200:200 ms|400:400 ms|600:600 ms")
	toggle("shadow", "Desktop text shadows", "Add drop shadows behind desktop icon labels.", "Disabling shadows can make labels harder to read.", adv, "ListviewShadow")
	toggle("taskanim", "Taskbar animations", "Animate supported taskbar transitions.", "Some Windows builds follow global animation settings instead.", adv, "TaskbarAnimations")
	theme := `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`
	add("apps", "App theme", "Choose colors for apps that follow Windows.", "Some apps use their own theme.", "DWORD", theme, "AppsUseLightTheme", "0:Dark|1:Light")
	add("system", "Windows theme", "Set the appearance of Start and the taskbar.", "May affect accent color visibility.", "DWORD", theme, "SystemUsesLightTheme", "0:Dark|1:Light")
	toggle("accent", "Taskbar accent color", "Show the accent color on Start and the taskbar.", "Requires a compatible dark Windows theme.", theme, "ColorPrevalence")
	group = "Explorer"
	toggle("expand", "Expand to current folder", "Follow the active folder in the navigation pane.", "Large folder trees may take longer to expand.", adv, "NavPaneExpandToCurrentFolder")
	add("ext", "File extensions", "Show the real extension of known file types.", "Keep extensions visible to help identify disguised files.", "DWORD", adv, "HideFileExt", "0:Show")
	add("hidden", "Hidden files", "Show or hide ordinary hidden files in Explorer.", "Avoid editing unfamiliar hidden files.", "DWORD", adv, "Hidden", "1:Show|2:Hide")
	add("thumb", "File thumbnails", "Choose between icons and content previews.", "Previews can expose file contents and use disk space.", "DWORD", adv, "IconsOnly", "1:Icons|0:Previews:CPU · SSD")
	toggle("checks", "Selection checkboxes", "Select files using checkboxes in Explorer.", "Changes how multiple selection looks.", adv, "AutoCheckSelect")
	toggle("status", "Explorer status bar", "Display item counts at the bottom of Explorer.", "Hiding this removes selection details.", adv, "ShowStatusBar")
	toggle("compact", "Compact spacing", "Use smaller gaps between file rows.", "Small targets may be harder to tap.", adv, "UseCompactMode")
	win11()
	toggle("fullpath", "Full title path", "Show the complete folder path in Explorer title bars.", "Paths may expose account names in screenshots.", explorer+`\CabinetState`, "FullPath")
	add("home", "Explorer start page", "Choose the destination when opening Explorer.", "Network drives can delay the This PC view.", "DWORD", adv, "LaunchTo", "1:This PC|2:Home")
	toggle("sync", "Provider messages", "Allow sync provider notifications in Explorer.", "Off may hide useful cloud storage messages.", adv, "ShowSyncProviderNotifications")
	toggle("recent", "Recent files", "Show recently accessed files in Explorer Home.", "Turning this off can remove recent file history. Undo restores the preference only.", explorer, "ShowRecent")
	toggle("freq", "Frequent folders", "Show frequently opened folders in Explorer Home.", "Displayed paths may contain personal information.", explorer, "ShowFrequent")
	toggle("info", "File tooltips", "Show information beside hovered items.", "Disabling this hides quick access to metadata.", adv, "ShowInfoTip")
	group = "Taskbar"
	add("align", "Taskbar alignment", "Position icons on the Windows 11 taskbar.", "Moves the Start button too.", "DWORD", adv, "TaskbarAl", "0:Left|1:Center")
	win11()
	toggle("view", "Task View button", "Show the virtual desktop shortcut.", "Win + Tab still opens Task View.", adv, "ShowTaskViewButton")
	toggle("seconds", "Clock seconds", "Show seconds in the system tray clock.", "Extra clock updates can use battery power.", adv, "ShowSecondsInSystemClock")
	toggle("badges", "App badges", "Show notification counts on taskbar icons.", "Off can make unread messages easier to miss.", adv, "TaskbarBadges")
	toggle("multi", "Taskbar on all displays", "Duplicate the taskbar on additional monitors.", "Only relevant when using multiple displays.", adv, "MMTaskbarEnabled")
	add("search", "Taskbar search", "Choose a compact search entry or hide it.", "Press the Windows key to search at any time.", "DWORD", `Software\Microsoft\Windows\CurrentVersion\Search`, "SearchboxTaskbarMode", "0:Hidden|1:Icon")
	add("combine", "Taskbar grouping", "Control grouping of open windows.", "Separate buttons can fill the taskbar quickly. Requires a supported build.", "DWORD", adv, "TaskbarGlomLevel", "0:Always|1:When full|2:Never")
	group = "Privacy"
	toggle("ads", "Advertising ID", "Let compatible apps use a per-user advertising identifier.", "Turning it off may reset the identifier. Undo cannot recover the old ID.", `Software\Microsoft\Windows\CurrentVersion\AdvertisingInfo`, "Enabled")
	toggle("personal", "Tailored experiences", "Allow personalized suggestions based on diagnostic data.", "This preference does not disable Windows diagnostics.", `Software\Microsoft\Windows\CurrentVersion\Privacy`, "TailoredExperiencesWithDiagnosticDataEnabled")
	toggle("suggest", "Windows tips", "Show tips and suggestions while using Windows.", "Off may hide feature guidance.", content, "SubscribedContent-338389Enabled")
	toggle("welcome", "Welcome experience", "Show post-update highlights.", "Off may hide details of new features.", content, "SubscribedContent-310093Enabled")
	toggle("locktips", "Lock screen tips", "Display tips on supported lock screens.", "Spotlight and policy may override this.", content, "RotatingLockScreenOverlayEnabled")
	toggle("silent", "Suggested app installs", "Allow automatic delivery of suggested apps on supported builds.", "Enabling may use bandwidth and disk. Undo will not remove installed apps.", content, "SilentInstalledAppsEnabled")
	toggle("settings", "Settings suggestions", "Show suggestions inside Windows Settings.", "Suggestions vary by Windows build.", content, "SubscribedContent-338393Enabled")
	toggle("start", "App launch tracking", "Use app launches to personalize Start and search.", "Turning it off may reset rankings.", adv, "Start_TrackProgs")
	toggle("clip", "Clipboard history", "Keep multiple copied items for Win + V.", "Clipboard history can store sensitive text. Disabling can clear history permanently.", `Software\Microsoft\Clipboard`, "EnableClipboardHistory")
	toggle("typing", "Typing insights", "Collect statistics for Windows typing insights.", "Disabling may reset your statistics.", `Software\Microsoft\Input\Settings`, "InsightsEnabled")

	toggle("cloud", "Cloud clipboard sync", "Keep copied content on this device.", "Cross-device paste will be unavailable.", `Software\Microsoft\Clipboard`, "EnableCloudClipboard")
	l[len(l)-1].Privacy = true
	toggle("searchmsa", "Personal cloud search", "Remove personal Microsoft account results from Windows Search.", "Online documents may be harder to find.", `Software\Microsoft\Windows\CurrentVersion\SearchSettings`, "IsMSACloudSearchEnabled")
	l[len(l)-1].Privacy = true
	toggle("searchaad", "Work cloud search", "Exclude organizational content from Windows Search.", "Workplace policy can override this.", `Software\Microsoft\Windows\CurrentVersion\SearchSettings`, "IsAADCloudSearchEnabled")
	l[len(l)-1].Privacy = true
	toggle("speech", "Online speech recognition", "Decline online speech recognition for this user.", "May stop voice typing and other speech features.", `Software\Microsoft\Speech_OneCore\Settings\OnlineSpeechPrivacy`, "HasAccepted")
	l[len(l)-1].Privacy = true
	for j := range l {
		i := &l[j]
		if i.Kind == "DWORD" && i.Target == "0" && i.Label(i.Target) == "Off" {
			i.Info = "Turn off " + strings.ToLower(i.Title[:1]) + i.Title[1:] + " for your account."
		}
		switch i.ID {
		case "game":
			i.Info = "Enable Game Mode to prioritize games while you play."
		case "status":
			i.Warning = "Only applies to Explorer views that support a status bar."
		case "trails":
			i.Info = "Remove the trail behind the pointer."
		case "snap":
			i.Info = "Keep the pointer in place when a dialog opens."
			i.Warning = "You may need to move the mouse farther to confirm a dialog."
		case "animate":
			i.Info = "Skip minimize and restore animations."
		case "drag":
			i.Info = "Show an outline while dragging a window."
		case "hints":
			i.Info = "Hide Game Bar tips when a game starts."
		case "view":
			i.Info = "Hide the Task View button on the taskbar."
		case "suggest":
			i.Info = "Hide Windows tips and suggestions."
		case "recent":
			i.Info = "Hide recently opened files in File Explorer Home."
		case "freq":
			i.Info = "Hide frequently used folders in File Explorer Home."
			i.Warning = "Explorer may clear folder history. Undo restores only the preference."
		case "mic":
			i.Warning = "Your voice may be missing from new Game Bar clips."
		case "audio":
			i.Warning = "Your Game Bar recordings may be silent."
		case "hidden":
			i.Info = "Hide ordinary hidden files in Explorer."
		case "menus":
			i.Info = "Open classic submenus after 100 ms."
		case "rate":
			i.Info = "Set keyboard repeat speed to the fastest setting (31)."
		case "delay":
			i.Info = "Use the shortest repeat delay for held keys."
		case "pad":
			i.Info = "Stop the controller shortcut from opening Game Bar."
		case "silent":
			i.Warning = "Suggested apps may stop installing. Existing apps stay installed."
		case "settings":
			i.Info = "Hide suggestions in Windows Settings."
		case "pointer":
			i.Info = "Set desktop speed to 10 for standard tracking. Scaling and raw input can differ."
		case "accel":
			i.Info = "Turn off Enhance pointer precision for the desktop cursor."
		case "capture":
			i.Info = "Turn off Game Bar recording for clips and screenshots."
		case "history":
			i.Info = "Stop background capture of recent gameplay."
		case "glass":
			i.Warning = "Windows menus and panels will use solid backgrounds."
		case "thumb":
			i.Info = "Show icons instead of content previews."
			i.Warning = "File lists will no longer preview pictures and videos."
		case "sync":
			i.Info = "Hide sync provider messages in File Explorer."
		case "ads":
			i.Info = "Turn off the per-user advertising identifier for compatible apps."
		case "personal":
			i.Info = "Turn off suggestions personalized with diagnostic data."
		case "cloud":
			i.Info = "Stop syncing clipboard content across devices."
		case "start":
			i.Info = "Stop Windows tracking app launches to personalize Start."
		case "fullpath":
			i.Info = "Hide the full folder path in File Explorer title bars."
			i.Warning = "It can be harder to tell similarly named folders apart."
			i.Privacy = true
		case "speech":
			i.Info = "Decline online speech recognition for this user."
		}
	}

	// Each additional preference declares its exact target alongside its tradeoff.
	pref := func(id, group, title, info, warn, path, name, target string, privacy, win bool) {
		l = append(l, Item{id, group, title, info, warn, "DWORD", path, name, target, "", privacy, false, win})
	}
	pref("signinapps", "System", "Restartable apps", "Stop Windows reopening restartable apps when you sign in.", "Save work before signing out. Reopen apps yourself.", `Software\Microsoft\Windows NT\CurrentVersion\Winlogon`, "RestartApps", "0", false, false)
	pref("folders", "Explorer", "Reopen folders", "Stop Explorer restoring folder windows at sign-in.", "You may need to reopen previous folders manually.", adv, "PersistBrowsers", "0", true, false)
	pref("shake", "Visuals", "Title bar shake", "Keep other windows visible when you shake a title bar.", "Shaking a title bar will no longer minimize other windows.", adv, "DisallowShaking", "1", false, true)
	pref("peek", "Visuals", "Desktop Peek", "Stop previewing the desktop when hovering over Show desktop.", "Only affects shells supporting Peek. The Show desktop button still works.", `Software\Microsoft\Windows\DWM`, "EnableAeroPeek", "0", false, false)
	l = append(l, Item{"instant", "Visuals", "Instant submenus", "Remove the hover delay on classic Windows submenus.", "Menus can open unintentionally. Changes only classic menu timing.", "String", desktop, "MenuShowDelay", "0", "", false, true, false})
	pref("widgets", "Taskbar", "Widgets button", "Hide the Widgets button on the Windows 11 taskbar.", "The panel may still open with Win + W. Policy can override this.", adv, "TaskbarDa", "0", false, true)
	pref("alttab", "Visuals", "Alt-Tab behavior", "Show windows only in Alt-Tab, without individual browser tabs.", "Use the browser to switch tabs. Browser support varies.", adv, "MultiTaskingAltTabFilter", "3", false, false)
	pref("searchlocal", "Privacy", "Search highlights", "Hide dynamic highlights from Windows Search.", "This does not turn off web results or remove search history.", `Software\Microsoft\Windows\CurrentVersion\SearchSettings`, "IsDynamicSearchBoxEnabled", "0", false, false)
	pref("ink", "Privacy", "Inking personalization", "Restrict collection of handwriting samples for personalization.", "Ink recognition may adapt less accurately. Existing learned data may remain.", `Software\Microsoft\InputPersonalization`, "RestrictImplicitInkCollection", "1", true, false)
	pref("typingdata", "Privacy", "Typing personalization", "Restrict collection of typed text for personalization.", "Personalized suggestions may be less accurate.", `Software\Microsoft\InputPersonalization`, "RestrictImplicitTextCollection", "1", true, false)
	pref("searchhistory", "Privacy", "Device search history", "Stop saving Windows search history on this device.", "Earlier searches may disappear. Restoring the switch cannot recreate history.", `Software\Microsoft\Windows\CurrentVersion\SearchSettings`, "IsDeviceSearchHistoryEnabled", "0", true, false)
	pref("jump", "Privacy", "Jump List history", "Stop showing recently opened items in Start and Jump Lists.", "Turning this off can clear recent items. Undo restores only the preference.", adv, "Start_TrackDocs", "0", true, false)
	pref("recommend", "Taskbar", "Start recommendations", "Hide tips, shortcuts and app promotions in Start.", "Requires a Windows build that supports personalized recommendations.", adv, "Start_IrisRecommendations", "0", false, true)
	pref("autoplay", "Explorer", "AutoPlay", "Stop showing AutoPlay actions for removable drives.", "Open removable drives manually in File Explorer.", explorer+`\AutoplayHandlers`, "DisableAutoplay", "1", false, false)
	pref("flash", "Taskbar", "Taskbar flashing", "Stop supported taskbar icons flashing for attention.", "You may miss important reminders.", adv, "TaskbarFlashing", "0", false, true)
	pref("launch", "Explorer", "Separate folder process", "Launch Explorer folder windows separately from the shell.", "This may use more RAM and may require signing out.", adv, "SeparateProcess", "1", false, false)
	pref("driveletters", "Explorer", "Drive letters", "Show drive letters alongside drive names in File Explorer.", "Changes the way paths are displayed. Drive assignments are unaffected.", explorer, "ShowDriveLettersFirst", "0", false, false)
	pref("pane", "Explorer", "Show all folders", "Show all folders in the Explorer navigation pane.", "More folders can make navigation crowded.", adv, "NavPaneShowAllFolders", "1", false, false)
	pref("screenclip", "Input", "Print Screen shortcut", "Open Snipping Tool with the Print Screen key.", "Can conflict with a capture shortcut in another app.", `Control Panel\Keyboard`, "PrintScreenKeyForSnippingEnabled", "1", false, false)
	pref("mousescroll", "Input", "Scroll inactive windows", "Scroll the window under the pointer without clicking it.", "You might accidentally scroll a background window.", desktop, "MouseWheelRouting", "2", false, false)
	pref("gamecursor", "Gaming", "Cursor in recordings", "Hide the mouse cursor in Game Bar recordings.", "Tutorials may be harder to follow. Applies only to supported recordings.", dvr, "CursorCaptureEnabled", "0", false, false)
	for _, item := range []struct{ id, title, folder, shortcut string }{
		{"sticky", "Sticky Keys shortcut", "StickyKeys", "pressing Shift five times"},
		{"filterkeys", "Filter Keys shortcut", "Keyboard Response", "holding right Shift"},
		{"togglekeys", "Toggle Keys shortcut", "ToggleKeys", "holding Num Lock"},
	} {
		l = append(l, Item{item.id, "Input", item.title, "Prevent activation by " + item.shortcut + ".", "Only disables the shortcut. Keep it if you rely on this accessibility feature.", "Hotkey", `Control Panel\Accessibility\` + item.folder, "Flags", "0", "", false, false, false})
	}
	const dx = `Software\Microsoft\DirectX\UserGpuPreferences`
	l = append(l,
		Item{"window", "Graphics", "Windowed optimizations", "Enable optimized presentation for compatible windowed DX10 and DX11 games.", "Restart the game. Test for flicker or stutter before keeping this change.", "DX", dx, "SwapEffectUpgradeEnable", "1", "GPU", false, true, true},
		Item{"vrr", "Graphics", "Variable refresh rate", "Request variable refresh for supported games, displays and drivers.", "No effect without VRR support. Restart the game and check for brightness flicker.", "DX", dx, "VRROptimizeEnable", "1", "Display • GPU", false, true, false})
	return describeChoices(append(append(append(l, extraItems()...), conveniences()...), morePreferences()...))
}
