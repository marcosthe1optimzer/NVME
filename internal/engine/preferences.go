package engine

func morePreferences() []Item {
	const cv = `Software\Microsoft\Windows\CurrentVersion\`
	const delivery = cv + "ContentDeliveryManager"
	list := []Item{}
	add := func(id, group, title, desc, risk, path, key, value string, privacy bool) {
		list = append(list, Item{ID: id, Group: group, Title: title, Info: desc, Warning: risk, Path: path, Name: key, Target: value, Privacy: privacy, Kind: "DWORD"})
	}
	add("sense", "Storage", "Automatic Storage Sense", "Stop Storage Sense from automatically cleaning up files for this account.", "Temporary files can accumulate. This does not change manual cleanup.", cv+`StorageSense\Parameters\StoragePolicy`, "01", "0", false)
	add("wer", "Privacy", "Windows error reporting", "Turn off automatic Windows Error Reporting for this user.", "Microsoft receives fewer crash reports. Troubleshooting may be harder.", `Software\Microsoft\Windows\Windows Error Reporting`, "Disabled", "1", true)
	add("game-dvr", "Gaming", "Game DVR capture", "Turn off the Game DVR recording preference for this account.", "Capture and clip shortcuts may stop working. This leaves the Game Bar app installed.", `System\GameConfigStore`, "GameDVR_Enabled", "0", true)
	add("spotlight", "Privacy", "Lock screen Spotlight", "Stop Spotlight from rotating lock screen images for this account.", "The current picture may remain. Windows can still show lock screen tips.", delivery, "RotatingLockScreenEnabled", "0", true)
	add("preinstall", "Privacy", "Preinstalled app offers", "Turn off the Windows preference for suggested preinstalled apps.", "Only applies to builds that use this preference. Existing apps stay installed.", delivery, "PreInstalledAppsEnabled", "0", true)
	add("start-offers", "Privacy", "Start app suggestions", "Suppress suggested apps in Start on builds that use Content Delivery Manager.", "Some Windows builds use a different recommendations feed.", delivery, "SubscribedContent-338388Enabled", "0", true)
	add("settings-offers", "Privacy", "Settings content offers", "Turn off additional promotional content in supported Settings pages.", "Other recommendations and account notices may remain.", delivery, "SubscribedContent-353694Enabled", "0", true)
	add("contact-learning", "Privacy", "Input personalization", "Stop contact names being collected for the personal typing dictionary.", "Name suggestions may become less useful. Existing dictionary entries are unaffected.", `Software\Microsoft\InputPersonalization\TrainedDataStore`, "HarvestContacts", "0", true)
	add("sync-credentials", "Privacy", "Password settings sync", "Turn off the Windows credentials sync preference for linked accounts.", "Saved passwords may no longer follow you. Browser sync is managed separately.", `Software\Microsoft\Windows\CurrentVersion\SettingSync\Groups\Credentials`, "Enabled", "0", true)
	add("app-location", "Privacy", "App location access", "Deny location access to apps that use this account’s Windows location permission.", "Maps and weather may lose local results. Device location and recovery settings stay unchanged.", cv+`CapabilityAccessManager\ConsentStore\location`, "Value", "Deny", true)
	list[len(list)-1].Kind = "String"
	add("legacy-copilot", "AI", "Legacy Copilot button", "Hide the original integrated Copilot taskbar shortcut on supported Windows 11 builds.", "Newer standalone Copilot apps are separate and remain installed.", cv+`Explorer\Advanced`, "ShowCopilotButton", "0", false)
	list[len(list)-1].Win11 = true
	add("copilot-pane", "AI", "Integrated Windows Copilot", "Turn off the original Copilot sidebar on supported versions of Windows 10 and 11.", "This legacy user policy leaves the newer standalone Copilot app installed.", `Software\Policies\Microsoft\Windows\WindowsCopilot`, "TurnOffWindowsCopilot", "1", true)
	add("search-web", "Search", "Search box suggestions", "Disable recent Explorer search suggestions. Some Windows builds also hide Bing web results.", "This is a user policy. It cannot guarantee local-only results in Start.", `Software\Policies\Microsoft\Windows\Explorer`, "DisableSearchBoxSuggestions", "1", true)
	return list
}
