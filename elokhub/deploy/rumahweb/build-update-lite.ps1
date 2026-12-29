# ==============================================================================
# BUILD UPDATE RINGAN KE RUMAHWEB (~9 MB — TANPA MP3 AUDIO STATIS 24 MB)
# Gunakan skrip ini untuk update rutin saat folder /home/eloe3382/elokhub/dist/audio
# sudah ada di server Rumahweb. Mengekstrak zip ini TIDAK menghapus dist/audio,
# .env, maupun storage/ di server!
#
# Jalankan di PowerShell Windows:
#   cd "d:\Project Code\Antigrafity\Annual Plan\elokhub\deploy\rumahweb"
#   .\build-update-lite.ps1
# ==============================================================================

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$rootDir   = Resolve-Path (Join-Path $scriptDir "..\..")
$feDir     = Join-Path $rootDir "frontend"
$beDir     = Join-Path $rootDir "backend"
$stageDir  = Join-Path $rootDir "dist-rumahweb-lite"
$zipPath   = Join-Path $rootDir "elokhub-update-lite.zip"

Write-Host "==> 1. Build Frontend Vue 3..." -ForegroundColor Cyan
Set-Location $feDir
npm run build
if ($LASTEXITCODE -ne 0) { throw "Frontend build gagal!" }

Write-Host "==> 2. Cross-compile Backend Go (Linux amd64, CGO_ENABLED=0)..." -ForegroundColor Cyan
if (Test-Path $stageDir) { Remove-Item -Recurse -Force $stageDir }
New-Item -ItemType Directory -Path $stageDir | Out-Null

Set-Location $beDir
$env:GOOS = "linux"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
$env:PATH = "C:\Program Files\Go\bin;" + $env:PATH

go build -ldflags="-s -w" -o (Join-Path $stageDir "elokhub-linux") ./cmd/server
if ($LASTEXITCODE -ne 0) { throw "Backend Go Linux build gagal!" }

Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue

Write-Host "==> 3. Menyalin frontend/dist (tanpa dist/audio/*.mp3)..." -ForegroundColor Cyan
Copy-Item -Recurse (Join-Path $feDir "dist") (Join-Path $stageDir "dist")
$audioDir = Join-Path $stageDir "dist\audio"
if (Test-Path $audioDir) {
  Remove-Item -Recurse -Force $audioDir
}

Copy-Item (Join-Path $scriptDir "keepalive.sh") (Join-Path $stageDir "keepalive.sh")
Copy-Item (Join-Path $scriptDir "update.sh") (Join-Path $stageDir "update.sh")

foreach ($f in @("keepalive.sh", "update.sh")) {
  $p = Join-Path $stageDir $f
  $txt = (Get-Content -Raw -Path $p) -replace "`r`n", "`n"
  [System.IO.File]::WriteAllText($p, $txt, (New-Object System.Text.UTF8Encoding $false))
}

Write-Host "==> 4. Membuat arsip ZIP RINGAN (tanpa MP3)..." -ForegroundColor Cyan
if (Test-Path $zipPath) { Remove-Item -Force $zipPath }
Compress-Archive -Path (Join-Path $stageDir "*") -DestinationPath $zipPath
Remove-Item -Recurse -Force $stageDir

$sizeMB = [math]::Round((Get-Item $zipPath).Length / 1MB, 2)
Write-Host ""
Write-Host "SELESAI! Paket UPDATE RINGAN siap upload ke /home/eloe3382/elokhub:" -ForegroundColor Green
Write-Host "  ZIP  : $zipPath ($sizeMB MB)" -ForegroundColor Yellow
Write-Host "  Note : File dist/audio/*.mp3, .env, dan storage/ di server TETAP AMAN!" -ForegroundColor Cyan
