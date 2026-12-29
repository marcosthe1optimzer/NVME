# NVME 1.5 • screenshot settings

The table combines repeated screenshots. Each row describes the actual scope of the closest controls. Search **Optimize → All** by label or service name. The app omits unsupported settings and missing services. The action button queues a change for review. Each card shows its detected value separately. **Review** on an all-user card starts a separate administrator confirmation. Recovery links to the system records where you can restore each saved change.

## Privacy, search and daily use

| Screenshot request | Where to look | What changes |
|---|---|---|
| Windows Widgets | Conveniences → Taskbar | The shortcut is per user. The panel policy disables the whole Widgets experience on eligible Windows 11 editions. |
| Activity history | Optimize → Privacy | Disable activity feed, publishing and upload policies. Existing data stays in place. |
| Location tracking | Optimize → Privacy and Search | Deny location access to apps using this account's permission. A separate policy limits location in Search. Device location and recovery remain available. |
| Storage Sense | Cleanup → Drives & storage | Stop automatic cleanup for the current account. Files stay in place. |
| Background apps | Optimize → Privacy | Restrict background permission for supported packaged apps. Classic desktop apps remain independent. |
| Microsoft telemetry | Optimize → Privacy | Limit diagnostic data to required on supported editions. Existing policies are preserved. See also Services. |
| Windows Error Reporting | Optimize → Privacy | Disable reporting for this user. Crash investigation may be harder. |
| Handwriting, typing and input personalization | Optimize → Privacy | Separate restrictions on implicit text and ink collection, typing insights and contact-name learning. Existing dictionaries remain. |
| Tailored experiences, app launch tracking, feedback | Optimize → Privacy | Separate preferences for personalized suggestions, launch history and feedback frequency. |
| Advertising ID | Optimize → Privacy | Turn off the advertising ID. The old ID may be lost. |
| Suggested content in Settings | Optimize → Privacy | Disable two promotional feed preferences on builds that use them. |
| Lock screen Spotlight | Optimize → Privacy | Turn off rotating lock screen images and optionally tips. |
| Silent installation and preinstalled app suggestions | Optimize → Privacy | Disable suggested app delivery, preinstalled app offers and Start app suggestions. Installed apps stay in place. |
| Bing web results | Optimize → Search | Enterprise and Education can restrict web queries. The Explorer search box policy affects recent suggestions and can also affect Bing on some builds. |
| Search highlights | Optimize → Search | Turn off dynamic search highlights. Personal and work cloud results have independent controls. |
| Cortana | Optimize → Search | Legacy Windows 10 policy only. Cortana is retired and may already be absent. |
| Store results and Store search suggestions | No independent switch | No verified Store-only switch was identified for current Windows. The app does not present Explorer search or app suggestions as a Store-specific block. |
| Clipboard sync and history | Optimize → Privacy | Two separate controls. Turning off history can erase previous clips. |
| Windows settings sync | Optimize → Privacy | Separate preferences for themes, browser, accessibility, language, Windows settings and credentials. Browser and Microsoft account features can have their own sync. |
| Find My Device | Unchanged | Device recovery remains available. |
| Delivery Optimization peer sharing | Network → Peer sharing | Use HTTP downloads without exchanging update files with other PCs. Windows Update, Delivery Optimization and Update Medic keep their startup modes. |

## AI, games and input

| Screenshot request | Where to look | What changes |
|---|---|---|
| Microsoft Copilot | Optimize → AI | Eligible legacy systems can disable the integrated sidebar. The Windows 11 shortcut is separate. The standalone Copilot app stays installed. |
| Recall | Optimize → AI | Stop saving snapshots on supported builds. **Windows can delete existing snapshots permanently.** |
| Click to Do | Optimize → AI | Disable Click to Do on builds with the policy. |
| Edge Compose | Optimize → AI | Restrict inline writing assistance in compatible Edge versions. |
| Paint AI | Optimize → AI | Review Cocreator, Image Creator and Generative Fill as one change on supported builds. |
| Notepad AI | Optimize → AI | Restrict AI writing features if the policy template is present and the app supports it. |
| AI service startup | Optimize → AI | Disable startup only for the installed AIHost service. |
| Xbox background services | Optimize → Games | Review XboxNetApiSvc and XblGameSave together. Multiplayer and save sync may break. |
| Game DVR and Xbox Bar | Optimize → Games | Game DVR capture, clip recording, background recording and the controller shortcut are separate choices. Game Bar remains installed and can still open. |
| Fullscreen optimizations | Optimize → Graphics | Apply the compatibility flag per detected supported game. This cannot force a game to use exclusive fullscreen. |
| Desktop Window Manager transparency | Optimize → Graphics or Conveniences → Visuals | Disable transparency effects. Desktop composition stays active. |
| GPU timer interrupt overhead | Timers offers a separate test | Boot timer overrides have no established GPU benefit. NVME leaves boot settings alone. Temporary requests affect NVME and provide no game latency guarantee. |
| Locked GPU card | Unchanged | The actual setting was obscured. |
| Keyboard repeat rate and delay | Optimize → Input | Set the repeat rate and the delay before a held key repeats separately. Neither shortens initial keypress latency. |
| Sticky, Filter and Toggle Keys | Optimize → Input | Disable each shortcut separately, preserving unrelated accessibility flags. |

## Services and storage

Under **Optimize → Services**, each service must exist and report a supported startup mode. The groups change only members that need a change. They do not stop active processes. A restart may be necessary. Each choice has its own warning and saved startup modes.

| Group or individual card | Windows services |
|---|---|
| Telemetry group and individual controls | DiagTrack, dmwappushservice |
| Search indexing group and individual controls | WSearch, SysMain |
| Diagnostics group and individual controls | DPS, WdiServiceHost, WdiSystemHost |
| Application compatibility and offline maps | PcaSvc, MapsBroker |
| Printer extensions, fax and touch keyboard | PrintNotify, Fax, TabletInputService |
| Streaming quality and connection sharing | QWAVE, SharedAccess |
| Device discovery and hosting | SSDPSRV, upnphost |
| Windows Insider | wisvc |
| Windows Update group, DoSvc and WaaSMedicSvc | Unchanged to preserve security updates, downloads and servicing repair. Peer sharing has a separate policy on Network. |

**Cleanup → Drives & storage** lists fixed drive letters. Windows chooses the appropriate operation for the selected volume. Disk optimization can take time and has no undo. The two NTFS controls change 8.3 name creation and last-access timestamp handling independently. They affect the whole machine. Restoring the setting cannot reconstruct missing aliases or historical timestamps. Legacy installers, backups and cleanup tools may depend on this metadata.

## Validation limits

NVME checks stored settings. Windows edition, build, hardware, policy and application version determine their effect. None of the screenshot switches alone establishes a performance gain. The test report separates automated checks, Wine checks and pending native Windows tests.

### Microsoft references

- [Windows AI policies](https://learn.microsoft.com/windows/client-management/mdm/policy-csp-windowsai)
- [News and interests](https://learn.microsoft.com/windows/client-management/mdm/policy-csp-newsandinterests)
- [Search policies](https://learn.microsoft.com/windows/client-management/mdm/policy-csp-search)
- [Privacy policies](https://learn.microsoft.com/windows/client-management/mdm/policy-csp-privacy)
- [Delivery Optimization](https://learn.microsoft.com/windows/client-management/mdm/policy-csp-deliveryoptimization)
- [Service configuration](https://learn.microsoft.com/windows/win32/api/winsvc/nf-winsvc-changeserviceconfigw)
- [Drive optimization](https://learn.microsoft.com/windows-server/administration/windows-commands/defrag)
- [NTFS short names](https://learn.microsoft.com/windows-server/administration/windows-commands/fsutil-8dot3name)
- [File system behavior](https://learn.microsoft.com/windows-server/administration/windows-commands/fsutil-behavior)
