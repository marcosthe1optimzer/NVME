package engine

import (
	"encoding/hex"
	"errors"
	"strings"
)

// An action's registry key always comes from the catalog. Only a validated
// game path can become a value name. Startup bindings contain no command text.
type Resolver interface{ Resolve(Item) (string, error) }

func (i Item) Game() bool    { return i.Kind == "GameFS" || i.Kind == "GameGPU" }
func (i Item) Dynamic() bool { return i.Game() || i.Kind == "Startup" }
func (i Item) Bind(binding string) (Item, error) {
	bad := errors.New("invalid application identity")
	switch {
	case i.Game():
		if len(binding) < 4 || len(binding) > 4096 || !strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz", rune(binding[0])) || binding[1:3] != `:\` || strings.ContainsAny(binding[3:], `<>:"/|?*`) || strings.IndexFunc(binding, func(r rune) bool { return r < 32 }) >= 0 {
			return Item{}, bad
		}
		parts := strings.Split(binding[3:], `\`)
		for _, part := range parts {
			if part == "" || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
				return Item{}, bad
			}
		}
		if !strings.EqualFold(parts[len(parts)-1], i.Name) {
			return Item{}, bad
		}
		i.Name = binding
	case i.Kind == "Startup":
		if _, e := hex.DecodeString(binding); e != nil || len(binding) != 64 || strings.ToLower(binding) != binding {
			return Item{}, bad
		}
	case binding != "":
		return Item{}, bad
	}
	return i, nil
}
func (d *DB) resolve(i Item) (string, error) {
	if !i.Dynamic() {
		return "", nil
	}
	if r, ok := d.Backend.(Resolver); ok {
		return r.Resolve(i)
	}
	return "", errors.New("application detection unavailable")
}
func (d *DB) current(i Item, binding string) error {
	found, e := d.resolve(i)
	if e != nil || !strings.EqualFold(found, binding) {
		return errors.New(i.Title + " changed since scan")
	}
	return nil
}
func extraItems() []Item {
	var items []Item
	pref := func(id, title, info, warn, path, key string) {
		items = append(items, Item{ID: id, Group: "Privacy", Title: title, Info: info, Warning: warn, Kind: "DWORD", Path: path, Name: key, Target: "0", Privacy: true})
	}
	for _, s := range [][3]string{
		{"theme", "Personalization", "Personalization"}, {"browser", "BrowserSettings", "Browser preferences"}, {"access", "Accessibility", "Accessibility settings"}, {"windows", "Windows", "Windows preferences"}, {"language", "Language", "Language settings"},
	} {
		pref("sync-"+s[0], s[2]+" sync", "Stop syncing this Windows preference group across devices linked to this account.", "Only affects Windows settings sync on supported accounts. Existing cloud copies stay intact.", `Software\Microsoft\Windows\CurrentVersion\SettingSync\Groups\`+s[1], "Enabled")
	}
	pref("voice-off", "Voice activation", "Turn off voice activation for apps using Windows voice activation controls.", "Wake words may stop working. This leaves microphone access unchanged.", `Software\Microsoft\Speech_OneCore\Settings\VoiceActivation\UserPreferenceForAllApps`, "AgentActivationEnabled")
	pref("feedback-off", "Feedback frequency", "Request no automatic Windows feedback prompts.", "Required diagnostics and error reports are unchanged.", `Software\Microsoft\Siuf\Rules`, "NumberOfSIUFInPeriod")
	pref("lock-notify", "Lock screen notifications", "Hide notification banners above the lock screen.", "Unlock the PC to see missed alerts.", `Software\Microsoft\Windows\CurrentVersion\Notifications\Settings`, "NOC_GLOBAL_SETTING_ALLOW_TOASTS_ABOVE_LOCK")
	for _, app := range [][3]string{{"discord", "Discord", "Discord"}, {"steam", "Steam", "Steam"}, {"spotify", "Spotify", "Spotify"}, {"epic", "EpicGamesLauncher", "Epic Games"}, {"battle", "Battle.net", "Battle.net"},
		{"riot", "RiotClient", "Riot Client"}, {"gog", "GOG Galaxy", "GOG Galaxy"}, {"ea", "EADesktop", "EA app"}, {"zoom", "Zoom", "Zoom"}} {
		items = append(items, Item{ID: "start-" + app[0], Group: "Startup", Title: app[2] + " at sign-in", Info: "Stop " + app[2] + " from starting with Windows for this account.", Warning: "Applies at next sign-in. Messages and updates may wait until the app opens.", Kind: "Startup", Path: `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`, Name: app[1], Target: "0"})
	}
	for _, game := range [][3]string{{"fortnite", "Fortnite", "FortniteClient-Win64-Shipping.exe"}, {"roblox", "Roblox", "RobloxPlayerBeta.exe"}, {"cs2", "Counter-Strike 2", "cs2.exe"}, {"valorant", "VALORANT", "VALORANT-Win64-Shipping.exe"}} {
		items = append(items, Item{ID: "gpu-" + game[0], Group: "Graphics", Title: game[1] + " GPU", Info: "Ask Windows to use the high performance GPU for this game.", Warning: "May increase battery drain and heat. Has little effect on a single GPU system.", Kind: "GameGPU", Path: `Software\Microsoft\DirectX\UserGpuPreferences`, Name: game[2], Target: "2", Heat: "GPU"},
			Item{ID: "fs-" + game[0], Group: "Gaming", Title: game[1] + " fullscreen", Info: "Turn off Windows fullscreen optimizations for this game only.", Warning: "May slow app switching or increase stutter. Exclusive fullscreen depends on game support.", Kind: "GameFS", Path: `Software\Microsoft\Windows NT\CurrentVersion\AppCompatFlags\Layers`, Name: game[2], Target: "1"})
	}
	return items
}
