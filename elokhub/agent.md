# Agent & Developer Guidelines (`agent.md`)

Dokumen ini menjadi acuan wajib bagi AI Agent maupun developer yang mengerjakan proyek **Annual Meeting Elok 2027 (`ELOK 2027 XPANSION`)**.

---

## 1. Konteks Proyek & Aset Penting

Workspace ini menyimpan dua kelompok aset utama:
1. **Aset Presentasi Hari-H (Root Workspace — Jangan Diubah Tanpa Instruksi Eksplisit):**
   - `ELOK_2027_XPANSION_Annual_Meeting.pptx` — Deck utama 35 slide mengikuti alur acara Hari H dengan transisi *Morph*.
   - `ELOK_2027_XPANSION_Rundown_Timer.pptx` — Deck khusus Rundown & Session Timer 36 slide untuk operator (**Zidhan**) & timekeeper (**Adinda**).
   - `ELOK_2027_XPANSION_Wisuda_Awarding.pptx` — Deck sesi malam Wisuda LDP & Awarding.
2. **Aplikasi Web Acara `ElokHub` (`elokhub/`):**
   - Stack terkunci (**Locked Stack**): **Backend Go (`Golang` + `Fiber v2` + `SQLite Pure-Go`)** di `elokhub/backend/` dan **Frontend `Vue 3` (`Vite` + `TypeScript` + `Tailwind CSS` + `Pinia`)** di `elokhub/frontend/`.
   - Jangan mengganti stack ke Laravel, PHP, React, atau Next.js.

---

## 2. Prinsip Kerja AI Agent (Aturan Mutlak)

1. **Wajib Konfirmasi Setiap Pekerjaan (`Confirmation Gate`):**
   - **Sebelum** mengeksekusi setiap tahapan pekerjaan baru, membuat/mengubah modul fitur, memodifikasi skema database, atau mengubah file penting, Agent **WAJIB** memaparkan rencana kerja singkat dan meminta konfirmasi pengguna terlebih dahulu.
   - **Setelah** satu tahapan selesai dikerjakan, Agent wajib melaporkan ringkasan hasilnya dan menunggu persetujuan pengguna sebelum lanjut ke tahapan berikutnya. Jangan pernah langsung melompat mengerjakan tahap berikutnya tanpa izin eksplisit.
2. **Larangan Mutlak `Co-Author` & Atribusi AI (`Zero Co-Author Policy`):**
   - Pada setiap `git commit`, pesan PR, komentar kode sumber, *header* file, `package.json`, `go.mod`, maupun metadata dokumen, **DILARANG KERAS** menambahkan `Co-Authored-By:`, nama/email AI atau Agent, maupun *watermark*/atribusi AI dalam bentuk apa pun.
   - Seluruh histori *commit* dan kepemilikan kode murni 100% atas nama pengguna/pemilik proyek.
3. **Feature-First, UI-Second:**
   - Pastikan skema data, validasi bisnis (presensi Pagi vs Malam, *Room Reveal Lock* jam `17.00 WIB`, relasi *roommate*, generator *Photobooth Canvas*), dan endpoint API berjalan benar & teruji terlebih dahulu sebelum memoles kosmetik antarmuka.
4. **Fleksibilitas Keputusan Acara:**
   - Rincian acara mengacu pada **Hasil Checkpoint 1 (10 Desember 2026)** dan **Sheet Rundown / Kontrol Panitia**. Hal-hal yang masih berstatus *menunggu konfirmasi ASTON/Acara* (seperti nama ruang meeting spesifik, lantai ballroom, jam check-out Minggu, atau pendamping MC Malam) wajib dibuat **dinamis/dapat diedit lewat Dashboard Admin**, tidak boleh di-*hardcode* mati di dalam komponen frontend.
5. **Zero-CGO Compatibility di Windows:**
   - Lingkungan Windows lokal tidak mengandalkan `GCC`/`MinGW`. Selalu gunakan driver SQLite murni Go **`modernc.org/sqlite`** (bukan `github.com/mattn/go-sqlite3`) dan jalankan dengan `CGO_ENABLED=0` agar `go run` dan `go build` berjalan mulus di semua mesin.

---

## 3. Konvensi Koding Backend (`Go + Fiber`)

*(Catatan jembatan konsep bagi developer berlatar **Laravel**)*:

| Konsep di Laravel | Padanan di Go (`elokhub/backend/`) | Aturan Penulisan |
| :--- | :--- | :--- |
| `routes/api.php` | `cmd/server/main.go` / `setupRoutes()` | Kelompokkan jelas antara `/api/public/*` dan `/api/admin/*`. |
| `Middleware` | `internal/middleware/` | Gunakan Fiber middleware (`c.Next()`) untuk Auth JWT, Rate Limit, & CORS. |
| `Controller` | `internal/handlers/` | Handler hanya mengurus parsing request (`c.BodyParser`), validasi input, memanggil `repository`, dan mengembalikan JSON standar. |
| `Eloquent Model / Query` | `internal/models/` + `internal/repository/` | Gunakan struct Go eksplisit dengan tag `json:"snake_case"` dan query SQL eksplisit (`database/sql`) menggunakan placeholder `?`. |
| `.env` & `config/*.php` | `internal/config/config.go` | Baca variabel lingkungan dengan nilai *default* pengembangan lokal yang aman. |

### Aturan Wajib Go:
- **Penanganan Error Eksplisit:** Jangan pernah mengabaikan `err` dengan `_` pada operasi database, file I/O, atau parsing token. Kembalikan HTTP status yang tepat (`400`, `401`, `403`, `404`, `409`, `500`) menggunakan helper response seragam:
  ```go
  type APIResponse struct {
      Success bool        `json:"success"`
      Message string      `json:"message"`
      Data    interface{} `json:"data,omitempty"`
  }
  ```
- **SQLite Concurrency & WAL Mode:** Saat inisialisasi koneksi SQLite, aktifkan:
  - `PRAGMA journal_mode = WAL;`
  - `PRAGMA busy_timeout = 5000;`
  - `PRAGMA foreign_keys = ON;`
  agar pembacaan & penulisan presensi serentak dari puluhan HP peserta tidak mengalami `database is locked`.
- **Timezone Konsisten WIB (`Asia/Jakarta`, `UTC+7`):** Seluruh waktu presensi (`checked_in_at`) dicatat dan diformat konsisten dalam zona waktu WIB (`UTC+7`).

---

## 4. Konvensi Koding Frontend (`Vue 3 + TypeScript`)

*(Catatan jembatan konsep bagi developer berlatar **React**)*:

| Konsep di React | Padanan di Vue 3 (`elokhub/frontend/`) | Aturan Penulisan |
| :--- | :--- | :--- |
| `useState(val)` | `const state = ref(val)` | Akses/ubah memakai `.value` di dalam `<script setup>`, dan langsung tanpa `.value` di dalam `<template>`. |
| `useMemo(...)` | `const derived = computed(() => ...)` | Otomatis melacak dependensi tanpa *dependency array* manual. |
| `useEffect(...)` | `onMounted(...)` / `watch(...)` | Pisahkan efek *initial fetch* (`onMounted`) dari pengamat perubahan state (`watch`). |
| Custom Hooks (`useX`) | Composables (`src/composables/useX.ts`) | Ekstrak logika kompleks (seperti render *HTML5 Canvas Photobooth* dan *QR Scanner*) ke dalam *composable* terpisah agar komponen `.vue` tetap ringkas. |
| JSX `map` / Conditional | `v-for` (wajib `:key`) / `v-if` / `v-show` | Jangan menggabungkan `v-if` dan `v-for` pada satu elemen DOM yang sama. |

### Aturan Wajib Vue 3:
- **Zero Unicode Emoji — Wajib 100% `@phosphor-icons/vue` (`Duotone`):** Dilarang keras memakai karakter emoji standar OS di komponen Vue mana pun (termasuk untuk tombol reaksi foto, navigasi, gembok kamar, *alert*, atau status kehadiran). Seluruh ikon wajib menggunakan komponen SVG `@phosphor-icons/vue` dengan `weight="duotone"` (mis. `PhFlame`, `PhHeart`, `PhHandsClapping`, `PhSparkle`, `PhAperture`, `PhLockKey`) agar tampilan konsisten, elegan, dan kreatif di semua perangkat.
- **Gunakan `<script setup lang="ts">` Saja:** Jangan menggunakan *Options API* (`data()`, `methods:`) agar kode konsisten, ringkas, dan *type-safe*.
- **Mobile-First UX (360px – 430px):** Mayoritas dari 37 peserta akan membuka website dengan memindai QR Code melalui kamera HP di lobi/ballroom hotel. Pastikan tombol aksi utama minimal tinggi `44px–48px`, kontras teks jelas, dan hemat kuota/memori.
- **Client-Side Photobooth Rendering:** Penggabungan 3–4 foto menjadi *Photobooth Strip* wajib dijalankan di browser menggunakan `<canvas>` (`toBlob` / `toDataURL('image/png')`) dengan `crossOrigin = "anonymous"` pada objek `Image`, sehingga server Go tidak terbebani proses manipulasi gambar berat.
- **Penyimpanan Sesi Peserta Ramah Pengguna:** Simpan `qr_token` peserta yang sudah berhasil *Self Check-In* ke `localStorage` (`elok2027_pass_token`), namun selalu sediakan tombol *"Bukan Anda? Ganti Peserta"* jika satu HP dipinjamkan ke rekan kerja.

---

## 5. Perintah Standar Pengembangan & Verifikasi

### Menjalankan Backend (`elokhub/backend`)
```powershell
cd "d:\Project Code\Antigrafity\Annual Plan\elokhub\backend"
$env:CGO_ENABLED="0"
go run ./cmd/server
```

### Menjalankan Frontend (`elokhub/frontend`)
```powershell
cd "d:\Project Code\Antigrafity\Annual Plan\elokhub\frontend"
npm install
npm run dev
```

### Checklist Verifikasi Sebelum Menyatakan Fitur Selesai
- [ ] `go test ./...` dan `go build ./cmd/server` lulus tanpa error (`CGO_ENABLED=0`).
- [ ] `npm run build` (`vue-tsc` + `vite build`) lulus tanpa error TypeScript.
- [ ] Uji alur Presensi Pagi & Malam baik lewat **QR Umum** maupun **QR Unik / Checklist LO**.
- [ ] Pastikan saat `room_reveal_enabled = false`, field nomor kamar & pasangan kamar benar-benar tidak bocor di response API publik.
- [ ] Uji unduh PNG **Photobooth Strip** (3 foto & 4 foto) tanpa error *Tainted Canvas*.
