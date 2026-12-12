$ErrorActionPreference = "Stop"
$env:PATH = "C:\Program Files\Go\bin;$env:PATH"
$env:CGO_ENABLED = "0"

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Write-Output "Building ElokHub Frontend (Vue 3)..."
Set-Location (Join-Path $root "frontend")
npm run build
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Output "Starting ElokHub Unified Server (Go Fiber + Vue SPA) on http://localhost:8080 ..."
Set-Location (Join-Path $root "backend")
go run ./cmd/server
