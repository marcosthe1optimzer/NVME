package platform

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"nvme/internal/engine"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const autorunKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const fullScreenFlag = "~ DISABLEDXMAXIMIZEDWINDOWEDMODE"

func startupIdentity(app, command string) (string, error) {
	// Parse an existing registration without evaluating it, fetching a path
	// from it or passing its content to a child process.
	tokens, e := windows.DecomposeCommandLine(command)
	if e != nil || len(tokens) == 0 || !filepath.IsAbs(tokens[0]) {
		return "", errors.New("unsupported startup registration")
	}
	exe := strings.ToLower(filepath.Base(tokens[0]))
	valid := map[string]string{"Steam": "steam.exe", "Spotify": "spotify.exe", "EpicGamesLauncher": "epicgameslauncher.exe", "Battle.net": "battle.net.exe", "Discord": "discord.exe",
		"RiotClient": "riotclientservices.exe", "GOG Galaxy": "galaxyclient.exe", "EADesktop": "eadesktop.exe", "Zoom": "zoom.exe"}
	match := exe == valid[app] && exe != ""
	if app == "Discord" && exe == "update.exe" && strings.EqualFold(filepath.Base(filepath.Dir(tokens[0])), "discord") {
		for j, token := range tokens {
			if strings.EqualFold(token, "--processStart") && j+1 < len(tokens) && strings.EqualFold(tokens[j+1], "Discord.exe") {
				match = true
			}
		}
	}
	if !match {
		return "", errors.New("unrecognized startup app")
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(command))), nil
}
func (Native) Resolve(i Item) (string, error) {
	if i.Kind == "Startup" {
		k, e := registry.OpenKey(registry.CURRENT_USER, autorunKey, registry.QUERY_VALUE)
		if e != nil {
			return "", errors.New("no startup entries detected")
		}
		defer k.Close()
		command, t, e := k.GetStringValue(i.Name)
		if e != nil || t != registry.SZ || len(command) > 32767 {
			return "", errors.New("no supported startup entry")
		}
		return startupIdentity(i.Name, command)
	}
	if !i.Game() {
		return "", errors.New("unknown application action")
	}
	return findGame(i)
}

// Only request read-only image paths for exact, allowlisted game names.
// Running from a custom library is enough for discovery during the scan.
func runningImages(name string, add func(string)) {
	h, e := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return
	}
	defer windows.CloseHandle(h)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for e = windows.Process32First(h, &entry); e == nil; e = windows.Process32Next(h, &entry) {
		if !strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), name) {
			continue
		}
		process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, entry.ProcessID)
		if err != nil {
			continue
		}
		var path [4097]uint16
		size := uint32(len(path))
		err = windows.QueryFullProcessImageName(process, 0, &path[0], &size)
		windows.CloseHandle(process)
		if err == nil && size > 0 && size < uint32(len(path)) {
			add(windows.UTF16ToString(path[:size]))
		}
	}
}
func localGame(path string) bool {
	if windows.GetDriveType(ptr(filepath.VolumeName(path)+`\`)) != windows.DRIVE_FIXED {
		return false
	}
	f, e := os.Lstat(path)
	if e != nil || !f.Mode().IsRegular() || f.Size() < 64 {
		return false
	}
	var binaryType uint32
	ok, _, _ := kernel.NewProc("GetBinaryTypeW").Call(uintptr(unsafe.Pointer(ptr(path))), uintptr(unsafe.Pointer(&binaryType)))
	return ok != 0 && (binaryType == 0 || binaryType == 6)
}
func findGame(i Item) (string, error) {
	var candidates []string
	add := func(path string) {
		if _, e := i.Bind(path); e != nil {
			return
		}
		for _, p := range candidates {
			if strings.EqualFold(p, path) {
				return
			}
		}
		if localGame(path) {
			candidates = append(candidates, path)
		}
	}
	runningImages(i.Name, add)
	// A single active executable disambiguates retained older game versions.
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	// Include custom install locations registered by Windows Graphics settings.
	k, e := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\DirectX\UserGpuPreferences`, registry.QUERY_VALUE)
	if e == nil {
		names, _ := k.ReadValueNames(-1)
		k.Close()
		for _, p := range names {
			if strings.EqualFold(filepath.Base(p), i.Name) {
				add(p)
			}
		}
	}
	switch i.Name {
	case "FortniteClient-Win64-Shipping.exe":
		if dir, e := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0); e == nil {
			add(filepath.Join(dir, `Epic Games\Fortnite\FortniteGame\Binaries\Win64`, i.Name))
		}
	case "VALORANT-Win64-Shipping.exe":
		if dir, e := windows.GetWindowsDirectory(); e == nil {
			add(filepath.VolumeName(dir) + `\Riot Games\VALORANT\live\ShooterGame\Binaries\Win64\` + i.Name)
		}
	case "cs2.exe":
		sub := `steamapps\common\Counter-Strike Global Offensive\game\bin\win64`
		if dir, e := windows.KnownFolderPath(windows.FOLDERID_ProgramFilesX86, 0); e == nil {
			add(filepath.Join(dir, "Steam", sub, i.Name))
		}
		if dir := ReadReg(registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"); dir != "" {
			add(filepath.Join(dir, sub, i.Name))
		}
	case "RobloxPlayerBeta.exe":
		if dir, e := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0); e == nil {
			paths, _ := filepath.Glob(filepath.Join(dir, `Roblox\Versions\version-*`, i.Name))
			for _, p := range paths {
				add(p)
			}
		}
	}
	if len(candidates) != 1 {
		return "", errors.New("no unique local game install detected")
	}
	return candidates[0], nil
}
func readApp(k registry.Key, i Item) (string, error) {
	if i.Kind == "Startup" {
		b, kind, e := k.GetBinaryValue(i.Name)
		if isAbsent(e) {
			return engine.Missing, nil
		}
		if e == nil && kind == registry.BINARY && len(b) == 12 {
			switch binary.LittleEndian.Uint32(b) {
			case 2:
				if binary.LittleEndian.Uint64(b[4:]) == 0 {
					return "1", nil
				}
			case 3:
				return "0", nil
			}
		}
		return "", errors.New("unknown startup state preserved")
	}
	raw, typ, e := k.GetStringValue(i.Name)
	if isAbsent(e) {
		return engine.Missing, nil
	}
	if e == nil && typ == registry.SZ && raw != "" {
		if i.Kind == "GameGPU" {
			v, _, err := dxEdit(raw, "GpuPreference", "")
			return v, err
		}
		if raw == fullScreenFlag {
			return "1", nil
		}
	}
	return "", errors.New("existing app overrides preserved")
}
func writeApp(k registry.Key, i Item, v string) error {
	if _, err := readApp(k, i); err != nil {
		return err
	}
	switch i.Kind {
	case "GameGPU":
		raw, typ, e := k.GetStringValue(i.Name)
		if !isAbsent(e) && (e != nil || typ != registry.SZ || raw == "") {
			return errors.New("unsupported graphics value")
		}
		_, next, e := dxEdit(raw, "GpuPreference", v)
		if e != nil {
			return e
		}
		if next == "" {
			return k.DeleteValue(i.Name)
		}
		return k.SetStringValue(i.Name, next)
	case "GameFS":
		if v == "1" {
			return k.SetStringValue(i.Name, fullScreenFlag)
		}
	case "Startup":
		b := make([]byte, 12)
		switch v {
		case "0":
			b[0] = 3
			binary.LittleEndian.PutUint64(b[4:], uint64(time.Now().UnixNano()/100)+116444736000000000)
			return k.SetBinaryValue(i.Name, b)
		case "1":
			b[0] = 2
			return k.SetBinaryValue(i.Name, b)
		}
	}
	if v == engine.Missing {
		return k.DeleteValue(i.Name)
	}
	return errors.New("invalid app preference")
}
