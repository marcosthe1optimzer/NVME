package platform

import (
	"encoding/json"
	"errors"
	"strings"
)

type Driver struct{ Name, ID, Class, Provider, Version, Date, INF, Signature, Status, Code, Hardware, Present, Origin string }

// Match device instance IDs case-insensitively. Never guess from similar names
// or class codes. Preserve unpaired records even when a provider is offline.
func JoinDrivers(devices, packages []Driver) []Driver {
	out := append([]Driver{}, devices...)
	byID := map[string][]int{}
	for j, d := range devices {
		if d.ID != "" {
			id := strings.ToUpper(d.ID)
			byID[id] = append(byID[id], j)
		}
	}
	for _, p := range packages {
		id := strings.ToUpper(p.ID)
		indexes := byID[id]
		if id == "" || len(indexes) != 1 || out[indexes[0]].Version != "" {
			out = append(out, p)
			continue
		}
		d := &out[indexes[0]]
		d.Provider, d.Version, d.Date, d.INF, d.Signature, d.Origin = p.Provider, p.Version, p.Date, p.INF, p.Signature, p.Origin
		if d.Name == "" {
			d.Name = p.Name
		}
		if d.Class == "" {
			d.Class = p.Class
		}
	}
	return out
}

func DecodeProvider(data []byte, v any) error {
	if len(data) == 0 || len(data) > 24<<20 {
		return errors.New("unexpected provider output size")
	}
	return json.Unmarshal(data, v)
}
