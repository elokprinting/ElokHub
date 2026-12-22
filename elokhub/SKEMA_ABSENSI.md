# Skema Absensi ElokHub: QR Dinamis & Kunci Nama

Pegangan singkat untuk absen **Sesi Pagi** dan **Sesi Malam** di Annual Meeting Elok 2027.
Detail keamanan teknis ada di [security.md](security.md) bagian 3.

---

## 1. Inti Aturan (Ingat 4 Hal Ini)

1. **Absen hanya lewat scan QR di lokasi.** QR ditampilkan panitia di tablet/proyektor dan **berganti otomatis tiap 15 menit**. Screenshot yang disebar cepat kedaluwarsa.
2. **1 nama = 1 HP.** Begitu peserta memilih namanya, nama itu terkunci ke HP tersebut untuk semua sesi. HP lain tidak bisa memakai nama itu.
3. **Sesi ditentukan panitia.** Yang tercatat selalu sesi aktif yang dipilih di admin (Pagi/Malam), bukan pilihan peserta.
4. **Ganti HP hanya lewat LO** (tombol **Pindah Perangkat**). HP lama otomatis tidak berlaku.

Poster QR cetak `/checkin` yang lama **tidak berlaku lagi**. Jangan dicetak/dipasang.

---

## 2. Alur Peserta

```mermaid
flowchart TD
    A[Peserta scan QR di layar lokasi] --> B{QR masih berlaku?}
    B -- Tidak --> B1[Muncul pesan: QR kedaluwarsa, scan ulang] --> A
    B -- Ya --> C{HP ini sudah punya kartu?}
    C -- Belum --> D[Pilih nama dari daftar]
    D --> E{Nama sudah terdaftar di HP lain?}
    E -- Ya --> E1[Label Terdaftar: hubungi LO]
    E -- Tidak --> F[Konfirmasi: Masuk 3D & Absen]
    F --> G[Hadir tercatat + nama terkunci ke HP ini]
    C -- Sudah --> H[Ketuk Absen Sekarang]
    H --> G2[Hadir tercatat untuk sesi aktif]
```

| Kapan | Yang dilakukan peserta |
|---|---|
| **Scan pertama** (pagi, atau malam kalau pagi tidak hadir) | Scan QR → **Pilih Nama** → cari nama → **Masuk 3D & Absen** |
| **Scan berikutnya** (malam) di HP yang sama | Scan QR → **Absen Sekarang** (1 ketukan, tanpa pilih nama) |
| **Sudah absen di sesi ini** | Tombol berubah jadi **Sudah Hadir** |

Di halaman Kartu Akses peserta hanya melihat status **Hadir / Belum**. Tidak ada tombol absen di sana: absen wajib lewat scan QR.

---

## 3. Tugas Panitia di Hari H

### Sebelum acara (H-1 / pagi sebelum registrasi)
- [ ] Deploy versi terbaru (`deploy/rumahweb/build-rumahweb.ps1` → upload ke Rumahweb).
- [ ] Siapkan **tablet/laptop + proyektor** di meja registrasi & ballroom.
- [ ] Login admin di perangkat itu (kode panitia).
- [ ] Buka **Admin → Overview → Buka Layar QR Absen** (halaman `/admin/qr-absen`) → tekan **Layar Penuh**.
- [ ] Pastikan durasi QR **15 menit** (pilihan 10 / 15 / 20 menit di bagian bawah layar).
- [ ] Uji coba 1 HP panitia: scan → pilih nama → absen berhasil.
- [ ] Copot/buang poster QR cetak lama jika masih ada.

### Sesi Pagi (registrasi ±07.30 WIB)
- [ ] Admin → Overview: **Presensi QR = DIBUKA**.
- [ ] Sesi aktif = **Pagi**.
- [ ] Layar QR Absen tampil di meja registrasi.
- [ ] Setelah registrasi selesai: **tutup presensi** (sakelar jadi DITUTUP).

### Sesi Malam (±20.00 WIB)
- [ ] Ubah sesi aktif ke **Malam**.
- [ ] Buka lagi **Presensi QR = DIBUKA**.
- [ ] Tampilkan Layar QR Absen lagi. Peserta yang HP-nya sama cukup scan → **Absen Sekarang**.
- [ ] Setelah selesai: **tutup presensi**.

### Kapan menekan "Ganti QR Sekarang"
- Ada yang memfoto QR dan menyebarkannya ke grup WA.
- Curiga ada yang absen dari luar lokasi.

Efeknya: QR lama (termasuk semua screenshot) **langsung tidak berlaku**, QR baru langsung tampil.

---

## 4. Tugas LO: Kasus yang Sering Terjadi

| Kasus | Penyebab | Yang dilakukan LO |
|---|---|---|
| Peserta melihat **"QR sudah kedaluwarsa"** | QR berganti saat dia memilih nama (lewat masa tenggang 2 menit) | Minta scan ulang QR di layar |
| Nama peserta berlabel **Terdaftar**, padahal dia belum pernah absen | Orang lain memakai namanya, **atau** dia sudah pernah absen di HP/browser lain | **Pindah Perangkat** (lihat langkah di bawah) |
| Peserta ganti HP / HP mati / hapus data browser / tadi buka dari WhatsApp lalu sekarang dari Chrome | Kartu tersimpan di browser lama | **Pindah Perangkat** |
| Peserta tidak punya HP / HP rusak total | — | Absenkan manual: **Admin → Presensi** → klik tombol **Belum → Hadir** di kolom Pagi/Malam |
| Peserta salah tercatat hadir | — | **Admin → Presensi** → klik **Hadir** untuk membatalkan |

### Langkah "Pindah Perangkat"
1. **Admin → Presensi** → cari nama peserta.
2. Klik **ikon QR** di kolom Aksi.
3. Klik **Pindah Perangkat (HP Baru)** → konfirmasi.
4. Muncul **QR pribadi baru**. Minta peserta scan dengan HP barunya. Kartu aksesnya langsung terbuka.
5. HP lama (atau HP orang yang memakai namanya) otomatis tidak bisa membuka kartu itu lagi.

QR pribadi membuka kartu tanpa memilih nama. **Tunjukkan hanya ke peserta yang bersangkutan**, jangan dibagikan di grup.

Label **HP** di samping nama peserta (Admin → Presensi) menandakan nama itu sudah terkunci ke sebuah HP.

---

## 5. Foto: Hapus & Sampah

- Peserta bisa **menghapus foto Kamera Instan miliknya sendiri** lewat tombol **Hapus** di Galeri (atau **Hapus Foto Saya** di detail foto). Foto orang lain dan foto resmi dokumentasi tidak bisa dihapus peserta.
- Foto yang dihapus (oleh peserta maupun panitia) masuk **Sampah**. Foto langsung hilang dari Galeri & Photo Wall, **tetapi file tetap tersimpan di server**.
- Panitia: **Admin → Dokumentasi → tab Sampah**
  - **Pulihkan**: foto kembali ke Galeri.
  - **Permanen**: file benar-benar dihapus dari server (tidak bisa dikembalikan).
- Menutup Chrome **tidak** menghapus foto apa pun. Yang hilang hanya foto yang belum selesai terkirim.

---

## 6. Referensi Teknis Singkat

| Hal | Nilai / Lokasi |
|---|---|
| Halaman layar QR (khusus panitia) | `/admin/qr-absen` |
| Isi QR | `/checkin?k=<kode 10 karakter>` |
| Durasi QR | setting `checkin_qr_rotate_minutes`, default `15`, batas 5–60 |
| Masa tenggang kode lama | 2 menit |
| Rumus kode | HMAC-SHA256(`system_checkin_qr_secret`, nomor jendela waktu), tidak pernah dikirim ke browser |
| Kunci nama | kolom `participants.device_bound_at` |
| Sampah foto | kolom `photos.deleted_at` & `photos.deleted_by` |
| Rate limit absen | 60 percobaan / menit / IP (longgar karena Wi-Fi hotel berbagi 1 IP) |
| Kode backend | `backend/internal/handlers/checkin_qr.go`, `public.go` (`SelfCheckIn`, `TrashOwnPhoto`), `admin.go` |
| Kode frontend | `views/participant/CheckInView.vue`, `views/admin/CheckinQRScreenView.vue`, `composables/useCheckinQR.ts` |

### Endpoint
| Method & Path | Fungsi |
|---|---|
| `GET /api/admin/checkin-qr` | Kode QR yang sedang berlaku (panitia) |
| `POST /api/admin/checkin-qr/rotate` | Ganti QR Sekarang |
| `GET /api/public/checkin/code?k=` | Cek kode masih berlaku |
| `POST /api/public/checkin/self` | Absen (`participant_id` atau `qr_token` + `checkin_code`) |
| `POST /api/admin/participants/:id/reset-device` | Pindah Perangkat |
| `POST /api/public/photos/:id/trash` | Peserta hapus foto sendiri |
| `GET /api/admin/photos/trash` | Daftar Sampah |
| `POST /api/admin/photos/:id/restore` | Pulihkan foto |
| `DELETE /api/admin/photos/:id/permanent` | Hapus permanen (hanya dari Sampah) |
