<p align="center">
  <img src="cmd/nvme/winres/icon.png" alt="" width="76">
</p>
<h1 align="center">NVME</h1>
<p align="center"><strong>Inspect Windows settings, review changes and measure the result.</strong></p>
<p align="center">
  Windows 11 &amp; Windows 10 22H2 · x64 · Go · <a href="LICENSE">MIT</a>
</p>
<p align="center">
  <a href="https://github.com/marcosthe1optimzer/NVME/actions/workflows/windows.yml"><img alt="Latest verification on main" src="https://github.com/marcosthe1optimzer/NVME/actions/workflows/windows.yml/badge.svg?branch=main"></a>
</p>
<p align="center">
  <a href="#download-nvme-154">Download</a> ·
  <a href="docs/USER-GUIDE.md">User guide</a> ·
  <a href="#build-on-windows">Build</a> ·
  <a href="docs/SAFETY.md">Safety</a> ·
  <a href="docs/ROADMAP.md">Roadmap</a> ·
  <a href="CONTRIBUTING.md">Contribute</a>
</p>

NVME is a Windows desktop optimizer for people who want to see what a setting changes before applying it. Compare live and saved values, queue a few changes, then review the original and proposed values together. The app keeps a local recovery history. It runs without an account.

> [!IMPORTANT]
> **1.5.4 is an unsigned preview.** Try it in a disposable Windows VM first. Setup and scans apply no optimizations. Some actions can clear existing history or interrupt services. Read the warning on each card. Uninstalling leaves settings in place.

## Download NVME 1.5.4

**[Windows x64 installer](https://github.com/marcosthe1optimzer/NVME/releases/download/v1.5.4/NVME-Setup.exe)** · [Portable ZIP](https://github.com/marcosthe1optimzer/NVME/releases/download/v1.5.4/NVME-1.5.4-windows-x64-unsigned.zip) · [SHA-256 checksums](https://github.com/marcosthe1optimzer/NVME/releases/download/v1.5.4/SHA256SUMS.txt) · [Release notes](https://github.com/marcosthe1optimzer/NVME/releases/tag/v1.5.4)

No GitHub account is required. Use the installer to choose a folder or extract the ZIP and start `NVME.exe` as a standard user. Windows may show **Unknown publisher** because these files are unsigned. Keep Windows protections enabled.

To check the installer, run `Get-FileHash .\NVME-Setup.exe -Algorithm SHA256` in PowerShell and compare the result with the linked checksums. A matching hash confirms file integrity. It cannot verify publisher identity.

![NVME Optimize showing Game Mode, recording options and the review queue](docs/screens/NVME-Optimize.png)

*Optimize in 1.5.4 under Wine.* [Queue a change](docs/screens/NVME-Staged.png) · [Review its values](docs/screens/NVME-Review.png) · [Inspect a privacy warning](docs/screens/NVME-Privacy.png)

## Try a change without applying it

1. Start **NVME.exe** as a standard user. Wait for the scan to finish.
2. Open **Optimize** and search for **Mouse hover delay**. Compare any live and saved readings. A missing preference means Windows reported no explicit value.
3. If available, queue **0 ms** and open **Review changes**. This setting controls hover events in compatible apps. Clicks and mouse polling are separate.
4. Remove the change from the queue to end the trial. For an applied batch, use **Recovery → Undo last batch** under the same Windows account.

## What you can check

| Area | What NVME shows |
| --- | --- |
| Optimize and Conveniences | 158 catalog entries, including 15 experiments. Availability depends on Windows, hardware and policy. |
| Power and Games | The active plan, individual AC settings and how closely a plan matches the NVME targets. The score describes settings. Benchmark games separately to measure FPS. |
| Drivers and Diagnostics | Detected hardware and driver details, with duplicate packages grouped together. NVME does not install drivers. |
| Timers and Benchmarks | Timer wake-up error and PresentMon frame-time comparisons. Neither measures end-to-end input latency. |
| Network and Security | Connection checks, temporary per-game QoS rules, Defender and firewall readings. Network checks require consent. |
| Cleanup and Recovery | Review eligible temporary files, move them to quarantine and restore them. A move on the same volume frees no disk space. |

[Setting reference](docs/SCREENSHOT-SETTINGS.md) · [Compatibility](docs/COMPATIBILITY.md) · [Test evidence and limitations](docs/TEST-REPORT.md)

The [Windows release check](https://github.com/marcosthe1optimzer/NVME/actions/runs/52487947194) tested a clean silent install into a custom folder, verified the installed files and read all 158 settings and six profiles through the CLI. Interactive setup, hardware behavior and game performance still need testing.

## Build on Windows

Use Windows x64, **Go 1.26.4**, **NSIS 3.11** and PowerShell 5.1 or 7. Run these commands in a clean development environment.

```powershell
git clone https://github.com/marcosthe1optimzer/NVME.git
Set-Location NVME
.\Build-Windows.ps1
```

The script uses the vendored Go dependency, runs tests and vet, and writes the desktop app, CLI, installer and SHA-256 checksums to `release\1.5.4\`. For a custom NSIS installation, pass `-MakeNSIS` with the compiler path.

To inspect the catalog and profiles without applying changes, run

```powershell
.\release\1.5.4\NVME-CLI.exe tweaks
.\release\1.5.4\NVME-CLI.exe profiles
```

Keep raw diagnostics and recovery files private. See [security and privacy](SECURITY.md) before sharing a report.

## Work on NVME

| Path | Responsibility |
| --- | --- |
| [cmd/nvme](cmd/nvme) · [cmd/nvme-cli](cmd/nvme-cli) | Win32 interface, keyboard navigation, rendering and read-only CLI |
| [internal/engine](internal/engine) · [internal/profiles](internal/profiles) | Catalog, validation, change history and profile selection |
| [internal/platform](internal/platform) | Windows APIs, inventory and policy checks |
| [internal/bench](internal/bench) · [internal/timing](internal/timing) | Frame-time analysis and timer tests |
| [installer](installer) | NSIS setup and uninstall |

Maintained by [@marcosthe1optimzer](https://github.com/marcosthe1optimzer). Start with the [contribution guide](CONTRIBUTING.md) or [architecture notes](docs/ARCHITECTURE.md).

NVME is distributed under the [MIT License](LICENSE). Third-party components retain their [own notices](docs/notices).
