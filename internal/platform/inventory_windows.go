package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type Output func(string, []string)

func simple(out Output, key string, values ...string) {
	var a []string
	for _, s := range values {
		if strings.TrimSpace(s) != "" {
			a = append(a, strings.TrimSpace(s))
		}
	}
	if len(a) > 0 {
		out(key, a)
	}
}
func Basic(out Output) {
	lm := registry.LOCAL_MACHINE
	bios := `HARDWARE\DESCRIPTION\System\BIOS`
	simple(out, "Processor", ReadReg(lm, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "ProcessorNameString"))
	simple(out, "Board", ReadReg(lm, bios, "BaseBoardManufacturer")+" "+ReadReg(lm, bios, "BaseBoardProduct")+"   •   BIOS "+ReadReg(lm, bios, "BIOSVersion"))
	os := "Windows 10"
	if Build >= 22000 {
		os = "Windows 11"
	}
	simple(out, "Windows", fmt.Sprintf("%s %s   •   build %d   •   x64   •   %d logical CPUs", os, ReadReg(lm, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "EditionID"), Build, runtime.NumCPU()))
	var m struct {
		Size, Load                                               uint32
		Total, Free, Limit, Available, Virtual, Unused, Extended uint64
	}
	m.Size = uint32(unsafe.Sizeof(m))
	if r, _, _ := kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m))); r != 0 {
		simple(out, "Memory", fmt.Sprintf("%.1f GiB   •   %d%% used", float64(m.Total)/(1<<30), m.Load), fmt.Sprintf("%.1f GiB available   •   %.1f GiB commit headroom", float64(m.Free)/(1<<30), float64(m.Available)/(1<<30)))
	}
	status := "No marker found"
	for _, path := range []string{`SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending`, `SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired`} {
		k, e := registry.OpenKey(lm, path, registry.READ)
		if e == nil {
			k.Close()
			status = "Restart required"
			break
		} else if !errors.Is(e, registry.ErrNotExist) {
			status = "Unknown"
		}
	}
	simple(out, "Restart", status)
	var path = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Multimedia\SystemProfile`
	for _, name := range []string{"SystemResponsiveness", "NetworkThrottlingIndex"} {
		if v := ReadReg(lm, path, name); v != "" {
			simple(out, name, v)
		}
	}
	var labels []string
	for _, name := range []string{"Priority", "GPU Priority", "Scheduling Category"} {
		if v := ReadReg(lm, path+`\Tasks\Games`, name); v != "" {
			labels = append(labels, name+"   •   "+v)
		}
	}
	out("MMCSS", labels)
	type display struct {
		Size    uint32
		Name    [32]uint16
		Desc    [128]uint16
		Flags   uint32
		ID, Key [128]uint16
	}
	u := windows.NewLazySystemDLL("user32.dll")
	enum := u.NewProc("EnumDisplayDevicesW")
	mode := u.NewProc("EnumDisplaySettingsW")
	var adapters, displays []string
	rates := displayRates()
	for j := 0; j < 64; j++ {
		d := display{}
		d.Size = uint32(unsafe.Sizeof(d))
		if r, _, _ := enum.Call(0, uintptr(j), uintptr(unsafe.Pointer(&d)), 0); r == 0 {
			break
		}
		name := windows.UTF16ToString(d.Desc[:])
		if d.Flags&1 != 0 && d.Flags&8 == 0 {
			adapters = append(adapters, name)
			var dm [220]byte
			dm[68] = 220
			if r, _, _ := mode.Call(uintptr(unsafe.Pointer(&d.Name[0])), 0xffffffff, uintptr(unsafe.Pointer(&dm))); r != 0 {
				v := (*[55]uint32)(unsafe.Pointer(&dm))
				rate := "refresh unknown"
				if v[46] > 1 {
					rate = fmt.Sprintf("%d Hz (mode)", v[46])
				}
				device := windows.UTF16ToString(d.Name[:])
				if exact := rates[device]; exact != "" {
					rate = exact
				}
				displays = append(displays, fmt.Sprintf("Display %s   •   %d × %d   •   %s   •   %s", strings.TrimPrefix(device, `\\.\DISPLAY`), v[43], v[44], rate, name))
			}
		}
	}
	simple(out, "Graphics", UniqueNames(adapters)...)
	simple(out, "Displays", displays...)
	if links, e := net.Interfaces(); e == nil {
		var lines []string
		for _, nic := range links {
			if nic.Flags&net.FlagLoopback == 0 {
				state := "Down"
				if nic.Flags&net.FlagUp != 0 {
					state = "Up"
				}
				lines = append(lines, nic.Name+"   •   "+state)
			}
		}
		simple(out, "Interfaces", lines...)
	}
}

type query struct{ Key, Command string }

// These read-only scripts are constants. No device names, paths or profile data
// are interpolated. Providers run independently and can time out separately.
var queries = []query{
	{"Drivers", `Get-CimInstance Win32_PnPEntity | ForEach-Object {
   [pscustomobject]@{Name=[string]$_.Name;ID=[string]$_.DeviceID;Class=[string]$_.PNPClass;Status=[string]$_.Status;Code=[string]$_.ConfigManagerErrorCode;Hardware=($_.HardwareID -join ', ');Present=[string]$_.Present}
 }`},
	{"Driver packages", `Get-CimInstance Win32_PnPSignedDriver | ForEach-Object {
   $origin='Unknown'
   if ($_.InfName -match '^oem[0-9]+[.]inf$') {$origin='OEM package'}
   $date='';if ($_.DriverDate) {$date=$_.DriverDate.ToString('yyyy-MM-dd')}
   [pscustomobject]@{Name=[string]$_.DeviceName;ID=[string]$_.DeviceID;Class=[string]$_.DeviceClass;Provider=[string]$_.DriverProviderName;Version=[string]$_.DriverVersion;Date=$date;INF=[string]$_.InfName;Signature=[string]$_.IsSigned;Origin=$origin}
 }`},
	{"Security", `Get-MpComputerStatus | ForEach-Object {"Defender antivirus   •   $($_.AntivirusEnabled)   •   Real-time protection   •   $($_.RealTimeProtectionEnabled)"}`},
	{"Hyper-V feature", `$f=Get-CimInstance Win32_OptionalFeature -Filter "Name='Microsoft-Hyper-V-Hypervisor'" -ErrorAction Stop; if ($null -eq $f) {"Not installed"} else {switch ([int]$f.InstallState){1 {"On"} 2 {"Off"} 3 {"Not installed"} default {"Unknown"}}}`},
	{"Hypervisor runtime", `$v=(Get-CimInstance Win32_ComputerSystem).HypervisorPresent; if($null -eq $v){"Unknown"}elseif($v){"Present"}else{"Not detected"}`},
	{"Firewall", `
 $pol=@();$fw=$null;$mask=$null;$svc=''
 try {$pol=@(Get-NetFirewallProfile -PolicyStore ActiveStore)} catch {}
 try {$svc=[string](Get-Service MpsSvc).Status} catch {}
 try {$fw=New-Object -ComObject HNetCfg.FwPolicy2; $mask=[int]$fw.CurrentProfileTypes} catch {}
 foreach($n in 'Domain','Private','Public') {
  $bit=@{Domain=1;Private=2;Public=4}[$n]
  $policy=''; $runtime=''; $active=''
  foreach($item in $pol){if ($item.Name -eq $n){$policy=[string]$item.Enabled}}
  if ($null -ne $mask) {$active=[string](($mask -band $bit) -ne 0)}
  if ($null -ne $fw) {
   try {$runtime=[string]$fw.FirewallEnabled($bit)} catch {try {$runtime=[string]$fw.get_FirewallEnabled($bit)} catch {}}
  }
  [pscustomobject]@{Name=$n;Policy=$policy;Runtime=$runtime;Active=$active;Service=$svc}
 }`},
	{"CPU topology", `Get-CimInstance Win32_Processor | ForEach-Object {"$($_.NumberOfCores) physical cores   •   $($_.NumberOfLogicalProcessors) threads   •   $($_.L3CacheSize) KiB L3"}`},
	{"Memory modules", `$i=0; Get-CimInstance Win32_PhysicalMemory | ForEach-Object {
 $i++; $rate='speed unknown';if ($_.ConfiguredClockSpeed -gt 0){$rate="$($_.ConfiguredClockSpeed) configured"}
 "Module $i   •   $($_.BankLabel) $($_.DeviceLocator)   •   $($_.Capacity/1GB) GiB   •   $rate"
 }`},
	{"Video drivers", `Get-CimInstance Win32_VideoController | ForEach-Object {"$($_.Name)   •   $($_.DriverVersion)   •   $($_.Status)"}`},
	{"GPU memory", `Get-CimInstance Win32_PerfFormattedData_GPUPerformanceCounters_GPUAdapterMemory | ForEach-Object {"$($_.Name)   •   $([math]::Round($_.DedicatedUsage/1MB)) MiB dedicated   •   $([math]::Round($_.SharedUsage/1MB)) MiB shared"}`},
	{"Drives", `Get-PhysicalDisk | ForEach-Object {"$($_.FriendlyName)   •   $($_.BusType)   •   $($_.MediaType)   •   $($_.HealthStatus)"}`},
	{"Free space", `Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3' | ForEach-Object {"$($_.DeviceID)   •   $([math]::Round($_.FreeSpace/1GB,1)) GiB free of $([math]::Round($_.Size/1GB,1)) GiB"}`},
	{"Activity", `Get-CimInstance Win32_PerfFormattedData_PerfProc_Process | Where-Object {$_.IDProcess -gt 0} | Sort-Object PercentProcessorTime -Descending | Select-Object -First 12 | ForEach-Object {"$($_.Name)   •   $($_.PercentProcessorTime)% core time   •   $([math]::Round($_.WorkingSet/1MB)) MiB   •   $($_.IODataBytesPersec) I/O B/s"}`},
	{"Paging", `Get-CimInstance Win32_PerfFormattedData_PerfOS_Memory | ForEach-Object {"$($_.PageReadsPersec) page reads/s   •   $($_.AvailableMBytes) MiB available"}`},
	{"Startup", `Get-CimInstance Win32_StartupCommand | ForEach-Object {[string]$_.Name}`},
	{"Services", `Get-Service -Name Audiosrv,SysMain,WlanSvc,wuauserv,BITS,Spooler,WinDefend,MpsSvc,EventLog,DiagTrack,DPS,PcaSvc,XblAuthManager -ErrorAction SilentlyContinue | ForEach-Object {"$($_.DisplayName)   •   $($_.Status)   •   $($_.StartType)"}`},
	{"Recent events", `Get-WinEvent -FilterHashtable @{LogName='System';Level=1,2,3;StartTime=(Get-Date).AddDays(-7)} -MaxEvents 200 | Where-Object {$_.ProviderName -match 'WHEA|Display|Disk|Kernel-Power|nvlddmkm|amdwddmg|storport'} | Select-Object -First 15 | ForEach-Object {"$($_.TimeCreated)   •   $($_.ProviderName)   •   event $($_.Id)"}`},
	{"Network links", `Get-NetAdapter | Where-Object {$_.Status -ne "Not Present" -and $_.InterfaceOperationalStatus -ne 6} | Sort-Object ifIndex -Unique | ForEach-Object {"$($_.Name)   •   $($_.InterfaceDescription)   •   $($_.Status)   •   $($_.LinkSpeed)   •   driver $($_.DriverVersion)"}`},
	{"Gateway", `Get-NetRoute -AddressFamily IPv4 -DestinationPrefix '0.0.0.0/0' | Sort-Object {$_.RouteMetric + $_.InterfaceMetric} | ForEach-Object {[string]$_.NextHop}`},
	{"DNS", `Get-DnsClientServerAddress | Where-Object {$_.ServerAddresses.Count -gt 0} | ForEach-Object {"$($_.InterfaceAlias)   •   $($_.ServerAddresses -join ', ')"}`},
	{"QoS", `Get-NetQosPolicy -PolicyStore ActiveStore | ForEach-Object {"$($_.Name)   •   $($_.AppPathNameMatchCondition)   •   DSCP $($_.DSCPAction)"}`},
	{"Adapter properties", `Get-NetAdapter | Where-Object {$_.Status -ne "Not Present" -and $_.InterfaceOperationalStatus -ne 6} | Sort-Object ifIndex -Unique | ForEach-Object {Get-NetAdapterAdvancedProperty -Name ([System.Management.Automation.WildcardPattern]::Escape($_.Name)) -ErrorAction SilentlyContinue} | ForEach-Object {"$($_.Name)   •   $($_.DisplayName)   •   $($_.DisplayValue)"}`},
	{"Wi-Fi link", `netsh.exe wlan show interfaces | Where-Object { $_ -match ':' -and $_ -notmatch '(?i)ssid|guid|([0-9a-f]{2}:){4}' } | ForEach-Object {$_.Trim()}`},
	{"Audio & USB", `Get-CimInstance Win32_PnPEntity | Where-Object {$_.PNPClass -in 'AudioEndpoint','USB','Mouse','Keyboard'} | ForEach-Object {"$($_.Name)   •   $($_.Status)"}`},
}

func Inventory(ctx context.Context, out Output, drivers func([]Driver)) {
	Basic(out)
	var devices, packages []Driver
	q := make(chan query, len(queries))
	for _, x := range queries {
		q <- x
	}
	close(q)
	done := make(chan bool, 3)
	for range 3 {
		go func() {
			defer func() { done <- true }()
			for job := range q {
				if ctx.Err() != nil {
					return
				}
				t, c := context.WithTimeout(ctx, 18*time.Second)
				cmd := `[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false); $ErrorActionPreference='Stop'; $ProgressPreference='SilentlyContinue'; $r=@(& { ` + job.Command + ` }); ConvertTo-Json -Compress -Depth 4 -InputObject $r`
				r, e := command(t, `WindowsPowerShell\v1.0\powershell.exe`, "-NoProfile", "-NonInteractive", "-Command", cmd)
				c()
				var lines []string
				if e == nil {
					if job.Key == "Firewall" {
						var ps []FirewallProfile
						e = DecodeProvider(r, &ps)
						for _, f := range ps {
							lines = append(lines, FirewallLine(f))
						}
					} else if job.Key == "Drivers" || job.Key == "Driver packages" {
						var ds []Driver
						e = DecodeProvider(r, &ds)
						if e == nil {
							if job.Key == "Drivers" {
								devices = ds
							} else {
								packages = ds
							}
							lines = []string{fmt.Sprintf("%d device records", len(ds))}
						}
					} else {
						e = DecodeProvider(r, &lines)
					}
				}
				if e != nil {
					lines = []string{"Unavailable • provider missing or access restricted"}
					if errors.Is(t.Err(), context.DeadlineExceeded) {
						lines = []string{"Provider timed out • rescan to retry"}
					}
				} else if job.Key == "Wi-Fi link" {
					lines = WiFiLines(lines)
				} else if job.Key == "Adapter properties" || job.Key == "Network links" {
					lines = UniqueNames(lines)
					if len(lines) == 0 {
						lines = []string{"No present adapters reported"}
					}
				} else if len(lines) == 0 {
					lines = []string{"No records returned"}
				}
				out(job.Key, lines)
			}
		}()
	}
	for range 3 {
		<-done
	}
	drivers(JoinDrivers(devices, packages))
}
func Running(names []string) (bool, error) {
	h, e := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return false, e
	}
	defer windows.CloseHandle(h)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for e = windows.Process32First(h, &entry); e == nil; e = windows.Process32Next(h, &entry) {
		for _, n := range names {
			if strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), n) {
				return true, nil
			}
		}
	}
	if errors.Is(e, syscall.ERROR_NO_MORE_FILES) {
		return false, nil
	}
	return false, e
}

// CPU set records are variable-length. Last-level cache domains are not
// equivalent to CCDs on all machines, so we report only what the OS exposes.
func CPUClasses() string {
	proc := kernel.NewProc("GetSystemCpuSetInformation")
	if proc.Find() != nil {
		return "CPU set API unavailable"
	}
	var size uint32
	proc.Call(0, 0, uintptr(unsafe.Pointer(&size)), 0, 0)
	if size == 0 || size > 4<<20 {
		return "CPU set data unavailable"
	}
	raw := make([]byte, size)
	if r, _, _ := proc.Call(uintptr(unsafe.Pointer(&raw[0])), uintptr(size), uintptr(unsafe.Pointer(&size)), 0, 0); r == 0 {
		return "CPU set data unavailable"
	}
	return ParseSets(raw)
}

// Update searches are explicitly started by the user. This COM call never
// creates an installer or downloader. Matching is delegated to Windows Update.
func CheckUpdates() ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := `$ErrorActionPreference='Stop'; [Console]::OutputEncoding=[Text.UTF8Encoding]::new($false); $s=(New-Object -ComObject Microsoft.Update.Session).CreateUpdateSearcher(); $s.Online=$true; $r=$s.Search("IsInstalled=0 and IsHidden=0 and Type='Driver'"); if ($r.ResultCode -ne 2) {throw 'incomplete search'}; $a=@($r.Updates | ForEach-Object { "$($_.Title)   •   $($_.DriverHardwareID)" }); ConvertTo-Json -Compress -InputObject $a`
	b, e := command(ctx, `WindowsPowerShell\v1.0\powershell.exe`, "-NoProfile", "-NonInteractive", "-Command", cmd)
	var result []string
	if e != nil || json.Unmarshal(b, &result) != nil {
		return nil, errors.New("Could not check • Windows Update unavailable, blocked or timed out")
	}
	if len(result) == 0 {
		result = []string{"No matching update found by Windows Update"}
	}
	return result, nil
}

// Query active display paths. DEVMODE frequencies are rounded integers and
// sometimes land a hertz above the refresh selected in Settings.
func displayRates() map[string]string {
	u := windows.NewLazySystemDLL("user32.dll")
	size, query, info := u.NewProc("GetDisplayConfigBufferSizes"), u.NewProc("QueryDisplayConfig"), u.NewProc("DisplayConfigGetDeviceInfo")
	rates := map[string]string{}
	if size.Find() != nil || query.Find() != nil || info.Find() != nil {
		return rates
	}
	var paths, modes uint32
	const active = 2
	if rc, _, _ := size.Call(active, uintptr(unsafe.Pointer(&paths)), uintptr(unsafe.Pointer(&modes))); rc != 0 || paths < 1 || paths > 256 || modes < 1 || modes > 1024 {
		return rates
	}
	// DISPLAYCONFIG_PATH_INFO (72 bytes) and DISPLAYCONFIG_MODE_INFO (64 bytes).
	p := make([][18]uint32, paths)
	m := make([][8]uint64, modes)
	if rc, _, _ := query.Call(active, uintptr(unsafe.Pointer(&paths)), uintptr(unsafe.Pointer(&p[0])), uintptr(unsafe.Pointer(&modes)), uintptr(unsafe.Pointer(&m[0])), 0); rc != 0 {
		return rates
	}
	for _, path := range p[:paths] {
		var src struct {
			Type, Size, Lo, Hi, ID uint32
			Name                   [32]uint16
		}
		src.Type = 1
		src.Size = uint32(unsafe.Sizeof(src))
		src.Lo = path[0]
		src.Hi = path[1]
		src.ID = path[2]
		if rc, _, _ := info.Call(uintptr(unsafe.Pointer(&src))); rc != 0 || path[13] == 0 || path[12] == 0 {
			continue
		}
		name := windows.UTF16ToString(src.Name[:])
		hz := float64(path[12]) / float64(path[13])
		rate := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", hz), "0"), ".") + " Hz"
		if old := rates[name]; old != "" && old != rate {
			rate = old + " / " + rate
		}
		rates[name] = rate
	}
	return rates
}
