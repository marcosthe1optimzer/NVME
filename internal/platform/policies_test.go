package platform

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func permit(string) bool  { return true }
func decline(string) bool { return false }

const activeData = `{"Status":{"AMRunningMode":"Normal","AMServiceEnabled":true,"AntivirusEnabled":true,"RealTimeProtectionEnabled":true},"Prefs":{"MAPSReporting":2,`

func TestDefenderPreferences(t *testing.T) {
	seen := map[string]bool{}
	items := DefenderSettings()
	if len(items) != 15 {
		t.Fatal(len(items))
	}
	for _, p := range items {
		t.Run(p.ID, func(t *testing.T) {
			if p.Info == "" || p.Warning == "" || seen[p.Field] || seen[p.ID] || !strings.Contains(defenderQuery(), p.Field) {
				t.Fatal(p)
			}
			seen[p.Field] = true
			seen[p.ID] = true
			before, after, want := "true", "false", "$false"
			switch p.Field {
			case "PUAProtection", "EnableControlledFolderAccess", "EnableNetworkProtection":
				before, after, want = "0", "1", "Enabled"
			case "CheckForSignaturesBeforeRunningScan":
				before, after, want = "false", "true", "$true"
			default:
				if !strings.HasPrefix(p.Field, "Disable") {
					t.Fatal(p.Field)
				}
			}
			arg := "--protect-" + p.ID
			value := before
			writes := 0
			blocked := false
			run := func(s string) (string, error) {
				if s == defenderQuery() {
					return activeData + fmt.Sprintf("%q:%s}}", p.Field, value), nil
				}
				if s != psPrelude+"Set-MpPreference -"+p.Field+" "+want {
					t.Fatal(s)
				}
				writes++
				if !blocked {
					value = after
				}
				return "", nil
			}
			if _, e := reviewDefense(arg, decline, run); e != nil || writes != 0 {
				t.Fatal("canceled write")
			}
			blocked = true
			if _, e := reviewDefense(arg, permit, run); e == nil || writes != 1 {
				t.Fatal("failed readback accepted")
			}
			blocked = false
			if _, e := reviewDefense(arg, permit, run); e != nil || writes != 2 {
				t.Fatal("failed activation", e)
			}
			if _, e := reviewDefense(arg, permit, run); e == nil || writes != 2 {
				t.Fatal("applied twice")
			}
			for _, v := range []string{"null", `"1"`, "2", "6", "-1", "10"} {
				value = v
				if _, e := reviewDefense(arg, permit, run); e == nil || writes != 2 {
					t.Fatal("unexpected mode", v)
				}
			}
		})
	}
}
func TestProtectionChecks(t *testing.T) {
	for _, s := range []string{"", "null", "{}", "{", activeData + `"DisableScriptScanning":true`, strings.Replace(activeData, "Normal", "Passive", 1) + `"DisableScriptScanning":true}}`} {
		d := decodeDefender([]byte(s))
		if d.Active() {
			t.Fatal("incorrectly active")
		}
	}
	d := decodeDefender([]byte(activeData + `"DisableRealtimeMonitoring":true}}`))
	if d.Preference(protections[0]) != "Off" || d.Text("RealTimeProtectionEnabled") != "On" || d.Text("IsTamperProtected") != "Unknown" {
		t.Fatal("mixed live and preference state")
	}
	for _, arg := range []string{"--protect-", "--protect-realtime -Force", "--qos-add-fortnite;", "--qos-remove-*", "--defender-quick x", "--protect-update", "--defender-disable"} {
		if IsGameAction(arg) || IsDefenseAction(arg) {
			t.Fatal(arg)
		}
	}
	for _, job := range jobs {
		calls := 0
		run := func(s string) (string, error) {
			if s == defenderQuery() {
				return activeData + `"PUAProtection":0}}`, nil
			}
			if s != psPrelude+job.script {
				t.Fatal(s)
			}
			calls++
			return "", errors.New("denied")
		}
		if _, e := reviewDefense("--defender-"+job.id, decline, run); e != nil || calls != 0 {
			t.Fatal(job.id)
		}
		if _, e := reviewDefense("--defender-"+job.id, permit, run); e == nil || calls != 1 {
			t.Fatal(job.id)
		}
	}
}

type mockRules struct {
	saved                  string
	rows                   []qosPolicy
	fail, ignore, denySave bool
	writes                 int
}

func (m *mockRules) get(GameRule) (string, error) { return m.saved, nil }
func (m *mockRules) put(_ GameRule, s string) error {
	if m.denySave {
		return errors.New("blocked")
	}
	m.saved = s
	return nil
}
func TestGameQoS(t *testing.T) {
	if len(GamesQoS()) != 4 {
		t.Fatal(GamesQoS())
	}
	for _, g := range GamesQoS() {
		t.Run(g.ID, func(t *testing.T) {
			if g.Name == "" || strings.ContainsAny(g.Exe+g.ID, "'`;*? ") || !strings.HasSuffix(g.Exe, ".exe") {
				t.Fatal(g)
			}
			m := &mockRules{rows: []qosPolicy{}}
			run := func(script string) (string, error) {
				if script == qosQuery {
					if m.fail {
						return "", errors.New("missing provider")
					}
					b, _ := json.Marshal(m.rows)
					return string(b), nil
				}
				if !validReceipt(g, m.saved) {
					t.Fatal(m.saved)
				}
				m.writes++
				switch script {
				case psPrelude + "New-NetQosPolicy -PolicyStore ActiveStore -Name '" + m.saved + "' -AppPathNameMatchCondition '" + g.Exe + "' -NetworkProfile All -IPProtocolMatchCondition Both -DSCPAction 46 | Out-Null":
					if !m.ignore {
						m.rows = append(m.rows, qosPolicy{m.saved, g.Exe, "46", "All", "Both"})
					}
				case psPrelude + "Remove-NetQosPolicy -PolicyStore ActiveStore -Name '" + m.saved + "' -Confirm:$false":
					if !m.ignore {
						m.rows = m.rows[:0]
					}
				default:
					t.Fatal(script)
				}
				return "", nil
			}
			try := func(verb string, accept func(string) bool, ok bool, writes int) {
				t.Helper()
				_, e := reviewGame("--qos-"+verb+"-"+g.ID, accept, run, m)
				if (e == nil) != ok || m.writes != writes {
					t.Fatal(e, m.writes, m.rows)
				}
			}
			m.fail = true
			try("add", permit, false, 0)
			m.fail = false
			m.denySave = true
			try("add", permit, false, 0)
			m.denySave = false
			m.rows = []qosPolicy{{"Elsewhere", `C:\Games\` + g.Exe, "12", "All", "Both"}}
			try("add", permit, false, 0)
			m.rows = m.rows[:0]
			try("add", decline, true, 0)
			m.ignore = true
			try("add", permit, false, 1)
			m.ignore = false
			try("add", permit, true, 2)
			try("add", permit, false, 2)
			try("remove", decline, true, 2)
			m.rows[0].DSCP = "22"
			try("remove", permit, false, 2)
			m.rows[0].DSCP = "46"
			m.rows[0].App = "other.exe"
			try("remove", permit, false, 2)
			m.rows[0].App = g.Exe
			m.ignore = true
			try("remove", permit, false, 3)
			m.ignore = false
			try("remove", permit, true, 4)
			if m.saved != "" || len(m.rows) > 0 {
				t.Fatal("stale policy after removal")
			}
			m.saved = qosPrefix(g) + strings.Repeat("3", 32)
			try("add", permit, true, 5)
			m.saved = "bad';echo"
			try("remove", permit, false, 5)
		})
	}
	for _, s := range []string{"", "null", "[{}]", "{\"Name\":\"X\"}"} {
		if _, e := decodeQoS(s); e == nil {
			t.Fatal(s)
		}
	}
}

// Optional portable integration check. The child only runs read-only query
// expressions, with the three Windows providers replaced by local functions.
func TestReadOnlyPowerShellFixtures(t *testing.T) {
	path := os.Getenv("NVME_PS_FIXTURE")
	if path == "" {
		t.Skip("requires portable pwsh")
	}
	run := func(script string) string {
		cmd := exec.Command(path, "-NoProfile", "-NonInteractive", "-Command", script)
		out, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal(e, string(out))
		}
		return string(out)
	}
	d := decodeDefender([]byte(run(`function Get-MpComputerStatus {[pscustomobject]@{AMRunningMode='Normal';AntivirusEnabled=$true;AMServiceEnabled=$true;RealTimeProtectionEnabled=$false}};function Get-MpPreference {[pscustomobject]@{DisableRealtimeMonitoring=$true;PUAProtection=2}};` + defenderQuery())))
	if !d.Active() || d.Text("RealTimeProtectionEnabled") != "Off" || d.Preference(protections[0]) != "Off" {
		t.Fatal(d)
	}
	rows, e := decodeQoS(run(`function Get-NetQosPolicy {param($PolicyStore) if($PolicyStore -ne 'ActiveStore'){throw 'unexpected store'};[pscustomobject]@{Name='a';AppPathNameMatchCondition='cs2.exe';DSCPAction=46;NetworkProfile='All';IPProtocolMatchCondition='Both'}};` + qosQuery))
	if e != nil || len(rows) != 1 || rows[0].App != "cs2.exe" || rows[0].DSCP != "46" {
		t.Fatal(e, rows)
	}
	rows, e = decodeQoS(run(`function Get-NetQosPolicy {param($PolicyStore)};` + qosQuery))
	if e != nil || len(rows) > 0 {
		t.Fatal(e, rows)
	}
}

func TestAdminReviewRechecks(t *testing.T) {
	// The confirmed UI state may be stale by the time the user answers.
	reads := 0
	dRun := func(s string) (string, error) {
		if s != defenderQuery() {
			t.Fatal("wrote after policy change")
		}
		reads++
		payload := activeData + `"DisableScriptScanning":true}}`
		if reads > 1 {
			payload = strings.Replace(payload, "Normal", "Passive", 1)
		}
		return payload, nil
	}
	if _, err := reviewDefense("--protect-scripts", permit, dRun); err == nil || reads != 2 {
		t.Fatalf("guard failed after %d reads", reads)
	}
	for _, p := range DefenderSettings() {
		if p.ID != "folders" && p.ID != "network" {
			continue
		}
		d := decodeDefender([]byte(activeData + fmt.Sprintf("%q:0}}", p.Field)))
		if !d.Ready(p) {
			t.Fatal("eligible request blocked", p.ID)
		}
		d.Status["RealTimeProtectionEnabled"] = false
		if d.Ready(p) {
			t.Fatal("missing real-time guard", p.ID)
		}
		d.Status["RealTimeProtectionEnabled"] = true
		delete(d.Prefs, "MAPSReporting")
		if d.Ready(p) != (p.ID == "folders") {
			t.Fatal("cloud guard", p.ID)
		}
	}
	g := GamesQoS()[0]
	reads = 0
	qRun := func(s string) (string, error) {
		if s != qosQuery {
			t.Fatal("wrote after policy conflict")
		}
		reads++
		if reads == 1 {
			return "[]", nil
		}
		return fmt.Sprintf(`[{"Name":"Elsewhere","App":%q,"DSCP":"10","Profile":"All","Protocol":"Both"}]`, g.Exe), nil
	}
	m := &mockRules{}
	if _, err := reviewGame("--qos-add-"+g.ID, permit, qRun, m); err == nil || reads != 2 || m.saved != "" {
		t.Fatal("failed race guard", reads, err)
	}
}

func TestQoSOwnership(t *testing.T) {
	for _, g := range GamesQoS() {
		id := qosPrefix(g) + strings.Repeat("ab", 16)
		row := qosPolicy{id, g.Exe, "46", "All", "Both"}
		if policyState(g, "", []qosPolicy{row}).Action != "" {
			t.Fatal("accepted without receipt")
		}
		if policyState(g, id, []qosPolicy{row, row}).Action != "" {
			t.Fatal("ambiguous policy")
		}
		row.Protocol = "UDP"
		if policyState(g, id, []qosPolicy{row}).Action != "" {
			t.Fatal("changed protocol")
		}
		row.Protocol = "Both"
		row.Profile = "Domain"
		if policyState(g, id, []qosPolicy{row}).Action != "" {
			t.Fatal("changed profile")
		}
	}
}

func TestVerifiedScanOptions(t *testing.T) {
	for _, bad := range []string{"--scan-scripts-off", "--scan-realtime-off", "--scan-priority-off -Force", "--protect-scripts-off", "--scan-priority-x"} {
		if IsDefenseAction(bad) {
			t.Fatal(bad)
		}
	}
	for _, o := range ScanOptions() {
		if !strings.Contains(defenderQuery(), o.Field) || o.Info == "" || o.Risk == "" {
			t.Fatal(o)
		}
		for _, on := range []bool{false, true} {
			arg := "--scan-" + o.ID + "-off"
			if on {
				arg = "--scan-" + o.ID + "-on"
			}
			if !IsDefenseAction(arg) {
				t.Fatal(arg)
			}
			for _, scenario := range []string{"ok", "cancel", "passive", "changed", "blocked", "unknown", "refused"} {
				reads, writes := 0, 0
				value := !on
				run := func(s string) (string, error) {
					if s == defenderQuery() {
						reads++
						if scenario == "changed" && reads == 2 {
							value = on
						}
						if scenario == "passive" {
							return strings.Replace(activeData, "Normal", "Passive", 1) + fmt.Sprintf("%q:%t}}", o.Field, value), nil
						}
						if scenario == "unknown" {
							return activeData + fmt.Sprintf("%q:null}}", o.Field), nil
						}
						return activeData + fmt.Sprintf("%q:%t}}", o.Field, value), nil
					}
					if s != psPrelude+fmt.Sprintf("Set-MpPreference -%s $%t", o.Field, on) {
						t.Fatal(s)
					}
					writes++
					if scenario == "refused" {
						return "", errors.New("blocked")
					}
					if scenario != "blocked" {
						value = on
					}
					return "", nil
				}
				_, err := reviewDefense(arg, func(string) bool { return scenario != "cancel" }, run)
				wantWrites := 0
				if scenario == "ok" || scenario == "blocked" || scenario == "refused" {
					wantWrites = 1
				}
				if writes != wantWrites || (err == nil) != (scenario == "ok" || scenario == "cancel") {
					t.Fatal(arg, scenario, writes, err)
				}
			}
		}
	}
}
