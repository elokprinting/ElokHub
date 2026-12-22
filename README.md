# ElokHub — Annual Meeting Elok 2027 (Xpansion)

**ElokHub** adalah aplikasi web pendamping resmi **Annual Meeting Elok 2027 — Xpansion** (Elok Creative Indonesia & Elok Printing) yang menggabungkan pengalaman peserta 3D interaktif, sistem presensi 1-QR, kamera & photo wall live, notifikasi push PWA, serta konsol operasional panitia bergaya **OBS Studio Mode** untuk kontrol multi-proyektor dan audio ballroom.

---

## Ringkasan Fitur Utama

### 1. Pengalaman Peserta (Mobile-First, Tema Gelap & Terang)
- **Gedung & Denah 3D Interaktif (`/checkin`, `/`)**
  - Model 3D gedung **Aston Jambi (12 Lantai + Basement B1)** yang dapat diputar dan diklik langsung tiap lantainya untuk membuka denah 3D:
    - **Basement B1** — Denah Parkiran Bawah Tanah (Mobil, Motor, VIP, Ramp, dan Lift Lobby).
    - **Lantai 1** — Denah Ruang Makan & Buffet (Jade Restaurant, Coffee/Tea Station, Meja VIP).
    - **Lantai 2** — Denah Ballroom Meeting & lokasi duduk peserta (mendukung upload model `.glb` kustom).
    - **Lantai Kamar Terpisah** — Denah khusus **Kamar Putri (Perempuan)** dan **Kamar Putra (Laki-Laki)** dengan animasi pintu 3D & **Room Reveal Lock** (terkunci di server hingga pukul `16.50 WIB`).
  - **Starting Kit 3D** — Karakter interaktif untuk cek dresscode Pagi, Malam, Minggu, daftar perlengkapan, dan lirik *Yel-Yel BRIGHT*.
- **Presensi 1-QR (`Pagi`, `Malam`, & `ATK`)** — Scan 1 QR bersama, pilih nama, otomatis masuk ke E-Pass personal dengan pengingat *GajiHub*.
- **Jadwal, Lokasi & Gudang Materi (`/rundown`)** — Rundown peserta bebas spoiler, info fasilitas hotel, kontak LO, serta unduhan materi/dokumen acara.
- **Kamera Instan, Galeri & Photobooth (`/instan`, `/galeri`)** — Jepret foto dengan bingkai squircle, reaksi live, sorotan ke Photo Wall, serta cetak strip photobooth HD PNG.
- **Quiz Interaktif & Catatan/Resolusi 2027 (`/quiz`)** — Jawab kuis realtime dari HP dengan klasemen otomatis, simpan catatan sesi, dan kirim Resolusi 2027 ke layar.
- **Notifikasi Push PWA + Alarm Web** — Mendukung Web Push layar kunci (VAPID Pure-Go + Service Worker + panduan iOS *Add to Home Screen*) serta popup alarm bunyi + getar secara realtime.

### 2. Konsol Panitia Bergaya OBS Studio (1 Layar, Gelap & Terang)
- **Operator Console (`/operator`)**
  - **Dual Monitor 16:9** (`Preview` | tombol `Tayangkan` & toggle `Langsung` | `Program · LIVE`).
  - **4 OBS Docks sejajar**: `Scenes`, `Sources` (Import PPTX/Gambar, Rundown, Quiz, Grand Launching, Banner), `Audio Mixer` (VU meter, BGM, `MC Bicara` auto-ducking, SFX pads), dan `Controls` (Timer, stepper `< Sesi >`, modal `Ruang 3D`, `Sound Desk` penuh dengan trim/fade/EQ, `Background`, dan `Notif`).
- **Studio Acara (`/acara`)**
  - 3 OBS Docks (`Menu & Kontrol`, `Utama`, `QR & Info`): sakelar Scan QR, Sesi Pagi/Malam, Kunci Kamar, Nama Hotel, pengumuman cepat, presensi & ATK, import/export Excel, 17 kamar & serah-terima kunci, denah meja, checklist persiapan, serta tombol **Notif / Colek**.
- **Studio Dokumentasi (`/dokumentasi`)**
  - 3 OBS Docks (`Menu & Filter`, `Media`, `Upload & Wall`): batch upload foto resmi fotografer, moderasi & Spotlight ke `/wall`, pengaturan animasi Photo Wall, moderasi Resolusi 2027, target momen, export ZIP, dan tautan Google Drive.

### 3. Output Multi-Proyektor (2–4 Layar Bersamaan)
| Rute | Peruntukan Layar |
| :--- | :--- |
| `/stage` | **Proyektor Utama** — Slide PPT, Grand Launching, Banner, Agenda, Quiz (dikontrol dari `/operator`) |
| `/wall` | **Proyektor 2 / Foyer** — Live Photo Wall, Spotlight Foto & Resolusi 2027 |
| `/stage-timer` | **Proyektor 3 / TV Pembicara** — Hitung mundur sesi & Flash Cue |
| `/stage-quiz` | **Layar Khusus Quiz** — Soal & Klasemen Quiz Live |

---

## Arsitektur & Tech Stack
- **Backend:** Go (`Fiber v2`), Pure-Go SQLite (`modernc.org/sqlite`, `WAL Mode`, `CGO_ENABLED=0`), Web Push VAPID (`webpush-go`), SSE & Mode Hemat Shared Hosting (`Smart Polling /api/public/sync`).
- **Frontend:** Vue 3 (`<script setup lang="ts">`), TypeScript, Vite, Tailwind CSS v4, Pinia, Three.js (`GLTFLoader`), `@phosphor-icons/vue`.
- **PWA:** `manifest.webmanifest`, Service Worker (`sw.js`), favicon & apple-touch-icon resmi Elok.

---

## Menjalankan di Lokal (Windows PowerShell)

### Cara 1 — Mode Development (2 Terminal Terpisah, Hot Reload)
**Terminal 1 (Backend Go — Port `8080`):**
```powershell
cd "elokhub\backend"
$env:CGO_ENABLED="0"
go run ./cmd/server
```

**Terminal 2 (Frontend Vite — Port `5173`):**
```powershell
cd "elokhub\frontend"
npm install
npm run dev
```
Akses aplikasi di `http://localhost:5173` (Peserta) atau `http://localhost:5173/admin/login` (Panitia, kode default: `ELOK2027`).

### Cara 2 — Mode Single-Server Produksi (Port `8080`)
```powershell
cd elokhub
.\start-elokhub.ps1
```
Atau build manual frontend lalu jalankan backend Go (`frontend/dist` otomatis disajikan oleh server Go di `http://localhost:8080`).

---

## Variabel Environment (`.env`)
| Variabel | Default | Keterangan |
| :--- | :--- | :--- |
| `PORT` | `8080` | Port HTTP server Go |
| `FRONTEND_ORIGIN` | `http://localhost:5173` | Origin CORS yang diizinkan (mis. `https://hub.elokprinting.com`) |
| `FRONTEND_DIST_DIR` | `../frontend/dist` | Lokasi hasil build `npm run build` |
| `COMMITTEE_PASSCODE` | `ELOK2027` | Kode login panitia (**wajib diganti di produksi**) |
| `SHARED_HOSTING_MODE` | `false` | Set `true` di Shared Hosting cPanel (`GOMAXPROCS=1`, batas memori 256 MiB, Smart Polling) |
| `TRUSTED_PROXIES` | *(kosong)* | Isi `127.0.0.1` bila berada di belakang reverse proxy Apache/LiteSpeed/Nginx |
| `DB_PATH` | `./storage/data/elok2027.db` | Lokasi file database SQLite |

---

## Pengujian & Build

### Backend Tests (Go)
```powershell
cd "elokhub\backend"
$env:CGO_ENABLED="0"
go test ./...
```

### Frontend Type-Check & Production Build
```powershell
cd "elokhub\frontend"
npm run build
```

---

## Deploy ke Shared Hosting / Rumahweb (`https://hub.elokprinting.com`)
Proyek ini sudah menyertakan paket build & deploy khusus Linux (`amd64`, `CGO_ENABLED=0`) beserta **Mode Hemat Shared Hosting** agar aman berdampingan dengan sistem lain dalam 1 cPanel:

```powershell
cd "elokhub\deploy\rumahweb"
.\build-rumahweb.ps1
```
Script menghasilkan arsip `elokhub-rumahweb-deploy.zip` berisi binary `elokhub-linux`, `dist/`, `.env`, `.htaccess`, dan script watchdog `keepalive.sh`. Ikuti panduan lengkap langkah demi langkah di [`elokhub/deploy/rumahweb/PANDUAN_DEPLOY_RUMAHWEB.md`](elokhub/deploy/rumahweb/PANDUAN_DEPLOY_RUMAHWEB.md).
