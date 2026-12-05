#Requires -Version 5.1
<#
.SYNOPSIS
    Builds assets/mdi.zip from a pinned Material Design Icons release.

.DESCRIPTION
    Downloads the @mdi/svg npm package of the requested version, packs every
    SVG together with the upstream LICENSE and a NOTICE file into a single
    zip, and records the version in assets/mdi/VERSION.

    The archive is committed to the repository; the application embeds it and
    never touches the network at runtime.

.PARAMETER Version
    @mdi/svg package version to use.
#>
[CmdletBinding()]
param(
    [string]$Version = "7.4.47"
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
$work = Join-Path $env:TEMP ("mdi-" + [guid]::NewGuid().ToString("N"))

try {
    New-Item -ItemType Directory -Path $work | Out-Null

    $tgz = Join-Path $work "svg.tgz"
    $url = "https://registry.npmjs.org/@mdi/svg/-/svg-$Version.tgz"
    Write-Host "downloading $url"
    Invoke-WebRequest -Uri $url -OutFile $tgz
    tar -xzf $tgz -C $work
    if ($LASTEXITCODE -ne 0) {
        throw "failed to extract $tgz"
    }

    $svgDir = Join-Path $work "package/svg"
    if (-not (Test-Path -LiteralPath $svgDir)) {
        throw "svg directory not found in the package"
    }

    $stage = Join-Path $work "stage"
    New-Item -ItemType Directory -Path $stage | Out-Null
    Copy-Item -Path (Join-Path $svgDir "*.svg") -Destination $stage

    $license = Join-Path $stage "LICENSE"
    Invoke-WebRequest -Uri "https://raw.githubusercontent.com/Templarian/MaterialDesign/master/LICENSE" -OutFile $license

    $notice = @"
Material Design Icons
Version: $Version
Source: https://github.com/Templarian/MaterialDesign
License: Apache License 2.0 (see LICENSE)
"@
    Set-Content -LiteralPath (Join-Path $stage "NOTICE") -Value $notice -Encoding ASCII

    $zip = Join-Path $root "assets/mdi.zip"
    if (Test-Path -LiteralPath $zip) {
        Remove-Item -LiteralPath $zip -Force
    }
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    [IO.Compression.ZipFile]::CreateFromDirectory($stage, $zip)

    $versionDir = Join-Path $root "assets/mdi"
    New-Item -ItemType Directory -Force -Path $versionDir | Out-Null
    Set-Content -LiteralPath (Join-Path $versionDir "VERSION") -Value $Version -Encoding ASCII

    Write-Host "built $zip ($Version)"
}
finally {
    Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
}
