package platform

import (
	"encoding/binary"
	"fmt"
)

func ParseSets(raw []byte) string {
	groups := map[uint16]bool{}
	cache := map[[2]int]bool{}
	cores := map[[2]int]bool{}
	classes := map[byte]bool{}
	total := 0
	for len(raw) >= 8 {
		size := int(binary.LittleEndian.Uint32(raw))
		if size < 8 || size > len(raw) {
			return "Invalid CPU set data"
		}
		if size >= 20 && binary.LittleEndian.Uint32(raw[4:]) == 0 {
			group := binary.LittleEndian.Uint16(raw[12:])
			groups[group] = true
			cores[[2]int{int(group), int(raw[15])}] = true
			cache[[2]int{int(group), int(raw[16])}] = true
			classes[raw[18]] = true
			total++
		}
		raw = raw[size:]
	}
	if total == 0 {
		return "No CPU sets reported"
	}
	return fmt.Sprintf("%d groups   •   %d cores / %d threads   •   %d efficiency classes   •   %d last-level cache domains", len(groups), len(cores), total, len(classes), len(cache))
}
