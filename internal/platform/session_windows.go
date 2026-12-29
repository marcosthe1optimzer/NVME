package platform

import (
	"golang.org/x/sys/windows"
	"strconv"
	"unsafe"
)

// The live desktop can have a different value from the saved user profile.
// Never substitute an SPI result for the original registry data used by Undo.
func liveDesktop() map[string]string {
	dll := windows.NewLazySystemDLL("user32.dll")
	spi := dll.NewProc("SystemParametersInfoW")
	out := map[string]string{}
	for _, f := range []struct {
		id        string
		action    uintptr
		low, high uint32
	}{
		{"hover", 0x0066, 0, 60000}, {"menus", 0x006a, 0, 60000},
		{"delay", 0x0016, 0, 3}, {"rate", 0x000a, 0, 31}, {"pointer", 0x0070, 1, 20},
		{"snap", 0x005f, 0, 1}, {"drag", 0x0026, 0, 1}, {"trails", 0x005e, 0, 65535},
		{"wheel", 0x0068, 0, 0xffffffff}, {"wheel-side", 0x006c, 0, 0xffffffff},
		{"caret-wide", 0x2006, 1, 100}, {"mousescroll", 0x201c, 0, 2},
	} {
		var v uint32
		if ok, _, _ := spi.Call(f.action, 0, uintptr(unsafe.Pointer(&v)), 0); ok == 0 || v < f.low || v > f.high {
			continue
		}
		out[f.id] = strconv.FormatInt(int64(int32(v)), 10)
	}
	if v, ok := out["menus"]; ok {
		out["instant"] = v
	}
	if v, _, _ := dll.NewProc("GetDoubleClickTime").Call(); v > 0 && v <= 5000 {
		out["double"] = strconv.Itoa(int(v))
	}
	return out
}
