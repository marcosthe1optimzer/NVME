# Security and privacy

NVME 1.5.4 is an unsigned preview. The current development branch is the target for fixes. Keep Windows protections enabled and test with a disposable Windows account or VM.

## Report a security issue

If GitHub shows **Report a vulnerability** in the [Security tab](https://github.com/marcosthe1optimzer/NVME/security), use that private channel. If the option is missing, open a public issue with only a request for a private contact method. Withhold sensitive details until a private channel is available.

For a private report, include the affected version or commit, Windows build, required permissions and impact. Use a minimal example with synthetic data. Avoid sharing credentials, private keys, personal files or real device identifiers.

## Protect local data

- Keep `%LOCALAPPDATA%\NVME` private. Recovery records, benchmark notes and file names can identify a person or device.
- Never attach raw CLI diagnostics, crash dumps, quarantine contents or registry exports to a public issue. Review even a redacted export before sharing it.
- Restore changes from the same Windows account before removing NVME. Uninstalling does not reverse system settings.
- For unexpected behavior, stop applying changes. Preserve recovery data and consult the [user guide](docs/USER-GUIDE.md) and [safety notes](docs/SAFETY.md).
