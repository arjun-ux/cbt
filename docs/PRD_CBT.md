# PRD — CBT School Exam Center

Dokumen ini mendefinisikan produk **aktual** yang berjalan di repository ini:
**Computer-Based Test (CBT) School Exam Center** berbasis SQLite. Folder root sudah
bernama `CBT` (sebelumnya `Lms` sampai 30 November 2026); tidak ada modul LMS aktif.

## 1. Identitas produk

| Aspek | Nilai |
|---|---|
| Nama produk | CBT School Exam Center |
| Basis data | SQLite (`database/cbt.db`, WAL) — 22 tabel |
| Backend | Go 1.27, Chi v5, `modernc.org/sqlite`, JWT HS256, bcrypt |
| Frontend | Vue 3 + Vite + Pinia + Vue Router + Axios + Tailwind 3 + KaTeX |
| Modul Go | `cbt-backend` |
| Peran | `super_admin`, `teacher` (guru/pengawas), `student` |
| Port | Backend `8081` (`APP_PORT`), frontend dev `5173` (proxy `/api`, `/uploads`) |

## 2. Ruang lingkup fitur

### 2.1 Administrasi & akademik pendukung
- Tahun ajaran, semester, rombel (class), wali kelas, siswa, guru, mata pelajaran.
- Manajemen pengguna: manual + impor CSV massal, status aktif/nonaktif.
- Identitas sekolah & kop surat resmi (nama sekolah, NPSN, kepala sekolah, panitia, logo).

### 2.2 Bank soal
- Bank soal per mapel/jenjang/kelas; status `draft`, `rilis`, `archived`.
- Butir soal PG (A–E) dan esai; media gambar/audio; rumus KaTeX dan teks Arab.
- Impor massal DOCX lewat template `template_soal_cbt.docx` (validasi → eksekusi), ekspor naskah.
- Bobot PG/esai dan pengacakan butir/opsi deterministik (CRC32) per attempt.

### 2.3 Pusat ujian (Exam Center)
- Event ujian: `pts`, `pas`, `pat`, `us`, `tryout`, `anbk`; status `draft` → `active` → `completed`.
- Rombel sasaran, plotting kursi silang antarrombel, ruang & sesi waktu.
- Jadwal mapel: durasi ujian, **durasi minimal** (default skema 35 menit; data aktif 5 menit), passing grade, bobot,
  pengacakan, izin review siswa.
- Penugasan pengawas per ruang/sesi (batch assign), token ruang, konsol proktor.
- Pemantauan pengerjaan, kunci/kunci ulang perangkat, anti-cheat (fullscreen, blur/visibility,
  device fingerprint).

### 2.4 Portal siswa
- Daftar ujian aktif → masuk dengan token ruang → lembar jawaban.
- Timer sisi klien (zero-write), autosave lokal, sinkron jawaban batch dengan jitter,
  status `locked_disconnect` saat putus koneksi.
- Submit sekali (single-flight), hitung skor PG otomatis, esai dinilai guru.

### 2.5 Penilaian & administrasi cetak
- Koreksi esai manual, rekap nilai per jadwal, status kelulusan.
- Cetak kartu peserta (8/A4), label meja, presensi siswa, BAP, daftar hadir pengawas.
- Auto-close jadwal dan ruang yang sudah lewat (ticker backend 30 detik).

## 3. Yang **tidak** termasuk produk

Modul berikut dihapus dari generasi kedua dan tidak boleh ditambahkan kembali tanpa
keputusan produk baru:

- Course / silabus / lesson / materi pembelajaran
- Assignment / submission / gradebook rapor
- Quiz formatif harian, absensi harian, promotion engine, peran Parent
- Tabel PostgreSQL lama (`courses`, `lessons`, `assignments`, `quizzes`, `gradebook`, ...)

Tiga route lama (`/admin/courses`, `/teacher/courses`, `/admin/gradebook`,
`/teacher/gradebook`) sudah dihapus; bookmark lama kini jatuh ke halaman dashboard.

## 4. Potret data saat dokumentasi ditulis

Pembacaan read-only terhadap `database/cbt.db`:

| Entitas | Jumlah |
|---|---:|
| Pengguna | 68 (55 siswa, 12 guru, 1 super admin) |
| Mata pelajaran | 12 |
| Bank soal / butir soal | 3 / 105 |
| Event ujian | 1 (`Penilai Akhir Semester`, `pas`, `active`) |
| Jadwal | 1 |
| Attempt siswa | 20 (`not_started` 18, `in_progress` 1, `submitted` 1) |
| Ruang / sesi / alokasi kursi | 3 / 3 / 34 |
| Gambar soal dirujuk | 66 file (semua ada di `uploads/questions/`) |

Data di atas adalah data uji/operasional yang sudah ada; bukan data seed bawaan.

## 5. Konfigurasi wajib

`APP_SECRET` **wajib** diisi di `.env` (tidak ada nilai default lagi). Variabel lain:
`APP_PORT`, `DB_DRIVER`, `DB_PATH`, `DEFAULT_ADMIN_EMAIL`, `DEFAULT_ADMIN_PASSWORD`.
Kredensial admin bawaan seeder: `admin@cbt.sch.id` / `Admin123!` — harus diganti
sebelum produksi. Detail: `docs/DATABASE_CBT.md`.

## 6. Kesiapan produksi — catatan jujur

Fitur inti CBT sudah berjalan, tetapi masih ada utang teknis yang berdampak nyata:
submit ujian sudah transaksional/idempoten dan `sync_version` sudah diverifikasi,
tetapi sebagian rute masih memakai role `academic_admin`/`admin` yang tidak ada di
seed, dan stress 300 siswa belum dijalankan di VPS. Lihat `docs/ROADMAP_CBT.md`
untuk prioritas dan statusnya.
