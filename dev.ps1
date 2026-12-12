# Windows entry point. No WSL, Docker or GNU Make required.
$ErrorActionPreference = 'Stop'
& python (Join-Path $PSScriptRoot 'scripts/dev.py') @args
exit $LASTEXITCODE
