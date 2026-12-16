# ElokHub — Laporan Audit Mendalam, Daftar Bug/Kekurangan, & Brief Lengkap Fungsi dan Tombol Sistem

Dokumen ini menyajikan dua bagian utama untuk aplikasi **ElokHub (Annual Meeting Elok 2027 — Xpansion)**:
1. **Hasil Audit Teknis Mendalam**: Status pengujian otomatis, daftar bug/error nyata (Backend & Frontend), celah keamanan, fitur yang belum selesai/terputus, serta data placeholder yang perlu difinalisasi sebelum Hari-H.
2. **Brief Lengkap Semua Fungsi, Halaman, & Tombol**: Panduan operasional lengkap setiap halaman, tab, tombol, pintasan keyboard, serta endpoint API di seluruh sistem (Peserta, Layar Proyektor, dan 4 Workspace Panitia).

---

## Ringkasan Eksekutif Audit

- **Build & Automated Tests:**
  - `go test ./...` & `go vet ./...`: **LULUS (Exit Code 0)** — seluruh unit & integration test backend (`app`, `database`, `pptx`, `spreadsheet`) berhasil.
  - `npm run build` (`vue-tsc -b && vite build`): **LULUS (Exit Code 0)** — tidak ada error kompilasi TypeScript maupun bundler Vite.
- **Temuan Audit Mendalam:** Meskipun build & tes dasar lulus, pemeriksaan baris-per-baris pada seluruh 50+ file sumber menemukan **28 temuan nyata** yang terbagi menjadi:
  - **5 Bug Kritis / Keamanan & Fungsionalitas Utama**
  - **12 Bug Fungsional & Inkonsistensi Data (Sedang)**
  - **6 Fitur Belum Selesai / Terputus dari UI**
  - **5 Catatan Kebersihan Kode, Konfigurasi, & Data Placeholder Hari-H**

---

# BAGIAN 1: HASIL AUDIT MENDALAM (BUG, ERROR, & YANG BELUM SELESAI)

## 1.1 Bug Kritis & Celah Keamanan (Prioritas Tinggi)

### 1. Kebocoran `system_jwt_secret` di Response `/api/admin/dashboard`
- **Lokasi:** `backend/internal/handlers/admin.go` (`GetAdminDashboard`, baris 112 & 128) dan `backend/internal/database/db.go` (`EnsureJWTSecret`, baris 293).
- **Masalah:** Saat `JWT_SECRET` tidak disetel di `.env`, server menyimpan kunci penandatangan JWT ke tabel `event_settings` dengan key `system_jwt_secret`. Namun `GetAdminDashboard` memanggil `getSettingsMap()` dan mengirim **seluruh isi tabel `event_settings`** ke frontend, sehingga `system_jwt_secret` ikut terekspos di JSON response.
- **Dampak:** Siapa pun yang melihat Network tab di Mode Panitia bisa menyalin secret penandatangan JWT permanen server.
- **Solusi:** Hapus `system_jwt_secret` (serta `timer_state_json`, `quiz_state_json`, `stage_state_json`) dari map `settings` sebelum dikirim di `GetAdminDashboard`.

### 2. Materi "Khusus Panitia" (`is_public = false`) Tetap Bisa Diunduh Publik + Celah XSS `.svg`
- **Lokasi:** `backend/internal/app/app.go` (baris 48–53) dan `backend/internal/handlers/admin.go` (`AdminCreateMaterial`, baris 1591–1596).
- **Masalah:**
  1. Route statis `app.Static("/uploads/materials", cfg.MaterialsDir)` melayani seluruh file materi **tanpa autentikasi JWT**, sehingga file bertanda `Khusus Panitia` tetap bisa diakses langsung via URL.
  2. Validasi file materi menggunakan blocklist (`blockedExt`), bukan allowlist, dan **tidak memblokir `.svg` / `.xhtml` / `.xml`**. File `.svg` yang dibuka langsung dari `/uploads/materials/` dapat mengeksekusi JavaScript (*Stored XSS*).
- **Solusi:** Layani file materi melalui handler Go terverifikasi (cek `is_public` atau JWT Admin) dan paksa `Content-Disposition: attachment` atau blokir `.svg`/`.xml`/`.xhtml`.

### 3. Kamera Instan Menjadi Layar Hitam Saat Peserta Menekan Tombol "Ulangi"
- **Lokasi:** `frontend/src/views/participant/InstanCameraView.vue` (baris 72–77 & 166–184) dan `frontend/src/composables/useInstanCamera.ts` (baris 12–34).
- **Masalah:** Setelah memotret, `<Transition mode="out-in">` mencopot elemen `<video>` dan menampilkan `<img>` preview. Ketika peserta menekan tombol **Ulangi (`discardCapture`)**, elemen `<video>` dipasang ulang sebagai DOM baru, tetapi `cam.startCamera()` **tidak pernah dipanggil ulang** dan `srcObject` tidak dipasang kembali ke elemen `<video>` yang baru.
- **Dampak:** Viewfinder kamera menjadi hitam total/macet setelah klik **Ulangi**.
- **Solusi:** Panggil `await nextTick(); await cam.startCamera()` di dalam `discardCapture()`, atau tetap mount `<video>` dengan `v-show` (tidak di-unmount).

### 4. Bug Double-Toggle pada Checklist "Starter Pack" di Pass Peserta
- **Lokasi:** `frontend/src/views/participant/PassView.vue` (baris 320–335).
- **Masalah:** Elemen `<label>` memiliki `@click="toggleChecklist(item.key)"`, sementara `<input type="checkbox">` di dalamnya juga memiliki `@click.stop="toggleChecklist(item.key)"`. Saat peserta mengetuk teks label, klik memicu `toggleChecklist` sekali di `<label>`, lalu perilaku bawaan HTML `<label>` memicu klik pada `<input>` sehingga `toggleChecklist` berjalan **dua kali** (`false → true → false`).
- **Dampak:** Peserta tidak bisa mencentang Starter Pack dengan mengetuk teksnya; hanya berhasil jika mengetuk kotak centang kecilnya secara persis.
- **Solusi:** Gunakan `v-model` / `@change` pada `<input>` saja dan hapus `@click` di `<label>`.

### 5. Bug `AdminCreateRundownItem`: Sesi Rahasia (`is_public = false`) Terpaksa Menjadi Publik
- **Lokasi:** `backend/internal/handlers/admin.go` (baris 579–585).
- **Masalah:** Logika:
  ```go
  if !body.IsPublic && body.PublicTitle == "" {
      pubInt = 1
  }
  ```
  memaksa sesi baru dengan `is_public: false` dan `public_title` kosong (persis pola agenda kejutan seperti *Bonus Tahunan*) berubah menjadi `is_public = 1` (**tampil ke seluruh peserta!**).
- **Solusi:** Gunakan `*bool` pada request body agar `nil` default `1`, sedangkan `false` selalu menyimpan `0`.

---

## 1.2 Bug Fungsional & Inkonsistensi Data (Prioritas Sedang)

### 6. Double-Escaping HTML (`&amp;`, `&#39;`, `&quot;`) Muncul Literal di Layar
- **Lokasi:** `backend/internal/handlers/helpers.go` (`sanitizeText`, baris 50–58) — dipakai di `public.go`, `admin.go`, `ppt.go`.
- **Masalah:** `sanitizeText` memanggil `html.EscapeString(s)` sebelum menyimpan ke database, padahal Vue 3 (`{{ ... }}`) sudah otomatis melakukan HTML-escape. Akibatnya teks seperti `"Marketing & Sales"` atau `"Jum'at"` yang diimpor/dibuat akan tampil literal sebagai `Marketing &amp; Sales` atau `Jum&#39;at`. Lebih parah lagi, `AdminStageControl` juga memakai `sanitizeText` untuk `BgImageURL` dan `LaunchLogoURL` sehingga URL yang mengandung `&` akan rusak.
- **Solusi:** Gunakan trim + batasan panjang rune (`clampText`) di backend saat simpan ke DB; biarkan Vue menangani escaping tampilan.

### 7. Divisi Penghuni Kamar Tidak Muncul (`undefined`) di Acara Studio Tab "17 Kamar"
- **Lokasi:** `backend/internal/handlers/admin.go` (`AdminListRooms`, baris 407–419) & `frontend/src/views/acara/AcaraStudioView.vue` (baris 1578).
- **Masalah:** Query SQL `AdminListRooms` hanya mengambil `id, full_name, participant_type, arrival_slot` tanpa `division`. Sementara template `AcaraStudioView.vue` menampilkan `{{ o.participant_type === 'PENDAMPING' ? 'Keluarga' : o.division }} · {{ o.arrival_slot }}`, sehingga semua Tim Elok tampil sebagai `" · PAGI"`.

### 8. Foto yang Disembunyikan di `/admin` Menghilang Permanen dari Panel `/admin`
- **Lokasi:** `frontend/src/views/admin/AdminDashboardView.vue` (baris 191, 433–440, 1280–1299).
- **Masalah:** Tab Dokumentasi di `/admin` memuat foto melalui `eventStore.fetchPhotos()` (`/api/public/photos` — hanya `is_approved = 1`), bukan `adminStore.fetchAdminPhotos()` (`/api/admin/photos`). Saat admin mengklik tombol sembunyikan (ikon Mata), foto langsung hilang dari daftar dan tidak bisa ditayangkan ulang dari `/admin` (hanya bisa dari `/dokumentasi`).

### 9. Link "Export CSV" di `/admin` Gagal Jika Tidak Menggunakan Cookie
- **Lokasi:** `frontend/src/views/admin/AdminDashboardView.vue` (baris 922–927).
- **Masalah:** Menggunakan `<a href="/api/admin/attendance/export">` polos tanpa header `Authorization: Bearer`. Jika sesi cookie tidak terkirim/kadaluarsa (atau mode lintas port), browser menampilkan JSON `401 Unauthorized`. Padahal di `AcaraStudioView.vue` sudah memakai helper `downloadAuthenticatedFile` yang benar.

### 10. Tombol "Buka Kunci Jawaban" di Quiz Mengabaikan `question_id` & Bocor Kunci di Status `IDLE`
- **Lokasi:** `backend/internal/handlers/admin.go` (`AdminQuizControl`, baris 1409–1410) & `backend/internal/handlers/public.go` (`GetQuizState`, baris 756–758).
- **Masalah:**
  1. Aksi `reveal_answer` tidak memperbarui `ActiveQuestionID`, sehingga mengklik "Buka Jawaban" pada soal yang bukan soal aktif justru membuka jawaban soal lain (atau kosong).
  2. Di `GetQuizState`, `correct_option` hanya disembunyikan saat `st.Status == "QUESTION_OPEN"`. Jika status diubah ke `IDLE` sementara `ActiveQuestionID > 0`, `correct_option` masih ikut terkirim di response publik.

### 11. Rundown Baru / Hasil Import Bisa Tidak Muncul di HP Peserta (`RundownView.vue`)
- **Lokasi:** `frontend/src/views/participant/RundownView.vue` (baris 17–23), `frontend/src/views/operator/OperatorConsoleView.vue` (baris 121), dan `frontend/src/views/stage/StageMasterView.vue` (baris 56–64).
- **Masalah:**
  1. `RundownView.vue` men-hardcode pilihan hari: `['Sabtu, 2 Januari 2027', 'Minggu, 3 Januari 2027']`. Jika panitia menambah sesi cepat di Operator Studio (default `day_label: 'Hari 1'`) atau mengimpor Excel dengan nama hari berbeda, baris tersebut tidak akan muncul di HP peserta.
  2. Di `StageMasterView.vue`, mode `RUNDOWN_DAY1` memotong daftar dengan `.slice(0, 10)`, sehingga hanya 10 agenda pertama Hari 1 yang tampil.

### 12. Inkonsistensi Perhitungan Denominator Kehadiran (28 Tim Elok vs 36 Total Peserta)
- **Lokasi:** `frontend/src/views/admin/AdminDashboardView.vue` (baris 571, 580, 956–973), `frontend/src/views/acara/AcaraStudioView.vue` (baris 1446, 1465), dan `frontend/src/views/stage/StageMasterView.vue` (baris 297).
- **Masalah:** `Pendamping/Keluarga` (8 orang) ditetapkan **bebas absensi** di backend `SelfCheckIn` dan di Tab Presensi `AcaraStudioView`. Namun:
  - Kartu KPI di `/admin` dan `/stage` memakai pembagi `36` (`total_participants`), sehingga kehadiran Tim Elok tidak pernah mencapai 100% (`28/36`).
  - Tabel Presensi `/admin` dan Tab Denah Meja `AcaraStudioView` masih menyediakan tombol klik `Hadir/Belum` untuk `PENDAMPING`.

### 13. Reset Kunci Kamar ke `WAITING` Tidak Menghapus Timestamp & Tidak Ada Tombol Reset di UI
- **Lokasi:** `backend/internal/handlers/admin.go` (baris 461–483), `AcaraStudioView.vue` (baris 1595–1608), `AdminDashboardView.vue` (baris 1017–1024).
- **Masalah:** Query SQL memakai `COALESCE(?, picked_up_at)` sehingga mengembalikan status kamar ke `WAITING` tidak menghapus `picked_up_at`/`returned_at` lama. Selain itu di UI tidak ada tombol untuk membatalkan/reset status kamar ke `WAITING`.

### 14. Shutter Flash Kamera Instan Menyala Sebelum Countdown 3 Detik Selesai
- **Lokasi:** `frontend/src/views/participant/InstanCameraView.vue` (baris 44–57).
- **Masalah:** `shutterFlash.value = true` dieksekusi sebelum `await cam.captureSquircleBlob()`. Saat mode timer 3 detik aktif, kilat layar muncul di detik ke-0 bukannya saat foto dijepret di detik ke-3.

### 15. SSE `photo_added` Menghapus Status Reaksi Pribadi (`my_reaction`) di Galeri Peserta
- **Lokasi:** `frontend/src/stores/event.ts` (baris 155–163).
- **Masalah:** Handler SSE `photo_added` & `photo_moderated` memanggil `fetchPhotos()` tanpa parameter `qrToken`. Saat ada peserta lain mengunggah foto baru, seluruh highlight tombol reaksi yang sudah ditekan pengguna (`my_reaction`) di `GalleryView.vue` hilang sesaat (walau di `GalleryView` tertolong oleh `onWallUpdated` setelahnya, sempat terjadi flicker/race condition).

### 16. Filter Kategori `GalleryView` Terbawa Diam-Diam ke Tab "Bank Foto"
- **Lokasi:** `frontend/src/views/participant/GalleryView.vue` (baris 142–155 & 390–430).
- **Masalah:** State `activeCategory` dipakai untuk menyaring `Bank Foto`, tetapi tombol pemilih kategori Story hanya ada di tab `Feed IG`. Jika peserta memilih `#Wisuda LDP` di Feed IG lalu pindah ke `Bank Foto`, Bank Foto tetap tersaring tanpa indikator ataupun cara meresetnya di tab tersebut.

### 17. Bug Minor Lain di Admin/Operator/Quiz/Backend
- **Error Handler & Toast Salah Warna di `/admin`:** `AdminDashboardView.vue` (baris 386, 412) memanggil `notify(e.message)` tanpa flag `isError = true` (tampil hijau); `saveQuizQuestion`, `deleteMaterial`, `togglePhotoApprove`, `deletePhoto` tanpa `try/catch` dan tanpa dialog konfirmasi hapus; `newQ.sort_order` di-hardcode `4`; error jaringan sementara di `loadAll()` langsung me-logout admin (baris 478–481).
- **Kategori Foto Tidak Cocok di `/admin`:** Dropdown unggah foto di `/admin` (baris 1260) berisi `"Acara Malam"`, sementara seluruh sistem lain (`GalleryView`, `InstanCameraView`, `DokumentasiStudioView`) menggunakan `"Awarding & Malam"`.
- **Ketidakkonsistenan Tipe ID pada Spotlight SSE:** `SpotlightWallPhoto` (`public.go:715`) mengirim `id` sebagai angka (`int64`), sedangkan `AdminSpotlightPhoto` (`dokumentasi.go:357`) mengirim `id` sebagai string (`c.Params("id")`).
- **Guest di `/quiz` & Pesan Error Berwarna Hijau:** Jika pengguna tanpa login membuka `/quiz` dan menekan opsi A/B/C/D, tombol tidak merespons apa pun tanpa peringatan; error saat simpan catatan/resolusi tampil di kotak hijau sukses (`bg-emerald-50`); saat status `LEADERBOARD` masih kosong, tampilan menjadi layar kosong.
- **PassView Quick Check-In Tanpa Error Handling:** `handleQuickSessionCheckIn` (`PassView.vue:64–71`) tidak menangkap error (misalnya saat presensi QR ditutup panitia).
- **Hapus Deck PPT Aktif Menyisakan Mode `PPT_SLIDE` Kosong:** `getStageState()` (`helpers.go:152–159`) mereset `PPTDeckID = 0` tapi membiarkan `Mode = "PPT_SLIDE"`.
- **Hapus Materi Tidak Broadcast SSE:** `AdminDeleteMaterial` (`admin.go:1664–1675`) tidak mengirim event `settings_updated`, sehingga daftar materi di HP peserta tidak langsung berkurang tanpa refresh.
- **Rate Limiter Berbasis IP Tanpa `ProxyHeader`:** Jika aplikasi dibuka lewat reverse proxy / tunnel (ngrok/Cloudflare), seluruh 37 peserta berbagi IP `127.0.0.1` dan bisa bersama-sama terkena batas `12 foto / 5 menit` atau `5 login / menit`.
- **Import Peserta Mode `replace` Tanpa Transaksi DB:** `AdminImportParticipantsFile` (`acara.go:264–267`) menghapus `attendances` & `participants` tanpa transaksi SQLite (`Begin/Commit`) dan tidak menyinkronkan ulang `room_handovers.children_count`.
- **Custom Slide di `AdminStageControl` Tidak Bisa Dikosongkan:** Field `CustomBadge`, `CustomTitle`, `CustomSubtitle` bertipe `string` biasa dengan pengecekan `!= ""`, sehingga tidak bisa dikosongkan ulang.

---

## 1.3 Fitur yang Belum Selesai / Terputus dari Antarmuka

| No | Fitur / Ekspektasi | Kondisi Saat Ini | Lokasi Terkait |
| :--- | :--- | :--- | :--- |
| 1 | **3 Mode Layar Proyektor (`WELCOME`, `RUNDOWN_DAY1`, `RUNDOWN_DAY2`)** | Template animasi lengkap sudah dibuat di `StageMasterView.vue`, tetapi **tidak ada tombol pemicunya** di `OperatorConsoleView.vue` maupun `AdminDashboardView.vue`. Setelah berpindah dari `WELCOME`, operator tidak bisa kembali ke 3 layar ini lewat UI. | `StageMasterView.vue`, `OperatorConsoleView.vue`, `AdminDashboardView.vue` |
| 2 | **Countdown Detik Soal di Proyektor Quiz** | HP peserta (`/quiz`) menampilkan sisa detik soal, tetapi layar proyektor (`/stage` mode `QUIZ_LIVE` dan `/stage-quiz`) **tidak menampilkan hitung mundur detik**. | `StageQuizBoard.vue` |
| 3 | **Edit, Hapus, & Unduh Catatan Sesi Pribadi** | Backend `SaveParticipantNote` sudah mendukung edit by `id` dan spesifikasi F7 mencantumkan ekspor teks, namun `QuizNotesView.vue` hanya mendukung tambah catatan baru (belum ada tombol Edit, Hapus, maupun Unduh `.txt`). | `QuizNotesView.vue` |
| 4 | **Route Fallback 404 & Router Auth Guard** | `router/index.ts` tidak memiliki rute catch-all (`/:pathMatch(.*)*`), sehingga salah ketik URL (mis. `/pass/abc`) menampilkan layar putih kosong. Proteksi `/admin`, `/acara`, `/operator`, `/dokumentasi` juga dilakukan di `onMounted` bukan `router.beforeEach`. | `frontend/src/router/index.ts` |
| 5 | **Kontak LO & Tanggal Acara Dinamis di Admin** | `contacts_json` dan `event_dates` ada di DB, tetapi **tidak ada di allowlist `AdminUpdateSettings`** maupun form UI Admin, sehingga nomor WA LO tidak bisa diubah lewat web. | `backend/internal/handlers/admin.go:794`, `AcaraStudioView.vue`, `AdminDashboardView.vue` |
| 6 | **Edit Lengkap Field Peserta, Kamar, & Checklist Dokumentasi** | Modal Peserta belum menyediakan input `children_count`, `hall_name`, `hall_floor`, `room_floor`, `room_notes`, `is_staying`. Kartu Kamar belum menyediakan input `notes`, `bed_type`, `returned_by_name` serta tombol reset `WAITING`. Checklist Dokumentasi belum punya tombol Edit & Hapus. Photobooth belum punya geser crop manual (hanya auto center-crop). Generator Kartu QR Unik per peserta belum ada di UI Admin (baru 1-QR Umum). | `AcaraStudioView.vue`, `AdminDashboardView.vue`, `DokumentasiStudioView.vue`, `GalleryView.vue` |

---

## 1.4 Catatan Konfigurasi, Kebersihan Kode, & Data Placeholder Sebelum Hari-H

1. **Data Placeholder di `backend/internal/database/seed.go`:**
   - Nomor WhatsApp ketiga LO (**Adinda, Ariyanto, Zidhan**) masih identik: `628117444342` (baris 70–72).
   - Nama peserta pendamping masih placeholder: `"Istri Sukirman"` (baris 263) dan `"Pasangan Gia"` (baris 279).
   - Lokasi default masih bertanda tunggu konfirmasi: `"Ballroom Meeting (Konfirmasi ASTON)"` & `"Lantai Kamar (Konfirmasi ASTON)"`.
   - Default `COMMITTEE_PASSCODE` adalah `ELOK2027` (`config.go:40`) — sebaiknya buat file `backend/.env` dengan passcode & `JWT_SECRET` khusus Hari-H.
2. **`.gitignore` Belum Mengabaikan Folder Upload Materi & PPT:**
   - `.gitignore` hanya mengabaikan `backend/storage/uploads/photos/*`, belum mengabaikan `backend/storage/uploads/materials/*` dan `backend/storage/uploads/ppt/*` (yang saat ini berisi puluhan PNG hasil render PPT).
3. **Konsistensi Library Ikon:**
   - `agent.md` menetapkan wajib 100% `@phosphor-icons/vue`, namun proyek saat ini mencampur `@phosphor-icons/vue` dan `lucide-vue-next` (tidak menyebabkan error, hanya menambah ukuran bundle sedikit).
4. **Lain-lain Minor:**
   - `StageTimerView.vue` mengimpor `PhTimer` yang tidak dipakai dan tidak menampilkan `pic_label`.
   - `MobileBottomDock.vue` tidak menandai tab `Pass` aktif ketika dibuka lewat URL `/p/:qr_token`.
   - `GalleryView.vue` & `usePhotobooth.ts` memakai fallback nama hotel `'ASTON Jambi'` jika `eventStore.info` belum selesai dimuat (berisiko membocorkan nama hotel jika `reveal_venue_name = false`).
   - `OperatorConsoleView.vue`: tombol hapus sesi rundown tidak meminta konfirmasi; pintasan panah kiri/kanan langsung memindahkan proyektor ke `PPT_SLIDE` walau sedang di mode lain.

---

# BAGIAN 2: BRIEF LENGKAP SEMUA FUNGSI & TOMBOL SISTEM ELOKHUB

## 2.1 Arsitektur & Peta Halaman (16 Route Frontend)

Aplikasi berjalan dalam **Single-Server Mode** (Go Fiber port `8080` melayani API, file upload, SSE real-time, sekaligus build SPA Vue 3) dan terbagi menjadi **3 Zona Pengalaman**:

| Zona | Route | Nama Halaman | Target Pengguna |
| :--- | :--- | :--- | :--- |
| **Peserta (HP)** | `/` & `/p/:qr_token` | Kartu Akses Personal (`PassView`) | 36 Peserta (28 Tim Elok + 8 Pendamping) |
| **Peserta (HP)** | `/checkin` | Presensi 1-QR Umum (`CheckInView`) | Tim Elok (28 orang) |
| **Peserta (HP)** | `/rundown` | Event Hub: Jadwal, Info Hotel & Materi (`RundownView`) | Semua Peserta |
| **Peserta (HP)** | `/instan` | Kamera "Instan Baru" (`InstanCameraView`) | Peserta yang sudah login |
| **Peserta (HP)** | `/galeri` | Feed IG, Bank Foto & Photobooth Strip (`GalleryView`) | Semua Peserta |
| **Peserta (HP)** | `/quiz` | Live Quiz Recall, Catatan Sesi & Resolusi 2027 (`QuizNotesView`) | Semua Peserta |
| **Layar Proyektor** | `/stage` | Layar Proyektor Utama Multi-Mode (`StageMasterView`) | Operator (Zidhan) / OBS / Proyektor Ballroom |
| **Layar Proyektor** | `/wall` | Layar Khusus Live Photo Wall & Resolusi (`StageWallView`) | Operator / Proyektor Foyer/Ballroom |
| **Layar Proyektor** | `/stage-timer` | Layar Khusus Timekeeper Countdown (`StageTimerView`) | Layar Pemateri / Operator |
| **Layar Proyektor** | `/stage-quiz` | Layar Khusus Live Quiz & Podium (`StageQuizView`) | Layar Proyektor Sesi Malam |
| **Panitia (Auth)** | `/admin/login` | Gerbang Masuk Control Center (`AdminLoginView`) | Panitia Inti, LO, Operator, FG |
| **Panitia (Auth)** | `/admin` | Dashboard Kontrol Panitia Terpadu (`AdminDashboardView`) | Semua Panitia (Overview 3 Role) |
| **Panitia (Auth)** | `/acara` | Acara & LO Studio (`AcaraStudioView`) | Koordinator Acara & LO (Ariyanto, Adinda, Zidhan) |
| **Panitia (Auth)** | `/operator` | Operator Stage Studio (`OperatorConsoleView`) | Operator Panggung (Zidhan) & Timekeeper (Adinda) |
| **Panitia (Auth)** | `/dokumentasi` | Dokumentasi Studio (`DokumentasiStudioView`) | Tim Dokumentasi (FG Andra & Adinda) |

---

## 2.2 Zona Peserta (Mobile Event Companion App)

### A. Navigasi Bawah Persisten (`MobileBottomDock.vue`)
Tampil mengambang di bawah layar pada halaman `/`, `/p/:qr_token`, `/rundown`, `/galeri`, dan `/quiz`:
| Tombol | Ikon | Fungsi |
| :--- | :--- | :--- |
| **Pass** | Badge Identitas | Membuka Kartu Akses Personal (`/`). |
| **Rundown** | Kalender Bintang | Membuka Jadwal, Info Hotel & Gudang Materi (`/rundown`). |
| **Instan** *(tengah, menonjol)* | Aperture | Membuka Kamera Instan ala Instagram (`/instan`). |
| **Galeri** | Gambar | Membuka Feed IG, Bank Foto & Photobooth (`/galeri`). |
| **Quiz** | Piala | Membuka Live Quiz Recall, Catatan & Resolusi 2027 (`/quiz`). |

---

### B. Halaman Presensi 1-QR (`/checkin` — `CheckInView.vue`)
**Fungsi:** Pintu masuk tanpa password/akun bagi ke-28 Tim Elok (Pendamping/Keluarga otomatis dikecualikan). Menampilkan status sesi aktif (Pagi `07.30 WIB` / Malam `20.00 WIB`) dan langsung sinkron via SSE bila panitia membuka/menutup presensi.

| Elemen / Tombol | Fungsi & Perilaku |
| :--- | :--- |
| **Panitia** *(pojok kanan atas)* | Navigasi ke `/admin/login`. |
| **Kolom Pencarian** | Menyaring daftar nama Tim Elok berdasarkan nama lengkap atau divisi secara real-time. |
| **Kartu Nama Peserta** | Memilih nama untuk membuka modal konfirmasi. Otomatis terkunci (*disabled* bertanda `Terkunci`) jika peserta tersebut sudah hadir di sesi aktif. |
| **Modal Konfirmasi → Batal / Tombol X** | Menutup dialog tanpa mencatat presensi. |
| **Modal Konfirmasi → Ya, Masuk & Absen** | Mengirim `POST /api/public/checkin/self`, mencatat kehadiran sesi aktif, menyimpan `qr_token` ke `localStorage`, dan mengarahkan ke Kartu Akses (`/`). |

---

### C. Halaman Kartu Akses Personal (`/` & `/p/:qr_token` — `PassView.vue`)
**Fungsi:** Kartu identitas digital peserta yang menampilkan Pengumuman Live, sesi yang sedang berlangsung, penempatan meja & ruang meeting, status absensi Pagi/Malam, pengingat GajiHub (khusus Tim Elok), status Kamar & Kunci (terkunci di sisi server sampai panitia membuka pukul `17.00 WIB`), Starter Pack, dan Lirik Yel-Yel BRIGHT.

| Elemen / Tombol | Fungsi & Perilaku |
| :--- | :--- |
| **Ganti** | Menghapus sesi peserta di browser (`localStorage`) dan kembali ke `/checkin` jika HP dipinjam rekan lain. |
| **Ikon Perisai (Mode Panitia)** | Pintasan menuju `/admin`. |
| **Absen Pagi** *(tampil jika belum absen pagi)* | Mencatat presensi Sesi Pagi langsung dari Kartu Akses (1-klik). |
| **Absen Malam** *(tampil jika belum absen malam)* | Mencatat presensi Sesi Malam langsung dari Kartu Akses (1-klik). |
| **Yel-Yel BRIGHT** | Membuka/menutup panel teks lirik resmi Yel-Yel BRIGHT. |
| **Checklist Starter Pack (4 item)** | Menandai kesiapan perlengkapan peserta; tersimpan lokal di `localStorage` (`elokhub_starter_pack`). *(Catatan: lihat Bug #4 di Bagian 1).* |

---

### D. Halaman Event Hub (`/rundown` — `RundownView.vue`)
**Fungsi:** Pusat informasi acara dalam 3 tab (Rundown publik anti-spoiler, Info Fasilitas Hotel & Kontak LO, serta Gudang Materi & Bahan).

| Tab | Elemen / Tombol | Fungsi & Perilaku |
| :--- | :--- | :--- |
| **Sub-Tab Utama** | **Rundown** / **Info Hotel** / **Materi** | Berpindah antara daftar jadwal, panduan hotel/LO, dan daftar file/tautan materi publik. |
| **Tab Rundown** | **Sabtu** / **Minggu** | Menyaring jadwal Hari 1 atau Hari 2 (menyorot otomatis sesi yang sedang aktif). |
| **Tab Info Hotel** | **Chat WA** *(per kontak LO: Adinda, Ariyanto, Zidhan)* | Membuka obrolan WhatsApp langsung (`https://wa.me/...`) di tab baru. |
| **Tab Materi** | **Unduh** *(untuk file)* / **Buka** *(untuk tautan eksternal)* | Mengunduh file presentasi/PDF/video atau membuka link eksternal di tab baru. |

---

### E. Halaman Kamera Instan Baru (`/instan` — `InstanCameraView.vue`)
**Fungsi:** Antarmuka kamera gelap ala Instagram dengan viewfinder *squircle* 1:1, kompresi otomatis di browser (maks. 1280px/1400px JPEG), dan unggah langsung ke Feed Galeri & Live Photo Wall.

| Elemen / Tombol | Fungsi & Perilaku |
| :--- | :--- |
| **Tombol X (Tutup)** | Kembali ke Kartu Akses (`/`). |
| **Ikon Grid (Bank Foto)** | Langsung menuju `/galeri?tab=bank`. |
| **Ikon Galeri + Badge Jumlah Foto** | Menuju Feed IG (`/galeri`). |
| **Timer 3 Detik (Ikon Jam)** | Mengaktifkan/menonaktifkan hitung mundur 3-2-1 sebelum menjepret. |
| **Tombol Shutter Bulat Besar** | Menangkap foto 1:1 dari kamera (otomatis mirror bila kamera depan). |
| **Putar Kamera (Ikon Panah Putar)** | Berganti antara kamera belakang (`environment`) dan kamera depan (`user`). |
| **Ambil dari Galeri HP** *(atau tombol fallback saat kamera diblokir)* | Memilih file JPG/PNG/WebP dari penyimpanan HP lalu mengompresnya otomatis. |
| **Pill Tag Momen (`#Instan Momen`, `#Pembukaan`, `#Evaluasi & Launching`, `#Wisuda LDP`, `#Awarding & Malam`, `#Free-Q-Me Time`)** | Memilih kategori hashtag sebelum posting. |
| **Input Caption** *(tampil setelah foto diambil)* | Menambahkan keterangan foto (maks. 80 karakter). |
| **Ulangi** | Membuang hasil tangkapan untuk memotret ulang. *(Catatan: lihat Bug #3 di Bagian 1).* |
| **Posting ke Feed** | Mengunggah foto via `POST /api/public/photos/instan`, menyiarkan SSE `photo_added`, dan berpindah ke `/galeri`. |

---

### F. Halaman Galeri, Bank Foto & Photobooth (`/galeri` — `GalleryView.vue`)
**Fungsi:** Tiga mode visual dalam satu halaman: Feed bergaya Instagram, Bank Foto terpusat (FG Andra + Instan), dan Photobooth Strip Builder berbasis HTML5 Canvas.

| Bagian / Tab | Elemen / Tombol | Fungsi & Perilaku |
| :--- | :--- | :--- |
| **Header** | **Posting** | Membuka Kamera Instan (`/instan`). |
| **Header** | **Drive** | Membuka folder Google Drive dokumentasi resolusi asli di tab baru. |
| **Mode Tabs** | **Feed IG** / **Bank Foto** / **Photobooth** | Beralih antar 3 tab utama galeri. |
| **Tab Feed IG** | **Ring Story Kategori** (`Semua`, `Sorotan`, `Instan Momen`, `Pembukaan`, `Evaluasi & Launching`, `Wisuda LDP`, `Awarding & Malam`, `Free-Q-Me Time`, `Dokumentasi Panitia`) | Menyaring postingan feed berdasarkan momen atau sorotan panitia. |
| **Tab Feed IG** | **Ketuk 1x Foto / Ketuk 2x Foto** | Ketuk 1x membuka Lightbox detail; Ketuk 2x memicu animasi Heart Burst + mengirim reaksi `HEART`. |
| **Tab Feed IG** | **Tombol Reaksi (`Heart`, `Fire`, `Clap/ThumbsUp`, `Sparkle`)** | Mengirim atau mengganti apresiasi foto (1 reaksi aktif per peserta per foto). |
| **Tab Feed IG** | **Wall** *(tampil bila diizinkan panitia)* | Mengirim foto tersebut tampil sebagai popup **LIVE SPOTLIGHT** selama 7,5 detik di layar proyektor `/wall` & `/stage`. |
| **Tab Feed IG** | **Ikon Unduh** | Mengunduh foto resolusi asli ke perangkat. |
| **Tab Feed IG** | **Strip** | Menambahkan/menghapus foto dari pilihan Photobooth dan langsung pindah ke tab Photobooth. |
| **Tab Bank Foto** | **Buka Folder Google Drive Resolusi Asli** | Membuka link Google Drive utama. |
| **Tab Bank Foto** | **Pencarian** | Mencari berdasarkan nama pengunggah, divisi, caption, kategori, atau tanggal. |
| **Tab Bank Foto** | **Filter Sumber (`Semua`, `FG Resmi`, `Instan`)** | Menyaring foto resmi fotografer vs jepretan instan peserta. |
| **Tab Bank Foto** | **Toggle Urutan (`Terbaru` / `Terfavorit`)** | Mengurutkan dari terbaru atau jumlah reaksi tertinggi. |
| **Tab Bank Foto** | **Kartu Foto Grid** | Membuka modal Lightbox detail foto. |
| **Lightbox Modal** | **X (Tutup)**, **4 Tombol Reaksi**, **Tayangkan Spotlight ke Photo Wall**, **Unduh Foto**, **Pilih ke Photobooth** | Aksi lengkap pada tampilan foto ukuran besar. |
| **Tab Photobooth** | **+ Dari HP** | Memilih foto lokal dari perangkat HP untuk dimasukkan ke slot strip. |
| **Tab Photobooth** | **Thumbnail Grid Galeri** | Memilih/membatalkan pilihan 3 atau 4 foto dari galeri acara. |
| **Tab Photobooth** | **Tata Letak (`Strip 3 Foto`, `Strip 4 Foto`, `Grid 2×2`)** | Mengatur formasi cetakan canvas (`720×1980`, `720×2460`, atau `1200×1420`). |
| **Tab Photobooth** | **4 Tema Frame (`Royal Purple`, `Starlight Navy`, `Lavender Grid`, `Exciting Night`)** | Mengganti desain bingkai `ELOK 2027 XPANSION` secara real-time di canvas. |
| **Tab Photobooth** | **Input Teks Keterangan Kartu** | Mengubah tulisan label kustom di bagian bawah strip (maks. 36 karakter). |
| **Tab Photobooth** | **Unduh PNG HD** | Mengekspor hasil canvas menjadi file `.png` siap simpan/cetak. |
| **Tab Photobooth** | **Bagikan** | Membagikan PNG via Web Share API HP (otomatis fallback ke unduh jika browser tidak mendukung). |

---

### G. Halaman Live Quiz, Catatan & Resolusi 2027 (`/quiz` — `QuizNotesView.vue`)
**Fungsi:** Klien interaktif peserta untuk menjawab Live Quiz Recall secara real-time, memantau klasemen Top 10, menulis Kartu Resolusi 2027 (tampil di Photo Wall), dan menyimpan catatan poin per sesi.

| Tab | Elemen / Tombol | Fungsi & Perilaku |
| :--- | :--- | :--- |
| **Sub-Tab** | **Quiz Recall** / **Catatan & Resolusi** | Berpindah antara arena Live Quiz dan form catatan/resolusi pribadi. |
| **Tab Quiz Recall** | **Tombol Pilihan Jawaban `A`, `B`, `C`, `D`** | Mengirim jawaban final (`POST /api/public/quiz/answer`) saat soal berstatus `QUESTION_OPEN`. Otomatis terkunci setelah dijawab; menampilkan jawaban benar warna hijau saat `ANSWER_REVEALED`. |
| **Tab Catatan & Resolusi** | **Textarea Resolusi + Tombol `Kirim ke Dinding Resolusi`** | Menyimpan/memperbarui 1 Kartu Resolusi 2027 (maks. 240 karakter) yang otomatis tampil bergilir di footer layar proyektor `/wall` & `/stage`. |
| **Tab Catatan & Resolusi** | **Dropdown Sesi + Textarea Catatan + Tombol `Simpan Catatan Pribadi`** | Menyimpan catatan poin pribadi (maks. 600 karakter) per sesi (`Evaluasi 2026`, `Grand Launching 2027`, `Action Plan M&S/FHC/Operational`). |

---

## 2.3 Zona Layar Proyektor Panggung (Fullscreen Display)

Semua layar panggung memakai komponen latar `StageBackdrop.vue` (tema dinamis + animasi bintang/frame emas PPT), tersinkronisasi real-time via SSE + fallback polling setiap 15 detik, dan memiliki **1 tombol tersembunyi di pojok kanan atas** (muncul saat kursor diarahkan / *hover-only*) untuk mengaktifkan/keluar dari mode **Layar Penuh (`Fullscreen`)**.

| Route | Nama Layar | Fungsi & Mode Tampilan |
| :--- | :--- | :--- |
| **`/stage`** | **Stage Master Display** (`StageMasterView.vue`) | Layar proyektor utama 10 mode yang dikendalikan penuh dari `/operator`: `WELCOME` (Cover + Kehadiran Live), `RUNDOWN_DAY1`, `RUNDOWN_DAY2`, `LIVE_AGENDA` (Sesi Sekarang + Timer + Sesi Berikutnya), `LAUNCHING` (Hitung Mundur N..1 + Reveal Logo/Judul), `TIMER_FOCUS`, `PHOTO_WALL` (Kolase + Spotlight + Resolusi), `QUIZ_LIVE` (Soal + Grafik Voting + Podium Top 3), `CUSTOM_SLIDE` (Banner Pengumuman/Wisuda/Awarding), dan `PPT_SLIDE` (mendukung mode **Full-Bleed Borderless Cinema** untuk slide hasil render HD/gambar penuh, Hero Cover, Split Image, dan Content Bullets). |
| **`/wall`** | **Live Photo Wall** (`StageWallView.vue`) | Layar khusus galeri foto hidup dengan 4 gaya animasi (`MORPH_ZOOM`, `PARALLAX_GLIDE`, `POLAROID_DROP`, `CASCADE_RISE`), rotasi halaman otomatis, popup **Live Spotlight** 7,5 detik (dilengkapi tombol **Kembali ke Kolase Wall**), dan rotasi kartu Resolusi 2027 di footer. |
| **`/stage-timer`** | **Stage Timekeeper** (`StageTimerView.vue`) | Layar hitung mundur raksasa (`MM:SS`) dengan progress bar otomatis berubah warna (Putih → Emas ≤ 5 menit → Merah berdenyut `00:00`) dan banner merah **Flash Cue** dari Timekeeper. |
| **`/stage-quiz`** | **Stage Quiz Board** (`StageQuizView.vue`) | Layar proyektor khusus Live Quiz Recall (Idle, Soal Aktif, Grafik Persentase & Kunci Jawaban, serta Podium Top 3 + Klasemen Rank 4–10). |

---

## 2.4 Zona Panitia (Protected JWT — 5 Halaman)

### A. Gerbang Masuk Panitia (`/admin/login` — `AdminLoginView.vue`)
**Fungsi:** Autentikasi tunggal dengan 1 Kode Panitia bersama (`COMMITTEE_PASSCODE`, default `ELOK2027`, berlaku 48 jam via Cookie `HttpOnly` + `localStorage` Bearer JWT, rate-limit 5 percobaan/menit).

| Elemen / Tombol | Fungsi & Perilaku |
| :--- | :--- |
| **Kembali** | Kembali ke halaman utama (`/`). |
| **Pilih Ruang Kerja (`Acara`, `Operator`, `Dokumentasi`, `Semua`)** | Menentukan tujuan redirect setelah login (`/acara`, `/operator`, `/dokumentasi`, atau `/admin`). |
| **Input Kode Panitia + `Buka Workspace Panitia`** | Memverifikasi kode ke `POST /api/admin/login` dan membuka workspace terpilih. |

---

### B. Acara & LO Studio (`/acara` — `AcaraStudioView.vue`)
**Fungsi:** Pusat komando khusus Koordinator Acara & LO (Ariyanto, Adinda, Zidhan) dengan pantauan Kuorum 50%, Presensi Pagi/Malam/ATK, Checklist Pelaksanaan Rundown + deteksi keterlambatan otomatis, Denah Meja per Divisi, Tracker 17 Kamar, dan Checklist Persiapan ASTON.

#### Header & Navigasi Acara Studio
| Tombol | Fungsi |
| :--- | :--- |
| **Sync** | Memuat ulang seluruh data (Dashboard, Peserta, Kamar, Rundown, Checklist, Event Info). |
| **Operator Studio** / **Dokumentasi** / **Semua Panel** | Berpindah cepat ke `/operator`, `/dokumentasi`, atau `/admin`. |
| **Keluar** | Logout panitia (`POST /api/admin/logout`) dan kembali ke `/`. |
| **4 Kartu KPI Bento** (`Presensi Pagi & Kuorum`, `Presensi Malam & ATK`, `Kunci 17 Kamar`, `Checklist Rundown & ASTON`) | Menampilkan ringkasan real-time sekaligus berfungsi sebagai pintasan klik ke tab terkait. |
| **5 Tab Workspace** (`Presensi, ATK & QR`, `Checklist Rundown`, `Denah Meja & Divisi`, `17 Kamar & Keluarga`, `Checklist ASTON & Perlengkapan`) | Berpindah antar modul kendali acara. |

#### Tab 1: Presensi, ATK & QR
| Elemen / Tombol | Fungsi |
| :--- | :--- |
| **Sakelar `Akses Scan QR`** | Membuka/menutup presensi QR publik (`checkin_enabled`). |
| **Sakelar `Kamar (17.00)`** | Membuka/mengunci pengumuman pasangan & nomor kamar di HP peserta (`room_reveal_enabled`). |
| **Sakelar `Nama Venue di Kartu Peserta`** | Membuka nama asli `ASTON Hotel Jambi` atau menyamarkannya sebagai `Hotel Bintang 4 Jambi` (`reveal_venue_name`). |
| **Sesi Aktif Scan QR (`Pagi` / `Malam`)** | Menentukan apakah scan QR umum mencatat kehadiran Sesi Pagi atau Sesi Malam. |
| **5 Preset Broadcast Cepat** (`Registrasi & ATK`, `Coffee Break`, `Launching 13.00`, `Ambil Kunci 17.00`, `Acara Malam 20.00`) | Langsung mengisi & menyiarkan pengumuman live banner ke HP seluruh peserta. |
| **Textarea Pengumuman + `Siarkan Banner Live`** | Menyiarkan pengumuman teks bebas secara real-time via SSE. |
| **Unduh Poster QR PNG** | Mengunduh gambar QR Code `/checkin` (560×560 px) untuk dicetak di meja registrasi. |
| **Template Peserta.xlsx** | Mengunduh template Excel peserta & kamar dari server. |
| **Dropdown Mode Import (`Update / Gabung Data` / `Ganti Semua Peserta`) + `Upload Excel / CSV Peserta`** | Mengimpor daftar peserta, divisi, meja, dan kamar dari `.xlsx`/`.csv`. |
| **Tambah Manual** | Membuka modal tambah peserta/pendamping baru. |
| **Export Rekap CSV** | Mengunduh file `rekap_kehadiran_elok2027.csv` (Pagi, Malam, ATK). |
| **Pencarian & Filter Kehadiran** (`Semua`, `Belum Absen Pagi`, `Belum Absen Malam`, `Belum Terima ATK`, `Khusus Pendamping`) | Menyaring tabel peserta. |
| **Tombol Tabel `Pagi`, `Malam`, `Terima ATK`** | Checklist manual 1-klik untuk menandai/membatalkan kehadiran & penerimaan ATK. |
| **Ikon Pensil (Edit) / Ikon Sampah (Hapus)** | Membuka modal edit peserta atau menghapus peserta (dengan konfirmasi). |

#### Tab 2: Checklist Rundown
| Elemen / Tombol | Fungsi |
| :--- | :--- |
| **Template.xlsx**, **Mode Import (`Ganti Rundown`/`Tambah Baris`)**, **Import Excel** | Mengunduh template atau mengimpor rundown acara dari `.xlsx`/`.csv`. |
| **Tambah Sesi** | Membuka modal tambah baris rundown baru. |
| **Pencarian & 7 Pill Filter** (`Semua`, `Hari 1`, `Hari 2`, `Khusus Panitia`, `Belum`, `Berjalan`, `Selesai`) | Menyaring daftar sesi rundown. |
| **Status Baris (`Belum`, `Berjalan`, `Selesai`, Ikon Skip `Lewati`)** | Mengubah `exec_status`, otomatis merekam jam aktual mulai/selesai WIB, dan menghitung selisih keterlambatan (*Tepat Waktu* / *Molor +X mnt* / *Lebih cepat*). |
| **Timer** | Mengaktifkan sesi di rundown, mengirim judul & durasi ke Timer Operator, dan menandai sesi `RUNNING`. |
| **Catatan** | Membuka input inline untuk menulis/menyimpan catatan kendala lapangan pada sesi tersebut. |
| **Ikon Pensil (Edit) / Ikon Sampah (Hapus)** | Membuka modal edit lengkap (rencana & jam aktual, visibilitas publik) atau menghapus sesi. |

#### Tab 3: Denah Meja & Divisi
| Elemen / Tombol | Fungsi |
| :--- | :--- |
| **Filter Divisi** | Menyaring kartu meja berdasarkan divisi tertentu atau semua divisi. |
| **Klik Nama Peserta di Kartu Meja** | Membuka modal edit peserta (untuk memindahkan meja/kamar cepat). |
| **Tombol `Hadir`/`Belum` & `ATK` per Peserta** | Toggle cepat presensi pagi & penerimaan ATK langsung dari denah meja. |
| **Form Info Lokasi ASTON (6 input) + `Simpan Info Lokasi ASTON`** | Memperbarui Ruang Meeting, Lantai, Lokasi Makan/Buffet, Salat, Penitipan Barang, & Info Check-Out secara real-time ke HP peserta. |

#### Tab 4: 17 Kamar & Keluarga
| Elemen / Tombol | Fungsi |
| :--- | :--- |
| **Filter Status (`Semua 17 Kamar`, `Belum Diambil`, `Sudah Diserahkan`, `Sudah Check-Out`)** | Menyaring kartu kamar. |
| **Sakelar `Buka Pembagian Kamar ke Peserta (17.00)`** | Membuka/mengunci info kamar di Kartu Akses peserta. |
| **Input `No. Kamar Fisik` + Dropdown `Pengambil Kunci`** | Memetakan nomor kamar fisik ASTON dan memilih perwakilan penghuni pengambil kunci. |
| **Serahkan Kunci** / **Check-Out** | Menyimpan status `HANDED_OVER` (catat jam ambil kunci) atau `RETURNED` (catat pengembalian kunci Minggu). |

#### Tab 5: Checklist ASTON & Perlengkapan
| Elemen / Tombol | Fungsi |
| :--- | :--- |
| **Template.xlsx**, **Mode Import (`Tambah Item`/`Ganti Semua`)**, **Import Excel** | Mengimpor daftar persiapan panitia dari `.xlsx`/`.csv`. |
| **Tambah Item** | Membuka modal tambah item persiapan baru. |
| **Filter Kategori** (`Semua Kategori`, `Koordinasi ASTON`, `Keluarga & Kamar`, `Perlengkapan Acara`, `Wisuda & Awarding`, `Teknis & Gladi`, `Dokumentasi & Foto`) | Menyaring daftar tugas persiapan. |
| **Klik Baris Checklist** | Menandai item selesai / dibuka ulang. |
| **Ikon Pensil (Edit) / Ikon Sampah (Hapus)** | Mengedit atau menghapus item checklist. |

---

### C. Operator Stage Studio (`/operator` — `OperatorConsoleView.vue`)
**Fungsi:** Konsol sutradara panggung untuk Operator Proyektor (**Zidhan**) & Timekeeper (**Adinda**) dengan pratinjau WYSIWYG 16:9, pengimpor PPTX (otomatis render Full HD 1920×1080 via PowerPoint COM di Windows + ekstraktor teks/catatan pembicara/tema latar), timer kustom bebas, Grand Launching kustom, Banner Cepat, Rundown Excel, dan Quiz Studio.

#### Pintasan Keyboard Global (saat fokus tidak di kotak ketik)
- **`Panah Kiri (←)` / `PageUp`:** Pindah ke Slide PPT Sebelumnya.
- **`Panah Kanan (→)` / `PageDown`:** Pindah ke Slide PPT Berikutnya.
- **`Spasi (Space)`:** Play / Pause Timer Panggung.

#### Header & Kolom Kiri (Control Tower)
| Bagian | Elemen / Tombol | Fungsi |
| :--- | :--- | :--- |
| **Header** | **Acara Studio**, **Dokumentasi**, **Panel Panitia**, **Keluar** | Navigasi antar workspace panitia & logout. |
| **Header** | **Buka Layar Proyektor (`/stage`)**, **Photo Wall (`/wall`)**, **Layar Timer (`/stage-timer`)**, **Layar Quiz (`/stage-quiz`)** | Membuka masing-masing layar panggung di tab baru untuk dikirim ke proyektor/OBS. |
| **Pratinjau Layar** | **Slide Sebelumnya** / **Slide Berikutnya** | Memajukan/memundurkan slide PPT aktif di `/stage`. |
| **Quick 5-Mode Switcher** | **Slide PPT**, **Sesi & Timer (`LIVE_AGENDA`)**, **Timer Fokus**, **Wall**, **Quiz** | Mengalihkan layar `/stage` secara instan antar 5 mode operasional utama. |
| **Timer & Rundown** | **Tayangkan Sesi** | Memindahkan `/stage` ke mode `LIVE_AGENDA`. |
| **Timer & Rundown** | **Checkbox `Otomatis tampilkan layar Sesi & Timer saat ganti sesi rundown`** | Mengaktifkan sinkronisasi otomatis mode layar saat menekan Sesi Sebelumnya/Berikutnya. |
| **Timer & Rundown** | **Sesi Sebelumnya** / **Lanjut Sesi Berikutnya** | Memindahkan sesi aktif rundown & otomatis memuat durasi sesi tersebut ke timer. |
| **Timer Kustom** | **Preset Cepat (`3m`, `5m`, `10m`, `15m`, `30m`)** | Mengatur durasi timer cepat sekali klik. |
| **Timer Kustom** | **Input Menit, Detik, Label Sesi + `Terapkan Durasi Custom`** | Menyetel durasi timer bebas (maks. 24 jam) beserta judul kustom. |
| **Playback Timer** | **Play**, **Pause**, **Reset**, **`-1m`**, **`+1m`** | Kontrol langsung jalannya hitung mundur di `/stage` & `/stage-timer`. |
| **Visibilitas Timer** | **Toggle `Header Timer Tampil/Tersembunyi di /stage`** | Menyembunyikan atau menampilkan kapsul timer di pojok kanan atas `/stage`. |
| **Flash Cue** | **Input Pesan Cue + `Kirim` + `Hapus`** | Mengirim atau menghapus peringatan merah kilat untuk pemateri. |

#### Kolom Kanan (4 Tab Studio)
| Tab | Elemen / Tombol | Fungsi |
| :--- | :--- | :--- |
| **1. Slide & Materi** | **Checkbox `Otomatis terapkan background tema dari file PPT`** | Menjadikan latar PPT otomatis sebagai tema background `/stage`. |
| **1. Slide & Materi** | **Dropzone / Pilih File (`.pptx`, `.png`, `.jpg`, `.webp`)** | Menampung antrean beberapa file PPTX maupun rangkaian gambar slide Full HD. |
| **1. Slide & Materi** | **Edit Nama Deck**, **Hapus dari Antrean (`X`/`Batal`)**, **`Import & Aktifkan Sekarang`** | Memproses impor PPTX (render Full HD / parser teks) atau Deck Gambar, lalu langsung menayangkan Slide #1. |
| **1. Slide & Materi** | **Tombol Pilih Deck**, **Ikon Palet (Terapkan Tema Deck)**, **Ikon Sampah (Hapus Deck)** | Memilih deck aktif, mengambil background tema dari deck, atau menghapus deck. |
| **1. Slide & Materi** | **Prev / Next Slide**, **Klik Kartu Slide**, **Ikon Pensil (Edit Isi Slide)** | Menayangkan nomor slide tertentu langsung ke `/stage`, atau membuka modal edit judul/subjudul/poin/catatan pembicara/layout (`CONTENT`, `HERO`, `SPLIT_IMAGE`, `FULL_IMAGE`). |
| **2. Tema & Launching** | **Upload Background** | Mengunggah gambar latar kustom (PNG/JPG/WebP/GIF maks. 15 MB) ke semua layar panggung. |
| **2. Tema & Launching** | **4 Preset Tema (`Royal Purple XPANSION`, `Imperial Gold Launching`, `Deep Gala Night`, `Emerald Expansion`)** | Mengubah nuansa warna latar seluruh proyektor real-time. |
| **2. Tema & Launching** | **Pakai Gambar Ini** + **Slider Gelap `0–85%`** | Mengaktifkan ulang background gambar tersimpan & mengatur tingkat overlay gelap agar teks tetap terbaca. |
| **2. Tema & Launching** | **Tombol `Pakai Tema "[Nama Deck]"`** | Memakai background yang diekstrak dari deck PPT tersimpan. |
| **2. Tema & Launching** | **Form Grand Launching Custom** (`Kicker`, `Pengantar`, `Judul Reveal`, `Subtitle`, `Hitungan 3/5/10 Detik`, **`Upload Logo Reveal`**, **`Reset Logo`**, **`Simpan Pengaturan`**) | Menyesuaikan animasi seremonial Grand Launching agar dapat dipakai ulang untuk acara apa pun. |
| **2. Tema & Launching** | **Tombol Hitung Mundur (`N .. 1`) & `REVEAL!`** | Memicu layar `/stage` masuk ke mode `LAUNCHING` angka hitung mundur hingga momen Reveal logo/judul. |
| **2. Tema & Launching** | **4 Preset Banner (`Break`, `Wisuda`, `Awarding`, `Kamar`)**, **Form Badge/Judul/Subtitle + `Tayangkan Banner ke Proyektor`** | Menayangkan slide pengumuman kustom (`CUSTOM_SLIDE`) ke `/stage`. |
| **3. Rundown (Excel)** | **Template Excel**, **Radio `Ganti Semua Sesi`/`Tambah ke Daftar`**, **Pilih File Excel (`.xlsx`/`.csv`)** | Mengimpor tabel rundown langsung dari Excel/CSV. |
| **3. Rundown (Excel)** | **Form Tambah Sesi Cepat Manual + `Tambah`** | Menambah 1 baris sesi ke rundown. |
| **3. Rundown (Excel)** | **`Set Aktif` / `Sedang Aktif`** & **Ikon Sampah (Hapus)** per baris | Mengaktifkan sesi untuk timer atau menghapus baris rundown. |
| **4. Quiz Studio** | **`Tampil ke /stage`**, **`Klasemen Top 3`**, **`Idle`**, **`Reset Skor`** | Kontrol mode layar quiz, menampilkan podium klasemen, kembali ke standby, atau menghapus semua jawaban/skor peserta. |
| **4. Quiz Studio** | **Radio `Ganti Bank Soal`/`Tambah`**, **`Template`**, **`Upload File Soal`** | Mengimpor bank soal quiz dari `.xlsx`/`.csv`. |
| **4. Quiz Studio** | **Form Buat/Edit Soal (`Pertanyaan`, `A–D`, `Kunci`, `Detik`, `Poin`) + `Tambah ke Bank Soal` / `Simpan Perubahan Soal` / `Batal Edit`** | Menambah atau mengubah soal langsung dari Studio. |
| **4. Quiz Studio** | **Ikon Pensil (Edit)**, **Ikon Sampah (Hapus)**, **`Tayangkan & Buka Soal`**, **`Buka Kunci Jawaban`** per kartu soal | Mengelola soal dan memandu jalannya ronde quiz secara live (otomatis memindahkan `/stage` ke `QUIZ_LIVE`). |

---

### D. Dokumentasi Studio (`/dokumentasi` — `DokumentasiStudioView.vue`)
**Fungsi:** Workspace khusus Tim Dokumentasi (**FG Andra** & **Adinda**) untuk multi-upload foto resmi, pengaturan animasi & sumber Live Photo Wall, moderasi foto & Resolusi 2027, pemicu Spotlight, peringkat foto terfavorit, arsip ZIP, tautan Google Drive, dan checklist target momen.

| Bagian / Tab | Elemen / Tombol | Fungsi |
| :--- | :--- | :--- |
| **Header** | **Sync**, **Acara Studio**, **Operator Studio**, **Semua Panel**, **Keluar** | Sinkronisasi data, pindah workspace, & logout. |
| **Quick Bar** | **Buka Live Photo Wall (`/wall`)** | Membuka proyektor Photo Wall di tab baru. |
| **Quick Bar** | **Tayangkan Wall ke `/stage`** | Mengalihkan proyektor utama `/stage` ke mode `PHOTO_WALL`. |
| **Quick Bar** | **Toggle `Instan Peserta: DIIZINKAN / DITUTUP`** | Membuka atau mengunci fitur unggah kamera Instan di HP peserta. |
| **Quick Bar** | **Unduh Semua Foto (`.zip`)** | Mengekspor seluruh foto (terkelompok rapi per folder kategori) dalam 1 berkas ZIP. |
| **4 KPI Cards** | **Total Koleksi Foto**, **Sorotan & Moderasi**, **Apresiasi Peserta**, **Momen Wajib & Resolusi** | Statistik live sekaligus pintasan menuju tab & filter terkait. |
| **4 Tab Workspace** | **Batch Upload & Moderasi Galeri**, **Rekap Foto Terfavorit**, **Moderasi Resolusi 2027**, **Target Momen & Live Report** | Berpindah antar modul kerja dokumentasi. |
| **Tab 1 (Kiri)** | **Pilih Banyak Foto (`10–50 foto`, maks. 12 MB/foto)**, **Batal**, **Kategori Sesi**, **Fotografer**, **Caption Batch**, **Checkbox Sorot Utama**, **`Unggah X Foto ke Galeri`** | Batch upload foto resmi langsung ke Galeri, Photobooth & Photo Wall. |
| **Tab 1 (Kiri)** | **Pengaturan Live Photo Wall** (`Sumber Foto`, `4 Animasi Kartu`, `Rotasi 4–12 Detik`, `4/6/8 Foto per Layar`, `Checkbox Izinkan Spotlight Peserta`) + **`Terapkan Pengaturan Photo Wall Live`** | Mengonfigurasi perilaku layar `/wall` & `/stage` secara real-time. |
| **Tab 1 (Kiri)** | **Input Tautan Google Drive + `Simpan Tautan Google Drive`** | Mengatur tautan tombol **Drive** di Galeri HP peserta. |
| **Tab 1 (Kanan)** | **`Unduh ZIP Foto Tayang`**, **Pencarian**, **Filter Sumber**, **Filter Kategori** | Mengunduh ZIP khusus foto berstatus tayang (sesuai filter kategori) & menyaring galeri. |
| **Tab 1 (Kartu Foto)** | **`Sorot` (Bintang)**, **`Spot` (Spotlight ke `/wall`)**, **`Tayang`/`Hidden` (Moderasi)**, **Ikon Pensil (Edit Metadata)**, **Ikon Sampah (Hapus Permanen)** | Kurasi penuh setiap foto (FG Resmi maupun Instan peserta). |
| **Tab 2 (Terfavorit)** | **Kartu Top 12 Foto + tombol `+ Sorot` / `Disorot`** | Melihat peringkat foto dengan jumlah reaksi terbanyak beserta rincian 4 reaksi (`Fire`, `Heart`, `Clap`, `Sparkle`). |
| **Tab 3 (Resolusi)** | **Pencarian**, **`Tampil di Wall`/`Disembunyikan`**, **Ikon Sampah (Hapus)** | Memoderasi kalimat Resolusi 2027 dari peserta yang tampil di layar proyektor. |
| **Tab 4 (Checklist)** | **`Tambah Target Momen`** (modal), **Klik Baris Target Momen** | Menambah dan mencentang penyelesaian 6+ target momen wajib foto & live report. |

---

### E. Dashboard Kontrol Panitia Terpadu (`/admin` — `AdminDashboardView.vue`)
**Fungsi:** Panel ringkas semua-dalam-satu dengan **Role Workspace Switcher** (`Kendali Acara & LO`, `Operator Panggung`, `Tim Dokumentasi`) serta tombol pintasan ke studio penuh (`/acara`, `/operator`, `/dokumentasi`) dan seluruh layar proyektor.

| Role Switcher | Sub-Tab | Tombol & Fungsi Utama |
| :--- | :--- | :--- |
| **Header** | — | **Keluar**, **Konsol Operator (`/operator`)**, **Buka Proyektor Utama (`/stage`)**, **Photo Wall (`/wall`)**, **Layar Timer (`/stage-timer`)**, **Layar Quiz (`/stage-quiz`)**, indikator live SSE/Mode/Timer. |
| **Kendali Acara & LO** | **Sakelar Hari-H & 1-QR** | Toggle `Akses Presensi QR`, `Pasangan Kamar (17.00)`, `Nama Hotel (ASTON)`, pilih Sesi QR `Pagi`/`Malam`, edit Live Banner & 6 Info Lokasi Hotel + `Simpan & Siarkan Live`, serta **`Unduh Gambar QR`**. |
| **Kendali Acara & LO** | **Presensi & Data Peserta** | Cari/filter peserta, **`Tambah Peserta`** (modal), **`Export CSV`**, tombol toggle `Pagi`/`Malam`, ikon Edit & Hapus peserta. |
| **Kendali Acara & LO** | **Pembagian 17 Kamar** | Input `No. Kamar Fisik ASTON`, pilih `Pengambil Kunci`, tombol **`Serahkan Kunci (17.00)`** & **`Kembali (Check-Out)`**. |
| **Kendali Acara & LO** | **Timekeeper & Rundown** | Tombol **`Tayangkan di /stage`**, kontrol **`Start`**, **`Pause`**, **`Reset`**, **`-1 Menit`**, **`+1 Menit`**, **`+5 Menit`**, preset Flash Cue (**`Sisa 5 Menit`**, **`Waktu Habis`**, **`Bersihkan`**, input cue kustom + **`Kirim`**), serta daftar rundown dengan tombol **Edit Jam/Durasi** & **`Muat & Tayangkan`**. |
| **Operator Panggung** | **Kendali Layar Proyektor** | Pintasan **`Buka Konsol Operator`**, 4 tombol mode (`Slide PPT`, `Timer Penuh`, `Photo Wall`, `Live Quiz`), tombol **`Start/Pause Timer`**, dan pintasan buka `/stage` & `/stage-timer`. |
| **Operator Panggung** | **Live Quiz Recall** | Tombol **`Tayangkan ke /stage`**, **`Tampil Klasemen`**, **`Reset Skor`**, per soal **`Buka Soal`** / **`Buka Jawaban`** / **Hapus**, serta form **`Tambah Soal Quiz Recall` + `Simpan Soal`**. |
| **Operator Panggung** | **Bank Materi, PPT & Video** | Form unggah file (maks. 150 MB) atau tempel tautan eksternal + pilihan kategori & checkbox `Tampil ke Peserta` + **`Simpan Materi / Bahan`**, serta daftar materi dengan tombol **Hapus**. *(Catatan: fitur gudang materi peserta saat ini hanya ada di tab ini!).* |
| **Tim Dokumentasi** | **Dokumentasi** | Pintasan **`Buka Dokumentasi Studio`**, **`Buka Live Photo Wall`**, **`Tayangkan Wall di /stage`**, toggle **`Unggah Foto Instan Peserta`**, form unggah 1 foto resmi, form tautan Google Drive, dan grid moderasi foto. |

---

## 2.5 Ringkasan Kontrak API & Event Real-Time (SSE)

### Endpoint Publik (`/api/public/*` & `/api/health`)
- `GET /api/health` — Cek kesehatan server, waktu WIB, jumlah data & klien SSE aktif.
- `GET /api/public/stream` — Koneksi **Server-Sent Events (SSE)** (event: `connected`, `settings_updated`, `timer_updated`, `stage_updated`, `photo_added`, `photo_moderated`, `wall_updated`, `wall_spotlight`, `quiz_updated`, `attendance_updated`, `ppt_updated`, `acara_checklist_updated`).
- `GET /api/public/event-info` — Pengaturan acara publik, info lokasi, kontak LO, rundown publik, status timer & stage.
- `GET /api/public/materials` — Daftar file/tautan materi berstatus `is_public = 1`.
- `GET /api/public/participants/lookup?q=` — Pencarian daftar Tim Elok untuk halaman `/checkin`.
- `POST /api/public/checkin/self` — Presensi Sesi Pagi/Malam & penerbitan sesi Kartu Akses.
- `GET /api/public/pass/:qr_token` — Detail Kartu Akses Personal (dengan *Server-Side Room Reveal Lock*).
- `GET /api/public/photos`, `POST /api/public/photos/instan` *(rate-limited 12/5 mnt)*, `POST /api/public/photos/:id/react` — Galeri, unggah foto instan, & 4 reaksi vektor.
- `GET /api/public/wall`, `POST /api/public/wall/spotlight` — Data Live Photo Wall & kirim popup Spotlight dari peserta.
- `GET /api/public/timer`, `GET /api/public/stage` — Status real-time timer, proyektor, statistik kehadiran, & slide PPT aktif.
- `GET /api/public/quiz/state`, `POST /api/public/quiz/answer` — Status Live Quiz & pengiriman jawaban (skor dihitung di server).
- `GET /api/public/notes/:qr_token`, `POST /api/public/notes/:qr_token` — Catatan sesi pribadi & Kartu Resolusi 2027.

### Endpoint Panitia (`/api/admin/*` — Dilindungi JWT)
- **Auth:** `POST /api/admin/login` *(rate-limited 5/mnt)*, `POST /api/admin/logout`.
- **Dashboard & Pengaturan:** `GET /dashboard`, `PUT /settings`.
- **Peserta & Presensi:** `GET/POST /participants`, `PUT/DELETE /participants/:id`, `POST /participants/import`, `POST /participants/import-file`, `POST /attendance/toggle`, `GET /attendance/export`.
- **17 Kamar:** `GET /rooms`, `PUT /rooms/:room_number/handover`.
- **Rundown & Checklist Acara:** `GET/POST /rundown`, `POST /rundown/import`, `PUT/DELETE /rundown/:id`, `POST /rundown/:id/activate`, `POST /rundown/:id/status`, `GET/POST /acara/checklists`, `POST /acara/checklists/import`, `POST /acara/checklists/:id/toggle`, `DELETE /acara/checklists/:id`.
- **Stage, Timekeeper & PPT:** `POST /timekeeper/control`, `POST /stage/control`, `POST /stage/background`, `POST /stage/launching-logo`, `GET /ppt/decks`, `POST /ppt/import`, `POST /ppt/import-images`, `GET/DELETE /ppt/decks/:id`, `POST /ppt/decks/:id/apply-theme`, `PUT /ppt/slides/:id`.
- **Quiz & Template Excel:** `GET/POST /quiz/questions`, `POST /quiz/import`, `DELETE /quiz/questions/:id`, `POST /quiz/control`, `GET /templates/:kind` (`rundown`, `quiz`, `participants`, `checklist`).
- **Dokumentasi, Resolusi & Materi:** `GET/POST /photos`, `POST /photos/batch`, `GET /photos/export.zip`, `PUT/DELETE /photos/:id`, `PUT /photos/:id/visibility`, `POST /photos/:id/spotlight`, `GET /resolutions`, `POST /resolutions/:id/toggle`, `DELETE /resolutions/:id`, `GET/POST /materials`, `DELETE /materials/:id`.

---

## 2.6 Rekomendasi Urutan Perbaikan Prioritas Sebelum Hari-H

1. **Prioritas 1 (Wajib Segera):** Perbaiki kebocoran `system_jwt_secret` di `GetAdminDashboard`, amankan file materi `is_public=false` + blokir `.svg`, perbaiki kamera hitam saat klik **Ulangi** di `InstanCameraView`, perbaiki double-toggle Starter Pack di `PassView`, dan perbaiki `is_public=false` di `AdminCreateRundownItem`.
2. **Prioritas 2 (Kelancaran Operasional Hari-H):** Hapus `html.EscapeString` ganda di `sanitizeText`, tambah kolom `division` di `AdminListRooms`, perbaiki moderasi foto tersembunyi & Export CSV di `/admin`, tambahkan tombol mode `WELCOME`/`RUNDOWN_DAY1`/`RUNDOWN_DAY2` di `/operator`, perbaiki `reveal_answer` + `IDLE` quiz + tampilkan countdown quiz di proyektor, dan buat filter hari `RundownView` dinamis.
3. **Prioritas 3 (Finalisasi Data Hari-H):** Isi nomor WA masing-masing LO, ganti nama placeholder (`Istri Sukirman`, `Pasangan Gia`), konfirmasi nama ballroom & lantai ASTON, setel `backend/.env` dengan passcode & `JWT_SECRET` produksi, dan tambahkan folder `uploads/materials` & `uploads/ppt` ke `.gitignore`.
