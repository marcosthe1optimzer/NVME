# NVME roadmap

The current source is the 1.5.4 preview. These are open validation and design tasks. The [test report](TEST-REPORT.md) records completed checks and previous results.

| Priority | Work | Completion criteria |
| --- | --- | --- |
| 1 | Clean Windows acceptance | Verify install, upgrade, custom paths and uninstall in a disposable x64 VM. Check history and recovery after an interrupted change. Record OS build and observed results. |
| 2 | Driver and display accuracy | Compare inventory against Device Manager on integrated and hybrid systems. Test a disconnected display and a driver rescan. Distinguish missing measurements from disabled features. |
| 3 | Accessibility | Validate keyboard navigation and focus after rescans on Windows. Check 150% and 225% text sizes, contrast themes and monitor transitions. Test a future read-only UI Automation provider with Narrator. |
| 4 | Measurement quality | Compare matched runs on AC and on battery. Document power plan and driver changes, sample spread and any inconclusive results. |
| 5 | Release readiness | Verify package contents and checksums on a clean machine, document remaining limitations and evaluate Windows code signing. |

For new settings, include a documented Windows interface, applicability checks, recovery behavior and a repeatable test. Preserve existing third-party power plans. Keep experimental changes out of presets.
