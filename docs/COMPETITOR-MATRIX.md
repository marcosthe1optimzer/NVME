# NVME 1.5.4 coverage

The source review dates refer to the supplied photos and earlier review of public pages. The references identify features. NVME is independent. Availability varies by device and Windows version.

## How to read this file

The catalog contains 158 actions, including 15 opt-in experiments. There are 141 user actions and 17 plan actions. Opposite targets for the same setting are mutually exclusive. System experiments, checkpoints, timing tests and other modules are counted separately.

Implemented means an action has a handler. Experiment indicates a higher tradeoff. Partial covers only the stated scope. Diagnostic indicates an observation. Excluded, pending and undocumented features have no matching action. These reference rows are separate from the app catalog. Stored value checks do not establish a performance gain. See TEST-REPORT.md for evidence and limitations.

## Sources

- https://exmtweaks.com/en-us/ (200)
- https://support.exmtweaks.com/en/our-recommended-optimizations (200)
- https://paragontweaks.net/utilities (200)
- None (404)
- None (404)
- https://learn.microsoft.com/en-us/windows/win32/sbscs/application-manifests (200)
- https://learn.microsoft.com/en-us/previous-versions/windows/desktop/whqlprov/win32-pnpsigneddriver (200)
- https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-iwindowsdriverupdate (200)
- https://learn.microsoft.com/en-us/windows/win32/power/managing-power-schemes (200)
- https://learn.microsoft.com/en-us/windows/win32/power/power-policy-settings (200)
- https://learn.microsoft.com/en-us/windows-hardware/design/device-experiences/powercfg-command-line-options (200)
- https://learn.microsoft.com/en-us/windows-hardware/customize/power-settings/options-for-perf-state-engine-perfenergypreference (200)
- https://learn.microsoft.com/en-us/windows-hardware/customize/power-settings/options-for-perf-state-engine-perfboostmode (200)
- https://github.com/GameTechDev/PresentMon (200)
- https://exmtweaks.com/en-us/changelog (200)
- https://raw.githubusercontent.com/GameTechDev/PresentMon/main/README-ConsoleApplication.md (200)

## EXM

User-supplied photos

| Feature | NVME IDs | Status | Scope |
|---|---|---|---|
| Enable 1:1 Pixel Mouse Movements | accel, pointer | partial | Desktop settings only. Raw input and in-game sensitivity can bypass Windows. |
| Disable USB Selective Suspend | usb | experiment | Disable USB selective suspend |
| Tune PowerPlan For lower USB latency | usb | experiment | Disable USB selective suspend |
| Disable HHD Parking | sata | partial | One AC link policy. Mechanical head parking and NVMe drives are separate. |
| Disable HDD Parking | sata | partial | One AC link policy. Mechanical head parking and NVMe drives are separate. |
| Disable HIPM Parking | sata | partial | One AC link policy. Mechanical head parking and NVMe drives are separate. |
| Disable DIPM Parking | sata | partial | One AC link policy. Mechanical head parking and NVMe drives are separate. |
| Disable SATA Link Power Management | sata | partial | One AC link policy. Mechanical head parking and NVMe drives are separate. |
| Disable Storage Idle Timeout | disk | experiment | Disable storage idle timeout |
| Disable Write Cache Buffer Flushing | — | excluded | Excluded to preserve write-cache safety. |
| Optimize and Group Svchost | — | excluded | Excluded to preserve service isolation. |
| Disable Superfetch | system-sysmain | partial | Change SysMain startup. No active processes are killed. |
| Disable Prefetcher | — | excluded | No automatic action for this feature. |
| Disable Segment Heap | — | excluded | No automatic action for this feature. |
| Set Energy Performance Preference | epp | implemented | Energy performance preference |
| Tune CPU Power Throttling | — | excluded | No automatic action for this feature. |
| Disable Platform Idle | — | excluded | No automatic action for this feature. |
| Set Minimum and Maximum Processor State | min, max | experiment | Minimum processor state / Maximum processor state |
| Optimize CPU Throttle States | min, max | experiment | Minimum processor state / Maximum processor state |
| Disable PCIe ASPM | pcie | experiment | Disable PCIe ASPM |
| Disable Dynamic Tick | — | excluded | No boot timer override. The Timers page tests temporary NVME requests. |
| Network Priority Fortnite | qos-fortnite | partial | Temporary outbound TCP and UDP DSCP 46 on all profiles. Fixed executable names. No change to the router. |
| Network Priority Roblox | qos-roblox | partial | Temporary outbound TCP and UDP DSCP 46 on all profiles. Fixed executable names. No change to the router. |
| DSCP 46 UDP TCP policy | qos-fortnite, qos-roblox, qos-cs2, qos-valorant | partial | Temporary outbound TCP and UDP DSCP 46 on all profiles. Fixed executable names. No change to the router. |
| Adapter Tuner | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |

## Paragon

User-supplied photos

| Feature | NVME IDs | Status | Scope |
|---|---|---|---|
| Disable Platform & Devices | — | excluded | No automatic action for this feature. |
| Disable Communication & Data | sync-theme, sync-browser, sync-access, sync-windows, sync-language, lock-notify | partial | Lock screen banners and any listed sync groups only. |
| Disable Local & Discovery | system-upnp, system-ssdp | partial | UPnP discovery and hosting only. |
| Disable Remote & Sharing | system-sharing | partial | Internet Connection Sharing only. |
| Disable Peripherals & Display | — | excluded | No automatic action for this feature. |
| Disable Print & Misc | system-printnotify, system-pca | partial | Printer notification extensions and compatibility checks only. |
| Disable AMD Radeon Driver Services | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Updates & Windows Store/Xbox | system-xbox | partial | Xbox Live networking and game-save services only. Update and Store servicing stays available. |
| Disable Diagnostics & Maintenance | system-diagnostics, system-indexing | partial | Troubleshooting and indexing service groups. |
| Disable Defender | scan | diagnostic | Defender status only for this request. The Security page supports protection increases and antivirus scans. |
| Security Quiet | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| RT Scan Trim | scan | diagnostic | Defender status only for this request. The Security page supports protection increases and antivirus scans. |
| Usage Insights Off | — | excluded | No automatic action for this feature. |
| SQM Tasks Off | — | excluded | No automatic action for this feature. |
| Feedback Tasks Off | feedback-off | partial | Feedback frequency only. Scheduled tasks stay intact. |
| Telemetry Zero | system-diagnostic-data, system-diagtrack, feedback-off | partial | Required diagnostics can remain. No promise of zero data collection. |
| USB Power Guard | usb | partial | Only the listed controls are available. |
| Voice Activation Off | voice-off | partial | Windows voice activation preference only. |
| WHQL Only | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Windows AI Tasks Off | system-clicktodo, system-recall, system-aihost | partial | Supported policies and optional service. No scheduled tasks deleted. |
| Windows Update Improvements | — | excluded | No automatic action for this feature. |
| WinSAT Benchmark Off | — | excluded | No automatic action for this feature. |
| Search Box Local | searchlocal, search-web, system-web-results | partial | Search highlights and recent Explorer suggestions. Web restriction depends on edition. |
| Search Cloud Off | searchaad, searchmsa | implemented | Work cloud search / Personal cloud search |
| Silent App Installs Off | silent | implemented | Suggested app installs |
| StickyKeys Guard | sticky | implemented | Sticky Keys shortcut |
| TRIM Force-On | — | excluded | No automatic action for this feature. |
| Troubleshooter Scans Off | — | excluded | No automatic action for this feature. |
| DO Solo Mode | system-peer | partial | Delivery Optimization HTTP only, on supported editions. |
| Experimentation Lock | — | excluded | No automatic action for this feature. |
| Hibernation Wipe | sleep | partial | AC idle sleep timeout only. No change to hibernation, Modern Standby or firmware. |
| Media Player Tracking Off | — | excluded | No automatic action for this feature. |
| Nudge Blocker | suggest, welcome, locktips, settings | partial | Individual suggestion settings only. |
| Proximity Deny | — | excluded | No automatic action for this feature. |
| Raw Aim Curve | accel, pointer | partial | No X/Y curve replacement. |
| Process Count Reduction | — | excluded | Excluded to preserve service isolation. |
| Cloud Sync Off | sync-theme, sync-browser, sync-access, sync-windows, sync-language, sync-credentials | partial | Individual Windows sync preferences. |
| AMD Power Hold | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |

## NVME reference

User-supplied photos

| Feature | NVME IDs | Status | Scope |
|---|---|---|---|
| USB Power Saving | usb | experiment | Disable USB selective suspend |
| Snipping Tool & Clipboard History | clip | partial | Only the listed controls are available. |
| Printing & Scanners | — | excluded | No automatic action for this feature. |
| Serial Ports | — | excluded | No automatic action for this feature. |
| Miracast | — | excluded | No automatic action for this feature. |
| Write-Cache Buffer Flushing | — | excluded | Excluded to preserve write-cache safety. |
| Wi-Fi Services | wifi | partial | Wireless power setting on the AC plan only. No service or driver changes. |
| VPN Services | — | excluded | No automatic action for this feature. |
| Bluetooth | — | excluded | No automatic action for this feature. |
| Network Throttling | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Nagle's Algorithm | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Network Adapter Tweaks | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Apply NVME Tweaks | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Microsoft Edge Auto-Install | — | excluded | No automatic action for this feature. |
| Hardware-Accelerated GPU Scheduling HAGS | — | excluded | No automatic action for this feature. |
| Variable Refresh Rate | vrr | experiment | Variable refresh rate |
| Auto HDR | — | excluded | No automatic action for this feature. |
| Automatically Manage Color for Apps | — | excluded | No automatic action for this feature. |
| Hardware Overlays | — | excluded | No automatic action for this feature. |
| Multiplane Overlay MPO | — | excluded | No automatic action for this feature. |
| MPO Minimum Frame Rate Requirement | — | excluded | No automatic action for this feature. |
| FiveM Services | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Game Bar & Full Screen Mode | capture, fs-fortnite, fs-roblox, fs-cs2, fs-valorant | partial | Per-game fullscreen optimization opt-out. Exclusive fullscreen cannot be forced. |
| Optimize FSE | capture, fs-fortnite, fs-roblox, fs-cs2, fs-valorant | partial | Per-game fullscreen optimization opt-out. Exclusive fullscreen cannot be forced. |
| Disable Game Bar Only | game-dvr, capture, pad, history | partial | Recording, history and controller shortcut. Game Bar stays installed. |
| Force FSE | — | excluded | No forced exclusive presentation. |
| Enable Fullscreen Optimizations | fs-fortnite, fs-roblox, fs-cs2, fs-valorant | partial | Restore NVME's per-game changes. |
| Optimizations for Windowed Games | window | experiment | Windowed optimizations |
| System Responsiveness for Games | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| CPU Priority for Gaming | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| GPU Priority for Gaming | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| High Scheduling Category for Gaming | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Windows Themes | — | excluded | No automatic action for this feature. |
| Alt-Tab Style | alttab | partial | Browser tab inclusion only. The Windows task switcher stays in place. |
| Widgets and News | widgets, system-widgets-panel | partial | Windows 11 taskbar shortcut and full panel on eligible devices. |
| Power Plan Context Menu | — | excluded | No automatic action for this feature. |
| Quick Access | — | excluded | No automatic action for this feature. |
| Home | — | excluded | No automatic action for this feature. |
| Gallery | — | excluded | No automatic action for this feature. |
| Network navigation pane | — | excluded | No automatic action for this feature. |
| Pictures | — | excluded | No automatic action for this feature. |
| Music | — | excluded | No automatic action for this feature. |
| Videos | — | excluded | No automatic action for this feature. |
| Open Shell | — | excluded | No automatic action for this feature. |

## EXM Free

https://support.exmtweaks.com/en/our-recommended-optimizations

| Feature | NVME IDs | Status | Scope |
|---|---|---|---|
| Disable Experimental Features | — | excluded | No automatic action for this feature. |
| Disable Transparency Effects | glass | implemented | Transparency effects |
| Disable All Notifications | lock-notify | partial | Lock screen banners and any listed sync groups only. |
| Optimize Visual Settings | animate, drag, taskanim | partial | Individual effects only. |
| Disable Animations | animate, drag, taskanim | partial | Individual effects only. |
| Optimize Hung Apps | — | excluded | No automatic action for this feature. |
| Disable Search Indexing | system-wsearch | partial | Disable the Windows Search service at next boot. |
| Disable Scheduled Maintenance | — | excluded | No automatic action for this feature. |
| Disable Sleep Timeout | sleep | partial | AC idle sleep timeout only. No change to hibernation, Modern Standby or firmware. |
| Disable Hybrid Sleep | sleep | partial | AC idle sleep timeout only. No change to hibernation, Modern Standby or firmware. |
| Disable Sleep Study | sleep | partial | AC idle sleep timeout only. No change to hibernation, Modern Standby or firmware. |
| Disable All Ads | ads, personal, suggest | partial | Opt out of specific suggestions only. |
| Disable Feedback Hub | — | excluded | No automatic action for this feature. |
| Disable Help Experience Program | — | excluded | No automatic action for this feature. |
| Disable Diagnostic Data Collection | — | excluded | No automatic action for this feature. |
| Disable Diagnostic Tracking | — | excluded | No automatic action for this feature. |
| Disable Unique Advertising ID | ads | implemented | Advertising ID |
| Optimize and Group Svchost | — | excluded | Excluded to preserve service isolation. |
| Set Minimum and Maximum Processor State | min, max | experiment | Minimum processor state / Maximum processor state |
| Disable Basic C-States | — | excluded | No automatic action for this feature. |
| Disable AMD Telemetry Reporting | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable AMD Updater and Scheduler | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Radeon Software Autostart | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Remove AMD Scheduled Tasks | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable AMD Noise Suppression | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Radeon Anti-Lag | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Radeon Boost | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Wait for Vertical Refresh | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Tessellation Override | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Enable Shader Cache | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Radeon Overlay | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable NVIDIA DMA Remapping | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable HDCP | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| NVIDIA Disable VSyncIdleTimeout | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| NVIDIA Enable Direct Flip | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| NVIDIA Disable Miracast | — | excluded | No automatic action for this feature. |
| Intel Disable Miracast | — | excluded | No automatic action for this feature. |
| Intel Enable Direct Flip | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable GPU Energy Driver | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable HDD Parking | sata | partial | One SATA link setting, no mechanical parking control. |
| Disable HIPM Parking | sata | partial | One SATA link setting, no mechanical parking control. |
| Disable DIPM Parking | sata | partial | One SATA link setting, no mechanical parking control. |

## EXM Premium

https://support.exmtweaks.com/en/our-recommended-optimizations

| Feature | NVME IDs | Status | Scope |
|---|---|---|---|
| Disable Audio Idle Timer | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Block Audio Idle Timeout | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Force Audio Devices Always Active | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Storage Sense | — | excluded | NVME quarantines eligible files separately. Storage Sense stays unchanged. |
| Disable Inking | ink | partial | Restrict personalization only. The pen remains usable. |
| Disable Speech Recognition | speech | partial | Online speech recognition only. |
| Optimize S3 Sleep States | sleep | excluded | Avoid firmware overrides. |
| Disable Modern Standby | sleep | excluded | Avoid firmware overrides. |
| Disable Device Power Saving | usb | partial | Supported USB plan setting only. |
| Disable Advertising | ads, personal | partial | Advertising ID / Tailored experiences |
| Disable Data Collection Hosts | — | excluded | No automatic action for this feature. |
| Disable Advanced Telemetry | system-diagnostic-data, system-diagtrack | partial | Limit optional diagnostics and review DiagTrack startup separately. |
| Disable All Auto Loggers | — | excluded | No automatic action for this feature. |
| Improve Network Packet Acknowledgement | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Optimize Offloading Features | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Reduce Network Background Interruptions | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Optimize Neighbor Cache | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Tracking of Memory Diagnostics History | — | excluded | No automatic action for this feature. |
| Disable Diagnostic Execution on RAM Errors | — | excluded | No automatic action for this feature. |
| Set Energy Performance Preference | epp | implemented | Energy performance preference |
| Disable Enhanced Sync | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| AMD Disable VSyncIdleTimeout | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| AMD Enable Direct Flip | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Force Constant Voltage Mode | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable AMD Power Gating | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable All Clock Gating Features | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable All Power Gating Features | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Optimize Spread Spectrum | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| NVIDIA Disable GPU Energy Driver | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Unlock NVIDIA Perf Limits | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable NVIDIA ASPM | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable NVIDIA Thermal Throttle | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Intel MC6 C-State Suppression | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Intel Disable VSyncIdleTimeout | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Storage Idle Timeout | disk | experiment | Disable storage idle timeout |
| Disable IoLatencyCap | — | excluded | No automatic action for this feature. |

## EXM Public

https://exmtweaks.com/en-us/

| Feature | NVME IDs | Status | Scope |
|---|---|---|---|
| Smart system detection | scan | diagnostic | System diagnostics |
| System cleaner | cleanup | partial | Only eligible temp files are moved to quarantine. |
| Optimize and debloat apps | — | excluded | No automatic action for this feature. |
| Advanced Debloater | — | excluded | No automatic action for this feature. |
| Windows Debloat | — | excluded | No automatic action for this feature. |
| Smart Service Cleaner | — | excluded | No automatic action for this feature. |
| Custom Power Plans | create, max, epp, boost, plan | partial | NVME copies the active plan and changes supported AC settings only. |
| Power Optimization | create, max, epp, boost, plan | partial | NVME copies the active plan and changes supported AC settings only. |
| Game Mode | session | partial | Power switching during games. No service interference. |
| All Game Mode Features | session | partial | Power switching during games. No service interference. |
| BIOS optimization | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| BIOS Tuner | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Adapter tuner | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Network Adapter Tuner | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Timer resolution | timerlab | implemented | Local wake-time comparison and temporary NVME-only request. |
| Network Priority | qos-fortnite, qos-roblox, qos-cs2, qos-valorant | partial | Temporary outbound TCP and UDP DSCP 46 on all profiles. Fixed executable names. No change to the router. |
| BufferBloat presets | network | pending | Gateway and remote probes do not measure bufferbloat. |
| Affinity optimizations | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Security Optimization | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Free 150+ Optimizations | — | undocumented | Aggregate counts or plan benefits do not identify settings. |
| Plus 500+ Optimizations | — | undocumented | Aggregate counts or plan benefits do not identify settings. |
| Premium 1000+ Optimizations | — | undocumented | Aggregate counts or plan benefits do not identify settings. |
| Advanced Hardware Optimization | — | undocumented | Aggregate counts or plan benefits do not identify settings. |
| High Priority Customer Support | — | undocumented | Aggregate counts or plan benefits do not identify settings. |
| Advanced Features | — | undocumented | Aggregate counts or plan benefits do not identify settings. |
| Add More Devices | — | undocumented | Aggregate counts or plan benefits do not identify settings. |

## EXM Release notes

https://exmtweaks.com/en-us/changelog

| Feature | NVME IDs | Status | Scope |
|---|---|---|---|
| Smart Game Detection | session | partial | Explicit process-name session start required. |
| Custom Game Profiles | session | partial | Explicit process-name session start required. |
| Manual game selection | session | partial | Explicit process-name session start required. |
| Smart Warning System | alerts | implemented | Warning badges |
| Temperature warnings | alerts | implemented | Warning badges |
| Optimization card badges | alerts | implemented | Warning badges |
| BIOS backups | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| BIOS restoration | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| BIOS version change alerts | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Apply BIOS tweaks | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| BIOS detection | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Advanced Desktop Powerplan | create | partial | Independent AC policy on a clone of the active plan. |
| Advanced Laptop Powerplan | create | partial | Independent AC policy on a clone of the active plan. |
| Low Latency and Plus power plans | create | partial | Independent AC policy on a clone of the active plan. |
| Optimize Steam | start-steam | partial | Startup approval for the supported registration only. |
| Automatic restore point creation | checkpoint | partial | One confirmed request inside Recovery. No checkpoint on every apply. |
| Tweak applied state persistency | recovery | implemented | Recovery |
| Disable Windows Updates | — | excluded | No automatic action for this feature. |
| Disable Driver Searching | — | excluded | No automatic action for this feature. |
| Block Automatic Peripheral Software Installs | — | excluded | No automatic action for this feature. |
| Disable GameDVR | capture, history | partial | Game recording / Background recording |
| Disable Scheduled Tasks | — | excluded | No automatic action for this feature. |
| Remove AI Integration (Windows 11) | — | excluded | No automatic action for this feature. |
| Optimize S3 Sleep States | sleep | partial | AC idle sleep timeout only. No change to hibernation, Modern Standby or firmware. |
| Dynamic Tick | — | excluded | No boot timer override. The Timers page tests temporary NVME requests. |
| Set New Native NVMe Driver | — | excluded | No automatic action for this feature. |
| Disable Filter Keys | filterkeys | partial | Shortcut only. The accessibility feature stays configured. |
| Optimize and Group Svchost | — | excluded | Excluded to preserve service isolation. |
| Disable Unique Advertising ID | ads | implemented | Advertising ID |
| Disable Content Delivery | silent, ads | partial | Suggested app installs / Advertising ID |
| Disable Advertising | silent, ads | partial | Suggested app installs / Advertising ID |
| Intel Wi-Fi Adapter Tuner | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Intel Ethernet Adapter Tuner | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Optimize Packet Coalescing | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Optimize Offloading Features | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Reduce Network Background Interruptions | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Enhance Connection Stability | network | pending | No validated reversible policy for this label. |
| Stabilize Network Routing | network | pending | No validated reversible policy for this label. |
| Optimize IPv6 Address Handling | network | pending | No validated reversible policy for this label. |
| Optimize Winsock Buffer Behavior | network | pending | No validated reversible policy for this label. |
| Optimize Neighbor Cache | network | pending | No validated reversible policy for this label. |
| Optimize TCP connection Settings | network | pending | No validated reversible policy for this label. |
| Remove Limits on QOS | network | pending | No validated reversible policy for this label. |
| Improve Network Packet Acknowledgement | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Automatic TCP Adjustments | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Nagel’s Algorithm | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Tune TCP Acknowledgments Settings | network | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable IPv6 Transition Services | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable Security Profiles | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Enable Weak Host Send / Receive | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Optimize UDP Firewall Settings | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Optimize Spread Spectrum | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable All Clock Gating Features | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Disable All Power Gating Features | drivers | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Basic service debloat preset | — | excluded | No automatic action for this feature. |
| Advanced service debloat presets | — | excluded | No automatic action for this feature. |
| Disable Inventory Collector | — | excluded | No automatic action for this feature. |
| Disable advanced telemetry | — | excluded | No automatic action for this feature. |

## Paragon Core

https://paragontweaks.net/utilities

| Feature | NVME IDs | Status | Scope |
|---|---|---|---|
| Generalized Tweaks | presets | partial | Profiles |
| Debloating | — | excluded | No automatic action for this feature. |
| Networking Tests | network | diagnostic | Network diagnostics |
| Hardware Monitoring | scan | diagnostic | System diagnostics |

## Paragon Edge

https://paragontweaks.net/utilities

| Feature | NVME IDs | Status | Scope |
|---|---|---|---|
| Advanced Tailored Tweaks | presets | partial | Profiles |
| Custom Tailored Power Plan | create, epp, max, plan | partial | Create NVME plan / Energy performance preference / Maximum processor state / Activate NVME plan |
| Auto Debloat Tool | — | excluded | No automatic action for this feature. |
| Game Profiles | session | partial | Game sessions |
| Windows Ascension | — | undocumented | Public mechanism unspecified. |
| Driver Automation | drivers | diagnostic | Read-only inventory and Windows Update search. |

## Paragon Apex

https://paragontweaks.net/utilities

| Feature | NVME IDs | Status | Scope |
|---|---|---|---|
| BIOS Optimization | scan | diagnostic | Related inventory and status only. No equivalent setting is applied. |
| Additional Advanced Tweaks | — | undocumented | Public mechanism unspecified. |
| Priority Support | — | undocumented | Public mechanism unspecified. |
| Early Access Features | — | undocumented | Public mechanism unspecified. |
| Apex Power Plan | create, max, epp, plan | partial | Independent plan. Private parameters unknown. |
| Network Optimizer | network | diagnostic | Network diagnostics |
| Enhanced Game Profiles | session | partial | Game sessions |

## Implementation records

Details of prerequisites, verification, recovery and evidence are in coverage.json.

### AI

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| legacy-copilot | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / ShowCopilotButton REG_DWORD = 0 | Hide the original integrated Copilot taskbar shortcut on supported Windows 11 builds. | Newer standalone Copilot apps are separate and remain installed. |
| copilot-pane | implemented | HKCU\Software\Policies\Microsoft\Windows\WindowsCopilot / TurnOffWindowsCopilot REG_DWORD = 1 | Turn off the original Copilot sidebar on supported versions of Windows 10 and 11. | This legacy user policy leaves the newer standalone Copilot app installed. |
| system-recall | implemented | HKLM policy DWORD DisableAIDataAnalysis = 1 | Prevent Recall from saving snapshots on supported Copilot+ systems. | Windows can delete existing snapshots permanently. Restore cannot recover those images. |
| system-clicktodo | implemented | HKLM policy DWORD DisableClickToDo = 1 | Disable Click to Do actions on builds with this Windows AI policy. | Screen-based text and image actions become unavailable. |
| system-paint | implemented | HKLM policy DWORD DisableCocreator = 1, DisableGenerativeFill = 1, DisableImageCreator = 1 | Disable Cocreator, Image Creator and Generative Fill in supported Paint versions. | Requires a compatible Paint build. Existing images are unchanged. |
| system-notepad | implemented | HKLM policy DWORD DisableAIFeatures = 1 | Turn off AI writing features in versions of Microsoft Notepad that honor this policy. | Summaries and rewriting tools may disappear after restarting Notepad. |
| system-edge-compose | implemented | HKLM policy DWORD ComposeInlineEnabled = 0 | Turn off inline writing assistance in supported Edge versions. | Availability depends on browser version and account. This leaves the browser installed. |
| system-aihost | implemented | Service Control Manager startup disabled for AIHost | Disable startup of the AIHost service only if it is installed. | Apps using this host may lose AI functions. |

### Defender

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| protect-realtime | implemented | Set-MpPreference -DisableRealtimeMonitoring $false | Checks files as they are accessed and programs as they run. | Scanning can add CPU and disk activity. |
| protect-behavior | implemented | Set-MpPreference -DisableBehaviorMonitoring $false | Detects suspicious activity by monitoring what running programs do. | Monitoring can add processor work. |
| protect-downloads | implemented | Set-MpPreference -DisableIOAVProtection $false | Checks files and attachments passed through Windows attachment scanning interfaces. | Opening a downloaded file can take longer. |
| protect-scripts | implemented | Set-MpPreference -DisableScriptScanning $false | Inspects scripts in supported scripting hosts for malicious content. | Some scripts may take longer to launch. |
| protect-fresh | implemented | Extra pre-scan signature check | Turn the additional scheduled check on or off. | Scans can start with older definitions if the extra check is off. |
| scan-throttle | implemented | Set-MpPreference ThrottleForScheduledScanOnly | Choose whether manual scans use the CPU throttle too. | Manual scans may use more CPU. |
| scan-priority | implemented | Set-MpPreference EnableLowCpuPriority | Use lower priority for scheduled scans. | Scans may take longer. |
| protect-network | implemented | Set-MpPreference -EnableNetworkProtection Enabled | Blocks connections to destinations Microsoft identifies as malicious. | May block legitimate sites. Requires cloud protection and real-time monitoring. |
| protect-pua | implemented | Set-MpPreference -PUAProtection Enabled | Blocks potentially unwanted applications, including bundled installers. | May stop an installer you intended to run. |
| protect-folders | implemented | Set-MpPreference -EnableControlledFolderAccess Enabled | Restricts changes to protected folders by untrusted apps to reduce ransomware damage. | Can block saves and app updates, including game saves. Requires real-time protection. |
| protect-archives | implemented | Set-MpPreference -DisableArchiveScanning $false | Inspects files inside supported archives during antivirus scans. | Large archives can extend scans and increase CPU use. |
| protect-usb | implemented | Set-MpPreference -DisableRemovableDriveScanning $false | Includes connected removable drives in full scans. | Scans may take longer while external drives are attached. |
| protect-email | implemented | Set-MpPreference -DisableEmailScanning $false | Inspects supported mail file formats during scans. | Large mail stores can increase disk activity. |
| protect-shares | implemented | Set-MpPreference -DisableScanningNetworkFiles $false | Includes files accessed over network shares in Defender checks. | Can slow file access on remote shares. |
| protect-mapped | implemented | Set-MpPreference -DisableScanningMappedNetworkDrivesForFullScan $false | Checks mapped network drives during full antivirus scans. | Can substantially increase scan time and network traffic. |
| protect-catchup-quick | implemented | Set-MpPreference -DisableCatchupQuickScan $false | Allows Defender to catch up on missed scheduled quick scans when the PC becomes available. | May start CPU and disk work after sign-in. |
| protect-catchup-full | implemented | Set-MpPreference -DisableCatchupFullScan $false | Allows Defender to run missed scheduled full scans when the PC becomes available. | Can cause sustained CPU and disk use after sign-in. |
| defender-quick | implemented | Start-MpScan -ScanType QuickScan | Checks common malware locations. Defender may use extra CPU and disk while scanning. | May require CPU, disk or network resources. |
| defender-full | implemented | Start-MpScan -ScanType FullScan | Checks files across this PC. A full scan can take hours and use significant CPU and disk. | May require CPU, disk or network resources. |
| defender-update | implemented | Update-MpSignature | Requests current security intelligence from the configured Defender update source. May use network data. | May require CPU, disk or network resources. |

### Explorer

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| expand | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / NavPaneExpandToCurrentFolder REG_DWORD = 1 | Follow the active folder in the navigation pane. | Large folder trees may take longer to expand. |
| ext | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / HideFileExt REG_DWORD = 0 | Show the real extension of known file types. | Keep extensions visible to help identify disguised files. |
| hidden | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / Hidden REG_DWORD = 2 | Hide ordinary hidden files in Explorer. | Avoid editing unfamiliar hidden files. |
| thumb | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / IconsOnly REG_DWORD = 1 | Show icons instead of content previews. | File lists will no longer preview pictures and videos. |
| checks | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / AutoCheckSelect REG_DWORD = 1 | Select files using checkboxes in Explorer. | Changes how multiple selection looks. |
| status | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / ShowStatusBar REG_DWORD = 1 | Display item counts at the bottom of Explorer. | Only applies to Explorer views that support a status bar. |
| compact | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / UseCompactMode REG_DWORD = 1 | Use smaller gaps between file rows. | Small targets may be harder to tap. |
| fullpath | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\CabinetState / FullPath REG_DWORD = 0 | Hide the full folder path in File Explorer title bars. | It can be harder to tell similarly named folders apart. |
| home | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / LaunchTo REG_DWORD = 1 | Choose the destination when opening Explorer. | Network drives can delay the This PC view. |
| sync | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / ShowSyncProviderNotifications REG_DWORD = 0 | Hide sync provider messages in File Explorer. | Off may hide useful cloud storage messages. |
| recent | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer / ShowRecent REG_DWORD = 0 | Hide recently opened files in File Explorer Home. | Turning this off can remove recent file history. Undo restores the preference only. |
| freq | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer / ShowFrequent REG_DWORD = 0 | Hide frequently used folders in File Explorer Home. | Explorer may clear folder history. Undo restores only the preference. |
| info | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / ShowInfoTip REG_DWORD = 0 | Hide pop-up file details when the pointer pauses on an item. | Disabling this hides quick access to metadata. |
| folders | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / PersistBrowsers REG_DWORD = 0 | Stop Explorer restoring folder windows at sign-in. | You may need to reopen previous folders manually. |
| autoplay | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\AutoplayHandlers / DisableAutoplay REG_DWORD = 1 | Stop showing AutoPlay actions for removable drives. | Open removable drives manually in File Explorer. |
| launch | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / SeparateProcess REG_DWORD = 1 | Launch Explorer folder windows separately from the shell. | This may use more RAM and may require signing out. |
| driveletters | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer / ShowDriveLettersFirst REG_DWORD = 0 | Show drive letters alongside drive names in File Explorer. | Changes the way paths are displayed. Drive assignments are unaffected. |
| pane | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / NavPaneShowAllFolders REG_DWORD = 1 | Show all folders in the Explorer navigation pane. | More folders can make navigation crowded. |
| show-hidden | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / Hidden REG_DWORD = 1 | Reveal ordinary hidden files and folders in File Explorer. | Protected system files stay hidden unless another setting exposes them. Take care when editing unfamiliar files. |
| show-path | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\CabinetState / FullPath REG_DWORD = 1 | Show the full path in Explorer’s title bar to distinguish folders with the same name. | Folder paths may reveal account names in screenshots. |
| drive-empty | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / HideDrivesWithNoMedia REG_DWORD = 0 | Show empty card readers and removable drives in This PC. | Empty slots can add entries to the drive list. |
| compressed-color | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / ShowCompColor REG_DWORD = 1 | Use a different text color for compressed or encrypted NTFS files. | The color depends on the theme. File contents stay unchanged. |
| no-previews | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / ShowPreviewHandlers REG_DWORD = 0 | Stop Explorer loading file preview handlers in the preview pane. | Documents may no longer preview. Icons and thumbnail settings stay unchanged. |
| no-type-icons | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / ShowTypeOverlay REG_DWORD = 0 | Remove the small file type icon from the corner of thumbnail previews. | Similar file types can be harder to distinguish. Keep extensions visible. |
| show-desktop | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / HideIcons REG_DWORD = 0 | Show files and shortcuts placed on your Windows desktop. | Screen sharing may expose file names and shortcuts. |

### Game QoS

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| qos-fortnite | implemented | ActiveStore DSCP 46 TCP and UDP for FortniteClient-Win64-Shipping.exe | Mark matching outbound traffic until restart. | Equipment may ignore markings. Other programs with the same filename match. |
| qos-roblox | implemented | ActiveStore DSCP 46 TCP and UDP for RobloxPlayerBeta.exe | Mark matching outbound traffic until restart. | Equipment may ignore markings. Other programs with the same filename match. |
| qos-cs2 | implemented | ActiveStore DSCP 46 TCP and UDP for cs2.exe | Mark matching outbound traffic until restart. | Equipment may ignore markings. Other programs with the same filename match. |
| qos-valorant | implemented | ActiveStore DSCP 46 TCP and UDP for VALORANT-Win64-Shipping.exe | Mark matching outbound traffic until restart. | Equipment may ignore markings. Other programs with the same filename match. |

### Gaming

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| game | implemented | HKCU\Software\Microsoft\GameBar / AutoGameModeEnabled REG_DWORD = 1 | Enable Game Mode to prioritize games while you play. | May leave less CPU time for recording or other apps. |
| capture | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\GameDVR / AppCaptureEnabled REG_DWORD = 0 | Turn off Game Bar recording for clips and screenshots. | Turning this off can stop Game Bar recording. |
| history | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\GameDVR / HistoricalCaptureEnabled REG_DWORD = 0 | Stop background capture of recent gameplay. | Requires recording support. Continuous capture uses disk space and GPU time. |
| mic | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\GameDVR / MicrophoneCaptureEnabled REG_DWORD = 0 | Leave microphone audio out of new Game Bar recordings. | Your voice may be missing from new Game Bar clips. |
| audio | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\GameDVR / AudioCaptureEnabled REG_DWORD = 0 | Record Game Bar clips without sound from the game. | Your Game Bar recordings may be silent. |
| pad | implemented | HKCU\Software\Microsoft\GameBar / UseNexusForGameBarEnabled REG_DWORD = 0 | Stop the controller shortcut from opening Game Bar. | May conflict with other game launchers. |
| hints | implemented | HKCU\Software\Microsoft\GameBar / ShowStartupPanel REG_DWORD = 0 | Hide Game Bar tips when a game starts. | Tips depend on the installed Game Bar version. |
| gamecursor | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\GameDVR / CursorCaptureEnabled REG_DWORD = 0 | Hide the mouse cursor in Game Bar recordings. | Tutorials may be harder to follow. Applies only to supported recordings. |
| fs-fortnite | implemented | HKCU\Software\Microsoft\Windows NT\CurrentVersion\AppCompatFlags\Layers / FortniteClient-Win64-Shipping.exe (full path) ~ DISABLEDXMAXIMIZEDWINDOWEDMODE | Turn off Windows fullscreen optimizations for this game only. | May slow app switching or increase stutter. Exclusive fullscreen depends on game support. |
| fs-roblox | implemented | HKCU\Software\Microsoft\Windows NT\CurrentVersion\AppCompatFlags\Layers / RobloxPlayerBeta.exe (full path) ~ DISABLEDXMAXIMIZEDWINDOWEDMODE | Turn off Windows fullscreen optimizations for this game only. | May slow app switching or increase stutter. Exclusive fullscreen depends on game support. |
| fs-cs2 | implemented | HKCU\Software\Microsoft\Windows NT\CurrentVersion\AppCompatFlags\Layers / cs2.exe (full path) ~ DISABLEDXMAXIMIZEDWINDOWEDMODE | Turn off Windows fullscreen optimizations for this game only. | May slow app switching or increase stutter. Exclusive fullscreen depends on game support. |
| fs-valorant | implemented | HKCU\Software\Microsoft\Windows NT\CurrentVersion\AppCompatFlags\Layers / VALORANT-Win64-Shipping.exe (full path) ~ DISABLEDXMAXIMIZEDWINDOWEDMODE | Turn off Windows fullscreen optimizations for this game only. | May slow app switching or increase stutter. Exclusive fullscreen depends on game support. |
| game-dvr | implemented | HKCU\System\GameConfigStore / GameDVR_Enabled REG_DWORD = 0 | Turn off the Game DVR recording preference for this account. | Capture and clip shortcuts may stop working. This leaves the Game Bar app installed. |
| system-xbox | implemented | Service Control Manager startup disabled for XboxNetApiSvc, XblGameSave | Disable Xbox Live networking and game-save service startup. | Online sign-in, multiplayer and save sync may fail. Finish syncing and close games first. |

### Graphics

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| window | experiment | HKCU\Software\Microsoft\DirectX\UserGpuPreferences / SwapEffectUpgradeEnable in DirectXUserGlobalSettings = 1 | Enable optimized presentation for compatible windowed DX10 and DX11 games. | Restart the game. Test for flicker or stutter before keeping this change. |
| vrr | experiment | HKCU\Software\Microsoft\DirectX\UserGpuPreferences / VRROptimizeEnable in DirectXUserGlobalSettings = 1 | Request variable refresh for supported games, displays and drivers. | No effect without VRR support. Restart the game and check for brightness flicker. |
| gpu-fortnite | implemented | HKCU\Software\Microsoft\DirectX\UserGpuPreferences / FortniteClient-Win64-Shipping.exe (full path) GpuPreference=2 | Ask Windows to use the high performance GPU for this game. | May increase battery drain and heat. Has little effect on a single GPU system. |
| gpu-roblox | implemented | HKCU\Software\Microsoft\DirectX\UserGpuPreferences / RobloxPlayerBeta.exe (full path) GpuPreference=2 | Ask Windows to use the high performance GPU for this game. | May increase battery drain and heat. Has little effect on a single GPU system. |
| gpu-cs2 | implemented | HKCU\Software\Microsoft\DirectX\UserGpuPreferences / cs2.exe (full path) GpuPreference=2 | Ask Windows to use the high performance GPU for this game. | May increase battery drain and heat. Has little effect on a single GPU system. |
| gpu-valorant | implemented | HKCU\Software\Microsoft\DirectX\UserGpuPreferences / VALORANT-Win64-Shipping.exe (full path) GpuPreference=2 | Ask Windows to use the high performance GPU for this game. | May increase battery drain and heat. Has little effect on a single GPU system. |

### Input

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| pointer | implemented | HKCU\Control Panel\Mouse / MouseSensitivity REG_SZ = 10 | Set desktop speed to 10 for standard tracking. Scaling and raw input can differ. | Changes aiming in games that use the desktop pointer. |
| accel | implemented | HKCU\Control Panel\Mouse / MouseSpeed REG_SZ = 0 | Turn off Enhance pointer precision for the desktop cursor. | Can change muscle memory. Raw input games may ignore this. |
| trails | implemented | HKCU\Control Panel\Mouse / MouseTrails REG_SZ = 0 | Remove the trail behind the pointer. | Some users rely on trails for visibility. |
| snap | implemented | HKCU\Control Panel\Mouse / SnapToDefaultButton REG_SZ = 0 | Keep the pointer in place when a dialog opens. | You may need to move the mouse farther to confirm a dialog. |
| wheel | implemented | HKCU\Control Panel\Desktop / WheelScrollLines REG_SZ = 3 | Change the number of lines per mouse wheel step. | Apps with custom scrolling may ignore this. |
| double | implemented | HKCU\Control Panel\Mouse / DoubleClickSpeed REG_SZ = 500 | Set the time window for two clicks to count as one double-click. | Short windows can make double-clicking harder. |
| hover | implemented | HKCU\Control Panel\Mouse / MouseHoverTime REG_SZ = 0 | Request a 0 ms hover interval. Apps may enforce a minimum. | Hover actions may appear sooner than intended. Mouse clicks and aim are unchanged. |
| delay | implemented | HKCU\Control Panel\Keyboard / KeyboardDelay REG_SZ = 0 | Use the shortest repeat delay for held keys. | Short delays can cause accidental repeats. |
| rate | implemented | HKCU\Control Panel\Keyboard / KeyboardSpeed REG_SZ = 31 | Set keyboard repeat speed to the fastest setting (31). | Fast repeats may make typing harder. |
| screenclip | implemented | HKCU\Control Panel\Keyboard / PrintScreenKeyForSnippingEnabled REG_DWORD = 1 | Open Snipping Tool with the Print Screen key. | Can conflict with a capture shortcut in another app. |
| mousescroll | implemented | HKCU\Control Panel\Desktop / MouseWheelRouting REG_DWORD = 2 | Scroll the window under the pointer without clicking it. | You might accidentally scroll a background window. |
| sticky | implemented | HKCU\Control Panel\Accessibility\StickyKeys / Flags bit mask 4 = 0 | Prevent activation by pressing Shift five times. | Only disables the shortcut. Keep it if you rely on this accessibility feature. |
| filterkeys | implemented | HKCU\Control Panel\Accessibility\Keyboard Response / Flags bit mask 4 = 0 | Prevent activation by holding right Shift. | Only disables the shortcut. Keep it if you rely on this accessibility feature. |
| togglekeys | implemented | HKCU\Control Panel\Accessibility\ToggleKeys / Flags bit mask 4 = 0 | Prevent activation by holding Num Lock. | Only disables the shortcut. Keep it if you rely on this accessibility feature. |
| locate-cursor | implemented | HKCU\Control Panel\Mouse / MouseSonar REG_SZ = 1 | Press and release Ctrl to draw a location ring around the mouse pointer. | The ring can appear when using Ctrl shortcuts. |
| visible-cursor | implemented | HKCU\Control Panel\Mouse / MouseVanish REG_SZ = 0 | Keep the mouse pointer visible while typing in supported apps. | The pointer may cover text until you move it. |
| wheel-side | implemented | HKCU\Control Panel\Desktop / WheelScrollChars REG_SZ = 3 | Scroll three characters per horizontal mouse wheel step. | Requires a tilt wheel or horizontal scroll gesture. Apps may use their own step size. |
| caret-wide | implemented | HKCU\Control Panel\Desktop / CaretWidth REG_DWORD = 2 | Make the text caret two pixels wide for easier tracking. | Some editors draw their own caret and ignore this width. |
| caret-steady | implemented | HKCU\Control Panel\Desktop / CursorBlinkRate REG_SZ = -1 | Stop the text insertion cursor from blinking in standard Windows controls. | A stationary caret can be easier to miss in a busy document. |

### Module

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| timerlab | implemented | WinMM requests and performance-counter samples | Compare one-millisecond waits in NVME only | May increase CPU wakeups and battery use |
| hpetdevice | experiment | SetupAPI and PnPUtil against one present ACPI PNP0103 instance | Request disable and verify device state | System-wide. Can affect audio, timing or stability |
| hypervfeature | experiment | DISM optional feature Microsoft-Hyper-V-Hypervisor | Change optional feature where supported. Runtime may differ | System-wide. VMs, WSL 2, Sandbox and Docker may stop working |
| clockbadge | implemented | Compare supported baseline with proposed value | Show a qualified explanation on hover and in details | Green is specific to the named interval |
| scan | diagnostic | Win32, PDH, CIM | Inspect hardware and resource samples | Providers may be absent |
| network | diagnostic | ICMP and Windows network inventory | Compare gateway and remote latency | Probes can be filtered |
| drivers | diagnostic | PnP instance ID join and optional Windows Update search | Inspect providers and package matches | Results may be incomplete |
| cleanup | implemented | Non-overwriting file move | Quarantine or restore matching files individually or together | In-use temp files may affect applications |
| session | implemented | Process enumeration and plan activation | Restore previous plan after game exit | AC power required. Interruptions may require manual recovery. |
| recovery | implemented | Per-user write journal and reverse replay | Restore reviewed changes, preserve outside edits and verify an optional Balanced fallback when the original scheme vanished | A competing change blocks automatic restore |
| alerts | implemented | Win32 hover and card details | Show heat, privacy and risk | Estimates only, no temperature sensor |
| presets | implemented | Validated lists of action IDs | Stage supported settings only | Review skipped or already configured settings |
| checkpoint | implemented | Checkpoint-Computer with a unique description | Request an extra recovery point | Disk use and system rate limits |
| rating | implemented | PowerReadACValueIndex | Compare each setting against the weighted reference. Only an exact match receives 100. | No performance forecast. |

### Network

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| system-peer | implemented | HKLM policy DWORD DODownloadMode = 0 | Use HTTP downloads without exchanging Windows update files with other PCs. | Downloads continue and may consume more internet bandwidth. |

### Power

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| create | implemented | PowerCfg duplicate by active and destination GUID, mark description | Duplicate the active plan without changing any existing scheme. | Creates a persistent copy. Review other optimizers’ settings first. |
| plan | implemented | PowerSetActiveScheme | Switch Windows to the NVME power scheme. | A previous custom plan can have different sleep and battery settings. Use on AC. |
| max | implemented | PowerWriteACValueIndex 54533251-82be-4824-96c1-47b60b740d00 / bc5038f7-23e0-4960-96da-33abaf5935ec = 100 | Allow 100% performance requests. | Can increase fan noise and compete with integrated graphics for power. |
| epp | implemented | PowerWriteACValueIndex 54533251-82be-4824-96c1-47b60b740d00 / 36687f9e-e3a5-4dbf-b1dc-15eb381c6863 = 0 | Request performance over efficiency with EPP 0. | Requires autonomous CPPC or HWP. The firmware can ignore this hint. |
| boost | implemented | PowerWriteACValueIndex 54533251-82be-4824-96c1-47b60b740d00 / be337238-0d82-4146-a960-4f3749d470c7 = 1 | Allow Windows to request boost under load. | Mode 1 can be less aggressive than a vendor default. No clock guarantees. |
| aggressive | experiment | PowerWriteACValueIndex 54533251-82be-4824-96c1-47b60b740d00 / be337238-0d82-4146-a960-4f3749d470c7 = 2 | Request boost mode 2 on compatible systems. | May have no effect on autonomous processors. Can hurt iGPU frame times. |
| rocket | experiment | PowerWriteACValueIndex 54533251-82be-4824-96c1-47b60b740d00 / 465e1f50-b610-473a-ab58-00d1077dc418 = 2 | Request the highest performance state when Windows raises CPU performance on AC. | Raises heat and power use. Hardware-managed processors can ignore this policy. |
| min | experiment | PowerWriteACValueIndex 54533251-82be-4824-96c1-47b60b740d00 / 893dee8e-2bef-41e0-89c6-b55d0929964c = 100 | Set the AC performance floor to 100%. | Higher idle power. Can reduce thermal headroom. |
| park | experiment | PowerWriteACValueIndex 54533251-82be-4824-96c1-47b60b740d00 / 0cc5b647-c1df-4637-891a-dec35c318583 = 100 | Request 100% unparked cores on AC. | May increase idle power or hurt scheduling on hybrid CPUs. |
| park-auto | experiment | PowerWriteACValueIndex 54533251-82be-4824-96c1-47b60b740d00 / 0cc5b647-c1df-4637-891a-dec35c318583 = 0 | Set the minimum unparked core percentage to 0 on AC. Windows decides how many cores stay active. | Cores may park during light workloads. Wake times and performance depend on the CPU. |
| pcie | experiment | PowerWriteACValueIndex 501a4d13-42af-4429-9fd1-a8218c268e20 / ee12f906-d277-404b-b6da-e5fa1a576df5 = 0 | Turn PCIe link power savings off. | Can increase idle power. Does not lock GPU clocks. |
| disk | experiment | PowerWriteACValueIndex 0012ee47-9041-4b5d-9b77-535fba8b1442 / 6738e2c4-e8a5-4a42-b16a-e040e769756e = 0 | Set disk idle timeout to never on AC. | Hard drives may spin continuously. Some SSDs ignore this. |
| sata | experiment | PowerWriteACValueIndex 0012ee47-9041-4b5d-9b77-535fba8b1442 / 0b2d69d7-a2a1-449c-9680-f91c70521c60 = 0 | Keep compatible SATA links active. Includes the HDD parking label. | Does not control physical head parking or NVMe drives. |
| usb | experiment | PowerWriteACValueIndex 2a737441-1930-4402-8d77-b2bebba308a3 / 48e6b7a6-50f5-4782-a5d4-53bb8f07e226 = 0 | Reduce USB port sleep on the NVME AC plan. | Affects all compatible ports on this plan. Test only for disconnects. No hub driver edits. |
| wifi | experiment | PowerWriteACValueIndex 19cbb8fa-5279-450e-9fac-8a3d5fedd0c1 / 12bbebe6-58d6-4636-95bb-3217ef867c1a = 0 | Choose maximum wireless performance on AC. | Your driver may ignore this. Test outside a match. Battery mode stays unchanged. |
| sleep | experiment | PowerWriteACValueIndex 238c9fa8-0aad-41ed-83f4-97be242c8f20 / 29f6c1db-86da-48c5-9fdb-f2b67b1f44da = 0 | Prevent automatic idle sleep while plugged in. | The computer can stay awake unattended. Hibernate and battery settings stay unchanged. |
| screenoff | experiment | PowerWriteACValueIndex 7516b95f-f776-4464-8c53-06167f40cc99 / 3c0bc021-c8a8-4e07-a973-6b14cbcb2b7e = 0 | Keep the screen awake while plugged in. | Can increase burn-in risk on OLED screens. Lock your PC when you step away. |

### Privacy

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| ads | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\AdvertisingInfo / Enabled REG_DWORD = 0 | Turn off the per-user advertising identifier for compatible apps. | Turning it off may reset the identifier. Undo cannot recover the old ID. |
| personal | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Privacy / TailoredExperiencesWithDiagnosticDataEnabled REG_DWORD = 0 | Turn off suggestions personalized with diagnostic data. | This preference does not disable Windows diagnostics. |
| suggest | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager / SubscribedContent-338389Enabled REG_DWORD = 0 | Hide Windows tips and suggestions. | Off may hide feature guidance. |
| welcome | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager / SubscribedContent-310093Enabled REG_DWORD = 0 | Skip Windows welcome screens highlighting features after updates. | Off may hide details of new features. |
| locktips | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager / RotatingLockScreenOverlayEnabled REG_DWORD = 0 | Hide tips and suggestions on the lock screen. | Spotlight and policy may override this. |
| silent | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager / SilentInstalledAppsEnabled REG_DWORD = 0 | Stop Windows from automatically installing suggested apps. | Suggested apps may stop installing. Existing apps stay installed. |
| settings | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager / SubscribedContent-338393Enabled REG_DWORD = 0 | Hide suggestions in Windows Settings. | Suggestions vary by Windows build. |
| start | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / Start_TrackProgs REG_DWORD = 0 | Stop Windows tracking app launches to personalize Start. | Turning it off may reset rankings. |
| clip | implemented | HKCU\Software\Microsoft\Clipboard / EnableClipboardHistory REG_DWORD = 0 | Stop Windows keeping a list of previously copied items for Win + V. | Clipboard history can store sensitive text. Disabling can clear history permanently. |
| typing | implemented | HKCU\Software\Microsoft\Input\Settings / InsightsEnabled REG_DWORD = 0 | Stop Windows collecting typing statistics for Typing Insights. | Disabling may reset your statistics. |
| cloud | implemented | HKCU\Software\Microsoft\Clipboard / EnableCloudClipboard REG_DWORD = 0 | Stop syncing clipboard content across devices. | Cross-device paste will be unavailable. |
| searchmsa | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\SearchSettings / IsMSACloudSearchEnabled REG_DWORD = 0 | Exclude personal Microsoft cloud results from Windows Search. | Online documents may be harder to find. |
| searchaad | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\SearchSettings / IsAADCloudSearchEnabled REG_DWORD = 0 | Exclude work or school cloud results from Windows Search. | Workplace policy can override this. |
| speech | implemented | HKCU\Software\Microsoft\Speech_OneCore\Settings\OnlineSpeechPrivacy / HasAccepted REG_DWORD = 0 | Decline online speech recognition for this user. | May stop voice typing and other speech features. |
| searchlocal | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\SearchSettings / IsDynamicSearchBoxEnabled REG_DWORD = 0 | Hide dynamic highlights from Windows Search. | This does not turn off web results or remove search history. |
| ink | implemented | HKCU\Software\Microsoft\InputPersonalization / RestrictImplicitInkCollection REG_DWORD = 1 | Restrict collection of handwriting samples for personalization. | Ink recognition may adapt less accurately. Existing learned data may remain. |
| typingdata | implemented | HKCU\Software\Microsoft\InputPersonalization / RestrictImplicitTextCollection REG_DWORD = 1 | Restrict collection of typed text for personalization. | Personalized suggestions may be less accurate. |
| searchhistory | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\SearchSettings / IsDeviceSearchHistoryEnabled REG_DWORD = 0 | Stop saving Windows search history on this device. | Earlier searches may disappear. Restoring the switch cannot recreate history. |
| jump | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / Start_TrackDocs REG_DWORD = 0 | Stop showing recently opened items in Start and Jump Lists. | Turning this off can clear recent items. Undo restores only the preference. |
| sync-theme | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\SettingSync\Groups\Personalization / Enabled REG_DWORD = 0 | Stop syncing this Windows preference group across devices linked to this account. | Only affects Windows settings sync on supported accounts. Existing cloud copies stay intact. |
| sync-browser | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\SettingSync\Groups\BrowserSettings / Enabled REG_DWORD = 0 | Stop syncing this Windows preference group across devices linked to this account. | Only affects Windows settings sync on supported accounts. Existing cloud copies stay intact. |
| sync-access | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\SettingSync\Groups\Accessibility / Enabled REG_DWORD = 0 | Stop syncing this Windows preference group across devices linked to this account. | Only affects Windows settings sync on supported accounts. Existing cloud copies stay intact. |
| sync-windows | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\SettingSync\Groups\Windows / Enabled REG_DWORD = 0 | Stop syncing this Windows preference group across devices linked to this account. | Only affects Windows settings sync on supported accounts. Existing cloud copies stay intact. |
| sync-language | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\SettingSync\Groups\Language / Enabled REG_DWORD = 0 | Stop syncing this Windows preference group across devices linked to this account. | Only affects Windows settings sync on supported accounts. Existing cloud copies stay intact. |
| voice-off | implemented | HKCU\Software\Microsoft\Speech_OneCore\Settings\VoiceActivation\UserPreferenceForAllApps / AgentActivationEnabled REG_DWORD = 0 | Turn off voice activation for apps using Windows voice activation controls. | Wake words may stop working. This leaves microphone access unchanged. |
| feedback-off | implemented | HKCU\Software\Microsoft\Siuf\Rules / NumberOfSIUFInPeriod REG_DWORD = 0 | Request no automatic Windows feedback prompts. | Required diagnostics and error reports are unchanged. |
| lock-notify | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Notifications\Settings / NOC_GLOBAL_SETTING_ALLOW_TOASTS_ABOVE_LOCK REG_DWORD = 0 | Hide notification banners above the lock screen. | Unlock the PC to see missed alerts. |
| wer | implemented | HKCU\Software\Microsoft\Windows\Windows Error Reporting / Disabled REG_DWORD = 1 | Turn off automatic Windows Error Reporting for this user. | Microsoft receives fewer crash reports. Troubleshooting may be harder. |
| spotlight | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager / RotatingLockScreenEnabled REG_DWORD = 0 | Stop Spotlight from rotating lock screen images for this account. | The current picture may remain. Windows can still show lock screen tips. |
| preinstall | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager / PreInstalledAppsEnabled REG_DWORD = 0 | Turn off the Windows preference for suggested preinstalled apps. | Only applies to builds that use this preference. Existing apps stay installed. |
| start-offers | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager / SubscribedContent-338388Enabled REG_DWORD = 0 | Suppress suggested apps in Start on builds that use Content Delivery Manager. | Some Windows builds use a different recommendations feed. |
| settings-offers | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager / SubscribedContent-353694Enabled REG_DWORD = 0 | Turn off additional promotional content in supported Settings pages. | Other recommendations and account notices may remain. |
| contact-learning | implemented | HKCU\Software\Microsoft\InputPersonalization\TrainedDataStore / HarvestContacts REG_DWORD = 0 | Stop contact names being collected for the personal typing dictionary. | Name suggestions may become less useful. Existing dictionary entries are unaffected. |
| sync-credentials | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\SettingSync\Groups\Credentials / Enabled REG_DWORD = 0 | Turn off the Windows credentials sync preference for linked accounts. | Saved passwords may no longer follow you. Browser sync is managed separately. |
| app-location | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\CapabilityAccessManager\ConsentStore\location / Value REG_SZ = Deny | Deny location access to apps that use this account’s Windows location permission. | Maps and weather may lose local results. Device location and recovery settings stay unchanged. |
| system-activity | implemented | HKLM policy DWORD EnableActivityFeed = 0, PublishUserActivities = 0, UploadUserActivities = 0 | Disable Windows activity feed, publication and activity uploads for all users. | Timeline and cross-device history can stop. Existing history is not erased. |
| system-background | implemented | HKLM policy DWORD LetAppsRunInBackground = 2 | Deny background permission to supported Windows apps. Desktop programs are separate. | Messaging, alarms and live notifications can be delayed or lost. |
| system-diagnostic-data | implemented | HKLM policy DWORD AllowTelemetry = 1 | Limit Windows diagnostic data to the required level on supported editions. | Required diagnostics continue. Insider builds may require optional data. |

### Search

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| search-web | implemented | HKCU\Software\Policies\Microsoft\Windows\Explorer / DisableSearchBoxSuggestions REG_DWORD = 1 | Disable recent Explorer search suggestions. Some Windows builds also hide Bing web results. | This is a user policy. It cannot guarantee local-only results in Start. |
| system-web-results | implemented | HKLM policy DWORD ConnectedSearchUseWeb = 0 | Prevent Windows Search from querying the web on supported Enterprise and Education PCs. | Online suggestions and some online results disappear. |
| system-search-location | implemented | HKLM policy DWORD AllowSearchToUseLocation = 0 | Prevent Windows Search from using location for personalized results. | Nearby search results can be less relevant. |
| system-cortana | implemented | HKLM policy DWORD AllowCortana = 0 | Disallow legacy Cortana on Windows 10. Local search remains available. | Cortana has been retired. The policy has no effect if it is absent. |

### Services

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| system-telemetry-services | implemented | Service Control Manager startup disabled for DiagTrack, dmwappushservice | Disable startup for the connected experiences and WAP push routing services. | Diagnostics and mobile device management can fail. Only available on unmanaged PCs. |
| system-indexing | implemented | Service Control Manager startup disabled for WSearch, SysMain | Disable launch of Windows Search and SysMain at startup or on demand. | Search, Outlook and app launches may become slower. Avoid on hard disks. |
| system-diagnostics | implemented | Service Control Manager startup disabled for DPS, WdiServiceHost, WdiSystemHost | Disable the diagnostic policy service and its two troubleshooting hosts. | Automatic network repair and Windows troubleshooters may stop working. |
| system-diagtrack | implemented | Service Control Manager startup disabled for DiagTrack | Disable the Connected User Experiences and Telemetry service at next boot. | May affect diagnostic reports and compatibility assessments. |
| system-wap | implemented | Service Control Manager startup disabled for dmwappushservice | Disable the device management push routing service on unmanaged PCs. | Can interfere with future device enrollment or configuration. |
| system-pca | implemented | Service Control Manager startup disabled for PcaSvc | Disable automatic checks for application compatibility problems. | Older games and installers may lose compatibility fixes. |
| system-sysmain | implemented | Service Control Manager startup disabled for SysMain | Disable automatic memory preloading of frequently used apps. | Can increase loading times, particularly on hard drives. |
| system-wsearch | implemented | Service Control Manager startup disabled for WSearch | Disable the indexing service for file and email search. | Searching can become slow or incomplete, including in Outlook. |
| system-dps | implemented | Service Control Manager startup disabled for DPS | Prevent the Windows problem-detection service from starting. | Windows may no longer identify or fix network problems. |
| system-wdi | implemented | Service Control Manager startup disabled for WdiServiceHost | Prevent the local service diagnostics host from starting. | Some troubleshooters may fail. |
| system-wdisystem | implemented | Service Control Manager startup disabled for WdiSystemHost | Prevent the local system diagnostics host from starting. | System troubleshooting scenarios may fail. |
| system-maps | implemented | Service Control Manager startup disabled for MapsBroker | Disable startup of the downloaded maps manager. | Offline map applications can lose access to saved maps. |
| system-printnotify | implemented | Service Control Manager startup disabled for PrintNotify | Disable the printer notifications and extension service. | Printer-specific dialogs may no longer work. |
| system-qwave | implemented | Service Control Manager startup disabled for QWAVE | Disable the quality service used by some audio and video streaming applications. | Streaming quality and app-managed traffic priority can suffer. |
| system-sharing | implemented | Service Control Manager startup disabled for SharedAccess | Disable startup of the Windows connection-sharing service. | Breaks mobile hotspots and may disrupt virtual networks. Avoid if sharing this connection. |
| system-ssdp | implemented | Service Control Manager startup disabled for SSDPSRV | Disable discovery of UPnP devices on the local network. | Casting, network discovery and UPnP hosting can fail. |
| system-upnp | implemented | Service Control Manager startup disabled for upnphost | Disable hosting of local Universal Plug and Play devices. | Media devices may no longer discover this computer. |
| system-insider | implemented | Service Control Manager startup disabled for wisvc | Disable the service used for Windows Insider enrollment. | Can interfere with preview builds. Leave unchanged if enrolled. |
| system-fax | implemented | Service Control Manager startup disabled for Fax | Disable Windows fax sending and receiving services. | Windows fax features will stop working. |
| system-tablet | implemented | Service Control Manager startup disabled for TabletInputService | Disable legacy touch keyboard and handwriting service startup. | Touch and pen input can fail. Requires a working physical keyboard. |

### Startup

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| start-discord | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run / Discord REG_BINARY approval state 3 and timestamp | Stop Discord from starting with Windows for this account. | Applies at next sign-in. Messages and updates may wait until the app opens. |
| start-steam | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run / Steam REG_BINARY approval state 3 and timestamp | Stop Steam from starting with Windows for this account. | Applies at next sign-in. Messages and updates may wait until the app opens. |
| start-spotify | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run / Spotify REG_BINARY approval state 3 and timestamp | Stop Spotify from starting with Windows for this account. | Applies at next sign-in. Messages and updates may wait until the app opens. |
| start-epic | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run / EpicGamesLauncher REG_BINARY approval state 3 and timestamp | Stop Epic Games from starting with Windows for this account. | Applies at next sign-in. Messages and updates may wait until the app opens. |
| start-battle | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run / Battle.net REG_BINARY approval state 3 and timestamp | Stop Battle.net from starting with Windows for this account. | Applies at next sign-in. Messages and updates may wait until the app opens. |
| start-riot | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run / RiotClient REG_BINARY approval state 3 with timestamp | Stop Riot Client from starting with Windows for this account. | Applies at next sign-in. Messages and updates may wait until the app opens. |
| start-gog | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run / GOG Galaxy REG_BINARY approval state 3 with timestamp | Stop GOG Galaxy from starting with Windows for this account. | Applies at next sign-in. Messages and updates may wait until the app opens. |
| start-ea | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run / EADesktop REG_BINARY approval state 3 with timestamp | Stop EA app from starting with Windows for this account. | Applies at next sign-in. Messages and updates may wait until the app opens. |
| start-zoom | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run / Zoom REG_BINARY approval state 3 with timestamp | Stop Zoom from starting with Windows for this account. | Applies at next sign-in. Messages and updates may wait until the app opens. |

### Storage

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| sense | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\StorageSense\Parameters\StoragePolicy / 01 REG_DWORD = 0 | Stop Storage Sense from automatically cleaning up files for this account. | Temporary files can accumulate. This does not change manual cleanup. |
| system-ntfs-short | implemented | fsutil 8dot3name set 1 | Stop generating new 8.3 aliases on NTFS volumes. Existing names remain. | Older programs and uninstallers may fail. Restoring cannot create missing aliases. |
| system-ntfs-access | implemented | fsutil behavior set disablelastaccess 1 | Use the NTFS manual mode that suppresses last-access timestamp updates. | Backup and cleanup tools may rely on these timestamps. Restart may be required. |
| optimize-drive | implemented | System defrag.exe /O with one fixed volume letter | Windows selects optimization according to media. | High disk activity and possible heat. |

### System

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| signinapps | implemented | HKCU\Software\Microsoft\Windows NT\CurrentVersion\Winlogon / RestartApps REG_DWORD = 0 | Stop Windows reopening restartable apps when you sign in. | Save work before signing out. Reopen apps yourself. |

### Taskbar

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| align | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / TaskbarAl REG_DWORD = 0 | Position icons on the Windows 11 taskbar. | Moves the Start button too. |
| view | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / ShowTaskViewButton REG_DWORD = 0 | Hide the Task View button on the taskbar. | Win + Tab still opens Task View. |
| seconds | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / ShowSecondsInSystemClock REG_DWORD = 0 | Show only hours and minutes in the taskbar clock. | Extra clock updates can use battery power. |
| badges | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / TaskbarBadges REG_DWORD = 0 | Hide unread counts and badges on taskbar icons. | Off can make unread messages easier to miss. |
| multi | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / MMTaskbarEnabled REG_DWORD = 0 | Show the taskbar on your primary display only. | Only relevant when using multiple displays. |
| search | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Search / SearchboxTaskbarMode REG_DWORD = 0 | Choose a compact search entry or hide it. | Press the Windows key to search at any time. |
| combine | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / TaskbarGlomLevel REG_DWORD = 0 | Control grouping of open windows. | Separate buttons can fill the taskbar quickly. Requires a supported build. |
| widgets | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / TaskbarDa REG_DWORD = 0 | Hide the Widgets button on the Windows 11 taskbar. | The panel may still open with Win + W. Policy can override this. |
| recommend | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / Start_IrisRecommendations REG_DWORD = 0 | Hide tips, shortcuts and app promotions in Start. | Requires a Windows build that supports personalized recommendations. |
| flash | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / TaskbarFlashing REG_DWORD = 0 | Stop supported taskbar icons flashing for attention. | You may miss important reminders. |
| last-window | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / LastActiveClick REG_DWORD = 1 | Click a grouped taskbar icon to switch directly to its last active window. | Clicking a group can skip the thumbnail chooser. Some taskbar versions ignore this preference. |
| clock-detail | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / ShowSecondsInSystemClock REG_DWORD = 1 | Include seconds beside hours and minutes in the taskbar clock. | More frequent clock updates can slightly increase battery use. |
| taskbar-center | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / TaskbarAl REG_DWORD = 1 | Move Start and pinned apps to the center of the Windows 11 taskbar. | Icon positions shift as you open more apps. |
| system-widgets-panel | implemented | HKLM policy DWORD AllowNewsAndInterests = 0 | Turn off the entire Widgets experience, including the taskbar feed and Win + W. | This applies to everyone. News, weather and other widgets will be unavailable. |

### Visuals

| ID | Status | Target | Expected effect | Risk |
|---|---|---|---|---|
| glass | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize / EnableTransparency REG_DWORD = 0 | Use solid backgrounds in supported Windows menus and panels. | Windows menus and panels will use solid backgrounds. |
| animate | implemented | HKCU\Control Panel\Desktop\WindowMetrics / MinAnimate REG_SZ = 0 | Skip minimize and restore animations. | Turning animations off makes transitions abrupt. |
| drag | implemented | HKCU\Control Panel\Desktop / DragFullWindows REG_SZ = 0 | Show an outline while dragging a window. | Off shows an outline on supported desktops. |
| menus | implemented | HKCU\Control Panel\Desktop / MenuShowDelay REG_SZ = 100 | Open classic submenus after 100 ms. | Short delays can open menus accidentally. |
| shadow | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / ListviewShadow REG_DWORD = 0 | Remove the shadow behind desktop icon labels. | Disabling shadows can make labels harder to read. |
| taskanim | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / TaskbarAnimations REG_DWORD = 0 | Skip taskbar animations when windows open and close. | Some Windows builds follow global animation settings instead. |
| apps | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize / AppsUseLightTheme REG_DWORD = 0 | Choose colors for apps that follow Windows. | Some apps use their own theme. |
| system | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize / SystemUsesLightTheme REG_DWORD = 0 | Set the appearance of Start and the taskbar. | May affect accent color visibility. |
| accent | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize / ColorPrevalence REG_DWORD = 0 | Use the standard taskbar color instead of the selected accent color. | Requires a compatible dark Windows theme. |
| shake | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / DisallowShaking REG_DWORD = 1 | Keep other windows visible when you shake a title bar. | Shaking a title bar will no longer minimize other windows. |
| peek | implemented | HKCU\Software\Microsoft\Windows\DWM / EnableAeroPeek REG_DWORD = 0 | Stop previewing the desktop when hovering over Show desktop. | Only affects shells supporting Peek. The Show desktop button still works. |
| instant | experiment | HKCU\Control Panel\Desktop / MenuShowDelay REG_SZ = 0 | Remove the hover delay on classic Windows submenus. | Menus can open unintentionally. Changes only classic menu timing. |
| alttab | implemented | HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced / MultiTaskingAltTabFilter REG_DWORD = 3 | Show windows only in Alt-Tab, without individual browser tabs. | Use the browser to switch tabs. Browser support varies. |
| title-accent | implemented | HKCU\Software\Microsoft\Windows\DWM / ColorPrevalence REG_DWORD = 1 | Use the Windows accent color on supported title bars and window borders. | Apps with their own window frames may ignore this setting. |
| wallpaper-quality | implemented | HKCU\Control Panel\Desktop / JPEGImportQuality REG_DWORD = 100 | Use maximum JPEG quality the next time Windows imports a desktop wallpaper. | Larger cached images can use more disk space. Existing wallpaper is unchanged. |
| text-size | implemented | HKCU\Software\Microsoft\Accessibility / TextScaleFactor REG_DWORD = 110 | Set Windows text size to 110% without changing display resolution. | This can reduce text size if you already use a larger setting. Some labels may wrap. |
