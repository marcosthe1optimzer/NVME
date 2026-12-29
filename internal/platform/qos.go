package platform

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"nvme/internal/engine"
	"strings"
)

type GameRule struct{ ID, Name, Exe string }

func GamesQoS() []GameRule {
	games := []GameRule{}
	for _, it := range engine.Catalog {
		if it.Kind == "GameGPU" {
			games = append(games, GameRule{strings.TrimPrefix(it.ID, "gpu-"), strings.TrimSuffix(it.Title, " GPU"), it.Name})
		}
	}
	return games
}
func gameAction(arg string) (GameRule, bool, bool) {
	for _, g := range GamesQoS() {
		if arg == "--qos-add-"+g.ID {
			return g, false, true
		}
		if arg == "--qos-remove-"+g.ID {
			return g, true, true
		}
	}
	return GameRule{}, false, false
}
func IsGameAction(arg string) bool { _, _, ok := gameAction(arg); return ok }

type qosPolicy struct{ Name, App, DSCP, Profile, Protocol string }
type GameQoSState struct{ Status, Action string }
type QoSView map[string]GameQoSState

const qosQuery = psPrelude + `$rows=@(Get-NetQosPolicy -PolicyStore ActiveStore | ForEach-Object {
 [pscustomobject]@{Name=[string]$_.Name;App=[string]$_.AppPathNameMatchCondition;DSCP=[string]$_.DSCPAction;Profile=[string]$_.NetworkProfile;Protocol=[string]$_.IPProtocolMatchCondition}
});ConvertTo-Json -InputObject $rows -Depth 3 -Compress`

func decodeQoS(out string) ([]qosPolicy, error) {
	var rows []qosPolicy
	if json.Unmarshal([]byte(out), &rows) != nil || rows == nil {
		return nil, errors.New("Windows did not return a policy list.")
	}
	for _, r := range rows {
		if r.Name == "" || r.DSCP == "" || r.Profile == "" || r.Protocol == "" {
			return nil, errors.New("Windows returned an incomplete policy.")
		}
	}
	return rows, nil
}
func qosPrefix(g GameRule) string { return "NVME-QoS-" + g.ID + "-" }
func validReceipt(g GameRule, v string) bool {
	suffix, ok := strings.CutPrefix(v, qosPrefix(g))
	_, e := hex.DecodeString(suffix)
	return ok && len(suffix) == 32 && e == nil
}
func policyState(g GameRule, saved string, rows []qosPolicy) GameQoSState {
	blocked := GameQoSState{Status: "Policy conflict"}
	if saved != "" && !validReceipt(g, saved) {
		return GameQoSState{Status: "Record conflict"}
	}
	owned, other := false, false
	for _, p := range rows {
		if saved != "" && strings.EqualFold(p.Name, saved) {
			if owned || !strings.EqualFold(p.App, g.Exe) || p.DSCP != "46" || p.Profile != "All" || p.Protocol != "Both" {
				return blocked
			}
			owned = true
		} else {
			parts := strings.Split(strings.ReplaceAll(p.App, "/", `\`), `\`)
			last := parts[len(parts)-1]
			if strings.EqualFold(last, g.Exe) || strings.ContainsAny(last, "*?") || strings.HasPrefix(strings.ToLower(p.Name), strings.ToLower(qosPrefix(g))) {
				other = true
			}
		}
	}
	if owned {
		return GameQoSState{"Tagged · DSCP 46", "remove"}
	}
	if other {
		return blocked
	}
	return GameQoSState{"No game rule", "add"}
}

type qosStorage interface {
	get(GameRule) (string, error)
	put(GameRule, string) error
}

func reviewGame(arg string, confirm func(string) bool, run psRunner, db qosStorage) (string, error) {
	g, remove, ok := gameAction(arg)
	if !ok {
		return "", errors.New("Unknown game.")
	}
	saved, e := db.get(g)
	if e != nil {
		return "", e
	}
	state := func(name string) GameQoSState {
		s, e := run(qosQuery)
		if e != nil {
			return GameQoSState{}
		}
		rows, e := decodeQoS(s)
		if e != nil {
			return GameQoSState{}
		}
		return policyState(g, name, rows)
	}
	current := state(saved)
	if current.Action == "" {
		return "", errors.New("Policy unavailable, changed or conflicting. No change made.")
	}
	if remove != (current.Action == "remove") {
		return "", errors.New("The current rules do not match the request. No change made.")
	}
	prompt := "Tag outbound TCP and UDP packets from " + g.Exe + " with DSCP 46 for all users and network profiles until restart?\n\nAny process with this file name matches. Routers may ignore or rewrite the tag. Priority can affect other traffic. No ping improvement is guaranteed."
	if remove {
		prompt = "Remove the temporary NVME DSCP 46 rule for " + g.Exe + " on this PC?"
	}
	if !confirm(prompt) {
		return "Canceled.", nil
	}
	if latest, e := db.get(g); e != nil || latest != saved || state(saved) != current {
		return "", errors.New("Network state changed during review. No change made.")
	}
	if remove {
		// Receipt must match the local random name format and the current rule.
		if !validReceipt(g, saved) {
			return "", errors.New("No valid policy record.")
		}
		if _, e := run(psPrelude + "Remove-NetQosPolicy -PolicyStore ActiveStore -Name '" + saved + "' -Confirm:$false"); e != nil {
			return "", errors.New("Windows rejected the removal.")
		}
		out, e := run(qosQuery)
		rows, parse := decodeQoS(out)
		if e != nil || parse != nil {
			return "", errors.New("Policy removal could not be confirmed. Refresh to check.")
		}
		for _, r := range rows {
			if strings.EqualFold(r.Name, saved) {
				return "", errors.New("The rule is still present.")
			}
		}
		if e := db.put(g, ""); e != nil {
			return "", errors.New("Rule removed, but the local receipt could not be cleared.")
		}
		return "Verified removal of the NVME game rule.", nil
	}
	var token [16]byte
	if _, e := rand.Read(token[:]); e != nil {
		return "", e
	}
	name := qosPrefix(g) + hex.EncodeToString(token[:])
	// Persist ownership before creation. Expired receipts are harmless after reboot.
	if e := db.put(g, name); e != nil {
		return "", e
	}
	_, e = run(psPrelude + "New-NetQosPolicy -PolicyStore ActiveStore -Name '" + name + "' -AppPathNameMatchCondition '" + g.Exe + "' -NetworkProfile All -IPProtocolMatchCondition Both -DSCPAction 46 | Out-Null")
	if e != nil || state(name).Action != "remove" {
		return "", errors.New("The temporary rule was not confirmed. Refresh to check. ActiveStore rules expire on restart.")
	}
	return "Verified the DSCP 46 rule for " + g.Name + ". It expires on restart. Network equipment decides how to handle tagged traffic.", nil
}
