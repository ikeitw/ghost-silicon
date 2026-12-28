# scripts/test.ps1
# Runs the full test suite on Windows.
# Usage: .\scripts\test.ps1 [-Race] [-Cover]

param(
    [switch]$Race,
    [switch]$Cover
)

$ErrorActionPreference = "Stop"

$env:GOOS   = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = if ($Race) { "1" } else { "0" }

$testArgs = @("test", "-timeout=120s", "-v")

if ($Race)  { $testArgs += "-race" }
if ($Cover) { $testArgs += "-coverprofile=coverage.out" }

Write-Host "Running tests..." -ForegroundColor Cyan
& go @testArgs ./...

if ($LASTEXITCODE -ne 0) {
    Write-Host "Tests failed." -ForegroundColor Red
    exit 1
}

if ($Cover) {
    go tool cover "-html=coverage.out" -o coverage.html
    if ($LASTEXITCODE -ne 0) { throw "Coverage generation failed." }
    Write-Host "Coverage report: coverage.html" -ForegroundColor Green
}

Write-Host "All tests passed." -ForegroundColor Green
