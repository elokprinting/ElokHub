# ==============================================================================
# BUILD PAKET SIAP UPLOAD KE RUMAHWEB (LINUX AMD64 + FRONTEND DIST)
# Jalankan di PowerShell Windows:
#   cd "d:\Project Code\Antigrafity\Annual Plan\elokhub\deploy\rumahweb"
#   .\build-rumahweb.ps1
# ==============================================================================

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$rootDir   = Resolve-Path (Join-Path $scriptDir "..\..")
$feDir     = Join-Path $rootDir "frontend"
$beDir     = Join-Path $rootDir "backend"
$outDir    = Join-Path $rootDir "dist-rumahweb"
$zipPath   = Join-Path $rootDir "elokhub-rumahweb-deploy.zip"

Write-Host "==> 1. Build Frontend Vue 3..." -ForegroundColor Cyan
Set-Location $feDir
npm run build
if ($LASTEXITCODE -ne 0) { throw "Frontend build gagal!" }

Write-Host "==> 2. Cross-compile Backend Go (Linux amd64, CGO_ENABLED=0)..." -ForegroundColor Cyan
if (Test-Path $outDir) { Remove-Item -Recurse -Force $outDir }
New-Item -ItemType Directory -Path $outDir | Out-Null

Set-Location $beDir
$env:GOOS = "linux"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
$env:PATH = "C:\Program Files\Go\bin;" + $env:PATH

go build -ldflags="-s -w" -o (Join-Path $outDir "elokhub-linux") ./cmd/server
if ($LASTEXITCODE -ne 0) { throw "Backend Go Linux build gagal!" }

# Reset GOOS/GOARCH agar sesi tidak terpengaruh
Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue

Write-Host "==> 3. Menyalin frontend/dist dan file konfigurasi Rumahweb..." -ForegroundColor Cyan
Copy-Item -Recurse (Join-Path $feDir "dist") (Join-Path $outDir "dist")
Copy-Item (Join-Path $scriptDir ".env.rumahweb") (Join-Path $outDir ".env")
Copy-Item (Join-Path $scriptDir "keepalive.sh") (Join-Path $outDir "keepalive.sh")
Copy-Item (Join-Path $scriptDir "update.sh") (Join-Path $outDir "update.sh")
Copy-Item (Join-Path $scriptDir ".htaccess") (Join-Path $outDir "htaccess_untuk_subdomain_hub.txt")

# Convert keepalive.sh, update.sh & .env line endings to LF (Linux-safe!)
foreach ($f in @("keepalive.sh", "update.sh", ".env", "htaccess_untuk_subdomain_hub.txt")) {
  $p = Join-Path $outDir $f
  $txt = (Get-Content -Raw -Path $p) -replace "`r`n", "`n"
  [System.IO.File]::WriteAllText($p, $txt, (New-Object System.Text.UTF8Encoding $false))
}

Write-Host "==> 4. Membuat arsip ZIP siap upload..." -ForegroundColor Cyan
if (Test-Path $zipPath) { Remove-Item -Force $zipPath }
Compress-Archive -Path (Join-Path $outDir "*") -DestinationPath $zipPath

Write-Host ""
Write-Host "SELESAI! File siap upload ke cPanel Rumahweb:" -ForegroundColor Green
Write-Host "  ZIP : $zipPath" -ForegroundColor Yellow
Write-Host "  Dir : $outDir" -ForegroundColor Yellow
