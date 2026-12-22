# Security & Privacy Policy (`security.md`)

Dokumen ini menetapkan kebijakan keamanan aplikasi, perlindungan privasi data peserta, keamanan presensi QR, dan aturan unggah media untuk **Annual Meeting Elok 2027 Web Hub (`Go Fiber + Vue 3`)**.

---

## 1. Model Ancaman & Konteks Acara

Walaupun aplikasi ini ditujukan untuk acara internal perusahaan (~37 peserta & panitia di ASTON Hotel Jambi), URL website akan diakses lewat jaringan publik/Wi-Fi hotel. Oleh karena itu, sistem wajib mencegah:
1. **Kebocoran rahasia acara sebelum waktunya** — khususnya daftar **Pasangan Kamar & Nomor Kamar** yang menurut kesepakatan Checkpoint 1 baru boleh diketahui peserta saat Hari H pukul `17.00 WIB`.
2. **Tebak URL peserta lain (*ID Enumeration*)** — mencegah peserta mengganti angka di URL (`/pass/1` → `/pass/2`) untuk melihat kartu akses rekan lain.
3. **Salah absen / manipulasi presensi** — baik tidak sengaja memilih nama rekan lain pada QR Umum maupun pengiriman request berulang (*spam*).
4. **Unggah file berbahaya (*Malicious Upload*)** — mencegah file non-gambar atau script berbahaya masuk melalui fitur unggah dokumentasi.
5. **Akses tanpa izin ke Panel Kontrol Panitia (`/admin`)** — menjaga agar hanya Panitia Inti & LO yang dapat mengubah kursi, membuka kunci kamar, atau memodifikasi kehadiran.

---

## 2. Keamanan Mode Panitia & LO (`Shared Committee Passcode`)

- **1 Kode Akses Bersama Tanpa Akun Rumit:** Panitia Inti & LO masuk ke `/admin` cukup dengan **1 Kode Panitia bersama** (`COMMITTEE_PASSCODE` yang didefinisikan melalui `.env` dan diverifikasi dengan hash **`bcrypt`** / *constant-time comparison* `subtle.ConstantTimeCompare`). Dilarang menyimpan kode akses produksi secara *hardcoded* di repositori publik.
- **Sesi JWT Terproteksi:**
  - Login `/api/admin/login` menerbitkan **JSON Web Token (JWT)** yang ditandatangani dengan `HMAC-SHA256` menggunakan `JWT_SECRET` acak minimal 32 byte dari `.env`.
  - Masa berlaku token mencakup rangkaian acara (`48 jam`) sehingga HP Ariyanto, Adinda, dan Zidhan cukup masuk **1 kali** di awal acara, dikirim melalui `HttpOnly; SameSite=Lax` cookie atau header `Authorization: Bearer` khusus route `/api/admin/*`.
- **Proteksi Brute-Force Kode Panitia:** Endpoint `/api/admin/login` wajib dipasangi *Rate Limiter* ketat (maksimal **5 percobaan gagal per menit per IP**).

---

## 3. Keamanan Presensi "QR Absen Dinamis", Kunci Nama & Token Sesi Peserta

1. **QR Absen Dinamis (wajib scan di lokasi):**
   - Panitia menampilkan QR di tablet/proyektor lewat halaman khusus panitia `/admin/qr-absen`. QR berisi `/checkin?k=<kode>`.
   - Kode = HMAC-SHA256(`system_checkin_qr_secret`, nomor jendela waktu), dihitung ulang oleh server sehingga tidak ada kode yang disimpan. Kode berganti otomatis tiap `checkin_qr_rotate_minutes` (default **15 menit**, pilihan 10/15/20, batas 5–60).
   - Kode yang baru kedaluwarsa masih diterima **2 menit** (masa tenggang) agar peserta yang scan tepat sebelum pergantian tetap bisa memilih nama.
   - Tombol **Ganti QR Sekarang** mengganti secret sehingga semua kode lama (termasuk screenshot yang beredar di grup WA) langsung tidak berlaku.
   - `POST /api/public/checkin/self` menolak (403) permintaan tanpa kode valid, baik absen pertama maupun absen sesi berikutnya. Secret QR tidak pernah dikirim ke browser (dikecualikan dari `getSettingsMap`).
2. **Sesi ditentukan server:** sesi yang dicatat selalu `active_checkin_session` yang dipilih panitia. Nilai `session_code` dari browser diabaikan.
3. **Kunci Nama ke Satu HP (`participants.device_bound_at`):**
   - Begitu nama dipilih dari daftar (atau link pribadi `/p/<token>` dibuka), nama itu terkunci permanen. HP lain yang memilih nama yang sama ditolak (409), di sesi mana pun. `UPDATE ... WHERE device_bound_at = ''` membuat dua HP yang berebut satu nama tetap aman.
   - HP yang sudah memegang token cukup scan QR lalu ketuk **Absen Sekarang** (check-in memakai `qr_token`).
   - **Pindah Perangkat** (Admin → Presensi → ikon QR): server menerbitkan `qr_token` baru, HP lama langsung tidak berlaku, langganan push HP lama dihapus, dan LO menunjukkan QR pribadi baru ke peserta.
4. **Cryptographic Random `qr_token`:** token sesi peserta adalah string acak kriptografis (`crypto/rand`, 20 karakter), bukan integer berurutan.
5. **Pembatasan Data Endpoint Daftar Nama (`/api/public/participants/lookup`):** hanya mengembalikan `id`, `full_name`, `division`, status hadir, dan `device_bound`. Dilarang mengembalikan `qr_token`, `room_number`, pasangan kamar, atau catatan internal panitia.
6. **Rate Limit:** check-in dibatasi 60 percobaan/menit per IP (longgar karena seluruh peserta di Wi-Fi hotel bisa berbagi satu IP publik). Constraint `UNIQUE(participant_id, session_code)` mencegah log ganda, dan LO tetap bisa mengoreksi kehadiran manual di `/admin`.

---

## 4. Penegakan Privasi di Sisi Server (*Server-Side Room Reveal Lock*)

- **Aturan Emas Privasi Kamar:**
  - Penyembunyian Nomor Kamar & Pasangan Kamar sebelum pukul `17.00 WIB` **WAJIB ditegakkan di backend Go**, bukan sekadar `v-if` di frontend Vue!
  - Ketika `event_settings.room_reveal_enabled != "true"`, handler Go pada seluruh endpoint `/api/public/*` wajib mengosongkan (`""` / `null`) field:
    - `room_number`
    - `room_floor`
    - `room_notes`
    - `roommates`
  - Dengan demikian, peserta yang membuka *Inspect Element / Network Tab* di browser tetap tidak dapat melihat bocoran pasangan kamar sebelum panitia menekan tombol **Buka Pengumuman Kamar**.

---

## 5. Keamanan Unggah Foto Dokumentasi & Photobooth

1. **Batas Ukuran & Kuota Request:**
   - Batasi ukuran body upload maksimal **`10 MB` per foto** di level konfigurasi `fiber.Config{ BodyLimit: ... }` untuk mencegah *Denial of Service* (kehabisan RAM/disk).
2. **Validasi Magic Bytes (Bukan Sekadar Ekstensi Nama File):**
   - Baca 512 byte pertama file unggahan di Go dan verifikasi menggunakan **`http.DetectContentType(buffer)`**.
   - Hanya terima MIME type putih (*allowlist*):
     - `image/jpeg`
     - `image/png`
     - `image/webp`
   - Tolak semua tipe lain (termasuk `image/svg+xml`, `text/html`, `application/octet-stream`) untuk mencegah **Stored XSS** melalui file gambar palsu.
3. **Sanitasi Nama File & Pencegahan *Path Traversal*:**
   - Abaikan nama file asli dari perangkat pengguna saat menyimpan ke disk. Bangkitkan nama file baru berbasis `UUIDv4` + ekstensi resmi hasil deteksi MIME (contoh: `f47ac10b-58cc-4372-a567-0e02b2c3d479.jpg`).
   - Simpan di folder khusus `storage/uploads/photos/` tanpa izin eksekusi script.
4. **Kontrol Unggah Kamera *Instan Baru* & Moderasi Layar Proyektor (`/wall`):**
   - Endpoint `POST /api/public/photos/instan` mewajibkan `qr_token` peserta yang valid (hanya peserta terdaftar yang dapat mengirim jepretan *Instan* ke feed acara), aktif bila `allow_participant_photo_upload == "true"`, dan dibatasi *Rate Limiter* (maks. 12 jepretan / 5 menit per peserta).
   - Teks *caption* foto & teks *Kartu Resolusi 2027* wajib dipangkas panjangnya (maks. 80 karakter untuk *caption*, maks. 240 karakter untuk resolusi) serta di-*escape* dari tag HTML untuk mencegah **XSS** pada layar proyektor `/wall`.
   - **Hapus Foto oleh Peserta & Sampah:** peserta dapat menghapus foto Instan miliknya sendiri (`POST /api/public/photos/:id/trash`, server mencocokkan `qr_token` dengan pemilik foto). Foto yang dihapus peserta maupun panitia masuk **Sampah** (`photos.deleted_at`): hilang dari Galeri, `/wall`, reaksi, dan export, tetapi filenya tetap di server dan bisa **Dipulihkan**. Hapus permanen (file ikut terhapus) hanya oleh panitia dan hanya dari Sampah.
   - Sediakan sakelar moderasi (`is_approved`) & tombol **Hide Instant** 1-klik di panel Admin (yang langsung mengirim sinyal SSE `photo_moderated`) agar operator dapat menarik foto salah jepret dari layar proyektor dalam hitungan milidetik.
5. **CORS Aman untuk HTML5 Canvas Photobooth:**
   - Route statis `/uploads/photos/*` menyertakan header CORS bersih khusus pembacaan `GET` aset gambar publik tanpa kredensial cookie agar `<canvas>` di Vue 3 dapat mengekspor PNG *Photobooth Strip* tanpa memicu *Cross-Origin Tainted Canvas Error*.

---

## 6. Anti-Curang *Live Quiz Recall* & Pengamanan Kontrol Panggung

- **Penyembunyian Kunci Jawaban (`correct_option`):**
  - Selama status soal adalah `QUESTION_OPEN`, endpoint publik `/api/public/quiz/state` dan event SSE `quiz_updated` **DILARANG KERAS** menyertakan field `correct_option`. Kunci jawaban baru dikirim setelah MC/Operator menekan `LOCK & REVEAL ANSWER`.
- **Validasi Waktu & Skor Murni di Server Go:**
  - Perhitungan kecepatan menjawab (`response_ms`) dan poin bonus dihitung murni menggunakan selisih `time.Now()` di server Go terhadap waktu soal dibuka (`opened_at_unix_ms`), **bukan** menggunakan timestamp dari browser peserta (mencegah manipulasi jam perangkat).
  - Constraint `UNIQUE(question_id, participant_id)` memastikan tiap peserta hanya bisa mengirim 1 jawaban final per soal, dan jawaban yang masuk setelah batas detik habis otomatis ditolak oleh server.
- **Otorisasi *Remote Timekeeper* & *Key Handover*:**
  - Seluruh aksi kontrol panggung (`/api/admin/timekeeper/control`, `/api/admin/quiz/control`) dan pencatatan serah-terima kunci kamar (`/api/admin/rooms/:room_number/handover`) wajib berada di balik middleware autentikasi JWT Admin/LO agar peserta biasa tidak bisa menghentikan *Stage Timer* atau mengubah status kunci kamar.

---

## 7. Perlindungan Database, Header HTTP & Kerahasiaan Acara

- **100% Parameterized SQL Queries:**
  - Seluruh interaksi `database/sql` di Go wajib memakai parameter `?` (`db.QueryContext(ctx, "SELECT ... WHERE qr_token = ?", token)`). Dilarang menyambung input user ke string SQL (`fmt.Sprintf`).
- **Security Headers & Anti-Indexing Mesin Pencari:**
  - Tambahkan middleware global di Go Fiber untuk menyematkan:
    - `X-Content-Type-Options: nosniff`
    - `X-Frame-Options: DENY`
    - `Referrer-Policy: no-referrer`
    - `X-Robots-Tag: noindex, nofollow, noarchive` (serta `<meta name="robots" content="noindex, nofollow">` di `index.html` Vue) agar halaman internal acara dan daftar nama karyawan Elok tidak terindeks oleh Google/mesin pencari.
- **Manajemen `.env` & Backup:**
  - Sediakan `.env.example` sebagai template dan pastikan `.env` serta file database `storage/data/*.db` masuk ke dalam `.gitignore` agar data pribadi peserta dan `JWT_SECRET` tidak pernah terunggah ke repositori publik.
