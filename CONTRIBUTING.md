# Contributing to NVME

Start with a reproducible observation or a focused change. Read the [architecture](docs/ARCHITECTURE.md) and [safety rules](docs/SAFETY.md) before editing the Windows backend.

## Report a problem

Search [existing issues](https://github.com/marcosthe1optimzer/NVME/issues) first. Include the NVME version, Windows build, page or setting, expected result and what happened. For display problems include the window size, Windows text size and display scale. Use synthetic values or a cropped, redacted screenshot. Follow [SECURITY.md](SECURITY.md) for sensitive concerns.

## Check a patch

Use Go 1.26.4. Fork the repository, create a short-lived branch and keep each pull request focused. The committed dependency supports offline builds.

On a Linux development machine run

```sh
gofmt -l cmd internal
go vet ./...
go test -count=1 -race ./...
GOOS=windows GOARCH=amd64 go vet ./...
```

Formatting should produce no output. The portable suite covers the engine, profiles, timing, benchmark calculations and platform logic. Cross-compiling checks Windows code without exercising Win32.

In a disposable Windows x64 environment, run PowerShell from the repository root

```powershell
$env:GOFLAGS = '-buildvcs=false -mod=vendor'
Remove-Item Env:NVME_FIXTURE -ErrorAction SilentlyContinue
go vet ./...
go test -count=1 -v ./cmd/nvme
$env:NVME_FIXTURE = '1'
go vet ./...
go test -count=1 ./...
Remove-Item Env:NVME_FIXTURE
```

Two desktop tests skip without the fixture flag. The enabled suite draws controls in memory and uses disposable registry keys. The optional PowerShell provider test uses local mocks. Set `NVME_PS_FIXTURE` to the path of PowerShell 7 to include it. Use [the Windows build script](Build-Windows.ps1) with NSIS 3.11 to verify packaging.

## Review expectations

- **Settings** — document the supported OS and API, prior and proposed values, reason to block a change, confirmation path, read-back and restore behavior. Preserve policy and changes made by other tools.
- **UI** — check keyboard and pointer operation, contrast, small windows and changed results after a rescan. A removed selection must never activate its replacement.
- **Performance** — include the baseline, workload, power source, repeated samples and variability. Frame times, timer precision and input latency measure different things.
- **Testing** — give exact commands, platforms, skips and remaining manual checks. Identify Wine and simulated data explicitly. Keep raw diagnostic files, personal paths and binaries out of commits.

Explain the user-visible result and link any related issue. Prefer a regression test that fails on the previous behavior. Send changes against `main`. Contributions are licensed under the [MIT License](LICENSE).
