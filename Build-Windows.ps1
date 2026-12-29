# Windows 10 22H2 or Windows 11 x64. Build with Go 1.26.4 and NSIS 3.11.
[CmdletBinding()]
param([string] $MakeNSIS = "")
$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest
function Invoke-NvmeBuildStep([string]$Program, [string[]]$Arguments) {
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Program failed with exit code $LASTEXITCODE" }
}
# Environment variables are process-wide even when this script runs in a child scope.
$previous = @{}
foreach ($name in 'GOTOOLCHAIN','GOOS','GOARCH','CGO_ENABLED','GOFLAGS','NVME_FIXTURE') {
    $previous[$name] = [Environment]::GetEnvironmentVariable($name)
}
Push-Location $PSScriptRoot
try {
    if (-not [Environment]::Is64BitOperatingSystem -or $env:OS -ne 'Windows_NT') { throw "Build on Windows x64" }
    if (-not $MakeNSIS) {
        $tool = Get-Command makensis.exe -ErrorAction SilentlyContinue
        if ($tool) { $MakeNSIS = $tool.Source }
        else { $MakeNSIS = Join-Path ${env:ProgramFiles(x86)} 'NSIS\makensis.exe' }
    }
    if (-not (Test-Path -LiteralPath $MakeNSIS)) { throw "Install NSIS 3.11 or pass -MakeNSIS with its full path" }
    $env:GOTOOLCHAIN = 'local'
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    $env:GOFLAGS = '-buildvcs=false -mod=vendor'
    if ((go env GOVERSION) -ne 'go1.26.4') { throw 'Use Go 1.26.4 for this release' }
    $out = Join-Path $PSScriptRoot 'release\1.5.4'
    New-Item -Path $out -ItemType Directory -Force | Out-Null
    $env:NVME_FIXTURE = '1'
    Invoke-NvmeBuildStep 'go' @('test','-count=1','./...')
    Invoke-NvmeBuildStep 'go' @('vet','./...')
    Invoke-NvmeBuildStep 'go' @('build','-trimpath','-ldflags=-H=windowsgui','-o',"$out\NVME.exe",'./cmd/nvme')
    Invoke-NvmeBuildStep 'go' @('build','-trimpath','-o',"$out\NVME-CLI.exe",'./cmd/nvme-cli')
    Invoke-NvmeBuildStep $MakeNSIS @('/V2','installer\setup.nsi')
    $cards = & "$out\NVME-CLI.exe" tweaks | Out-String | ConvertFrom-Json
    if ($LASTEXITCODE -ne 0 -or $cards.Count -ne 158 -or @($cards | Where-Object { $_.Kind -notin @("DWORD","String","Create","Plan","AC","Hotkey","DX","GameGPU","GameFS","Startup") -or !$_.Target }).Count) { throw 'Catalog smoke test failed' }
    $hashes = foreach ($name in 'NVME-Setup.exe','NVME.exe','NVME-CLI.exe') {
        $hash = Get-FileHash -Algorithm SHA256 -LiteralPath (Join-Path $out $name)
        "$($hash.Hash.ToLowerInvariant())  $name"
    }
    Set-Content -LiteralPath "$out\SHA256SUMS.txt" -Value $hashes -Encoding Ascii
    Copy-Item 'docs\USER-GUIDE.md' -Destination (Join-Path $out 'README.md') -Force
    Copy-Item 'LICENSE' -Destination $out -Force
    Copy-Item 'docs' -Destination $out -Recurse -Force
    Write-Host "Unsigned NVME build written to $out"
} finally {
    Pop-Location
    foreach ($name in $previous.Keys) {
        if ($null -eq $previous[$name]) {
            Remove-Item -LiteralPath "Env:$name" -ErrorAction SilentlyContinue
        } else {
            [Environment]::SetEnvironmentVariable($name, $previous[$name])
        }
    }
}
