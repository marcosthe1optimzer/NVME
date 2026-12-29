# Operating boundaries

**Test the preview on a disposable system first.** No code-signing key was available. The SHA-256 list identifies the provided files, without authenticating the publisher. No antivirus exclusions, hidden tasks, kernel changes, unsigned drivers or firmware writes are used.

## Before applying

Make a backup of important files. Recovery can create and verify an optional Windows restore point on supported systems. Take note of the existing active plan. Keep other tuning tools closed while testing and avoid simultaneous logins for the same account. Review each item. Registry rollback restores preferences, but Windows may discard clipboard history, learned suggestions or recent-item history after a setting changes. These contents cannot be reconstructed from a preference snapshot.

The fourteen advanced options cover instant submenus, CPU ramp-up, aggressive boost, a 100% minimum processor state, core parking, PCIe link power, disk timeout, SATA link power, USB suspend, Wi-Fi power, sleep timeout, display timeout, windowed game optimizations and variable refresh rate. Display changes can cause flicker or stuttering. Check for screen burn-in risk before changing display timeouts. They can increase power draw, heat, fan activity or resume issues. Some apply only to specific buses or platforms. A visible Windows policy can still be ignored by firmware. Test one at a time on AC and monitor with supported hardware tools. If a PC becomes unstable, stop the workload and restore the prior plan. Never disable thermal protection.

## Machine changes and timers

Treat HPET and Hyper-V as separate administrator experiments. Leave them alone on a managed or shared system or a computer needed for virtualization. Changing a timer device can cause stability or audio problems. Removing the optional Hyper-V hypervisor feature can interrupt virtual machines and dependent applications. Do not change Windows security to get around a blocked review. The app never forces a device transition or restarts the PC. A disabled feature, HPET device state and the Windows timer source are separate concepts.

Use Extreme → Review restore on the same machine, restart if required and check the status again. Undo batches is for user selections and power changes. Uninstall preserves any system recovery records. If a record cannot be read or restored, stop, check the precise device state in Device Manager or feature state in Windows Features and use your prior backup or administrator support. Leave unrelated devices alone.

A timer request can increase power consumption. Reset it or exit NVME when finished. It is never installed as a service or applied at startup. The clock badges describe specific mechanisms. They do not imply a faster PC overall.

## Scope and trust

- Local files inherit the Windows user profile directory's access controls. Treat recovery records as sensitive local files. The app cannot authenticate an edited history file. Never import someone else's history.json. Profile sharing uses only validated lists of built-in IDs.
- The admin security dialog reads configured values for UAC, Secure Boot and memory integrity. Defender and firewall reports depend on installed Windows modules. Unknown does not mean disabled. Leave all of these protections enabled.
- Updates and network probes are user initiated. There is no remote upload of diagnostics. Windows tools and optional third-party software have their own data handling. Review ZIP contents before sharing. Do not share raw captures or CLI history publicly.
- No driver removal, automatic app removal, global hub edits, boot timers, CPU voltage changes, protection suppression, global DSCP overrides, NIC resets or automatic service shutdown. No DLL injection, simulated player input or protected game-file access.
- Only the user-selected game names are watched during a session. There is no background recovery service. Use Recovery after a crash. The repeat check is name-based and launcher gaps longer than the grace period can end the session.

## Recovery exceptions

If the original active scheme disappeared, Recovery can offer Use Balanced. NVME verifies the original is missing, the NVME scheme is active and Windows Balanced is present. When the owned scheme is missing or was renamed, NVME can refuse edits and removal. Do not delete unrelated plans to clear a warning. Preserve the journal and inspect the precise affected entries. An interrupted clone between duplication and tagging may need manual reconciliation. Restoration can also be blocked by newly enforced policy, a damaged journal, a missing parent key or disk failure.

Cleanup is an independent file operation. It checks filename, age, reparse flags, size and modification time, then attempts a non-overwriting move. This does not prove a file is unneeded. Close other applications before moving files. Keep the quarantine folder until restoration is complete.

## Administrator controls

Defender requests are restricted to individual protection increases, three reversible scheduling choices, scans and signature updates with a separate confirmation. Saved preferences persist. NVME has no protection rollback or exclusion writer. Real-time scans can increase disk, CPU and heat. Active Defender mode and readable prerequisites are required. A successful scan request cannot establish the absence of malware.

Game QoS applies outbound DSCP 46 in ActiveStore for an explicit, fixed executable name on all profiles until Windows restarts. Matching traffic may receive priority only on cooperating networks. Avoid applying the rule without permission on a managed network. A per-game random policy name is recorded under HKLM alongside the machine recovery records. A stale record can remain after restart. NVME replaces it only when a fresh inspection permits a new rule.

## Windows references

- https://learn.microsoft.com/powershell/module/defender/set-mppreference
- https://learn.microsoft.com/powershell/module/defender/get-mpcomputerstatus
- https://learn.microsoft.com/powershell/module/netqos/new-netqospolicy
- https://learn.microsoft.com/powershell/module/netqos/get-netqospolicy
- https://learn.microsoft.com/powershell/module/netqos/remove-netqospolicy

- [Windows timer requests and application scope](https://learn.microsoft.com/en-us/windows/win32/api/timeapi/nf-timeapi-timebeginperiod)
- [Windows menu, hover and keyboard timing](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-systemparametersinfow)
- [Optimizations for windowed games](https://support.microsoft.com/en-us/windows/hardware/display-graphics/optimizations-for-windowed-games-in-windows-11)
- [PnPUtil device commands](https://learn.microsoft.com/en-us/windows-hardware/drivers/devtest/pnputil-command-syntax)
- [Hyper-V compatibility and optional feature](https://learn.microsoft.com/en-us/troubleshoot/windows-client/application-management/virtualization-apps-not-work-with-hyper-v)

## Device settings outside batch recovery

Use these only on a personal PC you administer. Review each choice individually. The system controls can affect every user. Existing management, access restrictions or unrecognized data can block a change. Recovery → System settings opens the saved controls under Optimize → NVME. Reversing a setting cannot restore data deleted by Windows, such as Recall snapshots or clipboard history. Setup and uninstall leave changes and recovery data in place.

Services remain running until they exit or Windows shuts down. Disabling startup can break search, accessibility, connection sharing, troubleshooting or game synchronization. Keep Windows Update and its repair services available. The peer-sharing preference is independent of service startup. Disk maintenance and NTFS mode changes have no established gaming benefit. Leave the defaults if unsure. Refer to SCREENSHOT-SETTINGS.md for scope and individual risks.
