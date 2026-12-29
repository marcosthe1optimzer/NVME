package engine

// These preferences are individual choices. Nothing here is applied by a
// performance preset. Opposite choices share the same registry value.
func conveniences() []Item {
	const explorer = `Software\Microsoft\Windows\CurrentVersion\Explorer`
	const adv = explorer + `\Advanced`
	const mouse = `Control Panel\Mouse`
	const desktop = `Control Panel\Desktop`
	const dwm = `Software\Microsoft\Windows\DWM`
	var out []Item
	add := func(id, group, title, info, risk, key, name, to string) {
		kind := "DWORD"
		if key == mouse || key == desktop {
			kind = "String"
		}
		i := Item{ID: id, Group: group, Title: title, Info: info, Warning: risk, Kind: kind, Path: key, Name: name, Target: to}
		out = append(out, i)
	}
	add("show-hidden", "Explorer", "Show hidden files", "Reveal ordinary hidden files and folders in File Explorer.", "Protected system files stay hidden unless another setting exposes them. Take care when editing unfamiliar files.", adv, "Hidden", "1")
	add("show-path", "Explorer", "Show full folder path", "Show the full path in Explorer’s title bar to distinguish folders with the same name.", "Folder paths may reveal account names in screenshots.", explorer+`\CabinetState`, "FullPath", "1")
	add("drive-empty", "Explorer", "Empty drives", "Show empty card readers and removable drives in This PC.", "Empty slots can add entries to the drive list.", adv, "HideDrivesWithNoMedia", "0")
	add("compressed-color", "Explorer", "File color indicators", "Use a different text color for compressed or encrypted NTFS files.", "The color depends on the theme. File contents stay unchanged.", adv, "ShowCompColor", "1")
	add("no-previews", "Explorer", "Preview handlers", "Stop Explorer loading file preview handlers in the preview pane.", "Documents may no longer preview. Icons and thumbnail settings stay unchanged.", adv, "ShowPreviewHandlers", "0")
	add("no-type-icons", "Explorer", "Thumbnail icons", "Remove the small file type icon from the corner of thumbnail previews.", "Similar file types can be harder to distinguish. Keep extensions visible.", adv, "ShowTypeOverlay", "0")
	add("show-desktop", "Explorer", "Desktop icons", "Show files and shortcuts placed on your Windows desktop.", "Screen sharing may expose file names and shortcuts.", adv, "HideIcons", "0")
	add("last-window", "Taskbar", "Last active window", "Click a grouped taskbar icon to switch directly to its last active window.", "Clicking a group can skip the thumbnail chooser. Some taskbar versions ignore this preference.", adv, "LastActiveClick", "1")
	add("clock-detail", "Taskbar", "Show clock seconds", "Include seconds beside hours and minutes in the taskbar clock.", "More frequent clock updates can slightly increase battery use.", adv, "ShowSecondsInSystemClock", "1")
	add("taskbar-center", "Taskbar", "Center taskbar icons", "Move Start and pinned apps to the center of the Windows 11 taskbar.", "Icon positions shift as you open more apps.", adv, "TaskbarAl", "1")
	out[len(out)-1].Win11 = true
	add("locate-cursor", "Input", "Find my pointer", "Press and release Ctrl to draw a location ring around the mouse pointer.", "The ring can appear when using Ctrl shortcuts.", mouse, "MouseSonar", "1")
	add("visible-cursor", "Input", "Pointer while typing", "Keep the mouse pointer visible while typing in supported apps.", "The pointer may cover text until you move it.", mouse, "MouseVanish", "0")
	add("wheel-side", "Input", "Horizontal scroll", "Scroll three characters per horizontal mouse wheel step.", "Requires a tilt wheel or horizontal scroll gesture. Apps may use their own step size.", desktop, "WheelScrollChars", "3")
	add("caret-wide", "Input", "Wider text cursor", "Make the text caret two pixels wide for easier tracking.", "Some editors draw their own caret and ignore this width.", desktop, "CaretWidth", "2")
	out[len(out)-1].Kind = "DWORD"
	add("caret-steady", "Input", "Steady text cursor", "Stop the text insertion cursor from blinking in standard Windows controls.", "A stationary caret can be easier to miss in a busy document.", desktop, "CursorBlinkRate", "-1")
	add("title-accent", "Visuals", "Title bar accents", "Use the Windows accent color on supported title bars and window borders.", "Apps with their own window frames may ignore this setting.", dwm, "ColorPrevalence", "1")
	add("wallpaper-quality", "Visuals", "Wallpaper quality", "Use maximum JPEG quality the next time Windows imports a desktop wallpaper.", "Larger cached images can use more disk space. Existing wallpaper is unchanged.", desktop, "JPEGImportQuality", "100")
	out[len(out)-1].Kind = "DWORD"
	add("text-size", "Visuals", "Larger system text", "Set Windows text size to 110% without changing display resolution.", "This can reduce text size if you already use a larger setting. Some labels may wrap.", `Software\Microsoft\Accessibility`, "TextScaleFactor", "110")
	return out
}

// Replace generic descriptions with the visible consequence of each action.
func describeChoices(items []Item) []Item {
	for j := range items {
		i := &items[j]
		switch i.ID {
		case "hidden":
			i.Title = "Hide hidden files"
		case "fullpath":
			i.Title = "Hide full folder path"
		case "seconds":
			i.Title = "Hide clock seconds"
			i.Info = "Show only hours and minutes in the taskbar clock."
		case "mic":
			i.Info = "Leave microphone audio out of new Game Bar recordings."
		case "audio":
			i.Info = "Record Game Bar clips without sound from the game."
		case "glass":
			i.Info = "Use solid backgrounds in supported Windows menus and panels."
		case "shadow":
			i.Info = "Remove the shadow behind desktop icon labels."
		case "taskanim":
			i.Info = "Skip taskbar animations when windows open and close."
		case "accent":
			i.Info = "Use the standard taskbar color instead of the selected accent color."
		case "info":
			i.Info = "Hide pop-up file details when the pointer pauses on an item."
		case "badges":
			i.Info = "Hide unread counts and badges on taskbar icons."
		case "multi":
			i.Info = "Show the taskbar on your primary display only."
		case "welcome":
			i.Info = "Skip Windows welcome screens highlighting features after updates."
		case "locktips":
			i.Info = "Hide tips and suggestions on the lock screen."
		case "silent":
			i.Info = "Stop Windows from automatically installing suggested apps."
		case "clip":
			i.Info = "Stop Windows keeping a list of previously copied items for Win + V."
		case "typing":
			i.Info = "Stop Windows collecting typing statistics for Typing Insights."
		case "searchmsa":
			i.Info = "Exclude personal Microsoft cloud results from Windows Search."
		case "searchaad":
			i.Info = "Exclude work or school cloud results from Windows Search."
		}
	}
	return items
}
