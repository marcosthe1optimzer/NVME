package platform

import (
	"context"
	"errors"
	"golang.org/x/sys/windows/registry"
	"time"
)

const psFile = `WindowsPowerShell\v1.0\powershell.exe`

func snapshotQuery(ctx context.Context, script string) (string, error) {
	ctx, stop := context.WithTimeout(ctx, 18*time.Second)
	defer stop()
	b, e := command(ctx, psFile, "-NoProfile", "-NonInteractive", "-Command", script)
	return string(b), e
}
func psAdmin(script string) (string, error) {
	out, _, e := machineCmd(psFile, "-NoProfile", "-NonInteractive", "-Command", script)
	return out, e
}
func ReadDefender(ctx context.Context) DefenderSnapshot {
	b, e := snapshotQuery(ctx, defenderQuery())
	if e != nil {
		return DefenderSnapshot{}
	}
	return decodeDefender([]byte(b))
}

type qosRegistry struct{}

func (qosRegistry) get(g GameRule) (string, error) {
	k, e := registry.OpenKey(registry.LOCAL_MACHINE, journalPath, registry.QUERY_VALUE)
	if isAbsent(e) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	defer k.Close()
	v, t, e := k.GetStringValue("QoS-" + g.ID)
	if isAbsent(e) {
		return "", nil
	}
	if e != nil || t != registry.SZ || !validReceipt(g, v) {
		return "", errors.New("Cannot verify the NVME network policy record.")
	}
	return v, nil
}
func (db qosRegistry) put(g GameRule, v string) error {
	if !Elevated || !IsGameAction("--qos-add-"+g.ID) || v != "" && !validReceipt(g, v) {
		return errors.New("Invalid network receipt.")
	}
	k, _, e := registry.CreateKey(registry.LOCAL_MACHINE, journalPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if e != nil {
		return e
	}
	defer k.Close()
	if v == "" {
		e = k.DeleteValue("QoS-" + g.ID)
	} else {
		e = k.SetStringValue("QoS-"+g.ID, v)
	}
	if e != nil {
		return e
	}
	if saved, e := db.get(g); e != nil || saved != v {
		return errors.New("Could not verify policy receipt.")
	}
	return nil
}
func ReadQoS(ctx context.Context) QoSView {
	view := QoSView{}
	out, e := snapshotQuery(ctx, qosQuery)
	rows, bad := decodeQoS(out)
	for _, g := range GamesQoS() {
		saved, err := (qosRegistry{}).get(g)
		switch {
		case err != nil:
			view[g.ID] = GameQoSState{Status: "Record conflict"}
		case e != nil || bad != nil:
			action := "add"
			if saved != "" {
				action = "remove"
			}
			view[g.ID] = GameQoSState{"Unverified", action}
		default:
			view[g.ID] = policyState(g, saved, rows)
		}
	}
	return view
}
