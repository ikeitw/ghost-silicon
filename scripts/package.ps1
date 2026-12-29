# scripts/package.ps1
# Builds and packages ghost-silicon into a zip archive for distribution.
# Usage: .\scripts\package.ps1 [-Version "0.1.0"] [-OutDir "dist"]

param(
    [string]$Version = "0.1.0",
    [string]$OutDir  = "dist"
)

$ErrorActionPreference = "Stop"

New-Item -ItemType Directory -Force -Path $OutDir | Out-Null

# Keep the release build separate from the local development executable.
$buildDir = Join-Path $OutDir "windows-amd64"
& "$PSScriptRoot\build.ps1" -OutDir $buildDir -Version $Version
if ($LASTEXITCODE -ne 0) { throw "Release build failed." }

$ZipName = "ghost-silicon-v$Version-windows-amd64.zip"
$ZipPath = Join-Path $OutDir $ZipName

Write-Host "Packaging $ZipName..." -ForegroundColor Cyan

Compress-Archive -Force -Path @(
    (Join-Path $buildDir "ghost-silicon.exe"),
    "configs\",
    "profiles\",
    "docs\",
    "README.md"
) -DestinationPath $ZipPath

Write-Host "Package ready: $ZipPath" -ForegroundColor Green
