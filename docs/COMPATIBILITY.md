# Target and compatibility matrix

All Windows and hardware rows below are targets, pending real-machine acceptance. The supplied test environment is Linux with 64-bit Wine 10.

| Target | What NVME does | Limit |
|---|---|---|
| Windows 11 x64 | Primary desktop, installer, user preferences and power APIs | Effective preferences depend on build, edition, policy and OEM |
| Windows 10 22H2 x64, build 19045 | Common preferences and power API paths | Windows 11-only entries are gated where identified. Use a supported security update channel |
| Timer check | Tests supported extra requests in NVME | A system reading can differ from application wake times. Windows may ignore requests while minimized |
| HPET | Only a single present ACPI PNP0103 device with a supported state | Protected hardware, errors or ambiguity can prevent changes |
| Hyper-V | Optional hypervisor feature when available and eligible | Edition, VBS, management, VM activity and servicing can block changes. A running hypervisor is reported separately |
| Older Windows, x86, ARM64 | Outside the release target | Setup checks 64-bit support and minimum build. No native ARM package |
| Standard user | Local scan, allowed HKCU writes, permitted scheme operations, recovery | Group Policy and access controls can block them. Detection is conservative and cannot enumerate all managed-device rules |
| Administrator | UAC for setup, security checks, checkpoint, Extreme, Defender and Game QoS transactions | Run the desktop normally for user changes. Alternate credentials never select a new tuning account |
| AMD, Intel, SMT, hybrid, multi-group | CPU topology, logical processors and Windows CPU-set/cache domains when available | No inferred CCD pinning, process priority changes or automatic class-specific policies |
| Radeon iGPU and a later discrete GPU | Adapter enumeration, refresh and active scanout paths, PDH load sample, shared/dedicated usage when available | No renderer attribution, no VRAM budget guarantee. Rescan in the same window for change reporting |
| NVIDIA, AMD and Intel drivers | PnP IDs, package details, signature reports, Windows Update matches | No third-party package selection, automated replacement, guaranteed inbox classification or automatic OEM validation |
| Laptops, Modern Standby, custom schemes | Active-plan copy, stored AC values, independent comparison, AC activation guard | Windows can block scheme creation or ignore values. No additional base fallback or guaranteed CPPC range detection |
| NVMe, SATA SSD, HDD | Disk type and health via Windows providers, free space, power controls | HIPM/DIPM refers to compatible SATA links. HDD head parking, NVMe controller states and write-cache flushing are left alone |
| Ethernet, Wi-Fi, VPN, offline | IPv4 route and DNS information, installed driver properties, QoS list, wireless details reported by Windows | WLAN data depends on language, location permissions and driver. No bandwidth stress test, router or adapter edits |
| Display, sound, game capture | Display timing, input, USB and audio inventory, recording preferences | No custom mode changes, live temperatures, polling-rate claims or click-to-photon measurements |
| Protected game processes | Name matching and temporary plan sessions | No process handles for invasive tuning. Package names can change. Windows edition Minecraft is the built-in target |
| Startup | Nine known per-user startup registrations | Other names, scheduled tasks, service launches and unsupported approval formats are skipped |
| Games | Four supported Windows game executables | Requires a unique local executable. Store packages and custom game folders may go undetected |
| Power plan rater | 13 AC indices per enumerated plan | Some devices expose only one scheme or omit EPP. Partial values show without a score |
| Security | Microsoft Defender in active mode and the built-in Windows PowerShell Defender module | Other antivirus products, policy, and tamper protection can block a request |
| Game QoS | NetQos module and administrator confirmation | ActiveStore rules match file names. A matching game installation is optional. Verification covers the local policy only |
| All-user preferences | Personal Windows PC with administrator approval, edition checks and matching templates where required | Domain join, detected management, access restrictions or existing policy can limit changes. A template alone cannot establish support in the installed app. |
| Services | Installed Windows service and supported startup type | Missing services and incomplete groups are skipped. Startup mode and running state are different. |
| Storage | Fixed drive letter for optimization, NTFS volume and supported existing modes for NTFS controls | Windows chooses the operation. Lost timestamps and omitted short names cannot be recovered by restoring the mode. |
| Integrated Copilot | Original Windows 10 or 11 pane, required update, supported edition and template, writable user policy | Deprecated policy. Standalone Copilot stays installed. |
| Checkpoints | Built-in Windows PowerShell and System Restore | Requires administrator approval. Windows can decline or rate-limit creation |
| Missing CIM, PowerShell, PDH or Windows Update | Independent availability reports, native settings remain accessible when supported | Some inventories may be empty. No assumption that absent readings equal zero |

Network access is optional. The desktop has no mandatory third-party runtime. Direct recording requires a separately installed compatible PresentMon console. The text UI is English and uses Unicode. Real high-DPI, mixed monitor, assistive technology and localized Windows checks remain open.
