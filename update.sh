#!/bin/bash
# ==============================================================================
# ELOKHUB 1-COMMAND UPDATE SCRIPT UNTUK CPANEL TERMINAL RUMAHWEB
# Cara pakai:
#   ~/elokhub/update.sh
# Otomatis menarik build terbaru dari branch `deploy`, tanpa menyentuh .env
# maupun database & media di folder storage/.
# ==============================================================================
set -euo pipefail

APP_DIR="$HOME/elokhub"
cd "$APP_DIR"

echo "==> [1/4] Mengambil build terbaru dari GitHub (branch deploy)..."
git fetch origin deploy --depth=1
git reset --hard origin/deploy

echo "==> [2/4] Menyesuaikan izin eksekusi..."
chmod +x elokhub-linux keepalive.sh update.sh

echo "==> [3/4] Merestart server ElokHub..."
pkill -f "$APP_DIR/elokhub-linux" || true
sleep 1
./keepalive.sh
sleep 2

echo "==> [4/4] Verifikasi kesehatan server..."
curl -s http://127.0.0.1:8088/api/health
echo ""
echo "SELESAI! https://hub.elokprinting.com sudah memakai versi terbaru."
