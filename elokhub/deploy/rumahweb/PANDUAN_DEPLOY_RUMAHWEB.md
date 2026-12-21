# Panduan Deploy ElokHub ke Rumahweb Unlimited M (`https://erp.elokprinting.com`)

Paket ini sudah dilengkapi **Mode Hemat Shared Hosting (`SHARED_HOSTING_MODE=true`)**:
- Membatasi CPU (`GOMAXPROCS=1`) dan RAM (`256 MiB`) agar tidak mengganggu `erp-new.elokprinting.com` dan `elokprinting.com`.
- Mengganti koneksi SSE terbuka menjadi **Smart Polling ringan** (~400 byte, <2ms, otomatis pause saat layar HP mati) sehingga tetap aman jauh di bawah batas **20 Entry Process**.
- Dilengkapi **Cron Watchdog (`keepalive.sh`)** agar server otomatis menyala kembali dalam 1 menit jika proses di-restart oleh hosting.

---

## Langkah 1 — Build Paket Linux dari Laptop Windows Anda
Buka PowerShell di laptop Anda dan jalankan:

```powershell
cd "d:\Project Code\Antigrafity\Annual Plan\elokhub\deploy\rumahweb"
.\build-rumahweb.ps1
```

Script ini akan menghasilkan file **`elokhub-rumahweb-deploy.zip`** di folder `elokhub\`.

---

## Langkah 2 — Backup & Bersihkan Folder `erp.elokprinting.com` di cPanel
1. Login ke **cPanel Rumahweb** → buka **File Manager**.
2. Buka folder root subdomain `erp.elokprinting.com` (biasanya `public_html/erp` atau `erp.elokprinting.com/`).
3. **Backup dulu** (pilih semua → Compress → download ke komputer Anda) jika ingin menyimpan arsip ERP lama.
4. Hapus seluruh file ERP lama di folder tersebut.
5. Cek menu **Cron Jobs** di cPanel → hapus cron lama milik `erp` yang sudah tidak dipakai.

---

## Langkah 3 — Upload Aplikasi ke Folder `~/elokhub` (Di Luar `public_html`)
1. Di **File Manager** cPanel, kembali ke folder home utama (`/home/<username_cpanel>/`).
2. Buat folder baru bernama **`elokhub`**.
3. Upload **`elokhub-rumahweb-deploy.zip`** ke dalam folder `elokhub`, lalu klik kanan → **Extract**.
4. Edit file **`.env`** di dalam folder `elokhub` jika ingin mengganti `COMMITTEE_PASSCODE` (default `ELOK2027`).

---

## Langkah 4 — Pasang `.htaccess` di Folder Subdomain `erp.elokprinting.com`
1. Pindahkan file `htaccess_untuk_subdomain_erp.txt` dari folder `~/elokhub` ke dalam folder root subdomain `erp.elokprinting.com`.
2. Rename menjadi **`.htaccess`** (pakai titik di depan).

---

## Langkah 5 — Jalankan Server & Pasang Cron Auto-Keepalive
1. Buka menu **Terminal** di cPanel (atau login SSH port `2223`) lalu jalankan:
   ```bash
   chmod +x ~/elokhub/elokhub-linux ~/elokhub/keepalive.sh
   ~/elokhub/keepalive.sh
   ```
2. Tes apakah server lokal berjalan:
   ```bash
   curl http://127.0.0.1:8088/api/health
   ```
   Jika muncul `"success":true`, server Go sudah aktif!
3. Pasang **Cron Job** di cPanel (agar menyala otomatis jangka panjang):
   - Menu **Cron Jobs** → Common Settings: **Once Per Minute (`* * * * *`)**
   - Command:
     ```bash
     /bin/bash $HOME/elokhub/keepalive.sh >/dev/null 2>&1
     ```
4. Buka **`https://erp.elokprinting.com`** di browser dan HP Anda!

---

## Catatan Jika Muncul Error 500 saat Membuka Web
Jika saat membuka `https://erp.elokprinting.com` muncul **500 Internal Server Error**, artinya server shared hosting menonaktifkan modul Apache `mod_proxy` (`[P]`) pada `.htaccess`. Dalam kondisi itu, hubungi Technical Support Rumahweb untuk mengaktifkan `mod_proxy`, atau jalankan lewat **Cloudflare Tunnel** / **Cloud Hosting 2 vCPU**.
