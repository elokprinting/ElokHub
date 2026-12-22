# Panduan Deploy ElokHub ke Rumahweb (`https://hub.elokprinting.com`)

Paket ini sudah disiapkan khusus untuk **`https://hub.elokprinting.com`** dengan **Mode Hemat Shared Hosting (`SHARED_HOSTING_MODE=true`)**:
- Membatasi CPU (`GOMAXPROCS=1`) dan RAM (`256 MiB`) agar aman berdampingan dengan `erp-new.elokprinting.com` dan `elokprinting.com`.
- Mengganti koneksi SSE terbuka menjadi **Smart Polling ringan** (~400 byte, <2 ms, otomatis pause saat layar HP mati) sehingga jauh di bawah batas **20 Entry Process**.
- Dilengkapi **Cron Watchdog (`keepalive.sh`)** agar otomatis menyala ulang dalam 1 menit jika proses di-restart server.

---

## Langkah 1 — Hapus Subdomain Lama `erp.elokprinting.com` di cPanel
1. Login ke **cPanel Rumahweb**.
2. *(Opsional backup)* Buka **File Manager** → buka folder `erp.elokprinting.com` → **Select All** → **Compress (Zip)** → Download ke laptop Anda.
3. Buka menu **Cron Jobs** → hapus cron milik `erp` lama jika ada.
4. Buka menu **Domains** → cari baris `erp.elokprinting.com` → klik **Manage** → klik **Remove Domain**.
5. Hapus folder lama `erp.elokprinting.com` di **File Manager** (dan database MySQL lama `erp` bila sudah tidak dipakai).

---

## Langkah 2 — Buat Subdomain Baru `hub.elokprinting.com` & Aktifkan SSL HTTPS
1. Di cPanel, buka menu **Domains** → klik **Create A New Domain**.
2. Isi Domain: **`hub.elokprinting.com`**.
3. Pastikan centang *"Share document root"* **DIMATIKAN**, biarkan document root otomatis (biasanya `hub.elokprinting.com` atau `public_html/hub.elokprinting.com` — **catat nama foldernya!**).
4. Klik **Submit**.
5. Buka menu **SSL/TLS Status** di cPanel → centang `hub.elokprinting.com` → klik **Run AutoSSL** (tunggu 1–2 menit sampai ikon gembok hijau muncul agar HTTPS aktif untuk Notif Push & Kamera Instan).

---

## Langkah 3 — Upload `elokhub-rumahweb-deploy.zip` ke Folder `~/elokhub`
1. Buka **File Manager** cPanel → klik ikon rumah (**Home Directory**, `/home/<username>/` — **di luar `public_html`**).
2. Klik **+ Folder** → buat folder baru bernama **`elokhub`**.
3. Masuk ke folder `elokhub` → klik **Upload** → pilih file dari laptop Anda:
   `d:\Project Code\Antigrafity\Annual Plan\elokhub\elokhub-rumahweb-deploy.zip`
4. Setelah selesai upload, kembali ke File Manager → klik kanan `elokhub-rumahweb-deploy.zip` → **Extract** → hapus file `.zip`-nya setelah selesai.
5. *(Opsional)* Klik **Settings** (kanan atas File Manager) → centang **Show Hidden Files (dotfiles)** → edit file `.env` di dalam `~/elokhub` bila ingin mengganti `COMMITTEE_PASSCODE` (default `ELOK2027`).

---

## Langkah 4 — Pasang `.htaccess` di Folder `hub.elokprinting.com`
1. Di File Manager, buka folder `~/elokhub` → klik kanan **`htaccess_untuk_subdomain_hub.txt`** → **Move** ke folder document root `hub.elokprinting.com` (yang dicatat di Langkah 2).
2. Buka folder `hub.elokprinting.com` → klik kanan `htaccess_untuk_subdomain_hub.txt` → **Rename** menjadi **`.htaccess`** (pakai titik di depan).

---

## Langkah 5 — Jalankan Server Go & Pasang Cron Keepalive
1. Di cPanel, buka menu **Terminal** (bagian *Advanced*).
2. Jalankan perintah berikut satu per satu:
   ```bash
   chmod +x ~/elokhub/elokhub-linux ~/elokhub/keepalive.sh
   ~/elokhub/keepalive.sh
   sleep 2
   curl -s http://127.0.0.1:8088/api/health
   ```
   Pastikan muncul JSON dengan `"success":true`!
3. Pasang **Cron Job** otomatis di cPanel:
   - Buka menu **Cron Jobs**
   - Common Settings: **Once Per Minute (`* * * * *`)**
   - Command:
     ```bash
     /bin/bash $HOME/elokhub/keepalive.sh >/dev/null 2>&1
     ```
   - Klik **Add New Cron Job**.
4. Buka **`https://hub.elokprinting.com`** di browser & HP Anda!
