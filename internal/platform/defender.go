package platform

import (
	"encoding/json"
	"errors"
	"strings"
)

// Only add protections. No exclusions, disabling switches or policy overrides.
// The argument passed by the unelevated window is a verb, never a PS fragment.
type DefenderSetting struct {
	ID, Group, Title, Field, Info, Warning string
}

var protections = []DefenderSetting{
	{"realtime", "Protection", "Real-time monitoring", "DisableRealtimeMonitoring", "Checks files as they are accessed and programs as they run.", "Scanning can add CPU and disk activity."},
	{"behavior", "Protection", "Behavior monitoring", "DisableBehaviorMonitoring", "Detects suspicious activity by monitoring what running programs do.", "Monitoring can add processor work."},
	{"downloads", "Protection", "Download checks", "DisableIOAVProtection", "Checks files and attachments passed through Windows attachment scanning interfaces.", "Opening a downloaded file can take longer."},
	{"scripts", "Protection", "Script scanning", "DisableScriptScanning", "Inspects scripts in supported scripting hosts for malicious content.", "Some scripts may take longer to launch."},
	{"fresh", "Schedule", "Check updates before scans", "CheckForSignaturesBeforeRunningScan", "Checks for new security intelligence before a scheduled scan starts.", "Can use network data and delay the start of a scan."},
	{"network", "Network", "Network protection", "EnableNetworkProtection", "Blocks connections to destinations Microsoft identifies as malicious.", "May block legitimate sites. Requires cloud protection and real-time monitoring."},
	{"pua", "Protection", "Unwanted app blocking", "PUAProtection", "Blocks potentially unwanted applications, including bundled installers.", "May stop an installer you intended to run."},
	{"folders", "Protection", "Controlled folder access", "EnableControlledFolderAccess", "Restricts changes to protected folders by untrusted apps to reduce ransomware damage.", "Can block saves and app updates, including game saves. Requires real-time protection."},
	{"archives", "Scanning", "Archive scanning", "DisableArchiveScanning", "Inspects files inside supported archives during antivirus scans.", "Large archives can extend scans and increase CPU use."},
	{"usb", "Scanning", "Removable drive scanning", "DisableRemovableDriveScanning", "Includes connected removable drives in full scans.", "Scans may take longer while external drives are attached."},
	{"email", "Scanning", "Email file scanning", "DisableEmailScanning", "Inspects supported mail file formats during scans.", "Large mail stores can increase disk activity."},
	{"shares", "Network", "Network file scanning", "DisableScanningNetworkFiles", "Includes files accessed over network shares in Defender checks.", "Can slow file access on remote shares."},
	{"mapped", "Network", "Mapped drives in full scans", "DisableScanningMappedNetworkDrivesForFullScan", "Checks mapped network drives during full antivirus scans.", "Can substantially increase scan time and network traffic."},
	{"catchup-quick", "Schedule", "Missed quick scans", "DisableCatchupQuickScan", "Allows Defender to catch up on missed scheduled quick scans when the PC becomes available.", "May start CPU and disk work after sign-in."},
	{"catchup-full", "Schedule", "Missed full scans", "DisableCatchupFullScan", "Allows Defender to run missed scheduled full scans when the PC becomes available.", "Can cause sustained CPU and disk use after sign-in."},
}

func DefenderSettings() []DefenderSetting { return append([]DefenderSetting(nil), protections...) }

type DefenderSnapshot struct {
	Status map[string]any
	Prefs  map[string]any
}

func (d DefenderSnapshot) Text(key string) string {
	switch v := d.Status[key].(type) {
	case bool:
		if v {
			return "On"
		}
		return "Off"
	case string:
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return "Unknown"
}
func (d DefenderSnapshot) Active() bool {
	return d.Status["AMServiceEnabled"] == true && d.Status["AntivirusEnabled"] == true && d.Status["AMRunningMode"] == "Normal"
}
func (d DefenderSnapshot) Preference(p DefenderSetting) string {
	if p.Field == "CheckForSignaturesBeforeRunningScan" {
		if yes, ok := d.Prefs[p.Field].(bool); ok {
			if yes {
				return "On"
			}
			return "Off"
		}
		return "Unknown"
	}
	if strings.HasPrefix(p.Field, "Disable") {
		if disabled, ok := d.Prefs[p.Field].(bool); ok {
			if disabled {
				return "Off"
			}
			return "On"
		}
	} else if v, ok := d.Prefs[p.Field].(float64); ok {
		switch v {
		case 0:
			return "Off"
		case 1:
			return "On"
		case 2:
			return "Audit"
		case 6:
			if p.ID == "network" {
				return "Warn"
			}
		}
	}
	return "Unknown"
}
func (d DefenderSnapshot) Ready(p DefenderSetting) bool {
	if !d.Active() || d.Preference(p) != "Off" {
		return false
	}
	if p.ID == "folders" || p.ID == "network" {
		if d.Status["RealTimeProtectionEnabled"] != true {
			return false
		}
	}
	if p.ID == "network" {
		return d.Prefs["MAPSReporting"] == float64(1) || d.Prefs["MAPSReporting"] == float64(2)
	}
	return true
}

const psPrelude = `$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue';[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false);`

func defenderQuery() string {
	fields := []string{"MAPSReporting"}
	for _, o := range ScanOptions() {
		if o.ID != "fresh" {
			fields = append(fields, o.Field)
		}
	}
	for _, p := range protections {
		fields = append(fields, p.Field)
	}
	return psPrelude + `$s=$null;$p=$null;try{$s=Get-MpComputerStatus | Select-Object AMRunningMode,AMServiceEnabled,AntivirusEnabled,RealTimeProtectionEnabled,BehaviorMonitorEnabled,IoavProtectionEnabled,OnAccessProtectionEnabled,IsTamperProtected,NISEnabled,AntivirusSignatureVersion,DefenderSignaturesOutOfDate}catch{};try{$p=Get-MpPreference | Select-Object ` + strings.Join(fields, ",") + `}catch{};[pscustomobject]@{Status=$s;Prefs=$p}|ConvertTo-Json -Depth 4 -Compress`
}
func decodeDefender(b []byte) DefenderSnapshot {
	var d DefenderSnapshot
	if json.Unmarshal(b, &d) != nil {
		return DefenderSnapshot{}
	}
	return d
}

type maintenanceJob struct{ id, title, script, info string }

var jobs = []maintenanceJob{
	{"quick", "Quick scan", "Start-MpScan -ScanType QuickScan", "Checks common malware locations. Defender may use extra CPU and disk while scanning."},
	{"full", "Full scan", "Start-MpScan -ScanType FullScan", "Checks files across this PC. A full scan can take hours and use significant CPU and disk."},
	{"update", "Update signatures", "Update-MpSignature", "Requests current security intelligence from the configured Defender update source. May use network data."},
}

func defenseAction(arg string) (DefenderSetting, maintenanceJob, bool) {
	for _, p := range protections {
		if arg == "--protect-"+p.ID {
			return p, maintenanceJob{}, true
		}
	}
	for _, j := range jobs {
		if arg == "--defender-"+j.id {
			return DefenderSetting{}, j, true
		}
	}
	return DefenderSetting{}, maintenanceJob{}, false
}
func IsDefenseAction(arg string) bool {
	_, _, ok := defenseAction(arg)
	_, _, scan := scanOption(arg)
	return ok || scan
}

type psRunner func(string) (string, error)

func reviewDefense(arg string, confirm func(string) bool, run psRunner) (string, error) {
	if o, on, ok := scanOption(arg); ok {
		return reviewScan(o, on, confirm, run)
	}
	p, j, ok := defenseAction(arg)
	if !ok {
		return "", errors.New("Unknown security action.")
	}
	get := func() DefenderSnapshot {
		s, e := run(defenderQuery())
		if e != nil {
			return DefenderSnapshot{}
		}
		return decodeDefender([]byte(s))
	}
	d := get()
	if !d.Active() {
		return "", errors.New("Microsoft Defender did not report active antivirus mode. No change made.")
	}
	if j.id != "" {
		if !confirm(j.title + "?\n\n" + j.info + "\n\nThe review process waits for Defender. A successful command alone cannot verify a clean system.") {
			return "Canceled.", nil
		}
		if _, e := run(psPrelude + j.script); e != nil {
			return "", errors.New("Defender could not complete the request. Another task or organization policy may be blocking it.")
		}
		return j.title + " command returned successfully. This does not certify a clean system.", nil
	}
	if !d.Ready(p) {
		return "", errors.New("The current preference or prerequisite does not allow this change. No change made.")
	}
	if !confirm("Enable " + p.Title + " for all users?\n\n" + p.Info + "\n\n" + p.Warning + "\n\nThis persists after restart. NVME does not undo protections or override managed settings.") {
		return "Canceled.", nil
	}
	if !get().Ready(p) {
		return "", errors.New("Defender settings changed during review. No change made.")
	}
	target := "Enabled"
	if p.Field == "CheckForSignaturesBeforeRunningScan" {
		target = "$true"
	}
	if strings.HasPrefix(p.Field, "Disable") {
		target = "$false"
	}
	if _, e := run(psPrelude + "Set-MpPreference -" + p.Field + " " + target); e != nil {
		return "", errors.New("Defender rejected the request. Policy or tamper protection may prevent changes.")
	}
	after := get()
	if !after.Active() || after.Preference(p) != "On" {
		return "", errors.New("Defender did not confirm the requested preference. Check the refreshed status.")
	}
	return p.Title + " preference verified on. Live protection status may take time to update.", nil
}
