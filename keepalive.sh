#!/bin/bash
# ==============================================================================
# ELOKHUB KEEPALIVE WATCHDOG UNTUK CPANEL CRON JOB RUMAHWEB
# Pasang di cPanel -> Cron Jobs setiap 1 menit (* * * * *):
#   /bin/bash $HOME/elokhub/keepalive.sh >/dev/null 2>&1
# ==============================================================================

APP_DIR="$HOME/elokhub"
BIN="$APP_DIR/elokhub-linux"
LOG="$APP_DIR/elokhub.log"

cd "$APP_DIR" || exit 1

# Cek apakah binary sudah berjalan
if pgrep -f "$BIN" >/dev/null 2>&1; then
  exit 0
fi

# Pastikan binary executable
chmod +x "$BIN"

# Jalankan di background dalam mode hemat resource
nohup "$BIN" >> "$LOG" 2>&1 &
