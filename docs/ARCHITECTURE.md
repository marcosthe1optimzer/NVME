# NVME 1.5.4 architecture

The workspace had no original NVME module or NVME source archive. The Go project starts with a new schema and six descriptive preset IDs. Some user-preference metadata and the PDH sampling approach were adapted from the available local Go project. Existing executables are never build inputs. Compatibility with private preset IDs or old history formats cannot be guaranteed.

## Components

- **cmd/nvme** owns the Win32 window and GDI drawing. One OS thread dispatches events and renders the current view. A buffered queue posts scan results and transaction progress to the UI. A local mutex limits normal windows per session. Display and device changes mark results stale. Hardware comparison is in memory between scans. Recheck after restarting the app.
- **cmd/nvme-cli** prints JSON using the same catalog, presets, current setting snapshot and pure preview function. It has no apply command. Its diagnose output focuses on power, preferences and history. The GUI runs the additional hardware providers.
- **internal/engine** defines stable action IDs, type, scope, build rules, heat, tradeoff, descriptive data, search aliases and desired values. Alternate labels are text only. The engine sequences creation, adjustment and activation, skips existing matches, reports pending changes and reverses owned operations. The two boost targets conflict, as do the two submenu delays. A malformed original value or unknown target locks the user journal. A setting owned by a live batch cannot be overwritten through another batch.
- **internal/platform** isolates the native Windows calls. The registry writer accepts catalog entries in the interactive account. Per-game entries bind the registry value name to a validated local executable path. Power writes use a cloned GUID and an ownership marker. A new scheme is derived from the active plan to preserve existing battery and cooling policy. Normal administrator launch runs an isolated native status report. Allowlisted system actions, including Defender and Game QoS, are dispatched before the main GUI can load history or profile inputs.
- **internal/profiles** accepts a version 1 JSON object with Name and IDs, capped at 16 KiB. Imported lists are reviewed against the current snapshot. Unknown, repeated, retired and conflicting IDs are rejected. Exported profiles take their name from the chosen filename.
- **internal/bench** validates frame intervals, calculates statistics and compares ranges. Measurements and notes stay in the user folder. A compatible PresentMon console is optional and is not redistributable content of this build.
- **installer** contains the original icon, SVG source and NSIS setup. Go embeds native icons, PE metadata, asInvoker and per-monitor DPI resources. The supplied resource object is reproducible by running `go-winres make --arch amd64` from cmd/nvme with github.com/tc-hib/go-winres v0.3.3. Standard builds already have the object.
- **vendor** holds golang.org/x/sys v0.40.0, the sole Go module dependency. It gives typed Windows APIs without a browser engine or background runtime. See notices for Go, x/sys and NSIS.

## Keyboard focus and rendering

Each paint registers controls by page, scope and action. A separate key identifies the opener of a details dialog. An absent or ambiguous command loses keyboard activation. Mouse actions use the hit rectangles in the current viewport. Before handling a press NVME flushes pending paint work, then checks the target and bounds again. Keyboard activation consumes the matching character message and ignores repeated presses while a key is down.

The grid registers card and action positions across the full layout, while drawing only visible rows. The temporary file list retains its first and last rows, the visible rows and the current row with its neighbours. The path, size, modified time and held state distinguish file actions. File operations retain their independent confirmation and filesystem checks. A transparent antialiased outline uses the same physical-pixel cache as the cards.

The keyboard remembers a list of control IDs with no action callbacks. When a focused item disappears, Enter and Space lose their target. Tab can find the next surviving ID in the previous order. Switching pages or deliberately scrolling discards the remembered order.

The driver list groups matching inventory records once per scan. The full report remains available for counts and device detection. All fields contribute to a package key, including the INF, provider, date and version. Selected monitor work area and frame metrics bound initial placement and DPI changes. The renderer reads Windows high contrast state through SystemParametersInfoW and the active colors through GetSysColor. A palette change drops the glyph, surface and symbol caches.

## Discovery and execution

Native data comes first. Fixed Windows PowerShell provider queries run in up to three independent workers with individual 18-second timeouts. A missing provider leaves other results visible. PnP and signed-driver inventories are joined case-insensitively on full device instance IDs. Incomplete results remain inspectable. The opt-in driver search uses Windows Update Agent with a separate timeout. No user text becomes a PowerShell command.

Preview is pure. Apply rechecks values and permissions, syncs the pending journal to a temporary file and atomically replaces history.json before each attempted write. Each mutation is read back. A failure initiates reverse-order recovery. On disk errors the app locks writes until recovery can be resumed from disk. Recovery compares current state with both stored endpoints. A mismatch blocks writing. Keep current can release a reviewed conflict without a setting write. Prior NT registry type is enforced by refusing mismatched input types. Supported writes include integer strings, DWORD values, binary startup approval, per-game compatibility flags, absent values, power operations and two kinds of shared fields. Accessibility shortcuts use only mask 4 in Flags. DirectX settings change one named field in DirectXUserGlobalSettings or the per-game preference. Ambiguous or duplicate fields prevent the write. An approved change can create a missing preference key. Undo may leave an empty key.

## Application detection and recovery

Every visible optimization has a registered writer. Unknown kinds and retired IDs fail validation. Catalog metadata, preview and the native writer share an allowlist. Profiles contain IDs only. Binding an executable changes only a registry value name in one of two fixed per-user keys. Discovery checks the game name against four supported executables and requires a local fixed drive, regular file and Windows binary type. Process inspection requests only limited query access. Rechecking the selected path protects against an installation moving between preview and apply. Recovery targets the saved path even after a game update.

Startup uses the approved per-user Run entry names. A SHA-256 digest ties preview and restoration to the exact command without executing it or adding it to history. Only missing or recognized binary approval states are eligible. Unrecognized states and replacements are preserved. DirectX edits preserve unrelated fields. A fullscreen setting conflicts with any other compatibility override and is skipped.

The separate restore point helper takes a fixed request, uses the system Windows PowerShell and requests a unique checkpoint. A matching description must appear in a fresh listing. It does not change protection settings or the creation frequency limit. Recovery of NVME changes uses the local journal independently.

## Timers and system experiments

- **internal/timing** uses timeGetDevCaps, matched timeBeginPeriod/timeEndPeriod pairs and QueryPerformanceCounter around Sleep(1). The optional NtQueryTimerResolution snapshot is read-only. The recommendation uses complete, supported samples and nearest-rank p95 absolute error. Leaving Timers or minimizing cancels a running test. A selected request stays in the app until Reset or exit. Nothing persists across launches.
- **internal/engine/latency.go** compares explicit baselines for classic submenus, system mouse hover, held-key repeat delay or rate and eligible windowed presentation. Unknown or already matching values get a gray clock. No clock reports measured game input latency.
- **internal/platform/experiment*.go** contains two machine transactions independent of profiles, the CLI and the per-user journal. A separate elevated instance checks hardware or the optional feature, asks for confirmation with No selected, rechecks the state, then saves the original On identity in HKLM\SOFTWARE\NVMEOptimizer\MachineRecovery before attempting a change. Afterward it reads the state again. Pending restart or uncertain readback keeps the record. Restore requires the same identity.
- The HPET path uses SetupAPI, configuration manager status and PnPUtil against one ACPI PNP0103 instance. It does not change firmware, the performance counter source or boot configuration. Hyper-V uses DISM for Microsoft-Hyper-V-Hypervisor. The disable guard checks management indicators, pending restart keys, Win32_DeviceGuard and visible VM processes. A failed guard blocks the change. It cannot detect every dependent program. System commands have fixed executable paths in the Windows directory and no profile-supplied arguments.

## Reporting

The graphics filter uses present display-class instance IDs. The active display list provides a fallback if Windows cannot supply usable device records. The display path supplies a rational refresh rate when available. The fallback shows a rounded Windows mode and labels it accordingly. A physical adapter can drive several displays.

Windows Firewall reports combine the active policy store with the per-profile Windows Firewall API. The network profile bit mask is a separate indicator. A disagreement displays both readings and an unknown state. This report never changes firewall rules. Wi-Fi details use a limited list of metrics. If no recognized field is available the app reports the limitation.

The left and right scrollbars share the page offset and mouse capture. The card symbols and NVME mark use original artwork. Text rendering uses a high-resolution glyph cache at lower display scales. Larger native fonts are used at high DPI.

## Desktop scaling and status

The app reads the current user's `Software\Microsoft\Accessibility\TextScaleFactor` as a DWORD on launch, settings changes and reactivation. A missing or mistyped value gives 100%. NVME limits the value to 100–225% and applies it once to the native monitor DPI. Frame metrics use native DPI. Layout zoom has a separate ceiling based on the 720 × 525 logical client minimum and the work area. Restoring a minimized or maximized window refits it to one work area. Timer cancellation shares that WM_SIZE handler.

Contrast themes add words to target and mismatch readings. Unknown, stale and policy-restricted readings cannot become a confirmed mismatch. An unset preference can still have a live default. The tooltip renderer measures wrapped text and finds a prefix with room for an ellipsis, leaving the original hit text intact.

On each paint, the client area limits rendering DPI independently of the monitor preference. The window resize limit uses the compact layout at up to 96 DPI. This allows a 960 px half-screen window on a 1920 px display, including when the preferred UI zoom is 150%. Increasing the client size restores the available zoom. Status text uses matching semibold measurements to allow taller rows. F1 advances by UTF-8 offsets through overflowing tooltips and preserves keyboard focus.

## Control metadata

The desktop builds a read-only list alongside the hit list. Both lists use the same key made from page, scope and action. A disabled button has metadata with no action. A modal replaces the background list. The queue name and selection reflect the staged change, while live and saved readings come from the latest snapshot. Power plan values use display labels. A rescan that changes a starting value clears its queued change. No provider, callback, focus command or approval path was added to the metadata.

Common buttons, navigation, filters, search fields, preference cards, queue actions, Review toggles and detail dialogs have coverage. Custom inventory rows, charts, status areas and pictograms still need coverage. The metadata remains internal and does not expose controls to Windows Narrator.

## Build notes

The Cloud build used Linux, Go 1.26.4, GOOS=windows, GOARCH=amd64, -buildvcs=false, -trimpath and the windowsgui linker option for the desktop target. The CLI uses the console subsystem. NSIS 3.11 built the installer from these two files. A fresh Windows build includes its own checksums. Hashes of separately compiled installers can differ with compiler packaging, compression and timestamps.


## Security and network

The standard GUI reads snapshots concurrently with hardware inventory. An elevated process accepts one exact action ID, takes the machine review mutex, probes the current provider and asks for confirmation. The main process rescans after the review window closes. Neither user input nor profile data supplies any PowerShell source. The queries select explicit fields.

Defender settings use a restricted field list. An inverse Boolean receives false to remove a disabled flag. Three separate scheduling fields use allowlisted Boolean actions in scan_options.go. These cover low CPU priority, throttle scope and the extra pre-scan update check. Supported off enums can move to Enabled. Audit and unknown states are preserved. Only a fresh read of the requested preference can confirm it. Status and preference are kept separate.

NetQos uses four catalog executable names and a random hexadecimal suffix. The program checks the registered name, app, DSCP, profile and protocol. It refuses known conflicts and never edits an existing rule. Removal verifies absence by name before clearing the receipt. A separate process can still race a check. Restart clears the temporary policy.

Plan ratings use 13 distinct AC indices from PowerReadACValueIndex. ReferencePolicies fixes the targets and weights for both the comparison and the max profile. The reported score cannot be complete if a required index is missing or invalid. The implementation and boundary tests live in internal/engine/rating.go and rating_test.go.

## All-user settings and storage

The allowlist in internal/platform/system.go holds 37 choices with static paths, fields, service names and targets. User input can select only an exact action ID. The Windows implementation checks machine management, edition, installed services and applicable policy templates. Each review reads values again, saves an original-value record under HKLM, verifies each write and makes a best-effort rollback on failure. The machine mutex serializes NVME reviews. Other processes can still change settings. A conflict or failed verification can leave a record for subsequent review.

Services use the Service Control Manager. No code stops a running service. The group does not acquire ownership of a setting already at its target. Undo leaves such fields alone. Device policy actions create missing DWORDs only. A current value must match an expected saved or target state. NTFS actions use fixed fsutil modes. Drive optimization accepts one uppercase fixed-drive letter and invokes the Windows system utility directly. Per-user profiles cannot supply these arguments.

User controls are separate from device policies. The app location preference accepts Allow, Deny or Prompt and preserves missing state. The legacy integrated Copilot policy requires an appropriate edition, build, Windows update and template. The app does not remove a packaged assistant. See SCREENSHOT-SETTINGS.md for the supported scope of each request.

## 1.4.1 benchmark changes

The comparison code rejects missing game, driver or display data. A run with StrictMissed records both the number of frames strictly above the frame budget and the number more than 10% above it. When StrictMissed is absent, Missed retains the original exact-count meaning. The bracketed 10% margin is a reporting aid and has no effect on FPS or percentiles.

The desktop loads runs asynchronously and blocks capture or import until the state is available. A failed read leaves the source untouched. An explicit archive action moves runs.json into a fresh local directory. Benchmark notes and game executable drafts are separate and kept in memory while changing pages.
