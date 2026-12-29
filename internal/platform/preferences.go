package platform

import (
	"errors"
	"nvme/internal/engine"
	"strconv"
	"strings"
)

// Read and edit just one named field. Unknown fields belong to Windows or
// the driver. Preserve their bytes, order and separator conventions.
func dxEdit(raw, name, to string) (value, next string, err error) {
	if len(raw) > 65536 {
		return "", "", errors.New("oversized graphics settings")
	}
	parts := strings.Split(raw, ";")
	index := -1
	value = engine.Missing
	for j, token := range parts {
		key, v, ok := strings.Cut(token, "=")
		if !strings.EqualFold(strings.TrimSpace(key), name) {
			continue
		}
		if index >= 0 || !ok || (v != "0" && v != "1" && !(name == "GpuPreference" && v == "2")) {
			return "", "", errors.New("ambiguous graphics preference • preserved")
		}
		index = j
		value = v
	}
	if to == "" || to == value {
		return value, raw, nil
	}
	if to == engine.Missing {
		parts = append(parts[:index], parts[index+1:]...)
	} else if to != "0" && to != "1" && !(name == "GpuPreference" && to == "2") {
		return "", "", errors.New("invalid graphics target")
	} else if index >= 0 {
		parts[index] = strings.TrimSuffix(parts[index], value) + to
	} else {
		if raw != "" && !strings.HasSuffix(raw, ";") {
			return value, name + "=" + to + ";" + raw, nil
		}
		return value, raw + name + "=" + to + ";", nil
	}
	return value, strings.Join(parts, ";"), nil
}
func shortcutEdit(raw, to string) (value, next string, err error) {
	v, e := strconv.ParseUint(raw, 10, 32)
	if e != nil {
		return "", "", errors.New("no valid accessibility flags • preserved")
	}
	value = "0"
	if v&4 != 0 {
		value = "1"
	}
	switch to {
	case "":
		return value, raw, nil
	case "0":
		v &^= 4
	case "1":
		v |= 4
	default:
		return "", "", errors.New("invalid keyboard shortcut target")
	}
	return value, strconv.FormatUint(v, 10), nil
}
