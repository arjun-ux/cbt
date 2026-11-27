# Desain Basis Data Learning Management System (LMS)

Dokumen ini merupakan spesifikasi teknis resmi basis data relasional untuk sistem LMS menggunakan **PostgreSQL**.

---

## 1. Konvensi & Standar Basis Data

- **Engine:** PostgreSQL 15+ / 16+
- **Primary Key:** `UUID` menggunakan fungsi bawaan `gen_random_uuid()` untuk skalabilitas terdistribusi dan keamanan ID.
- **Standar Penamaan:** `snake_case` untuk nama tabel dan nama kolom (seluruhnya huruf kecil).
- **Format Waktu:** `TIMESTAMPTZ` (Timestamp with Time Zone) disimpan dalam format UTC.
- **Audit Kolom:** Setiap tabel utama memiliki kolom `created_at` dan `updated_at`.
- **Integritas Referensial:** Setiap relasi wajib menggunakan `FOREIGN KEY` dengan aturan penghapusan yang tegas (`ON DELETE RESTRICT` untuk data krusial, `ON DELETE CASCADE` untuk data turunan anak).
- **Soft Delete:** Kolom `deleted_at TIMESTAMPTZ NULL` digunakan pada entitas yang memerlukan riwayat pemulihan (misal: pengguna, kursus, rombel).

---

## 2. Diagram Relasi Entitas (ERD)

```mermaid
erDiagram
    USERS ||--o{ USER_ROLES : has
    ROLES ||--o{ USER_ROLES : assigns
    ROLES ||--o{ ROLE_PERMISSIONS : defines
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : belongs

    USERS ||--o| STUDENT_PROFILES : profile
    USERS ||--o| TEACHER_PROFILES : profile

    ACADEMIC_YEARS ||--o{ SEMESTERS : divides
    SEMESTERS ||--o{ CLASSES : runs
    DEPARTMENTS ||--o{ CLASSES : organizes
    TEACHER_PROFILES ||--o{ CLASSES : supervises
    CLASSES ||--o{ CLASS_STUDENTS : contains
    STUDENT_PROFILES ||--o{ CLASS_STUDENTS : attends

    SUBJECTS ||--o{ COURSES : categorizes
    CLASSES ||--o{ COURSES : assigns
    TEACHER_PROFILES ||--o{ COURSES : teaches
    COURSES ||--o{ COURSE_SECTIONS : structured
    COURSE_SECTIONS ||--o{ LESSONS : includes
    LESSONS ||--o{ ATTACHMENTS : provides
    LESSONS ||--o{ LESSON_PROGRESS : tracks
    STUDENT_PROFILES ||--o{ LESSON_PROGRESS : records

    COURSES ||--o{ ENROLLMENTS : registers
    STUDENT_PROFILES ||--o{ ENROLLMENTS : enrolled

    COURSES ||--o{ ASSIGNMENTS : gives
    ASSIGNMENTS ||--o{ ASSIGNMENT_SUBMISSIONS : submits
    STUDENT_PROFILES ||--o{ ASSIGNMENT_SUBMISSIONS : sends

    QUESTION_BANKS ||--o{ QUESTIONS : stores
    COURSES ||--o{ QUIZZES : conducts
    QUIZZES ||--o{ QUIZ_QUESTIONS : contains
    QUESTIONS ||--o{ QUIZ_QUESTIONS : referenced
    QUIZZES ||--o{ QUIZ_ATTEMPTS : logs
    STUDENT_PROFILES ||--o{ QUIZ_ATTEMPTS : takes

    COURSES ||--o{ GRADE_ITEMS : plans
    GRADE_ITEMS ||--o{ GRADES : evaluates
    STUDENT_PROFILES ||--o{ GRADES : receives

    COURSES ||--o{ ATTENDANCE_SESSIONS : schedules
    ATTENDANCE_SESSIONS ||--o{ ATTENDANCE_RECORDS : registers
    STUDENT_PROFILES ||--o{ ATTENDANCE_RECORDS : logs
```

---

## 3. Spesifikasi Skema Tabel

### 3.1 Identitas & RBAC (Role-Based Access Control)

#### `users`
Menyimpan identitas akun pengguna utama seluruh sistem.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `username` | `VARCHAR(50)` | Unik, identitas login alternatif |
| `email` | `VARCHAR(100)` | Unik, identitas login utama |
| `password_hash` | `VARCHAR(255)` | Hash kata sandi aman (bcrypt/argon2) |
| `full_name` | `VARCHAR(100)` | Nama lengkap pengguna |
| `phone` | `VARCHAR(20)` | Nomor kontak telepon / WhatsApp |
| `avatar_url` | `TEXT` | URL berkas foto profil |
| `status` | `VARCHAR(20)` | `active`, `inactive`, `suspended` |
| `email_verified_at` | `TIMESTAMPTZ` | Waktu verifikasi email |
| `last_login_at` | `TIMESTAMPTZ` | Waktu login terakhir |
| `created_at` | `TIMESTAMPTZ` | Waktu pembuatan akun, `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | Waktu pembaruan data akun |
| `deleted_at` | `TIMESTAMPTZ` | Nullable, penanda soft delete |

#### `roles`
Daftar peran otoritas sistem (`super_admin`, `admin`, `teacher`, `student`).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `name` | `VARCHAR(50)` | Unik, nama kode peran (huruf kecil) |
| `display_name` | `VARCHAR(100)` | Label tampilan peran |
| `description` | `TEXT` | Deskripsi cakupan peran |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

#### `permissions`
Daftar hak akses granular (contoh: `users.create`, `courses.edit`, `grades.view`).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `name` | `VARCHAR(100)` | Unik, kode izin |
| `module` | `VARCHAR(50)` | Nama modul (users, academic, courses, grades) |
| `description` | `TEXT` | Deskripsi fungsionalitas izin |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

#### `user_roles`
Tabel relasi many-to-many pengguna dengan perannya.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `user_id` | `UUID` | Foreign Key ke `users(id)` ON DELETE CASCADE |
| `role_id` | `UUID` | Foreign Key ke `roles(id)` ON DELETE CASCADE |
| **PRIMARY KEY** | `(user_id, role_id)` | |

#### `role_permissions`
Tabel relasi many-to-many peran dengan hak aksesnya.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `role_id` | `UUID` | Foreign Key ke `roles(id)` ON DELETE CASCADE |
| `permission_id` | `UUID` | Foreign Key ke `permissions(id)` ON DELETE CASCADE |
| **PRIMARY KEY** | `(role_id, permission_id)` | |

---

### 3.2 Profil Pengguna Spesifik

#### `teacher_profiles`
Data tambahan khusus pengguna yang berperan sebagai guru/instruktur.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `user_id` | `UUID` | Unik, Foreign Key ke `users(id)` ON DELETE CASCADE |
| `employee_number` | `VARCHAR(50)` | Unik, NIP / NUPTK |
| `specialization` | `VARCHAR(100)` | Bidang keahlian mengajar |
| `bio` | `TEXT` | Biografi ringkas pendidik |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

#### `student_profiles`
Data tambahan khusus pengguna yang berperan sebagai siswa/peserta didik.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `user_id` | `UUID` | Unik, Foreign Key ke `users(id)` ON DELETE CASCADE |
| `student_number` | `VARCHAR(50)` | Unik, NIS / NISN |
| `gender` | `VARCHAR(10)` | `L` (Laki-laki) / `P` (Perempuan) |
| `birth_date` | `DATE` | Tanggal lahir |
| `address` | `TEXT` | Alamat tempat tinggal |
| `current_grade_level` | `INT` | Tingkat kelas aktif saat ini (10, 11, 12) |
| `enrollment_status` | `VARCHAR(20)` | `active`, `graduated`, `transferred`, `dropped_out`, `DEFAULT 'active'` |
| `graduation_date` | `DATE` | Tanggal kelulusan (khusus alumni) |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

---

### 3.3 Struktur Akademik Institusi

#### `academic_years`
Tahun ajaran akademik (contoh: 2026/2027).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `name` | `VARCHAR(20)` | Nama tahun ajaran (contoh: "2026/2027") |
| `start_date` | `DATE` | Tanggal mulai tahun ajaran |
| `end_date` | `DATE` | Tanggal selesai tahun ajaran |
| `is_active` | `BOOLEAN` | `DEFAULT false`, hanya 1 yang aktif |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

#### `semesters`
Semester dalam tahun ajaran (Ganjil / Genap).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `academic_year_id` | `UUID` | Foreign Key ke `academic_years(id)` ON DELETE CASCADE |
| `name` | `VARCHAR(20)` | `Ganjil` atau `Genap` |
| `start_date` | `DATE` | Tanggal mulai semester |
| `end_date` | `DATE` | Tanggal akhir semester |
| `is_active` | `BOOLEAN` | `DEFAULT false` |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

#### `departments`
Program keahlian atau jurusan (contoh: Rekayasa Perangkat Lunak, Teknik Jaringan).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `code` | `VARCHAR(20)` | Unik, kode jurusan (contoh: RPL, TKJ) |
| `name` | `VARCHAR(100)` | Nama lengkap jurusan |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

#### `classes`
Rombongan belajar atau kelas (contoh: X-RPL-1, XI-TKJ-2).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `semester_id` | `UUID` | Foreign Key ke `semesters(id)` ON DELETE RESTRICT |
| `department_id` | `UUID` | Foreign Key ke `departments(id)` ON DELETE RESTRICT |
| `homeroom_teacher_id`| `UUID` | Foreign Key ke `teacher_profiles(id)` ON DELETE SET NULL |
| `grade_level` | `INT` | Tingkat kelas (10, 11, 12) |
| `name` | `VARCHAR(50)` | Nama rombel (contoh: "X RPL 1") |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

#### `class_students`
Penempatan siswa ke dalam rombongan belajar dan riwayat status belajarnya di kelas tersebut.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `class_id` | `UUID` | Foreign Key ke `classes(id)` ON DELETE CASCADE |
| `student_id` | `UUID` | Foreign Key ke `student_profiles(id)` ON DELETE CASCADE |
| `academic_status` | `VARCHAR(20)` | `active`, `promoted` (naik), `retained` (tinggal), `graduated` (lulus), `transferred`, `DEFAULT 'active'` |
| `enrolled_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `promoted_at` | `TIMESTAMPTZ` | Waktu keputusan kenaikan kelas |
| `notes` | `TEXT` | Catatan kenaikan kelas dari wali kelas |
| **UNIQUE KEY** | `(class_id, student_id)` | 1 siswa hanya terdaftar 1x per rombel |

#### `student_promotions`
Catatan jejak riwayat kenaikan kelas atau kelulusan siswa lintas tahun ajaran.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `student_id` | `UUID` | Foreign Key ke `student_profiles(id)` ON DELETE CASCADE |
| `academic_year_id`| `UUID` | Foreign Key ke `academic_years(id)` ON DELETE RESTRICT |
| `from_class_id` | `UUID` | Foreign Key ke `classes(id)` ON DELETE RESTRICT |
| `to_class_id` | `UUID` | Nullable (jika lulus/keluar), FK ke `classes(id)` |
| `action_type` | `VARCHAR(20)` | `promote` (naik kelas), `retain` (tinggal kelas), `graduate` (lulus) |
| `decision_date` | `DATE` | Tanggal penetapan rapat dewan guru |
| `processed_by` | `UUID` | Foreign Key ke `users(id)` (Admin atau Kepala Sekolah) |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |

#### `subjects`
Mata pelajaran kurikulum (contoh: Matematika, Pemrograman Web, Bahasa Inggris).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `code` | `VARCHAR(20)` | Unik, kode mata pelajaran (contoh: MAT-10) |
| `name` | `VARCHAR(100)` | Nama mata pelajaran |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

---

### 3.4 Kursus, Silabus & Pembelajaran

#### `courses`
Kelas kursus pembelajaran digital yang menghubungkan mata pelajaran, kelas rombel, dan guru pengampu.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `subject_id` | `UUID` | Foreign Key ke `subjects(id)` ON DELETE RESTRICT |
| `class_id` | `UUID` | Foreign Key ke `classes(id)` ON DELETE RESTRICT |
| `teacher_id` | `UUID` | Foreign Key ke `teacher_profiles(id)` ON DELETE RESTRICT |
| `title` | `VARCHAR(150)` | Judul kursus (contoh: Pemrograman Web Dasar X-RPL) |
| `description` | `TEXT` | Deskripsi kursus dan silabus |
| `thumbnail_url` | `TEXT` | URL gambar sampul kursus |
| `status` | `VARCHAR(20)` | `draft`, `published`, `archived` |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

#### `course_sections`
Bab atau modul pembelajaran di dalam kursus.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `course_id` | `UUID` | Foreign Key ke `courses(id)` ON DELETE CASCADE |
| `title` | `VARCHAR(150)` | Judul bab/modul (contoh: "Bab 1 - Pengenalan HTML") |
| `order_index` | `INT` | Urutan penomoran modul |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

#### `lessons`
Materi pelajaran individual di dalam bab/modul.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `section_id` | `UUID` | Foreign Key ke `course_sections(id)` ON DELETE CASCADE |
| `title` | `VARCHAR(150)` | Judul pelajaran |
| `type` | `VARCHAR(20)` | `text`, `video`, `document`, `embed` |
| `content` | `TEXT` | Konten materi teks atau URL eksternal |
| `order_index` | `INT` | Urutan materi dalam bab |
| `is_mandatory` | `BOOLEAN` | `DEFAULT true` |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

#### `attachments`
Berkas unduhan yang disematkan pada materi atau tugas.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `lesson_id` | `UUID` | Foreign Key ke `lessons(id)` ON DELETE CASCADE |
| `file_name` | `VARCHAR(255)` | Nama asli berkas |
| `file_path` | `TEXT` | Jalur penyimpanan di server/storage |
| `file_size` | `BIGINT` | Ukuran berkas dalam bytes |
| `mime_type` | `VARCHAR(100)` | Tipe berkas (PDF, DOCX, ZIP) |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |

#### `enrollments`
Pendaftaran siswa ke kursus pembelajaran.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `course_id` | `UUID` | Foreign Key ke `courses(id)` ON DELETE CASCADE |
| `student_id` | `UUID` | Foreign Key ke `student_profiles(id)` ON DELETE CASCADE |
| `status` | `VARCHAR(20)` | `active`, `completed`, `dropped` |
| `enrolled_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| **UNIQUE KEY** | `(course_id, student_id)` | 1 siswa hanya terdaftar 1x per kursus |

#### `lesson_progress`
Pelacakan penyelesaian materi belajar oleh siswa.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `lesson_id` | `UUID` | Foreign Key ke `lessons(id)` ON DELETE CASCADE |
| `student_id` | `UUID` | Foreign Key ke `student_profiles(id)` ON DELETE CASCADE |
| `is_completed` | `BOOLEAN` | `DEFAULT false` |
| `completed_at` | `TIMESTAMPTZ` | Waktu siswa menuntaskan materi |
| **UNIQUE KEY** | `(lesson_id, student_id)`| |

---

### 3.5 Asesmen, Tugas, Kuis & Nilai

#### `assignments`
Instruksi tugas yang diberikan guru pada suatu kursus.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `course_id` | `UUID` | Foreign Key ke `courses(id)` ON DELETE CASCADE |
| `title` | `VARCHAR(150)` | Judul tugas |
| `instructions` | `TEXT` | Petunjuk pengerjaan |
| `max_score` | `NUMERIC(5,2)` | Skor maksimum, `DEFAULT 100.00` |
| `due_date` | `TIMESTAMPTZ` | Batas akhir pengumpulan tugas |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | |

#### `assignment_submissions`
Pengumpulan berkas/jawaban tugas oleh siswa.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `assignment_id`| `UUID` | Foreign Key ke `assignments(id)` ON DELETE CASCADE |
| `student_id` | `UUID` | Foreign Key ke `student_profiles(id)` ON DELETE CASCADE |
| `submission_text`| `TEXT` | Catatan/jawaban teks siswa |
| `file_url` | `TEXT` | URL berkas dokumen yang diunggah |
| `submitted_at` | `TIMESTAMPTZ` | Waktu pengumpulan |
| `score` | `NUMERIC(5,2)` | Nilai dari guru (nullable jika belum dinilai) |
| `feedback` | `TEXT` | Catatan masukan dari guru |
| `graded_at` | `TIMESTAMPTZ` | Waktu penilaian |
| **UNIQUE KEY** | `(assignment_id, student_id)` | |

#### `question_banks`
Bank soal terpusat yang dimiliki institusi atau guru.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `subject_id` | `UUID` | Foreign Key ke `subjects(id)` ON DELETE CASCADE |
| `teacher_id` | `UUID` | Foreign Key ke `teacher_profiles(id)` ON DELETE CASCADE |
| `title` | `VARCHAR(150)` | Judul bank soal |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |

#### `questions`
Butir-butir pertanyaan di dalam bank soal.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `bank_id` | `UUID` | Foreign Key ke `question_banks(id)` ON DELETE CASCADE |
| `type` | `VARCHAR(20)` | `multiple_choice`, `essay` |
| `prompt` | `TEXT` | Teks pertanyaan |
| `options` | `JSONB` | Array opsi pilihan ganda dan penanda kunci jawaban |
| `explanation` | `TEXT` | Penjelasan/pembahasan kunci jawaban |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |

#### `quizzes`
Kuis atau ujian daring terjadwal di dalam kursus.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `course_id` | `UUID` | Foreign Key ke `courses(id)` ON DELETE CASCADE |
| `title` | `VARCHAR(150)` | Judul kuis/ujian |
| `duration_minutes` | `INT` | Batas durasi pengerjaan (menit) |
| `start_time` | `TIMESTAMPTZ` | Waktu kuis dibuka |
| `end_time` | `TIMESTAMPTZ` | Waktu kuis ditutup |
| `shuffle_questions`| `BOOLEAN` | `DEFAULT true` |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |

#### `quiz_questions`
Hubungan soal dengan kuis serta bobot poinnya.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `quiz_id` | `UUID` | Foreign Key ke `quizzes(id)` ON DELETE CASCADE |
| `question_id` | `UUID` | Foreign Key ke `questions(id)` ON DELETE RESTRICT |
| `points` | `NUMERIC(5,2)` | Poin untuk soal ini |
| **PRIMARY KEY** | `(quiz_id, question_id)` | |

#### `quiz_attempts`
Sesi pengerjaan kuis oleh siswa.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `quiz_id` | `UUID` | Foreign Key ke `quizzes(id)` ON DELETE CASCADE |
| `student_id` | `UUID` | Foreign Key ke `student_profiles(id)` ON DELETE CASCADE |
| `started_at` | `TIMESTAMPTZ` | Waktu mulai mengerjakan |
| `finished_at`| `TIMESTAMPTZ` | Waktu submit ujian |
| `final_score`| `NUMERIC(5,2)` | Skor akhir yang diperoleh |
| `status` | `VARCHAR(20)` | `in_progress`, `submitted`, `graded` |

#### `grade_items` & `grades`
Komponen buku nilai untuk pembobotan nilai akhir siswa.

- `grade_items`: `(id, course_id, name, weight, max_score, created_at)`
- `grades`: `(id, grade_item_id, student_id, score, notes, created_at, updated_at)`

---

### 3.6 Presensi, Audit & Notifikasi

#### `attendance_sessions` & `attendance_records`
- `attendance_sessions`: `(id, course_id, session_date, title, start_time, end_time)`
- `attendance_records`: `(id, session_id, student_id, status ['present', 'sick', 'permitted', 'absent'], recorded_at)`

#### `audit_logs`
Mencatat jejak audit aktivitas sensitif di sistem.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `user_id` | `UUID` | Nullable (jika aksi sebelum auth), FK ke `users(id)` |
| `action` | `VARCHAR(100)` | Kode aksi (misal: `USER_DELETED`, `GRADE_UPDATED`) |
| `entity` | `VARCHAR(50)` | Nama tabel entitas terkait |
| `entity_id` | `UUID` | ID entitas yang dimanipulasi |
| `details` | `JSONB` | Data sebelum/sesudah perubahan |
| `ip_address` | `VARCHAR(45)` | Alamat IP pemohon |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |

---

### 3.7 Pusat Kegiatan Ujian & CBT (Exam Center)

#### `exam_rooms`
Master ruang laboratorium komputer dan ruang kelas ujian.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `room_code` | `VARCHAR(50)` | Unik, kode ruangan (contoh: `LAB-KOMP-1`) |
| `name` | `VARCHAR(100)` | Nama laboratorium / ruang ujian |
| `capacity` | `INTEGER` | Kapasitas meja komputer aktif (`DEFAULT 30`) |
| `location` | `VARCHAR(255)` | Lokasi gedung/lantai |
| `is_active` | `BOOLEAN` | Status aktifasi ruangan (`DEFAULT true`) |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | Waktu pembaruan data |

#### `exam_sessions`
Master pembagian sesi waktu ujian (shift gelombang).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `session_code` | `VARCHAR(50)` | Unik, kode sesi (contoh: `SESI-1`) |
| `name` | `VARCHAR(100)` | Nama sesi (contoh: `Sesi 1 (Pagi)`) |
| `start_time` | `TIME` | Waktu mulai sesi (contoh: `07:30:00`) |
| `end_time` | `TIME` | Waktu selesai sesi (contoh: `09:30:00`) |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | Waktu pembaruan data |

#### `exam_events`
Wadah kegiatan ujian terpusat sekolah (PTS, PAS, PAT, Asesmen Sekolah).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `academic_year_id` | `UUID` | FK ke `academic_years(id)` ON DELETE RESTRICT |
| `semester_id` | `UUID` | FK ke `semesters(id)` ON DELETE RESTRICT |
| `title` | `VARCHAR(255)` | Judul kegiatan ujian (contoh: `PTS Ganjil 2026/2027`) |
| `description` | `TEXT` | Deskripsi atau juknis ujian |
| `start_date` | `DATE` | Tanggal awal pelaksanaan |
| `end_date` | `DATE` | Tanggal akhir pelaksanaan |
| `is_active` | `BOOLEAN` | Penanda kegiatan aktif (`DEFAULT true`) |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | Waktu pembaruan data |

#### `exam_event_classes`
Relasi banyak-ke-banyak antara kegiatan ujian dan rombel kelas sasaran.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `event_id` | `UUID` | FK ke `exam_events(id)` ON DELETE CASCADE |
| `class_id` | `UUID` | FK ke `classes(id)` ON DELETE CASCADE |
| **PRIMARY KEY** | `(event_id, class_id)` | |

#### `exam_event_allocations`
Hasil alokasi nomor meja siswa per ruang dan sesi (Plotting Siswa & Silang Rombel).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `event_id` | `UUID` | FK ke `exam_events(id)` ON DELETE CASCADE |
| `student_id` | `UUID` | FK ke `student_profiles(id)` ON DELETE CASCADE |
| `room_id` | `UUID` | FK ke `exam_rooms(id)` ON DELETE CASCADE |
| `session_id` | `UUID` | FK ke `exam_sessions(id)` ON DELETE CASCADE |
| `seat_number` | `INTEGER` | Nomor meja siswa di ruang tersebut |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | Waktu pembaruan data |
| **UNIQUE** | `(event_id, student_id)` | Satu siswa hanya memiliki 1 penempatan meja |
| **UNIQUE** | `(event_id, room_id, session_id, seat_number)` | Satu meja hanya ditempati 1 siswa per sesi |

#### `exam_schedules`
Jadwal naskah mata pelajaran yang diujikan dalam satu kegiatan ujian.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `event_id` | `UUID` | FK ke `exam_events(id)` ON DELETE CASCADE |
| `subject_id` | `UUID` | FK ke `subjects(id)` ON DELETE RESTRICT |
| `bank_soal_id` | `UUID` | Nullable, FK ke `question_banks(id)` ON DELETE SET NULL |
| `exam_date` | `DATE` | Tanggal pelaksanaan ujian mata pelajaran |
| `start_time` | `TIME` | Waktu acuan mulai ujian |
| `end_time` | `TIME` | Waktu acuan selesai ujian |
| `duration_minutes` | `INTEGER` | Durasi total pengerjaan ujian dalam menit |
| `min_duration_minutes` | `INTEGER` | Durasi minimal pengerjaan (pengunci submit CBT, `DEFAULT 35`) |
| `randomize_questions` | `BOOLEAN` | Acak urutan butir soal per siswa (`DEFAULT true`) |
| `randomize_options` | `BOOLEAN` | Acak urutan opsi jawaban PG (`DEFAULT true`) |
| `allow_student_review` | `BOOLEAN` | Izinkan siswa melihat pembahasan setelah selesai (`DEFAULT false`) |
| `status` | `VARCHAR(20)` | `scheduled`, `active`, `completed` |
| `instructions` | `TEXT` | Petunjuk dan tata tertib pengerjaan soal |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | Waktu pembaruan data |

#### `exam_schedule_classes`
Rombel kelas peserta yang wajib mengikuti jadwal mata pelajaran bersangkutan.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `schedule_id` | `UUID` | FK ke `exam_schedules(id)` ON DELETE CASCADE |
| `class_id` | `UUID` | FK ke `classes(id)` ON DELETE CASCADE |
| **PRIMARY KEY** | `(schedule_id, class_id)` | |

#### `exam_schedule_rooms`
Kontrol ruang ujian, penugasan guru pengawas, token ruang, dan Berita Acara (BAP).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `schedule_id` | `UUID` | FK ke `exam_schedules(id)` ON DELETE CASCADE |
| `room_id` | `UUID` | FK ke `exam_rooms(id)` ON DELETE CASCADE |
| `session_id` | `UUID` | FK ke `exam_sessions(id)` ON DELETE CASCADE |
| `proctor_teacher_id` | `UUID` | Nullable, FK ke `teacher_profiles(id)` ON DELETE SET NULL |
| `room_token` | `VARCHAR(10)` | Token acak 6 karakter untuk masuk ujian CBT |
| `is_token_released` | `BOOLEAN` | Status token dirilis oleh pengawas (`DEFAULT false`) |
| `token_released_at` | `TIMESTAMPTZ` | Waktu token dirilis |
| `room_status` | `VARCHAR(20)` | `waiting`, `in_progress`, `completed`, `submitted` |
| `bap_notes` | `TEXT` | Catatan kendala teknis atau kejadian khusus di BAP |
| `bap_signed_at` | `TIMESTAMPTZ` | Waktu penandatanganan Berita Acara |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | Waktu pembaruan data |
| **UNIQUE** | `(schedule_id, room_id, session_id)` | |

#### `student_exam_attempts`
Riwayat pengerjaan naskah CBT siswa pada jadwal ujian tertentu.

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `UUID` | Primary Key, `DEFAULT gen_random_uuid()` |
| `schedule_id` | `UUID` | FK ke `exam_schedules(id)` ON DELETE CASCADE |
| `student_id` | `UUID` | FK ke `student_profiles(id)` ON DELETE CASCADE |
| `room_id` | `UUID` | FK ke `exam_rooms(id)` ON DELETE CASCADE |
| `session_id` | `UUID` | FK ke `exam_sessions(id)` ON DELETE CASCADE |
| `attendance_status` | `VARCHAR(20)` | `pending`, `present`, `absent` |
| `attempt_status` | `VARCHAR(20)` | `not_started`, `in_progress`, `submitted`, `blocked` |
| `remaining_seconds` | `INTEGER` | Sisa waktu pengerjaan siswa |
| `total_questions` | `INTEGER` | Jumlah total soal naskah |
| `started_at` | `TIMESTAMPTZ` | Waktu mulai pengerjaan |
| `submitted_at` | `TIMESTAMPTZ` | Waktu pengumpulan lembar ujian |
| `final_score` | `NUMERIC(5,2)` | Nilai hasil ujian CBT |
| `created_at` | `TIMESTAMPTZ` | `DEFAULT CURRENT_TIMESTAMP` |
| `updated_at` | `TIMESTAMPTZ` | Waktu pembaruan data |
| **UNIQUE** | `(schedule_id, student_id)` | |

### 3.8 Pengaturan Sistem & Profil Lembaga

#### `system_settings`
Menyimpan konfigurasi profil sekolah, kop surat dokumen fisik, identitas instansi pembina/yayasan, nama pejabat pengesahan, dan branding aplikasi (singleton row `id = 'default'`).

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| `id` | `VARCHAR(50)` | Primary Key (`'default'`) |
| `school_name` | `VARCHAR(150)` | Nama resmi satuan pendidikan / sekolah |
| `parent_entity` | `VARCHAR(200)` | Nama yayasan / dinas pendidikan pembina |
| `npsn` | `VARCHAR(30)` | Nomor Pokok Sekolah Nasional |
| `accreditation` | `VARCHAR(10)` | Status akreditasi (`A`, `B`, `C`, dll.) |
| `address` | `TEXT` | Alamat jalan sekolah |
| `subdistrict` | `VARCHAR(100)` | Nama kecamatan |
| `city` | `VARCHAR(100)` | Nama kota / kabupaten |
| `province` | `VARCHAR(100)` | Nama provinsi |
| `postal_code` | `VARCHAR(10)` | Kode pos wilayah |
| `phone` | `VARCHAR(30)` | Nomor telepon kontak resmi |
| `email` | `VARCHAR(100)` | Alamat email resmi instansi |
| `website` | `VARCHAR(150)` | Alamat situs web resmi |
| `logo_url` | `TEXT` | URL atau data URI logo resmi lembaga |
| `principal_name` | `VARCHAR(150)` | Nama Kepala Sekolah untuk tanda tangan pengesahan |
| `principal_nip` | `VARCHAR(50)` | NIP Kepala Sekolah |
| `exam_committee_name` | `VARCHAR(150)` | Nama Ketua Panitia Ujian |
| `exam_committee_nip` | `VARCHAR(50)` | NIP Ketua Panitia Ujian |
| `city_sign` | `VARCHAR(100)` | Kota titimangsa dokumen cetak |
| `app_title` | `VARCHAR(100)` | Judul aplikasi LMS |
| `app_slogan` | `VARCHAR(200)` | Slogan / tagline aplikasi |
| `updated_at` | `TIMESTAMPTZ` | Waktu pembaruan konfigurasi |

---

## 4. Strategi Indeks Performa

Untuk menjaga latensi query tetap rendah saat ribuan siswa mengakses LMS secara bersamaan:

1. **Foreign Key Indexes:** Seluruh kolom foreign key (`user_id`, `course_id`, `class_id`, `student_id`, `semester_id`) diindeks secara otomatis.
2. **Pencarian & Autentikasi:**
   - `CREATE UNIQUE INDEX idx_users_email ON users(LOWER(email));`
   - `CREATE UNIQUE INDEX idx_users_username ON users(LOWER(username));`
   - `CREATE INDEX idx_users_status ON users(status);`
3. **Penyaringan Akademik & Kursus:**
   - `CREATE INDEX idx_courses_class ON courses(class_id);`
   - `CREATE INDEX idx_courses_teacher ON courses(teacher_id);`
   - `CREATE INDEX idx_enrollments_student ON enrollments(student_id);`
4. **Audit Trail:**
   - `CREATE INDEX idx_audit_logs_user_date ON audit_logs(user_id, created_at DESC);`
