# NVME 1.5.4 — Windows optimizer preview

**Unsigned preview for Windows 11 x64 and compatible Windows 10 22H2 x64 PCs.** The Windows app ran in an isolated Wine environment. Native installation, hardware settings and live games still need Windows testing. Use a disposable Windows PC or VM for the first trial. Leave Windows security protections enabled. If Windows blocks a file, stop and check its origin.

## First three steps

1. **Install** with NVME-Setup.exe. Setup requests administrator approval, offers an empty folder on a local fixed drive (Program Files by default) and creates a Start menu entry. The desktop shortcut is optional. For a portable trial, start NVME.exe directly. Launch the main app normally. Direct administrator launch shows a read-only security report. Extreme requests approval separately for each machine change.
2. **Wait for the initial scan.** Home and Diagnostics show this PC’s status. Connect AC power for plan activation. For an extra checkpoint, use **Recovery → Restore point**. NVME requests administrator approval and verifies the new record. Windows can decline if protection is off or another checkpoint was made recently.
3. **Select and apply.** Choose settings in Optimize or Conveniences or select a profile. Open **Review changes**, check the before and after values, then click **Apply reviewed changes**. NVME saves the original values, applies the changes and checks them. Use **Recovery → Undo last batch** to reverse the last batch.

Setup, launch, scans and previews apply no optimizations. The standard app works offline. No account, Go toolchain, browser runtime or separate CLI is required for the desktop interface.

## Reading the cards

- Hover the triangle for the tradeoff. The thermometer explains potential heat and affected components. Gray means no extra heat is expected. Orange means a setting could raise temperature. These estimates do not come from sensors.
- Hover 👀 to see **Privacy boost**. A marked choice can reduce a particular exposure, such as recording or cross-device sharing. It cannot guarantee privacy. Changing history settings can permanently clear history.
- **Saved** gives the stored preference. **Live** gives a reading from the Windows desktop session. Both appear if they disagree. **No saved value** means Windows returned no explicit preference. An unconfirmed value is never assumed to be off.
- **Set to** queues a target. **Queued · Remove** takes it out of the batch. The card keeps showing the detected value. The pink switches in Review control batch membership. **Already set** can come from Windows or a different tool. Only NVME changes have NVME backups.
- **All** includes existing settings from the first visit. **Available** filters to editable choices. **Applied** checks the latest values against each target. **NVME** finds saved recovery records. Returning to the app rechecks the relevant settings when idle. You can also use **Rescan**. A changed starting value can remove a queued item.
- Service cards separate startup mode from current activity. A service with disabled startup can keep running. A partially matched service group stays outside Applied. Firewall policy, live API, service state and the active network profile can disagree. An unverified runtime appears as Unknown.

## Display, mouse and keyboard in 1.5.4

- Press **Ctrl+F** to reach the current page’s field, including a field below the visible list. Spaces are ordinary text. **Escape** clears an ordinary filter. Games and Benchmarks keep your draft unless you press Escape while editing that field or use the clear button.
- Use **Tab** and **Shift+Tab** to move the focus outline through controls in either direction. Use **Enter** or **Space** to activate a focused control. Manual scrolling releases keyboard focus. Drag either scrollbar, including the narrow rail beside the sidebar.
- Activate a card to see the warning, heat, privacy and timing details. Tab through the icons or hover to see each explanation. **Escape** closes details and returns to the original control when it still exists. If the control disappears, Enter and Space wait for a fresh selection. Tab and Shift+Tab continue from the nearest remaining controls in the old order.
- **Queued** indicates a staged setting. Review it before applying. On Games, **Watching** and **Ignored** indicate which processes a temporary power session will watch.
- On **Benchmarks**, the capture game selector keeps focus as the game name changes. Press Enter again to cycle to the next game. Capture requires its own button and confirmation.
- **Drivers** groups exact duplicate inventory records into one row with a count. Distinct packages stay separate even without a device ID. Under Inactive, a package without a known device state can represent an unmatched inventory record.
- Windows **Text size** enlarges the whole NVME interface, including controls. NVME combines it with display scaling. When you resize or snap the window, the layout reduces zoom as needed to keep the controls visible. Widen the window to restore your preferred size. Restoring the window rechecks the available space, including space reserved for the taskbar. Minimizing still cancels a running timer test.
- Windows contrast themes automatically change the colors of text, controls, icons and selections. NVME reads the system palette and leaves your Windows theme intact. Cards in a contrast theme show **At target** when confirmed and **Differs** when saved and live values conflict.
- When a long tooltip shows **F1 · More**, keep the pointer or keyboard focus on the control and press **F1** for the next part. Press F1 on the final part to start over.
- The app records names, roles and states for many controls in memory. Screen reader support still needs a Windows UI Automation provider.

## NVME 1.5 controls

NVME includes 158 selectable tuning actions. Availability depends on the Windows build, account, installed apps, hardware and policy. Another 37 device settings require separate administrator review. These and the Network and Security actions stay outside profiles.

- **Optimize** groups Privacy, AI, Search, Games, Input, Graphics, Storage and Services. Look for a warning on every card. The legacy Copilot controls apply to the integrated panel or taskbar shortcut. Standalone Copilot stays installed. Search for the service name or a familiar label from the screenshots. All is selected when you first open this tab.
- **Optimize → Services** offers individual startup changes and groups for diagnostics, indexing and telemetry. Running services continue until shutdown. Disabling them can disrupt search, troubleshooting, networking or accessibility. A lower service count does not establish better performance.
- **Cleanup → Drives & storage** offers automatic Storage Sense cleanup preferences, Windows optimization for a selected fixed volume and two independent NTFS controls. Disk maintenance has no undo. Restoring the NTFS settings cannot recreate missing short names or timestamps.
- **Network → Peer sharing** disables peer exchange for Delivery Optimization on supported editions. Update downloads and repair services stay available.
- **Restore all-user settings** on their original cards or follow Recovery → System settings to Optimize → NVME. Each Restore requires administrator review. Changing Recall policy can permanently delete saved snapshots. Reversing the policy cannot recover them. Windows may require a restart to honor a change. A verified value alone cannot confirm the effective behavior of an app.

- **Conveniences** groups Explorer, taskbar, input and visual preferences. Show hidden files sets the ordinary hidden-file preference and leaves the protected system-file setting alone. Opposite choices cannot be submitted together. Restore a previously applied opposite choice in Recovery first. Explorer or text settings can take effect at the next sign-in.
- **Power → Power plan rater** compares the 13 AC values in the table below. Expand any plan to see its stored indices, targets and points. Only an exact match earns 100. Changing a name cannot change the score. Missing or unsupported readings leave the score incomplete. The score cannot predict FPS, latency, battery life or temperature.
- **Network → Game QoS** manages temporary outbound TCP and UDP DSCP 46 rules for Fortnite, Roblox, Counter-Strike 2 and VALORANT. Matching uses an executable name on all profiles and for all users, including later installs. Any app with that name matches. Network equipment and other policies decide how to handle the mark. It may have no effect or affect other traffic. Each change needs administrator approval. Remove an owned rule here or restart Windows to clear temporary policies. NVME leaves conflicts alone.
- **Security** separates live Microsoft Defender status from saved preferences. Under Schedule, change low CPU priority, scheduled-only CPU throttling or the extra pre-scan update check in either direction. Normal intelligence updates continue. These preferences persist until you change them again. Protection controls are enable-only. Changes require separate administrator review and readback. Policy, passive mode, missing providers or tamper protection can block them. Controlled folder access can prevent game saves.
- **Startup** adds Riot Client, GOG Galaxy, EA app and Zoom to the five previously supported launch entries. Stopping an app at sign-in may reduce background work and delay app updates or messages. NVME checks for a recognized per-user registration and verifies its identity again before applying or restoring a change.

## Other controls

- **Startup** can stop Discord, Steam, Spotify, Epic Games and Battle.net from starting at sign-in. It looks for supported per-user Windows Run entries and changes their startup approval. Installed apps, launch commands and active processes are preserved. Store apps and scheduled tasks use different mechanisms.
- **Games and Graphics** can request a high performance GPU or turn off fullscreen optimizations separately for Fortnite, Roblox, Counter-Strike 2 and VALORANT. NVME looks for a single matching running executable, or one local install in standard folders or Windows graphics preferences. It skips ambiguous paths and conflicting compatibility flags. The detail card shows the target path. These changes take effect at the next launch. GPU selection depends on the available adapters. Fullscreen behavior depends on the game.
- **Privacy** can restrict Windows sync for five preference groups, voice activation, automatic feedback prompts and lock screen banners. These are stored preferences. Windows edition, sign-in status and app support affect their behavior. Previously synced content stays in the cloud.

Cleanup now handles a filtered set in one confirmation. Recovery can request a Windows checkpoint. Neither is part of the catalog count.

## Delay, timers and advanced settings

**Optimize → Input → Mouse hover delay** requests 0 ms. This affects hover events in apps using the Windows interval. It does not change clicks, polling rate or aim. Some apps clamp this value. You may need a fresh sign-in. If an older NVME release set 200 ms, use Undo 200 ms on the card to preserve the original recovery point before applying the new setting.

**Optimize → Delay** shows a specific opportunity to shorten a wait. The clock at the bottom of each card is green only if a supported setting has an explicit slower starting value. Hover or open the card for the scope. Gray means no verified reduction from the current setting. Recheck after applying. A shorter hover interval or key repeat cannot establish a faster first click, first keypress or game response. Windowed optimizations may reduce frame latency only when a compatible DX10/11 game switches presentation modes.

**Timers → Test resolution** compares the default with the supported requests among 1, 2 and 4 milliseconds. Keep NVME visible and idle. NVME measures a one-millisecond wait 96 times per candidate in four rounds, discarding warm-ups. The best result has the smallest 95th percentile absolute error from 1 ms. Within 0.05 ms of the best result the default wins, followed by the coarsest candidate. Repeat if results vary. The optional system snapshot is a separate reading.

**Select best** uses the recommendation inside NVME until Reset or exit. Default adds no request. Windows can ignore timing requests while the window is minimized. A finer period can use more power and raise temperatures. This test does not set a game timer or measure network delay, FPS or input lag. A canceled or failed test cannot be selected.

**Extreme** offers 15 advanced settings, including CPU ramp-up, boost mode, core parking, display preferences and instant submenus. These stay out of the built-in presets. Pick one and use Review changes. New preferences also cover mouse hover timing, restartable apps, folder restoration at sign-in, title bar shake and Desktop Peek. Choose only one submenu target and one boost mode. Restore a prior choice in Recovery before switching.

**HPET and Hyper-V** have separate system controls at the top of Extreme. Keep defaults unless testing a specific problem. Save work and make a backup first. Review disable requests administrator approval, checks the current state again and displays a separate confirmation. Neither operation is part of a profile. HPET targets one recognized ACPI device only. Timing or audio can regress. Hyper-V targets the optional hypervisor feature. VMs, Sandbox, Docker or WSL 2 can stop working. Other Windows components may keep a hypervisor active. Security, policy or unknown state can block the operation. Neither operation is a proven gaming speedup.

**Restore HPET and Hyper-V changes in Extreme** with Review restore. Restart when Windows requests it, rescan and check the device or feature again. Recovery links back to Extreme for these separate records. Do this before uninstalling. If a feature was already off, NVME has no original On state to restore. Setup and uninstall leave these states and their recovery records alone.

## Other controls

- Drivers shows detected display vendors and separates inactive records. Rescan after a hardware change. Diagnostics lists Windows firewall profile state separately from network usage. A conflict between providers is shown as Unknown.
- Windowed optimizations and variable refresh edit separate DirectX preferences. Restart the game to test. Windows may ignore settings on unsupported hardware. Keyboard accessibility shortcuts only change the hotkey flag. Settings may require sign-out to take effect.
- Missing ordinary preference values are shown as Not configured. An empty preference key can remain after undo. A policy, ambiguous stored value or provider failure can still prevent editing.
- Icons are original high-resolution illustrations. The eyes show Privacy boost. Heat indicators describe expected impact.

## Power and games

**Power → Review max plan** prepares a copy named NVME // MAX PERFORMANCE or tunes your existing verified NVME copy. It stages supported differences from the following targets in the original comparison order. Check skipped items in Review. Use Activate separately. Only the copy's plugged-in settings change. Battery settings and the original scheme remain intact. Windows may reject a setting or ignore it on your hardware.

| AC setting | Index | Points on an exact match |
|---|---:|---:|
| Maximum CPU percentage | 100 | 16 |
| Energy performance preference | 0 | 14 |
| Boost mode | 2 | 14 |
| Performance increase policy | 2 | 12 |
| Minimum CPU percentage | 100 | 10 |
| Minimum unparked percentage | 0 | 8 |
| PCIe link power management | 0 | 6 |
| Disk idle seconds | 0 | 3 |
| SATA link power management | 0 | 4 |
| USB selective suspend | 0 | 5 |
| Wireless savings | 0 | 4 |
| Idle sleep seconds | 0 | 2 |
| Display timeout seconds | 0 | 2 |

These weights emphasize CPU policies and reflect a scoring choice. A zero minimum unparked percentage allows Windows to park cores. The separate 100% unparked experiment will score differently. High clocks can increase heat or reduce thermal headroom. Sleep and display timeouts of zero keep the PC and display awake on AC and can increase OLED burn-in risk. Compare repeated runs in Benchmarks before deciding what performs best on a particular PC.

Use **Activate** for a persistent switch. For temporary use, start on the original plan, launch a supported game normally, then choose **Games → Use only while gaming**, select matching processes and start a session. Leave NVME open. It checks process names and requests restoration roughly 15 seconds after the last match disappears. An AC disconnect also triggers restoration. A crash requires Recovery on the next launch. A matching name can include an unrelated process. Do not change plans while benchmarking.

The Fortnite page preserves stretched resolution, render scale, cap and borderless mode. Profiles do not change network, BIOS, driver or protection settings. Lowest Input Latency affects Windows pointer and recording preferences. Many games use raw input. For Maximum FPS, use the separate Uncapped comparison tag only if your test is actually uncapped.

## Restore, repair and uninstall

- **Recovery → Restore** reverses one item. **Undo last batch**, **Undo batch** and **Undo batches** use the saved values, newest changes first. The app checks current values before writing. If recovery is interrupted, reopen under the same account, rescan and resolve outstanding entries before applying anything else. Keep the NVME data directory.
- If another tool changes a value, NVME leaves it alone. **Keep current** releases the reviewed entry after rechecking that value. If the original power plan disappeared, **Use Balanced** can switch to the built-in Windows Balanced plan after confirmation, only when the source is confirmed missing and Balanced is available. Ambiguous or inaccessible states remain unresolved.
- To remove just the owned plan, restore the previous plan, undo AC changes, then choose **Power → Remove NVME plan**. Review any other edits to the copy before deletion. Never remove your original or third-party plans. A failed naming step can leave an untagged copy. NVME refuses to delete an unverified copy.
- **Cleanup** recursively checks Local AppData Temp and eligible redirected Temp folders. Review .tmp, .temp, .log, .etl, .dmp and .cache files aged at least 24 hours, 7 days (default) or 30 days. Partial scans report errors. Check the displayed folder paths. Files can only move on the same volume. Restore redirected items before changing the Temp path. Close applications first. A confirmed move to quarantine frees **zero bytes**. Select individual files or filter by name or subfolder and use the counted Quarantine or Restore button. NVME checks each file again and skips conflicts. Restoration refuses to replace an existing file. Undo batches covers tuning batches only.
- To repair or upgrade, close NVME and rerun Setup in the same folder. To move the installation, uninstall first. Before removing it, review Optimize → NVME, Extreme and Game QoS, then restore settings and quarantined files for each affected user. Windows Settings → Apps → Installed apps → NVME → Uninstall offers to reopen the app for review. Choose Recovery in the app and run uninstall again afterward. Removing the program alone leaves applied changes, power plans and per-user data intact.

## Local files and measurements

The app stores history.json, profiles you export separately, runs.json, optional captures and Quarantine under or alongside your chosen storage. The default data directory is %LOCALAPPDATA%\NVME. History may contain game paths and hashes of startup commands. Keep it private. Diagnostics → Redacted ZIP exports counts and action states only. Raw CLI output, captures and custom notes may contain identifiers. No telemetry service, task, overlay or auto-start helper is installed.

Network → Connection → Measure latency sends eight ICMP probes per available destination to the IPv4 gateway and 1.1.1.1. Windows Update driver checks and Defender intelligence updates can use the network. These actions request consent. Review network filtering before interpreting loss. NVME does not install drivers.

In Benchmarks, import a PresentMon CSV containing one application and swap chain. For optional live capture, a compatible PresentMon console must already exist at %ProgramFiles%\PresentMon\PresentMon.exe and the current user needs ETW access. Use CSV import if access is denied. There is a ten-second lead-in and a sixty-second capture window. Record matching route, game version, render mode, resolution, scale, temperature and cap. Choose Warm-up for excluded practice runs. Alternate A and B at least three times each. Verify current display, plan and driver when importing historical data. Keep leaves the settings as they are. Revert last batch undoes the newest active NVME batch, which may differ from a historical run.

## Building from source

Use Windows x64, Go 1.26.4, NSIS 3.11 and PowerShell 5.1 or 7. From the extracted source directory run `./Build-Windows.ps1`. The script uses the bundled dependency and icon/manifest resources, runs tests including an isolated disposable registry key, runs vet and writes unsigned files and SHA-256 checksums under release/1.5.4. No production settings are used by those tests. Pass -MakeNSIS with the full compiler path for a custom NSIS installation.

The full bundle includes docs/TEST-REPORT.md, docs/COMPATIBILITY.md, docs/COMPETITOR-MATRIX.md, docs/coverage.json, architecture and safety notes, screenshots, licensing notices and the MIT license. For read-only JSON, use NVME-CLI.exe with diagnose, profiles, tweaks or plan followed by an optional profile ID. The desktop app handles writes.
