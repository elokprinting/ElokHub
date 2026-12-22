# Architecture & Feature Specification — ElokHub (Annual Meeting Elok 2027)

Dokumen ini mendefinisikan arsitektur sistem, daftar fitur bisnis, mekanisme *real-time*, skema database, dan kontrak API untuk aplikasi web **Annual Meeting Elok 2027 (`ELOK 2027 XPANSION`)** sebelum masuk ke tahap implementasi kode dan tampilan (UI).

*(Catatan Lingkup Fitur: Mencakup seluruh fitur inti acara + Kamera **"Instan Baru"** ala Instagram + Tracker Kunci Kamar + Live Quiz Recall + Remote Timekeeper + Catatan & Resolusi 2027. Fitur Live Voting ditiadakan sesuai keputusan).*

---

## 1. Tech Stack (Locked)

| Layer | Teknologi | Alasan Teknis |
| :--- | :--- | :--- |
| **Backend Language** | **Go (`Golang 1.22+`)** | Sangat ringan (RAM ~15–30 MB), konkurensi tinggi (*goroutines*) untuk menangani presensi QR, *Live Quiz*, *Remote Timekeeper*, dan unggah foto *Instan* secara serentak. |
| **HTTP & Real-Time** | **Fiber v2 (`github.com/gofiber/fiber/v2`) + SSE (`Server-Sent Events`)** | Routing REST ekspresif ditambah *in-memory Event Broadcaster* berbasis SSE (`EventSource`) agar layar proyektor (`/wall`, `/stage-timer`, `/stage-quiz`) dan HP 37 peserta tersinkronisasi *real-time* (<50 ms) dan otomatis *reconnect* di Wi-Fi hotel. |
| **Database** | **SQLite 3 (`WAL Mode`)** via **`modernc.org/sqlite`** | **Pure-Go (`CGO_ENABLED=0`)** — berjalan langsung di Windows maupun Linux tanpa `GCC`/`MinGW`, cukup 1 file `elok2027.db`. |
| **Frontend Framework** | **Vue 3 (`<script setup lang="ts">`) + Vite** | Reaktivitas Composition API yang bersih, cepat dibuka di browser HP peserta, mendukung akses kamera WebRTC (`getUserMedia`) & `<canvas>`. |
| **State & Routing** | **Pinia + Vue Router 4** | Manajemen state sesi peserta, sinkronisasi *real-time* SSE, dan sesi Admin/LO. |
| **Styling, Icons & Media** | **Tailwind CSS + `@phosphor-icons/vue` (Duotone) + HTML5 Canvas** | Desain *Mobile Event Companion App* & *Bento Dashboard* bertema **Elok Creative Purple & Lavender Blueprint Grid** (`#661190`, `#911CCB`, `#F4F2FA`), ikon kreatif *Phosphor Duotone*, serta kompresi kamera *Instan* & render *Photobooth Strip* langsung di browser peserta. |

---

## 2. Struktur Direktori Proyek

```text
Annual Plan/
├── ELOK_2027_XPANSION_Annual_Meeting.pptx
├── ELOK_2027_XPANSION_Rundown_Timer.pptx
├── ELOK_2027_XPANSION_Wisuda_Awarding.pptx
└── elokhub/                        # Folder utama aplikasi web ElokHub
    ├── architecture.md             # Spesifikasi fitur, database, real-time, dan API
    ├── agent.md                    # Pedoman kerja AI agent (Confirmation Gate & Zero Co-Author)
    ├── security.md                 # Standar keamanan QR, privasi kamar, anti-cheat quiz, & upload
    ├── backend/                    # Go (Fiber + Pure-Go SQLite + SSE Hub)
    │   ├── cmd/server/main.go      # Entrypoint server HTTP & static file serving
    │   ├── internal/
    │   │   ├── config/             # Konfigurasi .env (Port, JWT Secret, Storage Path)
    │   │   ├── database/           # Koneksi SQLite (WAL), migrasi skema, & initial seeder
    │   │   ├── realtime/           # In-memory SSE Pub/Sub Hub (timer, quiz, photo wall, settings)
    │   │   ├── models/             # Struct domain seluruh modul fitur
    │   │   ├── repository/         # Query SQLite terparameterisasi
    │   │   ├── handlers/           # HTTP Handler per modul fitur
    │   │   └── middleware/         # JWT Auth Admin/LO, Rate Limiter, CORS, Security Headers
    │   ├── storage/
    │   │   ├── data/               # File database elok2027.db
    │   │   └── uploads/photos/     # Penyimpanan foto Instan peserta & dokumentasi panitia
    │   └── go.mod
    └── frontend/                   # Vue 3 + Vite + TypeScript + Tailwind CSS
        ├── src/
        │   ├── api/                # HTTP Client & SSE Stream Connector
        │   ├── components/         # Komponen modular (InstanCamera, PhotoboothCanvas, QRCard, dll.)
        │   ├── composables/        # Reusable logic (useInstanCamera, usePhotobooth, useSSE, useTimer)
        │   ├── stores/             # Pinia stores (participant, admin, liveEvent, quiz, timekeeper)
        │   ├── views/
        │   │   ├── participant/    # Checkin, Kartu Akses, Event Hub, Instan Camera & Galeri, Photobooth, Quiz, Catatan & Resolusi
        │   │   ├── stage/          # Layar Proyektor: /wall (Photo Wall), /stage-timer, /stage-quiz
        │   │   └── admin/          # Dashboard LO, Checklist, Key Handover, Timekeeper Remote, Quiz Controller
        │   └── router/             # Definisi route publik, layar panggung, & admin
        ├── package.json
        └── vite.config.ts
```

---

## 3. Spesifikasi Modul Fitur Lengkap

### F1. Presensi Super Simpel: "1 QR untuk Semua → Klik Nama → Langsung Masuk" (Sesi Pagi & Malam)

> **Diperbarui:** QR statis sudah diganti **QR Absen Dinamis** (berganti tiap 15 menit, tampil di `/admin/qr-absen`) dan **Kunci Nama ke 1 HP** (ganti HP lewat LO → *Pindah Perangkat*). Alur dan tugas panitia/LO yang berlaku ada di [SKEMA_ABSENSI.md](SKEMA_ABSENSI.md). Uraian di bawah adalah rancangan awal.

Dirancang tanpa akun, tanpa email/password, dan tanpa PIN bagi ke-37 peserta internal kantor:
1. **1 QR Presensi Umum di Meja Registrasi (`Zero-Friction Check-In`):**
   - Panitia cukup mencetak/menampilkan **1 QR Code saja** di meja registrasi (atau membagikan 1 tautan website).
   - **Sesi Pagi (`07.30 WIB`):** Peserta *scan* QR → mencari/mengklik namanya dari daftar → menekan konfirmasi **"Ya, Masuk & Absen sebagai [Nama]"**.
   - Begitu dikonfirmasi, server mencatat kehadiran Sesi Pagi dan menyimpan token sesi peserta (`session_token`) otomatis di browser HP-nya (`localStorage` + `Cookie`). Sejak itu HP tersebut otomatis mengenali nama peserta untuk semua fitur (*Kartu Akses*, *Kamera Instan Baru*, *Quiz Recall*, & *Catatan/Resolusi*).
   - **Pengingat Presensi GajiHub & Jadwal Kedatangan:** Khusus peserta kategori **Tim Elok (28 orang)**, setelah absen pagi berhasil, muncul pengingat kilat untuk tetap melakukan **Presensi GajiHub**. Untuk kategori **Pendamping/Keluarga (8 orang)**, pengingat GajiHub tidak ditampilkan dan jadwal kedatangan (pagi/siang/sore) tercatat agar LO tidak salah mengira terlambat.
   - **Sesi Malam (`20.00 WIB`):** Peserta cukup *scan* QR yang sama (atau membuka kembali web di HP-nya) → langsung tampil **1 tombol besar "Konfirmasi Hadir Sesi Malam"** tanpa perlu mencari nama lagi.
   - Tersedia tombol kecil *"Bukan Saya / Ganti Peserta"* jika HP dipinjamkan atau salah klik, serta kontrol *Checklist Manual* bagi petugas LO (**Adinda** & **Zidhan**) di Mode Panitia.
2. **Mode Panitia dengan 1 Kode Akses Bersama (`Shared Committee Passcode`):**
   - Tanpa manajemen akun rumit per panitia: cukup buka **`Mode Panitia`** (`/admin`) → masukkan **1 Kode Panitia bersama** (mis. `ELOK2027` yang dikonfigurasi di `.env`) satu kali di HP Ariyanto, Adinda, dan Zidhan → langsung menyimpan sesi JWT panitia untuk mengakses seluruh kontrol acara.

### F2. Kartu Akses Personal & Tracker Kunci Kamar (`Room Reveal & Key Handover`)
1. **Kartu Akses Personal Peserta:**
   - Menampilkan status hadir **Pagi** & **Malam**, **Divisi & Nomor Meja**, **Nama Ballroom & Lantai**, *Dress Code* sesi aktif, serta pengingat peran petugas (MC, Dirigen, Doa, Pemateri, LO, Timekeeper).
   - **Room Reveal Lock (`16.50–17.00 WIB`):** Sebelum dibuka panitia, nomor kamar & pasangan sekamar disembunyikan di level server. Saat sakelar `room_reveal_enabled` diaktifkan panitia pada sesi pembagian kamar (`16.50–17.00 WIB`), kartu peserta otomatis menampilkan **Urut Kamar (`01–17`) / Nomor Kamar Fisik ASTON**, **Lantai Kamar**, **Tipe Kasur (`Single` / `Twin` / `Twin + Extra Bed`)**, **Nama Pasangan Sekamar** (beserta keterangan jumlah anak jika sekamar keluarga), dan status pengambilan kunci.
2. **Tracker Serah-Terima & Pengembalian Kunci Kamar (`Key Handover Tracker`):**
   - Halaman khusus LO (**Zidhan** & **Ariyanto**) di `/admin/rooms` yang mengelompokkan **17 Kamar** (36 dewasa + 7 anak = 43 orang) berdasarkan `room_sequence` (`01–17`) dengan kolom pemetaan cepat ke **`physical_room_number`** (nomor kamar fisik dari ASTON):
     - **Status 1 (`WAITING`):** Kunci belum diambil.
     - **Status 2 (`HANDED_OVER`):** Kunci sudah diserahkan (`16.50–17.00 WIB`, mencatat nama perwakilan kamar yang mengambil kunci & jam serah terima).
     - **Status 3 (`RETURNED`):** Kunci sudah dikembalikan saat *check-out* Minggu pagi/siang (mencatat jam pengembalian & catatan barang tertinggal bila ada).
   - Status kunci ini juga terlihat di Kartu Akses penghuni kamar (mis. *"Kunci Kamar sudah diambil oleh rekan sekamar Anda pukul 16.55 WIB"*), sehingga rekan sekamarnya langsung tahu siapa yang memegang kunci!

### F3. Pusat Informasi Keberlangsungan Acara (`Live Event Hub`)
- **Dual-View Rundown (Anti-Spoiler Kejutan) & Status Sesi Aktif:**
  - Setiap baris rundown memiliki penanda `is_public`. Peserta hanya melihat **Rundown Publikasi** (menjaga kejutan acara malam seperti *Pembagian Bonus Tahunan*, *Video Bang Pandi*, serta menyembunyikan jam teknis persiapan/pembersihan panitia), sedangkan Mode Panitia melihat **Detail Durasi Lengkap** (termasuk *Coffee Break 2* `15.00–15.15`, *Asar* `16.15–16.35`, & *Serah Kunci* `16.50–17.00`).
- **Sakelar Kerahasiaan Nama Hotel (`reveal_venue_name`):** Sebelum Hari-H, lokasi acara dapat disamarkan sebagai *"Hotel Bintang 4 Jambi"*, dan dapat dibuka menjadi *"ASTON Hotel Jambi"* oleh panitia saat Hari-H.
- **Panduan Lokasi & Fasilitas Hotel:** Nama & lantai ballroom, lokasi Mushola/area Salat (Zuhur, Asar `16.15`, Magrib, Isya), area *buffet* makan bertanda Elok, lokasi penitipan barang, serta batas jam *check-out* Minggu (*Free-Q-Me Time*).
- **Kartu Saku *Starter Pack Checklist* & Lirik *Yel-Yel BRIGHT / Jingle Elok*:** Daftar centang interaktif perlengkapan peserta (Kemeja Elok Corp, Bawahan Krem non-jeans, Baseball Jersey, Sepatu, dll.) plus kartu lirik **Yel-Yel BRIGHT** agar peserta kompak saat pembukaan pagi (`08.10`) maupun malam (`20.00`).
- **Live Announcement Banner** *real-time* dari panitia + **Tombol WhatsApp LO** 1-klik.

### F4. Kamera "Instan Baru" ala Instagram, Live Photo Wall, & Photobooth Strip
1. **Kamera Web "Instan Baru" (`Instagram Shots Style`):**
   - Antarmuka kamera langsung di dalam browser (`getUserMedia`) berlatar gelap minimalis sesuai referensi *Instagram Instan Baru*:
     - **Header:** Tombol tutup (`PhX`), judul **`Instan baru`**, tombol *Grid Galeri* (`PhSquaresFour`), dan *thumbnail stack* ber-*badge* jumlah foto yang sudah diambil.
     - **Tengah:** *Live Camera Viewfinder* berbentuk **Squircle (`1:1` dengan sudut membulat besar)** yang otomatis melakukan *center-crop* rapi.
     - **Kontrol Bawah:** Tombol *Flash / Countdown 3 Detik* (`PhLightning` / `PhTimer`), tombol **Shutter Bulat Besar** di tengah, tombol **Flip Kamera Depan/Belakang** (`PhArrowsClockwise`), serta *pill* pemilih kategori momen di paling bawah dengan ikon `PhUsersThree` (`Semua Peserta · Sesi Malam`).
   - Setelah memotret, peserta dapat meninjau hasil foto 1 detik, menambah *caption* singkat (maks. 80 karakter), lalu kirim! Foto otomatis dikompresi ringan di browser (`≤ 1400px` JPEG/WebP berkualitas tinggi) sehingga terunggah dalam `< 1 detik` di Wi-Fi hotel.
2. **Feed Instan Peserta & Layar Proyektor *Live Photo Wall* (`/wall`):**
   - Semua jepretan *Instan* peserta dan unggahan resmi fotografer (**Andra** / panitia) tampil di **Feed Dokumentasi Acara** lengkap dengan nama pengirim, divisi, jam momen, dan tombol apresiasi cepat berbasis **ikon vektor `@phosphor-icons/vue` (`weight="duotone"`)**: `PhFlame` (`FIRE`), `PhHeart` (`HEART`), `PhHandsClapping` (`CLAP`), dan `PhSparkle` (`SPARKLE`) — **tanpa menggunakan emoji bawaan OS** dan tanpa kolom komentar panjang agar tampilan tetap elegan dan seragam di semua perangkat.
   - Halaman khusus proyektor **`/wall`** bagi operator (**Zidhan**): menampilkan kolase *polaroid/squircle* bergerak yang otomatis memperbarui diri secara *live* lewat SSE setiap ada peserta yang menjepret *Instan Baru*! Panitia juga memiliki tombol *Hide/Moderate* 1-klik di Admin jika ada foto buram/salah jepret.
3. **Generator *Photobooth Strip* (`ELOK 2027 XPANSION` Frame):**
   - Dari ikon tumpukan foto di kanan atas kamera *Instan* (atau dari tab Photobooth), peserta memilih **3 atau 4 foto terbaik** (bebas dari hasil jepretan *Instan*, foto resmi fotografer **Andra** di Galeri, maupun file foto dari memori HP).
   - Menyusun tata letak (*Vertical Strip 3 Foto*, *Vertical Strip 4 Foto*, atau *Grid 2×2*) dengan bingkai *Royal Navy & Gold* `ELOK 2027 XPANSION`, geser posisi *crop*, tambah teks nama/tim, lalu **Unduh PNG Resolusi Tinggi** atau bagikan langsung lewat *Web Share API*.

### F5. *Remote Timekeeper* Adinda → Layar Panggung Operator (`/stage-timer`)
- **Remote Kontrol HP Timekeeper (`/admin/timekeeper`):**
  - Dirancang khusus untuk **Adinda** agar dapat mengendalikan waktu dari kursinya menggunakan HP:
  - Pilih sesi dari daftar 33 sesi *rundown* (otomatis mengisi alokasi menit default, atau ketik durasi menit custom).
  - Kontrol 1-klik: **`START`**, **`PAUSE`**, **`RESET`**, **`+1 MENIT`**, **`+5 MENIT`**, **`-1 MENIT`**.
  - Tombol **Pesan Peringatan Kilat (*Flash Cue*)** ke pemateri: *"5 MENIT LAGI"*, *"2 MENIT LAGI — MOHON DIRANGKUM"*, *"WAKTU HABIS"*, atau ketik pesan custom singkat.
- **Layar Monitor Panggung / Operator (`/stage-timer`):**
  - Dibuka *fullscreen* di laptop **Zidhan** (atau layar menghadap pemateri).
  - Tersinkronisasi *real-time* via SSE berdasarkan `target_end_timestamp` server (sehingga hitung mundur detik `MM:SS` tidak pernah meleset meskipun koneksi sempat jeda), berubah warna otomatis (Biru-Emas → Kuning Amber saat sisa ≤ 5 menit → Merah Berdenyut saat `00:00`), dan memunculkan *banner Flash Cue* dari Adinda.

### F6. *Live Quiz Recall* Interaktif & *Leaderboard* (Sesi Malam)
Memenuhi agenda wajib **Games / Quiz Recall** tanpa ketergantungan platform berbayar eksternal:
- **Manajemen Bank Soal (`/admin/quiz`):** Panitia menyiapkan daftar pertanyaan *recall* seputar materi Evaluasi 2026, Visi/Launching 2027, & fakta unik Elok (4 pilihan jawaban `A`, `B`, `C`, `D` + batas waktu jawab per soal, mis. `20 detik`).
- **Kontrol Live MC & Operator:** Operator membuka `/stage-quiz` di layar proyektor dan menekan:
  1. `OPEN QUESTION` — Soal & 4 opsi tampil serentak di proyektor dan di HP ke-37 peserta beserta hitung mundur detik.
  2. `LOCK & REVEAL ANSWER` — Menutup jawaban, menampilkan distribusi grafik jawaban peserta & kunci jawaban yang benar.
  3. `SHOW LEADERBOARD` — Menampilkan **Top 5 / Top 10 Klasemen Peserta** dengan akumulasi poin tertinggi.
- **Sistem Skor Adil di Server Go:** Jawaban benar mendapat poin dasar (`500 poin`) ditambah bonus kecepatan (`0–500 poin` dihitung dari selisih milidetik timestamp server saat soal dibuka vs jawaban diterima).

### F7. Catatan Poin Sesi & Kartu Resolusi 2027 Peserta (`Notes & Resolution`)
- **Catatan Sesi Pribadi (`My Recall Notes`):** Peserta dapat mencatat rangkuman singkat per sesi (Evaluasi Direktur, M&S, FHC, Operational, Action Plan 2027) langsung di aplikasinya selama acara berlangsung (memudahkan peserta mengingat materi saat *Quiz Recall* malam hari & bisa diunduh sebagai teks pribadi).
- **Kartu Resolusi / Komitmen 2027 (`Elok 2027 Resolution Card`):** Peserta dapat menuliskan **1 kalimat komitmen/harapan terbaik untuk Elok 2027** yang tersimpan atas nama & divisinya, dan dapat ikut ditampilkan secara bergantian bersama foto di layar `/wall` pada penghujung acara malam.

### F8. Gudang Materi, Bahan & Video Acara (`Materials & Media Hub`)
Memudahkan panitia mengunggah atau menautkan materi presentasi, panduan, maupun video langsung dari website tanpa menyentuh database:
- **Multi-Format Upload & Link:** Panitia dapat mengunggah file format apa pun (**PPTX, PDF, DOCX, XLSX, MP4/MOV, ZIP, Gambar**, maks. `150 MB` per file) atau cukup menempelkan **Tautan Eksternal** (Google Drive, YouTube, Canva) lewat `/admin/materials`.
- **Kontrol Visibilitas (`Publik Peserta` vs `Khusus Panitia`):** Materi yang ditandai *Publik* langsung muncul di tab **Materi & Bahan** pada HP peserta (untuk diunduh/dibaca), sedangkan file internal (*Naskah MC*, *Master Rundown*, *Video Cadangan*) bisa disetel *Khusus Panitia*.

### F9. Dashboard Admin Terpadu (`/admin`)
- Statistik *real-time* kehadiran Pagi & Malam (total + per divisi), status serah-terima kunci kamar, jumlah foto *Instan* masuk, dan jumlah Resolusi 2027 terkumpul.
- CRUD Peserta, Meja, Lantai, Kamar + Import/Export CSV + Generator Poster QR Umum & Kartu QR Unik.
- Pengaturan Live Event (Buka Kunci Kamar `17.00 WIB`, Sesi Presensi Aktif, Nama Ruangan/Lantai ASTON, *Live Announcement*, Moderasi Galeri).

---

## 4. Skema Database SQLite (9 Tabel Ringan & Terelasi)

### 4.1 `participants`
- `id` (`INTEGER PK`), `qr_token` (`TEXT UNIQUE`), `full_name` (`TEXT`), `participant_type` (`'TIM_ELOK' | 'PENDAMPING'`), `arrival_slot` (`'PAGI' | 'SIANG' | 'SORE'`), `division` (`TEXT`), `role_title` (`TEXT`), `committee_notes` (`TEXT`), `table_label` (`TEXT`), `hall_name` (`TEXT`), `hall_floor` (`TEXT`), `room_number` (`TEXT` — Urut `01–17`), `room_floor` (`TEXT`), `room_notes` (`TEXT`), `children_count` (`INTEGER DEFAULT 0`), `is_staying` (`INTEGER`), `created_at`, `updated_at`.

### 4.2 `attendances`
- `id` (`INTEGER PK`), `participant_id` (`INTEGER FK`), `session_code` (`'MORNING' | 'NIGHT'`), `checked_in_at` (`DATETIME`), `method` (`'SELF_QR' | 'UNIQUE_QR' | 'MANUAL_LO'`), `checked_by` (`TEXT`).
- Constraint: `UNIQUE(participant_id, session_code)`.

### 4.3 `room_handovers` *(Tracker 17 Kamar & Kunci Hotel)*
- `room_number` (`TEXT PRIMARY KEY` — Nomor Urut `01–17`)
- `physical_room_number` (`TEXT NOT NULL DEFAULT ''` — Nomor kamar fisik ASTON saat Hari-H)
- `bed_type` (`TEXT NOT NULL DEFAULT 'Twin Bed'` — `'Single Bed' | 'Twin Bed' | 'Twin + Extra Bed'`)
- `children_count` (`INTEGER NOT NULL DEFAULT 0`)
- `status` (`TEXT NOT NULL DEFAULT 'WAITING'`) — `'WAITING' | 'HANDED_OVER' | 'RETURNED'`
- `picked_up_by_name` (`TEXT DEFAULT ''`) — Nama penghuni/perwakilan kamar yang mengambil kunci (`16.50–17.00`)
- `picked_up_at` (`DATETIME NULL`)
- `returned_by_name` (`TEXT DEFAULT ''`) — Pengembali kunci saat *check-out* Minggu
- `returned_at` (`DATETIME NULL`)
- `notes` (`TEXT DEFAULT ''`) — Catatan kondisi kamar / barang tertinggal

### 4.4 `rundown_items`
- `id` (`INTEGER PK`), `day_label` (`TEXT`), `block_name` (`TEXT`), `start_time` (`TEXT`), `end_time` (`TEXT`), `duration_mins` (`INTEGER`), `title` (`TEXT`), `public_title` (`TEXT` — Judul versi peserta jika disamarkan/diringkas), `pic_label` (`TEXT`), `dress_code` (`TEXT`), `is_public` (`INTEGER DEFAULT 1` — `0` = khusus panitia / kejutan rahasia), `sort_order` (`INTEGER`), `is_active` (`INTEGER`).

### 4.5 `photos` & `photo_reactions` *(Diperluas — F4 Instan Baru & Live Wall)*
- **`photos`:**
  - `id` (`INTEGER PK`), `file_name` (`TEXT`), `source_type` (`'INSTAN_CAMERA' | 'OFFICIAL_FG' | 'UPLOAD'`), `participant_id` (`INTEGER NULL`), `uploader_name` (`TEXT`), `uploader_division` (`TEXT`), `caption` (`TEXT`), `category` (`TEXT`), `is_featured` (`INTEGER`), `is_approved` (`INTEGER DEFAULT 1`), `created_at` (`DATETIME`).
- **`photo_reactions`:**
  - `id` (`INTEGER PK`), `photo_id` (`INTEGER FK`), `participant_id` (`INTEGER FK`), `emoji` (`'FIRE' | 'HEART' | 'CLAP' | 'SPARKLE'`), `created_at` (`DATETIME`).
  - Constraint: `UNIQUE(photo_id, participant_id)` (1 reaksi aktif per peserta per foto, dapat diganti).

### 4.6 `participant_notes` *(Baru — F7 Catatan Sesi & Resolusi 2027)*
- `id` (`INTEGER PK`), `participant_id` (`INTEGER FK`), `note_type` (`'SESSION_NOTE' | 'RESOLUTION_2027'`), `session_ref` (`TEXT DEFAULT ''`), `content` (`TEXT NOT NULL`), `show_on_wall` (`INTEGER DEFAULT 1`), `updated_at` (`DATETIME`).

### 4.7 `quiz_questions` & `quiz_answers` *(Baru — F6 Live Quiz Recall)*
- **`quiz_questions`:**
  - `id` (`INTEGER PK`), `sort_order` (`INTEGER`), `question_text` (`TEXT`), `option_a` (`TEXT`), `option_b` (`TEXT`), `option_c` (`TEXT`), `option_d` (`TEXT`), `correct_option` (`'A' | 'B' | 'C' | 'D'`), `time_limit_sec` (`INTEGER DEFAULT 20`), `points_base` (`INTEGER DEFAULT 500`).
- **`quiz_answers`:**
  - `id` (`INTEGER PK`), `question_id` (`INTEGER FK`), `participant_id` (`INTEGER FK`), `selected_option` (`TEXT`), `is_correct` (`INTEGER`), `response_ms` (`INTEGER`), `score_awarded` (`INTEGER`), `answered_at` (`DATETIME`).
  - Constraint: `UNIQUE(question_id, participant_id)`.

### 4.9 `materials` *(Baru — F8 Gudang Materi, Bahan & Video)*
- `id` (`INTEGER PK`), `title` (`TEXT NOT NULL`), `category` (`TEXT NOT NULL`), `description` (`TEXT DEFAULT ''`), `item_type` (`'FILE' | 'LINK'`), `file_name` (`TEXT DEFAULT ''`), `original_name` (`TEXT DEFAULT ''`), `mime_type` (`TEXT DEFAULT ''`), `file_size` (`INTEGER DEFAULT 0`), `external_url` (`TEXT DEFAULT ''`), `is_public` (`INTEGER DEFAULT 1`), `uploaded_by` (`TEXT DEFAULT 'Panitia'`), `created_at` (`DATETIME`).
Menyimpan pengaturan lokasi hotel, `active_checkin_session`, `room_reveal_enabled`, `live_announcement`, serta status aktif **Timekeeper** (`timer_state_json`: `running/paused`, `remaining_sec`, `ends_at_unix_ms`, `flash_cue_text`) dan **Live Quiz** (`quiz_state_json`: `status: IDLE | QUESTION_OPEN | ANSWER_REVEALED | LEADERBOARD`, `active_question_id`, `opened_at_unix_ms`).

---

## 5. Kontrak REST API & Real-Time Stream (`Go Fiber`)

### 5.1 Real-Time SSE Stream
- `GET /api/public/stream` — Koneksi *Server-Sent Events* satu arah dari Go ke seluruh klien aktif. Mengirim event ringan bertipe:
  - `settings_updated` (perubahan pengumuman live, sesi aktif, atau pembukaan kunci kamar `17.00`)
  - `timer_updated` (perubahan start/pause/reset/+waktu atau *flash cue* dari Timekeeper Adinda)
  - `photo_added` / `photo_moderated` (jepretan *Instan Baru* masuk ke `/wall` & feed)
  - `quiz_updated` (pergantian soal aktif, penutupan waktu jawab, jumlah penjawab, atau tampilan *Leaderboard*)

### 5.2 Endpoint Publik & Peserta (`/api/public/...`)
- `GET /api/public/event-info` — Info acara, lokasi/lantai, *live announcement*, kontak LO, & daftar `rundown_items`.
- `GET /api/public/participants/lookup?q=...` — Pencarian nama peserta untuk *Self Check-In* (tanpa data kamar/token).
- `POST /api/public/checkin/self` & `POST /api/public/checkin/token` — Presensi Sesi Pagi & Malam.
- `GET /api/public/pass/:qr_token` — Kartu Akses Personal + status kunci kamar (`room_handovers`) jika `room_reveal_enabled == "true"`.
- `GET /api/public/photos` & `POST /api/public/photos/instan` — Ambil feed dokumentasi & unggah jepretan kamera *Instan Baru*.
- `POST /api/public/photos/:id/react` — Beri apresiasi ikon (`FIRE` | `HEART` | `CLAP` | `SPARKLE`) pada foto *Instan* menggunakan identitas `qr_token`.
- `GET /api/public/wall` — Data gabungan foto *Instan* terkurasi + Kartu Resolusi 2027 untuk layar proyektor `/wall`.
- `GET /api/public/timer` — Status terkini *Stage Timer* untuk layar `/stage-timer`.
- `GET /api/public/quiz/state` & `POST /api/public/quiz/answer` — Ambil soal *Live Quiz* yang sedang dibuka (tanpa `correct_option` saat status `QUESTION_OPEN`) & kirim jawaban peserta.
- `GET /api/public/notes/:qr_token` & `POST /api/public/notes/:qr_token` — Baca/simpan catatan sesi pribadi & Resolusi 2027 peserta.

### 5.3 Endpoint Admin, LO, & Timekeeper (`/api/admin/...` — Protected JWT)
- **Auth & Dashboard:** `POST /login`, `POST /logout`, `GET /dashboard`.
- **Peserta & Presensi:** CRUD `/participants`, `POST /participants/import`, `POST /attendance/scan`, `POST /attendance/toggle`, `GET /attendance/export`.
- **Tracker Kunci Kamar:** `GET /rooms`, `PUT /rooms/:room_number/handover` (catat ambil kunci `17.00` / pengembalian kunci Minggu).
- **Remote Timekeeper:** `POST /timekeeper/control` (`start`, `pause`, `reset`, `adjust_sec`, `set_session`, `flash_cue`).
- **Live Quiz Controller:** CRUD `/quiz/questions`, `POST /quiz/control` (`open_question`, `reveal_answer`, `show_leaderboard`, `reset_quiz`).
- **Moderasi Galeri & Pengaturan:** `POST /photos`, `PUT /photos/:id/visibility`, `DELETE /photos/:id`, `PUT /settings`, `POST /rundown/:id/activate`.

---

## 6. Design System & Konsep Antarmuka (Locked UI Specification)

Bentuk aplikasi **bukan website katalog/profil perusahaan statis**, melainkan **Hybrid Event Companion Super-App** yang terbagi menjadi 3 pengalaman layar:
1. **Layar HP Peserta (`Mobile Event Pass App`):** Tata letak aplikasi *mobile-first* dengan *Floating Bottom Navigation Dock* berikon Phosphor Duotone (5 menu: `Pass Saya` [`PhIdentificationBadge`], `Rundown & Info` [`PhCalendarStar`], tombol tengah menonjol `Instan Baru` [`PhAperture`], `Galeri & Photobooth` [`PhImages`], serta `Quiz & Catatan` [`PhTrophy`]).
2. **Layar Mode Panitia (`/admin` — `Bento Control Dashboard`):** Dashboard modern berbasis kartu *Bento* untuk memantau *progress bar* kehadiran Pagi/Malam, *Manual Checklist LO*, *Key Handover*, *Remote Timekeeper Adinda*, *Quiz Controller*, dan sakelar *Buka Kamar 17.00*.
3. **Layar Proyektor Panggung (`/wall`, `/stage-timer`, `/stage-quiz`):** Tampilan layar lebar *fullscreen* tanpa navigasi untuk ditayangkan operator (**Zidhan**) di ballroom ASTON.

### Palet Warna Resmi (Diekstrak dari Brand *Elok Creative Indonesia*)
- **Elok Royal Purple (Primary):** `#661190`
- **Creative Orchid (Gradient Accent):** `#911CCB` → `#AF6CDA`
- **Deep Plum Ink (Heading & High-Contrast Text):** `#2B0942` (menggantikan hitam kaku)
- **Lavender Blueprint Grid (Main Background):** `#F4F2FA` & `#E9E6F4` dengan aksen *architectural grid* tipis `#DCDFF2` + permukaan kartu `#FFFFFF`
- **Instan Dark Viewfinder (Khusus Kamera *Instan Baru*):** `#0B0910` agar *viewfinder squircle* kamera kontras maksimal
- **Xpansion Gold (VIP & Highlight Badge):** `#F5CB5C` / `#FDE68A` (menyambungkan identitas acara `ELOK 2027 XPANSION`)

### Sistem Ikon (Zero Unicode Emoji Policy)
- **Wajib 100% Vector Icons (`@phosphor-icons/vue` — `weight="duotone"` & `weight="bold"`):** Dilarang menggunakan karakter emoji bawaan sistem operasi (seperti emoji api, hati, kamera, gembok, dll.) di seluruh antarmuka, tombol reaksi foto, *badge*, maupun notifikasi. Seluruh elemen visual ikon wajib memakai komponen SVG Phosphor Duotone bernuansa ungu Elok (`#661190` / `#911CCB`).

---

## 7. Tahapan Eksekusi Pembangunan (Feature-First Roadmap)

1. **Tahap 1 — Fondasi Backend Go, SQLite & Real-Time SSE Hub:** Inisialisasi modul Go, koneksi Pure-Go SQLite (`WAL`), migrasi 9 tabel, *seeder* data awal (35 sesi rundown Checkpoint 1, data contoh peserta/divisi/kamar, contoh soal quiz), serta *SSE Broadcaster*.
2. **Tahap 2 — Implementasi API Fitur Inti & Keamanan Backend:** Handler Presensi 1-QR, Kartu Akses + *Room Reveal Lock* + *Key Handover*, *Instan Photo Upload* & *Vector Reaction Codes*, *Remote Timekeeper*, *Live Quiz Scoring*, dan *Notes/Resolution*.
3. **Tahap 3 — Logika Core Frontend (`Vue 3 + Pinia + Composables`):** Integrasi API & SSE, logika *1-QR Check-in*, *WebRTC Squircle Instan Camera* + kompresi gambar klien, *HTML5 Canvas Photobooth Strip*, *Quiz Client*, dan *Admin/Timekeeper Controls*.
4. **Tahap 4 — Desain Tampilan & Polish UI (`Tailwind CSS + @phosphor-icons/vue`):** Penerapan sistem desain **Elok Creative Purple & Lavender Blueprint Grid (`#661190` · `#911CCB` · `#F4F2FA`)**, seluruh ikon *Phosphor Duotone* tanpa emoji OS, antarmuka gelap kamera *Instan Baru*, serta 3 layar proyektor panggung (`/wall`, `/stage-timer`, `/stage-quiz`).
