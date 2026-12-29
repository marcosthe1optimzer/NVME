# NVME 1.5.4 verification

## Public source import

[Pull request #1](https://github.com/marcosthe1optimzer/NVME/pull/1) includes the driver and diagnostics row metadata and regression coverage. The [first hosted run](https://github.com/marcosthe1optimzer/NVME/actions/runs/52476219777) passed Linux race tests, Windows x64 tests with and without desktop fixtures, and the NSIS package build. The workflow runs again on each pull request update. Consult the checks on the exact commit you intend to use.

Local checks on the imported code under Wine passed 23 desktop tests with the two fixture-only tests skipped, then all 25 with fixtures enabled. The expanded rendering fixture checked replacement startup entries, duplicate drivers, focus after reordering and an empty inventory. The CLI returned 158 unique entries and six profiles. Catalog titles, categories, descriptions and warnings matched the coverage file. The installer payloads, offline guide and license files matched the build inputs.

These checks do not exercise a physical GPU, interactive Windows setup or Narrator. The historical results below describe earlier snapshots.

## Before the driver row changes

**Unsigned Windows x64 preview.** Codex integrated the Sonnet desktop changes into a verified copy of NVME 1.5.3. All tests below used Linux or an isolated Windows compatibility environment with Wine. The Windows UI Automation provider is still outstanding. The app now records read-only control descriptions internally.

## Checks on the submitted patch

The code as submitted passed gofmt and host and Windows vet checks. Running the Windows desktop tests normally gave 18 passes and two expected fixture skips. With NVME_FIXTURE=1 all 20 passed. The submitted disabled, queued and rescan test passed in both modes. See docs/sonnet-submission-tests.txt in the ZIP.

## Checks on the integrated build

| Area | Result |
|---|---|
| Desktop suite | Windows Go tests under Wine passed 20 tests with two fixture-only skips in normal mode and all 22 with fixtures enabled. See docs/desktop-tests.txt. |
| Actual drawn controls | In-memory GDI rendering checked names, roles and enabled states against interactive controls. Modal isolation, selection and queue labels passed. A replacement snapshot restricted a queued setting. The app removed it from Review, cleared focus and kept Enter from activating a replacement control. The test also covered removal by the Available filter. |
| Values | The description tests distinguish a live 200 ms value, a saved 400 ms value and a queued 0 ms target. Stale readings and raw plan IDs were excluded. No settings were applied through the test UI. |
| Scaling | Seven work areas at seven scales passed. Three logical sizes at five rendering scales retained focus. A separate instrumented build at 150% text size used 144 DPI, scaled to 126 DPI at a 960 px outer width and returned to 144 DPI on expansion. At a requested 225% it used 164 DPI on restore and 191 DPI when maximized. |
| Contrast | Tests rendered both light and dark palettes. The narrow status line used semibold measurements with space for wrapping. Live and saved readings were visible in the instrumented dark contrast layout. |
| F1 | Long tooltips with multiple lines, short words and unbroken Unicode strings advanced to the end and returned to the beginning without invoking controls. New content reset the position. |
| Full suite | All five host packages passed normal and race tests. Host and Windows vet passed. Under Wine, 35 platform, 3 timer, 9 benchmark and 22 desktop tests passed. The PowerShell fixture skipped under Wine and passed separately with PowerShell 7 on Linux. See docs/test-output.txt. |
| Settings | The 158 entries, including 15 experiments, matched the coverage file by ID, title, category, description and warning. Targets were populated. The six profiles loaded. The settings backend and CLI matched the previous release byte for byte. |
| Setup | Extracted the installer and verified both payloads. Upgraded 1.5.3 to 1.5.4, checked installed GUI, CLI and README, launched the app, then uninstalled. Repeated installation using the wizard with a custom folder containing spaces. Uninstall removed the program both times and history.json and runs.json kept their original checksums. |
| Installed GUI | Staged the 0 ms hover target, checked the before and after values in Review, checked the Privacy boost tooltip, ran Rescan and dragged the left scrollbar. |

## Screens and remaining checks

Optimize, Staged, Review, Delay, Privacy and Install show the 1.5.4 release under Wine. The 150, 225, Contrast and Half-Screen fixtures show a separate instrumented build using simulated text sizes, a contrast palette and sample values. Other screen captures document earlier releases. A headless session without a window manager clipped a maximized window. The maximized layout displayed correctly with a window manager running.

Native Windows installation, Windows Snap, physical monitor transitions, live hardware readings and Windows accessibility tools still need testing on a Windows PC. Zoom scales the entire interface and may be limited by available space. The metadata is not yet exposed to Narrator. This update makes no claims about measured game latency or frame rates.

---

## Historical 1.5.3 verification

**Unsigned Windows x64 preview.** Codex reviewed the proposed changes against the 1.5.2 source archive. The uploaded patch did not compile because 0x5 and 5 both handle WM_SIZE. One handler now manages refitting and timer cancellation. This release changes the desktop interface, tests and packaging. The settings backend and CLI match 1.5.2.

### 1.5.3 desktop results

| Area | Checks performed |
|---|---|
| Text size | An isolated registry key covered absent, out-of-range and mistyped values. The reader accepts DWORD percentages from 100 to 225 and clamps outside that range. The layout respects the available work area. |
| Minimize and restore | A separate instrumented build ran in Wine at 1920 × 1080 with simulated text size changes. At 150% the app used 144 DPI. A request for 225% while minimized took effect on restore, capped at 191 DPI so the footer fit. Maximizing, changing back to 150% and restoring returned to 144 DPI. The production app contains no simulated inputs. |
| Timer | A WM_SIZE regression test observed one cancellation on minimize. Restore, maximize and unrelated size notifications caused no extra cancellations. |
| Contrast | Light and dark palette tests sampled rendered Windows GDI pixels, including the navigation border, filter underline and row mark. Cards distinguish confirmed matches from conflicts using words. Unverified, stale and missing preferences do not trigger a false conflict. |
| Layout | Tested 49 work area and DPI combinations. Card focus survived reflow across three logical client sizes and five rendering scales from 100% to 225%. Long Unicode text and single unbroken strings fit the test tooltip bounds with an ellipsis. |
| Installed app | Dragged the left scrollbar, checked the Privacy boost tooltip, queued the 0 ms mouse hover preference and inspected the 400 ms to 0 ms review. No optimization was applied through the app. The values belong to the isolated test desktop. |

### 1.5.3 build and distribution

- Linux host tests and race tests passed across five packages. Host and Windows vet passed. The Windows binaries ran under Wine. There were 35 platform, 3 timing, 9 benchmark and 19 desktop tests passed. The PowerShell fixture skipped in Wine and passed separately with PowerShell 7 on Linux. See test-output.txt.
- The CLI exported 158 unique entries and six profiles. All IDs, titles, descriptions, warnings and categories matched the coverage record. All targets were present, including the 15 experiment entries. This check validates catalog consistency. It cannot establish real-world effects.
- Rebuilt both executables offline from the source ZIP with vendored dependencies. Both matched the packaged binaries byte for byte. Extracted the installer and matched both payloads. Installed 1.5.2, upgraded to 1.5.3 and compared both binaries and README to the release. Verified removal after closing the confirmation dialog. The first fixed-time check ran while the prompt was still open, so the folder and data were checked again after confirmation.
- A Wine command-line trial using a quoted destination containing spaces defaulted to Program Files. Repeating the trial with the NSIS destination argument unquoted and last installed to the expected folder, including the spaces. The interactive setup wizard accepted `C:\NVME test 153`, installed the expected GUI, CLI and README in that folder and removed them on uninstall. The hashes of history.json and runs.json stayed identical across the upgrade and both installation paths. The setup wizard is the easiest way to choose a custom folder.

### 1.5.3 screens and limits

The Optimize, Staged, Review, Privacy and Install captures show the packaged 1.5.3 UI running under Wine. The 150, 225 and Contrast fixture captures show a separate build with simulated accessibility input. Remaining captures are historical.

A native Windows computer was unavailable. Real monitor transitions, taskbar changes, accessibility notifications, hardware detection and live game performance still need testing on Windows. Text size scales the entire interface. A Windows UI Automation provider for screen readers remains outstanding. No FPS or latency improvement was measured in this update.

---

## Historical 1.5.2 verification

**Unsigned Windows x64 preview.** The review file contained findings only. Codex reproduced the five issues in version 1.5.1 and implemented fixes against the verified source archive. Tests ran on Linux and in a private Wine environment. No physical Windows machine was available.

### 1.5.2 review results

| Area | Reproduction in 1.5.1 | Verification in 1.5.2 |
|---|---|---|
| Window placement | At 175% on a simulated 1080p display, the old 1067 px minimum exceeded a 996 px work area. | Tested seven scales from 100% through 250% against seven work areas. Covered taskbars on all four sides and negative monitor coordinates. Checked initial placement, minimum size and clamping. A separate 175% test build showed the footer inside the reserved boundary. |
| Driver identity | An inventory fixture preserved duplicate no-ID packages. Rows with matching names and classes were unreachable using Tab. | A six-record fixture produced five reachable rows. Packages differing in INF, provider, date or version stayed distinct. One exact duplicate pair shared a row with a count. Reordering preserved the selected record. |
| Capture game | Changing the game name cleared keyboard focus. | Cycled every game by keyboard while retaining focus. Confirmed two consecutive Enter presses in the installed app. No capture was started. |
| Escape | Inactive Games and Benchmarks drafts were erased. | Confirmed active and inactive Escape behavior, ordinary filters and draft retention in the installed app. |
| Focus recovery | After a device vanished, Tab selected Home. | Tab and Shift+Tab now look for remaining neighbours. Verified a rescan with an empty intermediate list, removal of multiple records, and Enter with no valid target. |

### 1.5.2 additional checks

- Windows contrast theme support reads system colors. Light and dark simulated palettes passed checks against rendered GDI pixels, text roles and cache resets. The separate contrast fixture simulated an 84 px bottom taskbar on a 1920 × 1080 display. The release has no forced test colors or fixed work area.
- Five host packages passed normal and race tests. Host and Windows vet passed. The Windows platform, timer, benchmark and desktop test binaries passed 35, 3, 9 and 14 top-level tests under Wine. The PowerShell fixture skipped under Wine and passed separately under PowerShell 7 on Linux. See test-output.txt for the run log.
- Compared all 158 unique CLI actions against coverage.json, including group, title, description and warning. All targets were populated. The 15 experiment entries remained present. The backend source and CLI binary matched 1.5.1.
- Extracted the NSIS installer and compared both binaries. Installed 1.5.1, upgraded to 1.5.2, checked both installed executables and README, launched the installed GUI, and uninstalled. Recovery history and benchmark data retained the same hashes.
- The Optimize, Staged, Games and Benchmarks screenshots show the installed 1.5.2 build. The benchmark record is synthetic. Contrast-Fixture shows the separate simulated palette. Other captures are historical.

### 1.5.2 limits

Physical monitor transitions and native contrast changes still need Windows testing. Independent text enlargement and Windows UI Automation for screen readers remain outstanding. The UI tests do not validate a particular PC’s hardware, live Defender state, firewall, game latency or FPS.

---

## Historical 1.5.1 verification

**Unsigned Windows x64 preview.** Tests used Linux, a private Wine environment and an isolated virtual display. No native Windows PC or live game was available. The performance, security, timer, hardware and recovery backend is unchanged from 1.5.0.

### 1.5.1 results

| Check | Observed result |
|---|---|
| Build | Go 1.26.4 built the GUI and CLI with vendored dependencies. NSIS built setup. All five host packages passed tests and race checks. Host and Windows vet passed. The installer payload matched the release binaries. |
| Windows test binaries | Under Wine, 35 platform, 3 timing, 9 benchmark and 11 UI tests passed, counting top-level tests. One PowerShell test skipped in Wine and passed separately with PowerShell 7 on Linux. See test-output.txt. |
| Keyboard | Tested WM_KEYDOWN and WM_CHAR handling for Enter, Space, held keys and Escape. Verified typing spaces, Tab order, returning to the opener, modal boundaries, checkbox changes, stale target rejection and manual scrolling. The running app accepted Ctrl+F followed by “mouse hover”. |
| Long lists | In-memory GDI test data contained 500 identically named drivers with distinct IDs and 10,000 files. Reverse navigation reached both final rows. Removing, moving and replacing rows did not transfer focus to unrelated actions. The cleanup page retained fewer than 100 controls in the fixture. No actual file was moved by the UI test. |
| Reflow | The focused card stayed visible at 842 × 576 and 1112 × 717 logical client sizes with simulated 96, 120, 144 and 192 DPI. The running GUI was checked at an 850 × 610 outer window, a 1112 × 717 client and larger sizes. Both scroll rails moved the list. |
| Color and labels | The primary button’s foreground and fill give 5.04 to 1 contrast at rest and 4.78 to 1 on hover. The outline has a transparent center. Verified the Privacy boost tooltip by keyboard, queued text in details and Review, and Watching and Ignored on Games. |
| Catalog | The CLI exported 158 unique actions including 15 experiments. IDs, groups, titles, descriptions and warnings matched docs/coverage.json. All targets were populated. The CLI binary matched 1.5.0 exactly. |
| Upgrade | Installed 1.5.0, upgraded to 1.5.1 in the test prefix, compared both installed executables and README, launched the installed build, then uninstalled. The executable files were removed. The hashes of history.json and runs.json matched before and after. |

The Delay, Privacy, Review, Compact and Dialog screenshots are from the 1.5.1 build.

## Limits

Version 1.5.1 lacked a UI Automation provider and dedicated high contrast mode. Screen reader accessibility, physical display transitions, native Defender and firewall values, administrator prompts on Windows, and hardware-specific changes still require Windows testing. This release makes no new FPS or latency claim.

## Earlier verification for NVME 1.5.0

This is an unsigned Windows x64 preview. Tests ran on Linux and in an isolated Wine session. No native Windows hardware, production Defender configuration or real game was available. These notes describe the previous release.

| Area | What was checked |
|---|---|
| Build | Go 1.26.4, vendored dependencies, host tests, race tests, host vet and Windows x64 vet passed. The GUI, CLI and NSIS installer built. Extracted setup payloads matched the release binaries. |
| Windows execution | Platform, timer, benchmark and desktop Windows test binaries passed in Wine. Read-only PowerShell fixtures ran separately with PowerShell 7 on Linux. The Windows run skips that host-only fixture. See test-output.txt. |
| Actions | The built CLI returned 158 actions, including 15 experiments. All 158 IDs, titles, descriptions and warnings matched coverage.json. The target tests compare the catalog with separate expectations. The Windows suite uses 124 isolated user preference cases and per-app fixtures. Power changes used a simulated backend. |
| Detection | Verified separation of stored values, live defaults, changed values, stale data and unknown readings. Tested startup and runtime service reporting, partial groups, missing or conflicting firewall data, and clearing changed selections. A separate UI build redirected Game Mode to an isolated registry key. A second process changed that key and sent WM_SETTINGCHANGE. NVME showed the new match, removed that queued change and kept an unrelated one. No test redirects are in the release. |
| Mouse hover | Verified the 0 ms target, journal reload and undo of an older 200 ms change, and preservation of the prior value. The running release showed a 400 ms live value and a 0 ms target on the test desktop. No click latency claim. |
| Scoring | The reference vector came from the submitted screenshot in the order of the previous NVME comparison table. Every one-field mismatch loses its stated weight. Missing and out-of-range readings prevent a full score. An isolated UI build showed 100, 64 and Incomplete for three test cases. The 64 was a synthetic example, not a benchmark or the score of any stock Windows plan. |
| Defender | Verified both directions of all three schedule and CPU preferences with simulated provider responses. Covered decline, passive mode, changes during review, unexpected values, policy refusal and failed readback. The test UI displayed both action directions. No changes were made to a real Defender installation. |
| Interface | Checked rounded edges, card states, details, staged review, the delay filter, power breakdown and security controls. Tested 1112 × 717 client size, an 850 × 610 outer window, and larger sizes. Surface tests cover partial coverage, channel bounds and symmetry. Physical multi-monitor DPI transitions remain unverified. |
| Installer | Installed 1.4.1, upgraded to 1.5.0, verified both installed binaries and README, launched the installed app, closed it and uninstalled it. The history and benchmark file hashes matched before and after. |

## Native checks still needed

- Verify DPI changes between real monitors and visual accessibility on the target PC.
- Compare Windows settings, service states, device policies, firewall profiles and Defender status against native Windows. Check a standard personal account and a managed or restricted device.
- Confirm a supported test plan can be created, tuned, activated and restored without changing the original or battery values. Test devices with missing power policies.
- Check hover behavior after sign-in. Measure game performance, heat and latency separately. The score is a weighted settings match.

## Historical notes

Earlier release results follow for context. The screenshots in docs/screens include earlier releases.

## 1.4.1 checks after the Sonnet review

The five source files in the review matched the patch applied to NVME 1.4.0. The original patch built and its benchmark test passed. The release includes the following additional corrections.

| Area | Verification |
|---|---|
| Tests | All five host packages passed fresh tests and race detection. Both host vet and Windows vet passed. Under Wine, 32 platform tests, 3 timing tests, 9 benchmark tests and 1 desktop draft test passed. The PowerShell fixture skipped under Wine and passed separately on the host. See test-output.txt. |
| A/B comparisons | Test cases cover a different game, notes, cap, driver, display, missing application and duration. The shorter run is the reference for the 5% limit. The range across the entire series must fit. Warm-ups are ignored. Repeated verdicts require alternating runs. Plan differences between groups are allowed. |
| Frame counts | A 100 FPS test with four interval lengths repeated 25 times produced 75 frames above 10 ms and 25 above 11 ms. The 10% threshold is a reporting choice. New captures keep both counts. Older results keep the exact count and a legacy label. |
| File integrity | Unreadable or unexpected benchmark files stay in place. Import waits for the initial load. The saved list is rechecked before replacement. Confirmed archives use separate directories. Tests cover bad files, changes during import, repeated archives and an older run mixed with a new run. They do not establish protection against two writers racing the final file replacement. |
| Session and cleanup | Ordinary Apply was already blocked during game sessions. A regression test now verifies lookup of the live plan owner despite intervening batches. The cleanup age selector now uses the same availability guards as the scan. Physical game exit and a real active power plan still need native tests. |
| Upgrade | Installed 1.4.0, upgraded to 1.4.1, verified both installed executables, launched the installed app and uninstalled in disposable Wine. SHA-256 hashes of the existing history.json and runs.json matched before and after the upgrade and app session. Extracted installer payloads matched the desktop and CLI builds. The PowerShell catalog assertion was corrected from 156 to 157 and the built CLI returned 157 entries. The complete Windows PowerShell build script was not run on native Windows. |
| Desktop | Checked that benchmark notes survive page changes and a previous result is labeled legacy. Staged two changes and inspected Review at the initial size and at 850 × 610 without applying them. The Optimize grid still limits Tab navigation to visible hits. The Sonnet brief covers that issue, clearer staged labels, keyboard access to tips and accessibility review. Screen reader and high contrast support are unverified. |

The benchmark archive includes a new optional StrictMissed field. Use the same or newer NVME version for new results. Back up local data before a downgrade. An older app may not recognize that field.

## Prior 1.4.0 verification

These earlier scenarios provide baseline context. The 1.4.1 checks above identify what was repeated. The screenshots directory contains both baseline and refreshed captures.

| Check | Result |
|---|---|
| Tests and builds | Five Go packages passed fresh host tests and race detection. Host and Windows-targeted vet passed. The x64 app, CLI and installer built. Installer extraction produced identical app and CLI binaries. |
| Windows test executables | 32 platform tests and 3 timer tests passed under Wine. The optional portable PowerShell test ran on the Linux host instead. See test-output.txt. |
| Catalog | 157 selectable actions have descriptions, warnings and expected targets. This includes 141 user actions and 16 plan actions. Opposing targets are mutually exclusive. Recovery, Security, Game QoS and the rater are separate. |
| Windows registry | The fixture exercised 124 ordinary preferences and 17 app-specific actions in isolated keys. The latter include nine startup registrations and two choices per supported game. The commands for startup entries are checked without running them. These tests verify stored values. A separate fixture tested Allow and Prompt consent restoration and preserved an unrecognized permission. Whether a particular shell or application honors them depends on Windows. |
| System controls | 37 administrator choices passed simulated configuration tests covering cancellation, ownership, rejected writes, ignored changes, readback and recovery. Additional tests covered changes during review, overlapping individual and group restore, failed group restore, recovery retry, unsupported service requests and screenshot search terms. Approval and service changes were simulated. No real service, NTFS mode or device policy was changed. |
| Storage | Checked the fixed-drive letter validation and the installed drive selection page. No disk maintenance was launched. |
| Conveniences | Dragged the sidebar scrollbar and searched for hidden files from the scrolled view. Selecting Show followed by Hide left one reviewed choice. Canceling Show kept the value absent. Applying Show created a DWORD of 1. Undo restored absence, independently checked with Windows reg.exe. |
| Plan rating | 15 cases covered valid readings, limits, rounding, missing fields, unsupported indices and malformed inputs. A separate test build using fixture plans displayed the active plan first and rendered the expected scores. The distributed build showed no score when Wine returned no schemes. |
| Defender | All 15 protection preferences were tested with controlled data for the required target, cancellation, blocked readback, success, repeat requests and invalid modes. Additional checks exercised passive mode, missing prerequisites, changed state and denied maintenance jobs. A test build verified layout with simulated live and saved values. No actual security setting was changed. |
| Game QoS | Four fixed game names were tested for creation, confirmation, failed storage, readback failure, conflicts, changed policy fields, duplicate name, stale receipt, failed removal and verified removal. No Windows network policy was created on the host. |
| Queries | PowerShell 7.4.19 evaluated both read-only queries against local provider fixtures including an empty rule list. Those functions simulate Windows responses. No Defender or NetQos module was installed in the test environment. |
| UI | Inspected the installed app at its initial size and 850 × 610 outer dimensions. Checked the sidebar, search, selection, scrolling, privacy tooltip, provider failure states and compact card layout. The screenshots directory contains application and setup captures under Wine. Separate test builds with fixture data checked Services, the Recovery link to a saved service, AI and warning wrapping. These builds are excluded. The installed build found Windows Error Reporting under Privacy from the screenshot wording. |
| Setup | Installed from the wizard to C:\NVME Test\NVME and verified both binaries. Launched the installed app and uninstalled it. During the initial 1.4 pass, separately upgraded a default-location 1.3 installation to 1.4, checked the registered version and binary, then removed the application. The recovery history hash stayed unchanged. The older installer ignored a quoted silent directory argument under Wine. The new wizard directory picker was tested interactively. |

## 1.4 native acceptance priorities

- On an isolated test VM compare startup modes before and after review and restore, including automatic delayed start, partial service groups and management restrictions. Check absent and pre-existing policies on Home, Pro and Enterprise. Verify that the relevant apps honor each policy. Test Recall only with disposable snapshots.
- Use a disposable NTFS test volume to check the reported modes against fsutil, validate restoration after restart, and verify that drive maintenance targets only the selected fixed volume. Do not test on important storage.

- Check the saved Explorer preferences after sign-in and after Undo. Verify taskbar seconds on supported Windows builds and that Show hidden files leaves protected operating system files unchanged.
- Compare each AC input with the active scheme and a custom plan. Check a machine where EPP is absent. Benchmark comparable workloads separately from the rating.
- On an isolated authorized PC compare the Security dashboard with native Defender status and preferences. Check active and passive mode, unavailable providers, tamper protection, managed policies, blocked actions, UAC cancellation, scans and signature refresh. Only approve a protection increase intended for that test system.
- On an isolated network verify each temporary QoS rule with Get-NetQosPolicy, observe outbound marking, remove the owned rule and check reboot expiry. Include a pre-existing rule and a competing change. Verify network behavior separately.

## Native Windows acceptance queue

Use a disposable, authorized test system with a recovery snapshot. Save before and after evidence locally. Do not use the preview on a production PC for these checks. None of the checks below has a passing result yet.

1. Install on clean Windows 11 x64 and supported Windows 10 22H2 x64 without developer tools. Test UAC cancellation, approval, another administrator's credentials, standard-user Start launch and the separate read-only administrator report. Verify no console flash or alternate-account history changes. Run Build-Windows.ps1 and check the supplied Windows CI on a build host.
2. Verify 100%, 125%, 150% and 200% scaling, mixed DPI, keyboard access, Narrator, high contrast, long hardware names and localized Windows. Check the privacy, heat and tradeoff messages at each scale.
3. Compare private, domain and public status to Windows Security and the active policy store. Check an inactive profile separately from a disabled one. Check restricted Wi-Fi details and the reported network links. Compare device IDs and installed driver versions against Device Manager. Compare active displays against Advanced display. Rescan an integrated-only PC after adding a discrete GPU. Verify stale hardware is flagged. Test a laptop on battery, Modern Standby, blocked providers, missing sensors, enterprise restrictions and no internet. Confirm network measurements and Windows Update searches need consent.
4. Save powercfg /list, /getactivescheme and /qh results before testing. Start with third-party plans present. Create the NVME copy, review AC edits, activate twice and compare active GUID, AC and unchanged DC indexes independently. Verify exactly one owned plan. Test unsupported settings. Restore and remove the owned plan. Compare all original GUIDs and settings.
5. Review a single gaming preference and a batch. Test cancellation, repeated Apply, individual restore, batch undo, pending reboot and sign-in indicators, an external edit and interruption during a write. Check on-disk recovery under the same user. Check launch, recovery and repair offline. Test a supported startup entry, change its registered command between preview and Apply, and verify the replacement is preserved.
6. Rerun setup to repair and upgrade while retaining history. Verify uninstall offers recovery, preserves user data and leaves no running NVME process, task or service. Check restored settings separately. Verify quarantine restoration before uninstall.
7. Test a temporary game session with the original plan active on AC. Compare active GUID at start, after exit plus 15 seconds and after AC disconnection. Test a crash and recovery on next launch. Confirm a manual plan change is respected.

8. Compare timer candidates with the window visible. Verify supported ranges and cancellation, selection, release on Reset and exit, and repeated trials under stable load. Compare recorded waits against an independent trace. Verify that changing a desktop hover setting does not imply reduced game latency.
9. On authorized disposable hardware only, check protected and absent HPET cases, a declined UAC request and a denied optional feature before testing an eligible device. Verify independent confirmation, current state, matching identity, restart handling, recovery after interruption, and restore before uninstall. Check that active security, managed policy and incomplete data block a Hyper-V change. Preserve protection settings. Record the Windows feature and runtime states independently.

10. Verify checkpoint creation, rejection by Windows when rate-limited, System Restore disabled and UAC denied. No declined request should report success. Check each supported startup entry on the next sign-in. Validate graphics selection and fullscreen behavior with a real installed game. Check privacy preferences on supported account types after sign-in.

## Hardware acceptance scenarios

**Fortnite.** On a signed-in test PC, write down the existing resolution, window mode, cap, render scale, refresh, V-Sync, rendering mode and driver. For the reference scenario keep 1152×1080 or 1280×1080 stretched, 75% 3D resolution, Performance Mode, windowed fullscreen, V-Sync off, 240 FPS and a 300 Hz display. Check against the actual machine. Do not force exclusive fullscreen. Log flicker, input feel and frame spikes over at least ten minutes. Repeat the same route and maintain the same settings after the change. Undo and confirm the original configuration.

**Roblox.** Join the same experience and region for at least ten uninterrupted minutes before and another ten minutes after a reviewed change. Use the same connection and log symptoms at minutes 0, 5 and 10, including time, disconnect code and whether other devices lost connectivity. Keep VPN, services and adapter settings unchanged. If a disconnect recurs, undo the latest batch and repeat the baseline. A prior disconnect does not establish its cause.

**Frame times.** Use one process and swap chain per CSV. Optional PresentMon console capture has a ten-second lead-in and a sixty-second measurement. Verify the app, cap, plan, driver and display when importing. Metadata recorded at import can differ from the capture machine. Alternate A and B three or more times each after warm-up. Keep duration within 5% and use identical conditions within each group. Record temperature separately if available. Compare uncapped tests separately. Use the ranges of average FPS, 1% lows and p99 before drawing a conclusion. Overlap can mean the result is inconclusive.

The importer reads positive finite MsBetweenPresents or FrameTime intervals in milliseconds. It accepts 100 to 2,000,000 valid intervals in a file up to 512 MiB. Average FPS is 1,000 times count divided by total milliseconds. The 1% low is 1,000 divided by the mean of the slowest 1% of frames, rounding count up. Percentiles use nearest rank. At 240 FPS the budget is 4.167 ms. A 300 Hz refresh interval is 3.333 ms. In a synthetic GUI check, 99 intervals of 4 ms and one of 20 ms gave 240.38 average FPS, 50 FPS for the 1% low, a 4 ms p99 and one interval over budget. Frame data cannot establish click-to-photon latency.
