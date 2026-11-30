# Database — CBT SQLite (22 Tabel)

Sumber kebenaran skema: **`database/schema_cbt_sqlite.sql`**.
Basis data runtime: **`database/cbt.db`** (SQLite 3, `journal_mode = WAL`).
Seeder: `backend/cmd/seed/main.go` + `database/seeds/001_seed_cbt_sqlite.sql`.

> Angka **22 tabel** adalah angka aktual. `CBT_OVERHAUL_MASTERPLAN.md` masih menyebut
> "13 tabel" di bagian awal; DDL di dokumen itu sendiri dan database aktual berisi 22.

## 1. Konfigurasi engine

| Parameter | Nilai | Lokasi |
|---|---|---|
| Driver | `modernc.org/sqlite` (pure-Go, tanpa CGo) | `backend/go.mod` |
| `journal_mode` | `WAL` | `internal/database/sqlite.go` |
| `synchronous` | `NORMAL` | `internal/database/sqlite.go` |
| `busy_timeout` | `10000` ms | `internal/database/sqlite.go` |
| Pool baca | `dbRead`, `SetMaxOpenConns(50)` | `internal/database/sqlite.go` |
| Pool tulis | `dbWrite`, `SetMaxOpenConns(1)` (single writer) | `internal/database/sqlite.go` |
| `foreign_keys` | `ON` | `schema_cbt_sqlite.sql` |

Pemisahan pool + WAL mencegah `SQLITE_BUSY` ketika banyak siswa membaca naskah
bersamaan, sementara semua penulisan diantre lewat satu koneksi.

## 2. Daftar tabel

### Identitas & otoritas (5)
| Tabel | Fungsi | Catatan penting |
|---|---|---|
| `users` | Akun seluruh pengguna | `status` (`active`/`inactive`/`suspended`), `deleted_at`, `last_login_at` |
| `roles` | `super_admin`, `teacher`, `student` | Hanya 3 role yang dibuat seeder |
| `user_roles` | Relasi many-to-many user ↔ role | PK `(user_id, role_id)` |
| `teacher_profiles` | NIP, spesialisasi, bio | `user_id` UNIQUE |
| `student_profiles` | NISN, jenis kelamin, tanggal lahir, `current_grade_level` | Jenjang **1–13**, tidak lagi hardcode 7–9 |

### Akademik pendukung (5)
| Tabel | Fungsi | Catatan penting |
|---|---|---|
| `academic_years` | Tahun ajaran | `is_active` |
| `semesters` | Ganjil/Genap | FK ke `academic_years`, `UNIQUE(academic_year_id, name)` |
| `classes` | Rombel | FK ke `semesters` & wali kelas, `grade_level` |
| `class_students` | Keanggotaan rombel | `UNIQUE(class_id, student_id)` |
| `subjects` | Mata pelajaran | `grade_level` NULL = universal |

### Bank soal (2)
| Tabel | Fungsi | Catatan penting |
|---|---|---|
| `question_banks` | Naskah soal | `mc_weight`, `essay_weight`, status `draft`/`rilis`/`archived` |
| `questions` | Butir PG & esai | `options` JSON, `media_type`/`media_url`/`media_settings`, `explanation` |

### Penyelenggaraan ujian (8)
| Tabel | Fungsi | Catatan penting |
|---|---|---|
| `exam_rooms` | Ruang lab | `room_code` UNIQUE, `capacity` |
| `exam_sessions` | Sesi waktu | `session_code`, `start_time`, `end_time` |
| `exam_events` | Induk kegiatan ujian | `exam_type` (`pts`/`pas`/`pat`/`us`/`tryout`/`anbk`), status |
| `exam_event_classes` | Rombel sasaran event | PK `(event_id, class_id)` |
| `exam_event_allocations` | Plotting kursi siswa | `UNIQUE(event_id, student_id)` dan `UNIQUE(event_id, room_id, session_id, seat_number)` |
| `exam_schedules` | Jadwal mapel | `duration_minutes`, `min_duration_minutes`, `passing_grade`, bobot, flag randomisasi, `allow_student_review`, flag rekap nilai |
| `exam_schedule_classes` | Rombel yang mengikuti jadwal | PK `(schedule_id, class_id)` |
| `exam_schedule_rooms` | Kontrol ruang per jadwal | `room_token`, `is_token_released`, `proctor_teacher_id`, `room_status`, `bap_notes` |

### Lembar jawaban & pengaturan (2)
| Tabel | Fungsi | Catatan penting |
|---|---|---|
| `student_exam_attempts` | Satu attempt siswa per jadwal | `attempt_status`, `remaining_seconds`, **`sync_version`**, `student_answers` JSON, skor PG/esai/raw/final, `is_passed`, `device_session_token`, `device_fingerprint`, `finished_at`; `UNIQUE(schedule_id, student_id)` |
| `system_settings` | Identitas sekolah & kop surat | `id = 'default'`, `app_name`, `logo_url` |

**Tidak ada** tabel `courses`, `lessons`, `assignments`, `quizzes`, `gradebook`,
`attendances`, `promotions`, ataupun `student_exam_answers` (tabel terakhir masih
disebut di dokumentasi lama dan pernah muncul di daftar drop seeder; sudah dibersihkan).

## 3. Status dan enum penting

- `attempt_status`: `not_started` → `in_progress` → `submitted`;
  juga `locked_disconnect`, `terminated`, `disqualified`.
- `room_status`: `standby` → `in_progress` → `completed` → `closed`.
- `attendance_status`: `pending`, `present`, `absent`, `sick`, `permit`, `excused`.
- `exam_events.status`: `draft`, `ready`, `active`, `ongoing`, `completed`, `archived`.

## 4. Media soal

Gambar/audio soal disimpan sebagai berkas di `uploads/` dan dirujuk dari:
- `questions.media_url`
- `questions.options[].image_url`
- `questions.prompt` (HTML `<img>` tertanam)
- `system_settings.logo_url`

Pemeriksaan terakhir: **66 referensi, 66 file ada, 0 yang hilang**.
450 berkas 0 byte hasil impor gagal sudah dibersihkan. Jangan menghapus
`uploads/questions/` tanpa memindai keempat sumber referensi di atas.

## 5. Reset & seed

```powershell
# dari root proyek
.\seed.ps1              # atau seed.bat
# alternatif manual
cd backend
go run ./cmd/seed/main.go --fresh
```

`--fresh` menjatuhkan ke-22 tabel lalu menerapkan ulang `schema_cbt_sqlite.sql`
dan seeder. `--seed-only` hanya mengisi data tanpa mengubah skema.

## 6. Kebijakan penghapusan pengguna — belum diputuskan

- Skema menyediakan `users.deleted_at`, dan seluruh query aktif memfilter
  `deleted_at IS NULL`.
- `UserRepository.DeleteUser` mencoba `DELETE FROM users` lebih dulu; bila gagal
  karena foreign key, ia melakukan soft delete (`status = 'inactive'` +
  `deleted_at = NOW`).
- Dokumentasi lama menyatakan *hard delete* absolut.

**Keputusan yang perlu diambil:** samakan kebijakan — disarankan soft delete
semua akun untuk menjaga riwayat attempt ujian. Sampai diputuskan, jangan
menghapus pengguna yang sudah memiliki attempt.
