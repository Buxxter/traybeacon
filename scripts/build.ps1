#Requires -Version 5.1
<#
.SYNOPSIS
    Builds the Tray Beacon executable as a single self-contained binary.

.DESCRIPTION
    Generates the Windows resource file (icon, manifest, version info) and
    builds the executable without a console window. The version string is
    injected into main.version; by default it is taken from git describe.

    Resource generation downloads go-winres once (Go module cache); use
    -SkipResources for an offline build with an already generated .syso.

    The script refuses to build while an instance is running from the output
    path, because the executable file is locked.

.PARAMETER Version
    Explicit version string. When empty, git describe --tags --always --dirty
    is used and "dev" is the fallback.

.PARAMETER Output
    Output path relative to the repository root.

.PARAMETER Arch
    Target architecture for GOARCH and for the generated resources.

.PARAMETER SkipResources
    Do not regenerate cmd/traybeacon/rsrc_windows_<arch>.syso.
#>
[CmdletBinding()]
param(
    [string]$Version = "",
    [string]$Output = "bin/traybeacon.exe",
    [string]$Arch = "amd64",
    [switch]$SkipResources
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
    if (-not $Version) {
        $Version = "dev"
        try {
            $described = git describe --tags --always --dirty 2>$null
            if ($LASTEXITCODE -eq 0 -and $described) {
                $Version = $described.Trim()
            }
        }
        catch {
            # No git available or no commits yet; keep the default.
        }
    }

    $out = Join-Path $root $Output
    $processName = [IO.Path]::GetFileNameWithoutExtension($Output)
    $running = @(Get-Process -Name $processName -ErrorAction SilentlyContinue | Where-Object {
        try {
            $_.Path -and ([IO.Path]::GetFullPath($_.Path) -ieq $out)
        }
        catch {
            $false
        }
    })
    if ($running.Count -gt 0) {
        $pids = ($running | ForEach-Object { $_.Id }) -join ", "
        throw "Tray Beacon is running from $out (PID: $pids). Exit it before building."
    }

    if (-not $SkipResources) {
        $fileVersion = "0.1.0.0"
        if ($Version -match '^v?(\d+)\.(\d+)\.(\d+)') {
            $fileVersion = "{0}.{1}.{2}.0" -f $Matches[1], $Matches[2], $Matches[3]
        }

        go run github.com/tc-hib/go-winres@v0.3.3 make `
            --in cmd/traybeacon/winres.json `
            --out cmd/traybeacon/rsrc `
            --arch $Arch `
            --product-version $fileVersion `
            --file-version $fileVersion
        if ($LASTEXITCODE -ne 0) {
            throw "go-winres failed with exit code $LASTEXITCODE"
        }
    }

    $env:CGO_ENABLED = "0"
    $env:GOARCH = $Arch
    New-Item -ItemType Directory -Force -Path (Split-Path $out) | Out-Null

    $ldflags = "-H=windowsgui -s -w -X main.version=$Version"
    go build -trimpath -ldflags $ldflags -o $out ./cmd/traybeacon
    if ($LASTEXITCODE -ne 0) {
        throw "go build failed with exit code $LASTEXITCODE"
    }

    Write-Host "built $out ($Version, $Arch)"
}
finally {
    Pop-Location
}
