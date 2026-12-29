package platform

import (
	"encoding/binary"
	"fmt"
	"golang.org/x/sys/windows"
	"math"
	"net"
	"time"
	"unsafe"
)

// Eight ICMP echoes. This diagnostic does not change adapter state.
func Ping(target string) string {
	ip := net.ParseIP(target).To4()
	if ip == nil || ip.IsUnspecified() || ip.IsMulticast() || ip.Equal(net.IPv4bcast) {
		return "No usable IPv4 target"
	}
	dll := windows.NewLazySystemDLL("iphlpapi.dll")
	create := dll.NewProc("IcmpCreateFile")
	send := dll.NewProc("IcmpSendEcho")
	closeHandle := dll.NewProc("IcmpCloseHandle")
	if create.Find() != nil || send.Find() != nil || closeHandle.Find() != nil {
		return "ICMP unavailable"
	}
	h, _, _ := create.Call()
	if h == ^uintptr(0) {
		return "ICMP unavailable"
	}
	defer closeHandle.Call(h)
	var sum, jitter, last float64
	count := 0
	for n := 0; n < 8; n++ {
		var r [128]uint32
		msg := [4]byte{'N', 'V', 'M', 'E'}
		result, _, _ := send.Call(h, uintptr(binary.LittleEndian.Uint32(ip)), uintptr(unsafe.Pointer(&msg)), 4, 0, uintptr(unsafe.Pointer(&r[0])), 512, 900)
		if result > 0 && r[1] == 0 {
			ms := float64(r[2])
			sum += ms
			if count > 0 {
				jitter += math.Abs(ms - last)
			}
			last = ms
			count++
		}
		time.Sleep(150 * time.Millisecond)
	}
	if count == 0 {
		return "No ICMP replies • offline or filtered"
	}
	j := "n/a"
	if count > 1 {
		j = fmt.Sprintf("%.1f ms", jitter/float64(count-1))
	}
	return fmt.Sprintf("%.1f ms mean RTT    •    %s jitter    •    %d / 8 unanswered", sum/float64(count), j, 8-count)
}
