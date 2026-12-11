# Runs every test of tigr-url from the repository root.
# Usage: powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 [-Daomai path\to\daomai.exe]
param([string]$Daomai = $(if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }))
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
$failed = 0
foreach ($t in 'legacy_probe', 'api_probe', 'rfc3986_probe', 'wpt_probe', 'idna_probe') {
    Write-Host "== $t"
    & $Daomai run --strict --path . "tests/$t.tg"
    if ($LASTEXITCODE -ne 0) { Write-Host "FAILED $t (exit $LASTEXITCODE)"; $failed++ }
}
if ($failed -ne 0) { exit 1 }
Write-Host 'all tigr-url tests passed'
