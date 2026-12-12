# ElokHub

**ElokHub** adalah aplikasi web resmi pendamping **Annual Meeting Elok 2027 — Xpansion** (Elok Creative Indonesia & Elok Printing, 2–3 Januari 2027).

## Tech Stack
- **Backend:** Go (Fiber v2) + Pure-Go SQLite (`WAL Mode`, `CGO_ENABLED=0`) + Server-Sent Events (SSE)
- **Frontend:** Vue 3 (`<script setup lang="ts">`) + Vite + Tailwind CSS + Pinia + `@phosphor-icons/vue` (Duotone)

## Fitur Utama
1. **Presensi 1-QR untuk Semua (Sesi Pagi & Malam)** — Peserta scan 1 QR, pilih nama, otomatis masuk & tersimpan di HP, dilengkapi pengingat *GajiHub* khusus Tim Elok.
2. **Kartu Akses Personal & *Room Reveal Lock* (`16.50–17.00 WIB`)** — Menampilkan meja divisi, lantai ballroom, *Starter Pack Checklist*, Lirik *Yel-Yel BRIGHT*, serta pembagian 17 kamar & *Key Handover Tracker* yang dikunci di sisi server hingga dibuka panitia.
3. **Kamera Web *"Instan Baru"* + *Live Photo Wall* + *Photobooth Strip*** — Jepret momen lewat *squircle viewfinder*, tampil live di proyektor `/wall`, dan cetak 3–4 foto pilihan ke bingkai PNG HD `ELOK 2027 XPANSION`.
4. **Dual-View Rundown & Gudang Materi/Video** — Rundown peserta bebas spoiler, sedangkan panitia melihat *Detail Durasi* lengkap dan dapat mengunggah materi presentasi, dokumen, atau video format apa pun langsung dari web.
5. **Remote Timekeeper (`/stage-timer`) & Live Quiz Recall (`/stage-quiz`)** — Kontrol timer real-time oleh Timekeeper dan kuis interaktif dengan klasemen otomatis.

## Cara Menjalankan (Windows)
```powershell
cd elokhub
.\start-elokhub.ps1
```
Buka browser ke `http://localhost:8080` (Peserta) atau `http://localhost:8080/admin` (Mode Panitia, kode default: `ELOK2027`).
