package timing

import (
	"errors"
	"golang.org/x/sys/windows"
	"unsafe"
)

var (
	winmm     = windows.NewLazySystemDLL("winmm.dll")
	kernel    = windows.NewLazySystemDLL("kernel32.dll")
	caps      = winmm.NewProc("timeGetDevCaps")
	begin     = winmm.NewProc("timeBeginPeriod")
	end       = winmm.NewProc("timeEndPeriod")
	query     = windows.NewLazySystemDLL("ntdll.dll").NewProc("NtQueryTimerResolution")
	sleep     = kernel.NewProc("Sleep")
	counter   = kernel.NewProc("QueryPerformanceCounter")
	frequency = kernel.NewProc("QueryPerformanceFrequency")
)

type WindowsClock struct {
	Min, Max  uint32
	frequency int64
}

func Open() (WindowsClock, error) {
	var c WindowsClock
	var periods [2]uint32
	for _, proc := range []*windows.LazyProc{caps, begin, end, counter, frequency, sleep} {
		if proc.Find() != nil {
			return c, errors.New("Windows timing provider unavailable")
		}
	}
	if r, _, _ := caps.Call(uintptr(unsafe.Pointer(&periods)), unsafe.Sizeof(periods)); r != 0 || periods[0] < 1 || periods[1] < periods[0] {
		return c, errors.New("Windows timer capabilities unavailable")
	}
	if r, _, _ := frequency.Call(uintptr(unsafe.Pointer(&c.frequency))); r == 0 || c.frequency < 1 {
		return c, errors.New("performance counter unavailable")
	}
	c.Min, c.Max = periods[0], periods[1]
	return c, nil
}

// This optional system snapshot never determines the result of a test.
func Snapshot() float64 {
	if query.Find() != nil {
		return 0
	}
	var coarse, fine, current uint32
	if r, _, _ := query.Call(uintptr(unsafe.Pointer(&coarse)), uintptr(unsafe.Pointer(&fine)), uintptr(unsafe.Pointer(&current))); r != 0 || current == 0 || current < fine || current > coarse {
		return 0
	}
	return float64(current) / 10000
}
func (c WindowsClock) Begin(p uint32) error {
	if p < c.Min || p > c.Max || p != 1 && p != 2 && p != 4 {
		return errors.New("unsupported period")
	}
	if code, _, _ := begin.Call(uintptr(p)); code != 0 {
		return errors.New("request declined")
	}
	return nil
}
func (c WindowsClock) End(p uint32) error {
	if code, _, _ := end.Call(uintptr(p)); code != 0 {
		return errors.New("Windows could not release the request")
	}
	return nil
}
func (c WindowsClock) Wait() float64 {
	var a, b int64
	if ok, _, _ := counter.Call(uintptr(unsafe.Pointer(&a))); ok == 0 {
		return -1
	}
	sleep.Call(1)
	if ok, _, _ := counter.Call(uintptr(unsafe.Pointer(&b))); ok == 0 {
		return -1
	}
	return float64(b-a) * 1000 / float64(c.frequency)
}
