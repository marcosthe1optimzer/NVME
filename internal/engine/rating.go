package engine

import "strconv"

// Each row represents one unique AC policy GUID. The read key and the
// action for a particular target can differ where there are two choices.
type ACPolicy struct {
	ID, Action, Label, Target string
	Weight, Max               uint32
}

func ReferencePolicies() []ACPolicy {
	return []ACPolicy{
		{"max", "max", "CPU maximum (%)", "100", 16, 100},
		{"epp", "epp", "Energy preference", "0", 14, 100},
		{"boost", "aggressive", "CPU boost mode", "2", 14, 6},
		{"rocket", "rocket", "CPU ramp-up policy", "2", 12, 3},
		{"min", "min", "CPU minimum (%)", "100", 10, 100},
		{"park", "park-auto", "Unparked minimum (%)", "0", 8, 100},
		{"pcie", "pcie", "PCIe link savings", "0", 6, 2},
		{"disk", "disk", "Disk idle (s)", "0", 3, ^uint32(0)},
		{"sata", "sata", "SATA link policy", "0", 4, 4},
		{"usb", "usb", "USB selective suspend", "0", 5, 1},
		{"wifi", "wifi", "Wi-Fi power saving", "0", 4, 3},
		{"sleep", "sleep", "Idle sleep (s)", "0", 2, ^uint32(0)},
		{"screenoff", "screenoff", "Display timeout (s)", "0", 2, ^uint32(0)},
	}
}
func MaxPlanActions() []string {
	ids := []string{"create"}
	for _, row := range ReferencePolicies() {
		ids = append(ids, row.Action)
	}
	return ids
}

type PlanRating struct {
	Points  *int
	Matches int
	Unknown []string
}

func (p ACPolicy) Valid(v string) bool {
	n, e := strconv.ParseUint(v, 10, 32)
	return e == nil && n <= uint64(p.Max) && strconv.FormatUint(n, 10) == v
}

// RatePlan describes an exact configuration match. It has no plan-name
// input and makes no inference from missing values or performance data.
func RatePlan(values map[string]string) PlanRating {
	var result PlanRating
	score := 0
	for _, p := range ReferencePolicies() {
		v := values[p.ID]
		if !p.Valid(v) {
			result.Unknown = append(result.Unknown, p.Label)
			continue
		}
		if v == p.Target {
			score += int(p.Weight)
			result.Matches++
		}
	}
	if len(result.Unknown) == 0 {
		result.Points = &score
	}
	return result
}
