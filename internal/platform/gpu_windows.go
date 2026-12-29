package platform

import (
	"math"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows reports GPU engine counters per process. Sum matching physical
// engines and show the busiest engine rather than adding percentages across GPUs.
var (
	pdh        = windows.NewLazySystemDLL("pdh.dll")
	openQuery  = pdh.NewProc("PdhOpenQueryW")
	addCounter = pdh.NewProc("PdhAddEnglishCounterW")
	collect    = pdh.NewProc("PdhCollectQueryData")
	values     = pdh.NewProc("PdhGetFormattedCounterArrayW")
	closeQuery = pdh.NewProc("PdhCloseQuery")
)

type GPU struct {
	query, counter uintptr
	attempted      bool
}

func (g *GPU) Close() {
	if g.query != 0 {
		closeQuery.Call(g.query)
		g.query = 0
	}
}
func (g *GPU) Read(m map[string]any) {
	if !g.attempted {
		g.attempted = true
		if pdh.Load() != nil || openQuery.Find() != nil || addCounter.Find() != nil || collect.Find() != nil || values.Find() != nil || closeQuery.Find() != nil {
			return
		}
		if r, _, _ := openQuery.Call(0, 0, uintptr(unsafe.Pointer(&g.query))); r != 0 {
			g.query = 0
			return
		}
		name := ptr(`\GPU Engine(*)\Utilization Percentage`)
		if r, _, _ := addCounter.Call(g.query, uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&g.counter))); r != 0 {
			g.Close()
			return
		}
	}
	if g.query == 0 {
		return
	}
	if r, _, _ := collect.Call(g.query); r != 0 {
		return
	}
	const formatDouble = 0x200
	var size, count uint32
	values.Call(g.counter, formatDouble, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	if size == 0 || size > 16<<20 {
		return
	}
	buf := make([]uint64, (size+7)/8)
	base := unsafe.Pointer(&buf[0])
	if r, _, _ := values.Call(g.counter, formatDouble, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(base)); r != 0 {
		return
	}
	type entry struct {
		Name        uintptr
		Status, Pad uint32
		Value       float64
	}
	limit := uintptr(len(buf)) * 8
	if uintptr(count)*unsafe.Sizeof(entry{}) > limit {
		return
	}
	engines := map[string]float64{}
	var peak float64
	for _, e := range unsafe.Slice((*entry)(base), int(count)) {
		off := e.Name - uintptr(base)
		if off >= limit || off%2 != 0 || e.Status > 1 || e.Value < 0 || math.IsNaN(e.Value) || math.IsInf(e.Value, 0) {
			continue
		}
		str := windows.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Add(base, off)), int((limit-off)/2)))
		_, id, ok := strings.Cut(str, "_luid_")
		if !ok {
			continue
		}
		engines[id] += e.Value
		peak = max(peak, engines[id])
	}
	if len(engines) > 0 {
		m["gpu"] = min(100.0, peak)
	}
}
func SampleGPU() (float64, bool) {
	var q GPU
	defer q.Close()
	m := map[string]any{}
	q.Read(m)
	if q.query == 0 {
		return 0, false
	}
	time.Sleep(850 * time.Millisecond)
	q.Read(m)
	v, ok := m["gpu"].(float64)
	return v, ok
}
