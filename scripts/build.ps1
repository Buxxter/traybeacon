#Requires -Version 5.1
<#
.SYNOPSIS
    Builds the traybeacon executable as a single self-contained binary.

.DESCRIPTION
    Uses CGO_ENABLED=0 and the windowsgui subsystem so the resulting
    executable does not open a console window. The version string is
    injected into main.version; by default it is taken from git describe.

.PARAMETER Version
    Explicit version string. When empty, git describe --tags --always --dirty
    is used and "dev" is the fallback.

.PARAMETER Output
    Output path relative to the repository root. Defaults to
    bin/traybeacon.exe.
#>
[CmdletBinding()]
param(
    [string]$Version = "",
    [string]$Output = "bin/traybeacon.exe"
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

    $env:CGO_ENABLED = "0"
    $out = Join-Path $root $Output
    New-Item -ItemType Directory -Force -Path (Split-Path $out) | Out-Null

    $ldflags = "-H=windowsgui -s -w -X main.version=$Version"
    go build -trimpath -ldflags $ldflags -o $out ./cmd/traybeacon
    if ($LASTEXITCODE -ne 0) {
        throw "go build failed with exit code $LASTEXITCODE"
    }

    Write-Host "built $out ($Version)"
}
finally {
    Pop-Location
}
