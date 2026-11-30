# LMS — Product Requirements, Database Design & Technical Architecture

**Dokumen:** `LMS-PRD-DB-ARCHITECTURE.md`  
**Versi:** 2.0  
**Status:** Integrated Technical Baseline — Terintegrasi School Exam Center, CBT & Word DOCX Import  
**Tujuan:** Menjadi sumber kebenaran (single source of truth) untuk perencanaan dan pengembangan LMS dengan bantuan AI coding agent

---

# 1. Product Requirements Document (PRD)

## 1.1 Product Overview

LMS (Learning Management System) adalah platform pembelajaran digital untuk institusi pendidikan, sekolah, lembaga kursus, dan program pelatihan.

Sistem menyediakan:

- Manajemen pengguna dan hak akses (RBAC multi-role: Super Admin, Teacher, Student, Parent)
- Manajemen akademik (Tahun Ajaran, Semester, Rombel, Mata Pelajaran, Promosi Kenaikan Kelas)
- Course / kelas pembelajaran & Silabus Bab
- Materi pembelajaran (Rich Content Editor dengan LaTeX KaTeX & Aksara Arab)
- Assignment / tugas & Pengumpulan Berkas
- Quiz kursus & Evaluasi mandiri
- Question Bank Terpusat dengan Ekspor & Impor Naskah Word (.docx) Mandiri & Konverter OMML KaTeX
- School Exam Center 2.0 (PTS, PAS, PAT, US, Tryout, ANBK) dengan Plotting Meja Silang & Plotting Pengawas
- Studio Cetak Administrasi Ujian Resmi (Kartu Peserta 8/A4, Label Meja, Presensi, BAP, Daftar Hadir Pengawas)
- Admin Exam Monitoring Command Center (War Room Real-Time) & Konsol Pengawas Guru (Proctor Console)
- Mesin CBT Siswa Offline-First (Layar Penuh, Single-Flight Finish, Offline Cache, Deterministik CRC32, Strict Integrity Lockout)
- Penilaian Ujian & Koreksi Esai Interaktif (Bobot Dinamis PG/Esai, KKM, Pengesahan Rekap Nilai, Raw CBT Score)
- Gradebook & Normalisasi Katrol Nilai Buku Nilai
- Progress pembelajaran
- Attendance / Presensi
- Discussion & Forum Kelas
- Announcement / Pengumuman Terarah
- Notification / Notifikasi Terpadu
- Calendar / Kalender Akademik & Ujian
- Certificate / Sertifikat Kelulusan
- Reporting / Statistik & Rekapitulasi Rapor
- File management / Manajemen Media & Pembersihan Otomatis
- System settings / Pengaturan Identitas Sekolah & Logo Resmi

## 1.2 Product Goals

### Primary Goals

1. Memusatkan proses pembelajaran dalam satu platform.
2. Memudahkan guru/instruktur membuat dan mengelola pembelajaran.
3. Memudahkan siswa mengikuti materi dan memantau progress.
4. Menyediakan assessment dan pengelolaan nilai.
5. Menyediakan data pembelajaran yang dapat dipantau administrator.
6. Memiliki arsitektur yang mudah dikembangkan menjadi mobile app dan fitur AI.

### Non-Goals untuk MVP

Fitur berikut tidak wajib pada MVP:

- Video conference native
- Marketplace course
- Payment gateway
- AI tutor
- Adaptive learning
- Gamification kompleks
- Social networking
- Microservices
- Multi-region deployment

Fitur tersebut dapat ditambahkan setelah core LMS stabil.

---

# 2. Target Users

## 2.1 Super Admin

Mengelola seluruh sistem.

Kebutuhan:

- User management
- Role & permission
- Academic structure
- Course
- System settings
- Reports
- Audit logs

## 2.2 Admin

Mengelola operasional LMS sesuai permission.

## 2.3 Teacher / Instructor

Kebutuhan:

- Membuat course
- Mengelola materi
- Membuat assignment
- Membuat quiz
- Menilai siswa
- Melihat progress
- Mengelola attendance
- Membuat announcement
- Mengelola discussion

## 2.4 Student

Kebutuhan:

- Melihat course
- Mengakses materi
- Mengikuti lesson
- Mengerjakan assignment
- Mengerjakan quiz
- Melihat nilai
- Melihat progress
- Melihat jadwal
- Mengikuti discussion

## 2.5 Parent / Guardian

Opsional.

Kebutuhan:

- Melihat anak yang terhubung
- Melihat progress
- Melihat nilai
- Melihat attendance
- Melihat pengumuman

---

# 3. Functional Requirements

## 3.1 Authentication

Fitur:

- Login
- Logout
- Refresh session/token
- Forgot password
- Reset password
- Change password
- Email verification jika diperlukan
- Account activation/deactivation
- Session management

Security:

- Password wajib di-hash dengan Argon2id atau bcrypt.
- Password tidak pernah disimpan plaintext.
- Rate limiting untuk login.
- Audit login.
- Token/session harus dapat dicabut.

---

# 3.2 User Management

Admin dapat:

- Create user
- View user
- Update user
- Activate/deactivate user
- Reset password
- Assign role
- Assign teacher/student profile
- Import users
- Export users

Data dasar user:

- ID
- Username
- Email
- Password hash
- Full name
- Phone
- Avatar
- Status
- Last login
- Created at
- Updated at

---

# 3.3 Role & Permission

Role minimum:

- Super Admin
- Admin
- Teacher
- Student
- Parent

Permission berbasis resource/action.

Contoh:

```text
course.view
course.create
course.update
course.delete
course.publish

assignment.view
assignment.create
assignment.grade

quiz.view
quiz.create
quiz.attempt
quiz.grade

report.view
user.manage
```

Jangan hard-code permission ke frontend.

Authorization harus selalu diverifikasi backend.

---

# 3.4 Academic Management

Entitas:

- Academic Year
- Semester
- Program
- Level/Grade
- Class/Rombel
- Subject
- Teacher assignment
- Student enrollment
- Schedule

Contoh struktur:

```text
Academic Year
 └── Semester
      └── Class
           ├── Subject
           ├── Teacher
           └── Students
```

---

# 3.5 Course Management

Course adalah unit utama pembelajaran.

Course memiliki:

- Title
- Code
- Description
- Cover
- Instructor
- Category
- Status
- Visibility
- Start date
- End date
- Passing grade
- Completion rules

Status:

```text
draft
published
archived
```

Course dapat terdiri dari:

```text
Course
 ├── Section
 │    ├── Lesson
 │    ├── Material
 │    ├── Assignment
 │    └── Quiz
 ├── Discussion
 └── Announcement
```

---

# 3.6 Enrollment

Siswa harus terdaftar pada course sebelum mengakses konten privat.

Enrollment memiliki:

- User
- Course
- Status
- Enrolled at
- Completion percentage
- Completed at

Status:

```text
active
completed
suspended
cancelled
```

---

# 3.7 Learning Content

Jenis content:

- Rich text
- PDF
- Document
- Presentation
- Spreadsheet
- Image
- Audio
- Video
- External link
- Embed

Lesson dapat memiliki satu atau beberapa content item.

Content harus memiliki metadata:

- MIME type
- File size
- Storage key
- Original filename
- URL jika external
- Duration jika media

---

# 3.8 Learning Progress

Sistem mencatat progress per enrollment dan lesson.

Minimal:

- Enrollment
- Lesson
- Status
- Progress percentage
- First accessed
- Last accessed
- Completed at
- Time spent

Status:

```text
not_started
in_progress
completed
```

Progress tidak boleh hanya dihitung dari frontend.

Backend adalah sumber kebenaran.

---

# 3.9 Assignment

Teacher dapat:

- Create assignment
- Edit assignment
- Publish assignment
- Set deadline
- Set max score
- Attach files
- Configure submission rules

Student dapat:

- View assignment
- Upload submission
- Add comment
- Submit
- Resubmit jika diizinkan

Submission status:

```text
draft
submitted
late
graded
returned
```

Teacher dapat:

- View submissions
- Grade
- Give feedback
- Return submission
- Re-grade

---

# 3.10 Quiz

Quiz memiliki:

- Title
- Instructions
- Time limit
- Attempt limit
- Passing score
- Start time
- End time
- Question configuration
- Result visibility

Question types:

- multiple_choice
- multiple_answer
- true_false
- short_answer
- essay
- matching
- fill_blank
- numerical

Auto grading digunakan jika question type mendukung.

Essay dapat membutuhkan manual grading.

---

# 3.11 Question Bank

Question bank memungkinkan guru dan sekolah membuat, mengelola, serta menggunakan kembali bank instrumen evaluasi secara terpusat.

Fitur:

- Create question
- Edit question
- Delete question with automatic physical media cleanup (uploads/questions & uploads/audio)
- Duplicate question (penggandaan butir soal instan)
- Question type (multiple_choice, essay)
- Target class/rombel filter (class_id)
- Explanation & feedback pembahasan
- Answer options (A s/d E dengan gambar per opsi)
- Correct answer key
- Math LaTeX / KaTeX rendering ($...$ dan $$...$$) dengan dukungan pustaka rumus lengkap (pecahan, akar, eksponen, matriks, integral, sigma, vektor)
- Tipografi Aksara Arab Otomatis (font Amiri, pembesaran skala 1.25x, isolasi arah baca RTL/BiDi otomatis, penanganan harakat utuh)
- Stimulus multimedia (gambar diagram stimulus dan gambar pilihan jawaban, audio listening)
- Reuse question in quizzes (penautan soal ke kuis kursus)
- Import questions (.docx): Unggah massal butir soal via berkas tunggal Microsoft Word (.docx) berbasis template resmi 2-tabel (Tabel 1: Pilihan Ganda JENIS=1, Tabel 2: Uraian/Esai JENIS=2). Mengeliminasi kebutuhan paket arsip ZIP/Excel yang merepotkan guru. Menyertakan ekstraksi gambar otomatis langsung dari berkas Word, konversi otomatis persamaan matematika Word Equation (OMML) ke LaTeX KaTeX ($...$), konversi tabel bersarang (nested tables) ke Markdown table, jaminan urutan monotonik butir soal (100% presisi sesuai naskah asli), validasi dry-run 3-langkah dengan pratinjau instan, dan batch insert atomik.
- Export questions (.docx): Ekspor seluruh butir soal ke dokumen Microsoft Word (.docx) resmi berbasis template 2-tabel standar sekolah (Tabel 1: Pilihan Ganda JENIS=1 dengan opsi A-E dan kunci jawaban 'v', Tabel 2: Uraian/Esai JENIS=2 dengan jawaban pembahasan). Menggunakan algoritma penelusuran tabel top-level berbasis depth-tracking presisi (mengeliminasi bug kegagalan regex dan benturan namespace), menyisipkan styling tabel resmi (tblPr border tunggal 15302 dxa & gridCol proporsional), embedding gambar stimulus dan opsi ke word/media/ dengan pendaftaran relasi OpenXML yang valid (<w:r><w:drawing>...</w:drawing></w:r>), serta pemutakhiran dinamis [Content_Types].xml (dukungan .jpg/.jpeg/.png). Menghasilkan berkas Word bersih yang 100% round-trip compatible (dapat langsung diimpor kembali ke LMS tanpa error).
- Mode Impor Fleksibel (Append vs Replace): Pilihan mencicil butir soal baru atau menimpa bersih seluruh soal lama dengan pembersihan berkas media yatim otomatis (orphan media cleanup).

Question dapat digunakan oleh beberapa quiz.

Perubahan soal setelah quiz attempt harus tidak merusak histori attempt.

Karena itu, quiz attempt harus menyimpan snapshot atau referensi versi soal yang digunakan.

---

# 3.12 Gradebook

Gradebook menggabungkan:

- Assignment score
- Quiz score
- Manual grade
- Attendance score jika digunakan
- Final grade

Grade calculation harus dapat dikonfigurasi.

Contoh:

```text
Assignments  = 30%
Quiz         = 20%
Final Exam   = 50%
```

Formula:

```text
Final Grade =
(Assignment Average × 30%)
+
(Quiz Average × 20%)
+
(Final Exam × 50%)
```

---

# 3.13 Attendance

Attendance dapat dikelola berdasarkan course/session.

Status:

```text
present
late
excused
sick
absent
```

Guru dapat membuka attendance session.

Student dapat melihat riwayat attendance.

---

# 3.14 Discussion

Fitur:

- Discussion thread
- Reply
- Edit own post
- Delete own post
- Pin
- Lock
- Moderation
- Report

Discussion dapat berada pada:

- Course
- Section
- Lesson

---

# 3.15 Announcement

Scope:

- Global
- Academic
- Class
- Course

Announcement memiliki:

- Title
- Content
- Author
- Publish date
- Expiration date
- Status

---

# 3.16 Notification

Notification dapat berasal dari:

- New assignment
- Assignment deadline
- Assignment graded
- New quiz
- Quiz result
- Announcement
- Course enrollment
- Discussion reply
- System event

Notification harus memiliki read/unread state.

---

# 3.17 Calendar

Calendar menampilkan:

- Schedule
- Assignment deadline
- Quiz
- Exam
- Event
- Announcement

Event dapat memiliki:

- Title
- Description
- Start
- End
- Location/URL
- Related entity

---

# 3.18 Certificate

Certificate diberikan berdasarkan completion rule.

Contoh:

```text
Course completed
AND
Final grade >= passing grade
```

Certificate:

- Certificate number
- Student
- Course
- Issue date
- Verification token
- QR code
- Status

Verification endpoint harus dapat memverifikasi certificate tanpa login.

---

# 3.19 Reporting

Admin:

- User statistics
- Course statistics
- Enrollment
- Completion
- Activity
- Attendance
- Grade

Teacher:

- Course progress
- Student progress
- Assignment submission
- Quiz results
- Grade distribution

Student:

- Personal progress
- Grades
- Attendance
- Certificates

---

# 3.20 File Management

Storage abstraction wajib digunakan.

Application tidak boleh bergantung langsung pada filesystem lokal.

Interface:

```text
Storage
 ├── LocalStorage
 ├── S3Storage
 └── CompatibleObjectStorage
```

File metadata disimpan di database.

File binary disimpan di object storage/filesystem.

---

# 3.21 Audit Log

Audit log mencatat aktivitas penting:

- Login
- Logout
- User creation
- Role change
- Course publish
- Grade change
- Assignment grading
- Quiz changes
- Permission changes
- System settings

Minimal:

```text
actor
action
resource
resource_id
metadata
ip
user_agent
created_at
```

---

# 3.22 School Exam Center 2.0 & Computer-Based Test (CBT)

School Exam Center 2.0 adalah sub-sistem terintegrasi institusional sekolah untuk merancang, mengorganisasi, mengawasi, dan mengevaluasi ujian formal berskala besar (Penilaian Tengah Semester/PTS, Penilaian Akhir Semester/PAS, Penilaian Akhir Tahun/PAT, Ujian Sekolah/US, Tryout, dan Simulasi ANBK).

Sub-sistem ini beroperasi dengan **6 Pilar Utama**:

### 1. Perancangan Jadwal & Konfigurasi Bobot Nilai
- **Struktur Induk Event:** Mewadahi seluruh rangkaian pekan ujian per Tahun Ajaran dan Semester aktif dengan pendaftaran rombel lintas jenjang.
- **Jadwal per Mata Pelajaran:** Pengaturan tanggal pelaksanaan, jam mulai-selesai, durasi total, dan penautan Bank Soal riil (`bank_soal_id`).
- **Durasi Minimal Pengerjaan (Anti-Submit Cepat):** Kunci keamanan submit CBT (default 35 menit). Siswa tidak dapat mengumpulkan ujian sebelum durasi minimal tercapai.
- **Konfigurasi Bobot Dinamis & KKM:** Passing Grade KKM (default 75), bobot Pilihan Ganda (`mc_weight`), dan bobot Esai (`essay_weight`) yang langsung terintegrasi ke kalkulasi nilai akhir otomatis.
- **Opsi CBT:** Sakelar pengacakan urutan butir soal, pengacakan opsi jawaban A-E, dan peninjauan lembar jawaban pasca-ujian.

### 2. Plotting Meja Siswa Silang Rombel (Interleaved Seat Assignment)
- **Distribusi Kursi Interleaved:** Algoritma penataan kursi selang-seling rombel otomatis (misal: Siswa Kelas 7A berselang-seling dengan 7B) untuk meminimalkan potensi kecurangan di laboratorium komputer.
- **Penomoran Meja Urut 1..N:** Penomoran meja peserta berurutan per ruangan dan sesi tanpa tabrakan kursi.
- **Fleksibilitas Operasional:** Fitur alokasi manual, pemindahan nomor meja perorangan, pelepasan nomor meja, dan reset meja aman (tanpa menghapus data penugasan pengawas atau jadwal ujian).
- **Aktivasi Ruang & Sesi Riil:** Otomatis mendeteksi dan mengaktifkan ruangan serta sesi waktu yang terisi siswa.

### 3. Plotting Guru Pengawas Ruangan Mandiri
- **Tab Mandiri Terdedikasi:** Pemisahan ke tab pengawasan dengan daftar tabel yang ringkas dan bebas kartu redundan.
- **Penyaringan Ruangan & Sesi Terisi:** Daftar ruangan dan sesi yang ditampilkan murni hanya ruangan/sesi yang telah memiliki alokasi siswa, mencegah panitia menugaskan guru pada ruangan lab kosong.
- **Toolbar Filter Presisi:** Filter berdasarkan Ruang Lab, Sesi Waktu, dan Rombel Kelas.
- **Penugasan Cepat:** Penugasan guru pengawas satuan dan penugasan massal via *checkbox batch assign* untuk banyak ruang dan sesi sekaligus.
- **Ketahanan Relasional:** Data guru pengawas tersimpan di tabel kontrol ruangan (`exam_schedule_rooms`) dan tetap aman saat alokasi meja siswa direset ulang.

### 4. Studio Cetak Administrasi Ujian Resmi
- **Rute Khusus & Sidebar Mandiri:** Akses langsung via `/admin/exam-center/print` untuk efisiensi operasional panitia ujian.
- **5 Dokumen Administrasi Standar Sekolah:**
  1. *Kartu Peserta Ujian Sepekan:* Layout presisi 8 kartu per lembar A4 hemat kertas, memuat foto profil, barcode/QR token, jadwal sepekan, dan tanda tangan kepala sekolah.
  2. *Label Meja Peserta:* Format tempel meja laboratorium lengkap dengan barcode nomor peserta dan identitas rombel.
  3. *Daftar Presensi Peserta:* Format kehadiran per ruangan dan sesi dengan tanda tangan zig-zag resmi.
  4. *Berita Acara Pelaksanaan (BAP):* Catatan integritas ruang ujian, jumlah hadir/absen, catatan insiden, dan tanda tangan pengawas.
  5. *Daftar Hadir Pengawas Sepekan:* Rekapitulasi absensi guru pengawas selama pekan ujian berlangsung.
- **Browser Native Vector Print Engine:** Menggunakan print CSS tingkat lanjut tanpa dependensi library eksternal, menghasilkan cetakan PDF tajam berbasis vektor anti-geser.

### 5. War Room Monitoring Real-Time & Konsol Pengawas Guru
- **Admin Exam Monitoring (Command Center):** Pusat pemantauan real-time panitia di `/admin/exam-monitoring` dengan deteksi zero-click event aktif, filter cerdas mapel hari ini, pemurnian dropdown master ruangan/sesi, rilis token fleksibel (per ruangan, per mapel, atau serentak), 5 kartu metrik real-time, live datatable siswa, dan auto-sync latar belakang.
- **Guru Proctor Console:** Antarmuka guru pengawas di `/teacher/proctor-monitoring` dengan pembatasan penugasan tanggal hari ini, visibilitas dinamis, dan denah meja interaktif.
- **Intervensi Panitia & Pengawas:** Fitur *Reset Login* untuk siswa yang mengalami pemadaman listrik/pergantian perangkat, *Buka Kunci Pelanggaran* (Strict Integrity Unlock), *Force Submit*, dan *Reset Total Sesi*.
- **Sinkronisasi BAP Digital & Safety Confirmation:** Pengawas dapat memasukkan catatan kejadian dan mengesahkan BAP digital dengan dialog verifikasi pre-flight aman yang mencegah pengesahan sebelum seluruh siswa menyelesaikan ujian.

### 6. Mesin CBT Siswa Offline-First & Konsol Integritas
- **Portal Siswa Layar Penuh (Kiosk-like Experience):** `StudentExamWorkspaceView` berjalan dalam mode layar penuh mulus tanpa bilah navigasi yang mengganggu konsentrasi siswa.
- **Single-Flight Atomic Finish:** Pengumpulan jawaban menggunakan endpoint tunggal atomik `POST /finish` yang membawa seluruh jawaban final, mengeliminasi latensi ganda dan risiko jawaban hilang saat koneksi tersendat.
- **Preloading Media & Offline CacheStorage:** Seluruh gambar stimulus, audio soal, dan gambar pilihan jawaban di-cache ke `CacheStorage` browser saat lembar soal dibuka, memastikan soal tetap tampil sempurna meski koneksi internet terputus.
- **Pengacakan Deterministik CRC32:** Pengacakan urutan butir soal dan opsi jawaban menggunakan benih `CRC32(attempt_id)`, menjamin naskah unik antar siswa namun 100% konsisten saat halaman dimuat ulang (*refresh*), serta pemisahan blok soal PG (1..N) dan Esai di bagian akhir.
- **Strict Integrity Lockout:** Deteksi pelanggaran keluar tab/jendela browser yang membekukan layar pengerjaan secara total tanpa tombol tutup mandiri, mewajibkan verifikasi dan pembukaan kunci oleh guru pengawas di konsol proctor.

### 7. Penilaian Ujian & Koreksi Esai Interaktif
- **Halaman Penilaian Mandiri (`ExamGradingView.vue`):** Akses rute `/admin/exam-grading` dengan filter hierarkis Event -> Rombel -> Mapel.
- **Skoring Otomatis PG:** Penilaian otomatis langsung terhitung berdasarkan kunci jawaban asli dengan pemetaan presisi terhadap posisi acak siswa.
- **Studio Koreksi Esai Cepat:** Modal koreksi interaktif dengan tombol skor preset (0, 25, 50, 75, 100), catatan masukan korektor, serta tombol navigasi *Simpan & Lanjut ke Siswa Berikutnya*.
- **Pengesahan Rekapitulasi Nilai:** Mekanisme penguncian hasil ujian (`is_grades_recapitulated = true`) yang mensyaratkan seluruh butir esai telah selesai dinilai (`needs_grading_count = 0`).
- **Prinsip Nilai Murni (Raw CBT Score):** Nilai pada modul Exam Center selalu dijaga otentik sebagai skor murni pengerjaan (*raw score*). Fitur normalisasi dan katrol nilai (Score Curve Normalization) dialokasikan pada modul Buku Nilai (Gradebook) saat mengimpor nilai sumatif ujian ke rapor kelas.

---

# 4. Non-Functional Requirements

## Performance

Target awal:

- API p95 < 500 ms untuk operasi normal.
- Halaman dashboard < 2 detik pada koneksi normal.
- Pagination untuk list besar.
- Database query harus menggunakan index yang sesuai.
- Hindari N+1 queries.

## Scalability

Arsitektur harus dapat berkembang dari:

```text
1 institution
→ 10 institutions
→ 100 institutions
```

tanpa redesign total.

## Security

Wajib:

- TLS/HTTPS
- Password hashing
- RBAC
- Backend authorization
- Input validation
- Output encoding
- SQL parameterization
- CSRF protection jika memakai cookie auth
- CORS policy
- Rate limiting
- File validation
- Audit log
- Secure headers

## Reliability

- Database backup
- Transaction untuk operasi penting
- Error logging
- Health check
- Graceful shutdown
- Migration system

## Accessibility

Target minimal:

- Keyboard navigation
- Semantic HTML
- Form labels
- Contrast yang memadai
- Accessible error message

---

# 5. Database Design

## 5.1 Database Recommendation

Default:

```text
PostgreSQL
```

Alasan:

- Relational integrity
- Transaction
- JSONB
- Indexing
- Mature ecosystem
- Suitable untuk LMS
- Mudah dikembangkan

Development dapat menggunakan PostgreSQL melalui Docker.

---

# 5.2 Database Conventions

Gunakan:

- UUID atau UUIDv7 sebagai primary key.
- `created_at`
- `updated_at`
- UTC untuk timestamp.
- Foreign key.
- Unique constraint.
- Check constraint jika diperlukan.
- Kebijakan Penghapusan (Hard Delete Terstandar): Seluruh entitas dalam sistem (pengguna, tahun ajaran, semester, rombel kelas, mata pelajaran, kursus, modul silabus, materi, asesmen tugas/kuis) dipatenkan menggunakan Hard Delete permanen (`DELETE FROM ...`) dengan relasi `ON DELETE CASCADE` atau `ON DELETE SET NULL`. Soft delete ditiadakan agar tidak menimbulkan benturan konstrain unik (seperti email, username, NIP, NISN, kode mapel, atau kombinasi subject-class) ketika entitas dibuat kembali secara bersih.

Nama tabel:

```text
snake_case
```

Contoh:

```text
users
roles
courses
course_sections
lessons
assignments
```

---

# 5.3 Core Tables

## users

```text
id UUID PK
username VARCHAR UNIQUE
email VARCHAR UNIQUE
password_hash TEXT
full_name VARCHAR
phone VARCHAR
avatar_url TEXT
status VARCHAR
email_verified_at TIMESTAMP NULL
last_login_at TIMESTAMP NULL
created_at TIMESTAMP
updated_at TIMESTAMP
```

## roles

```text
id UUID PK
name VARCHAR UNIQUE
description TEXT
created_at TIMESTAMP
updated_at TIMESTAMP
```

## permissions

```text
id UUID PK
name VARCHAR UNIQUE
description TEXT
created_at TIMESTAMP
updated_at TIMESTAMP
```

## user_roles

```text
user_id UUID FK users.id
role_id UUID FK roles.id
PRIMARY KEY(user_id, role_id)
```

## role_permissions

```text
role_id UUID FK roles.id
permission_id UUID FK permissions.id
PRIMARY KEY(role_id, permission_id)
```

---

# 5.4 User Profiles

## student_profiles

```text
id UUID PK
user_id UUID UNIQUE FK users.id
student_number VARCHAR UNIQUE
birth_date DATE NULL
gender VARCHAR NULL
address TEXT NULL
created_at TIMESTAMP
updated_at TIMESTAMP
```

## teacher_profiles

```text
id UUID PK
user_id UUID UNIQUE FK users.id
employee_number VARCHAR UNIQUE
bio TEXT NULL
created_at TIMESTAMP
updated_at TIMESTAMP
```

## parent_profiles

```text
id UUID PK
user_id UUID UNIQUE FK users.id
created_at TIMESTAMP
updated_at TIMESTAMP
```

## parent_student

```text
parent_id UUID FK parent_profiles.id
student_id UUID FK student_profiles.id
relationship VARCHAR
PRIMARY KEY(parent_id, student_id)
```

---

# 5.5 Academic Tables

## academic_years

```text
id UUID PK
name VARCHAR
start_date DATE
end_date DATE
status VARCHAR
created_at TIMESTAMP
updated_at TIMESTAMP
```

## semesters

```text
id UUID PK
academic_year_id UUID FK academic_years.id
name VARCHAR
start_date DATE
end_date DATE
status VARCHAR
created_at TIMESTAMP
updated_at TIMESTAMP
```

## programs

```text
id UUID PK
name VARCHAR
code VARCHAR UNIQUE
description TEXT
created_at TIMESTAMP
updated_at TIMESTAMP
```

## grades

```text
id UUID PK
name VARCHAR
level INTEGER
created_at TIMESTAMP
updated_at TIMESTAMP
```

## classes

```text
id UUID PK
academic_year_id UUID FK academic_years.id
grade_id UUID FK grades.id
program_id UUID NULL FK programs.id
name VARCHAR
code VARCHAR UNIQUE
created_at TIMESTAMP
updated_at TIMESTAMP
```

## subjects

```text
id UUID PK
code VARCHAR UNIQUE
name VARCHAR
description TEXT
created_at TIMESTAMP
updated_at TIMESTAMP
```

## class_students

```text
class_id UUID FK classes.id
student_id UUID FK student_profiles.id
joined_at TIMESTAMP
status VARCHAR
PRIMARY KEY(class_id, student_id)
```

## subject_teachers

```text
subject_id UUID FK subjects.id
teacher_id UUID FK teacher_profiles.id
class_id UUID FK classes.id
PRIMARY KEY(subject_id, teacher_id, class_id)
```

---

# 5.6 Course Tables

## courses

```text
id UUID PK
code VARCHAR UNIQUE
title VARCHAR
description TEXT
cover_url TEXT NULL
status VARCHAR
visibility VARCHAR
start_at TIMESTAMP NULL
end_at TIMESTAMP NULL
passing_grade NUMERIC
created_by UUID FK users.id
created_at TIMESTAMP
updated_at TIMESTAMP
```

## course_instructors

```text
course_id UUID FK courses.id
user_id UUID FK users.id
role VARCHAR
PRIMARY KEY(course_id, user_id)
```

## course_sections

```text
id UUID PK
course_id UUID FK courses.id
title VARCHAR
description TEXT
position INTEGER
created_at TIMESTAMP
updated_at TIMESTAMP
```

## lessons

```text
id UUID PK
section_id UUID FK course_sections.id
title VARCHAR
description TEXT
position INTEGER
is_required BOOLEAN
estimated_minutes INTEGER
status VARCHAR
created_at TIMESTAMP
updated_at TIMESTAMP
```

---

# 5.7 Enrollment

## enrollments

```text
id UUID PK
course_id UUID FK courses.id
student_id UUID FK student_profiles.id
status VARCHAR
enrolled_at TIMESTAMP
completed_at TIMESTAMP NULL
created_at TIMESTAMP
updated_at TIMESTAMP

UNIQUE(course_id, student_id)
```

---

# 5.8 Content Tables

## content_items

```text
id UUID PK
lesson_id UUID FK lessons.id
type VARCHAR
title VARCHAR
body TEXT NULL
position INTEGER
is_required BOOLEAN
created_at TIMESTAMP
updated_at TIMESTAMP
```

`type`:

```text
rich_text
file
video
audio
image
external_link
embed
```

## files

```text
id UUID PK
uploaded_by UUID FK users.id
storage_provider VARCHAR
storage_key TEXT
original_name VARCHAR
mime_type VARCHAR
size_bytes BIGINT
checksum VARCHAR NULL
created_at TIMESTAMP
```

## content_files

```text
content_item_id UUID FK content_items.id
file_id UUID FK files.id
PRIMARY KEY(content_item_id, file_id)
```

---

# 5.9 Progress

## lesson_progress

```text
id UUID PK
enrollment_id UUID FK enrollments.id
lesson_id UUID FK lessons.id
status VARCHAR
progress_percent NUMERIC
time_spent_seconds BIGINT
first_accessed_at TIMESTAMP NULL
last_accessed_at TIMESTAMP NULL
completed_at TIMESTAMP NULL
created_at TIMESTAMP
updated_at TIMESTAMP

UNIQUE(enrollment_id, lesson_id)
```

---

# 5.10 Assignment

## assignments

```text
id UUID PK
course_id UUID FK courses.id
section_id UUID NULL FK course_sections.id
title VARCHAR
description TEXT
instructions TEXT
max_score NUMERIC
due_at TIMESTAMP NULL
allow_late_submission BOOLEAN
allow_resubmission BOOLEAN
status VARCHAR
created_by UUID FK users.id
created_at TIMESTAMP
updated_at TIMESTAMP
```

## assignment_submissions

```text
id UUID PK
assignment_id UUID FK assignments.id
student_id UUID FK student_profiles.id
status VARCHAR
submitted_at TIMESTAMP NULL
score NUMERIC NULL
feedback TEXT NULL
graded_by UUID NULL FK users.id
graded_at TIMESTAMP NULL
created_at TIMESTAMP
updated_at TIMESTAMP

UNIQUE(assignment_id, student_id)
```

## submission_files

```text
submission_id UUID FK assignment_submissions.id
file_id UUID FK files.id
PRIMARY KEY(submission_id, file_id)
```

---

# 5.11 Question Bank

## question_banks

```text
id UUID PK
course_id UUID NULL FK courses.id
name VARCHAR
description TEXT
created_by UUID FK users.id
created_at TIMESTAMP
updated_at TIMESTAMP
```

## questions

```text
id UUID PK
question_bank_id UUID FK question_banks.id
type VARCHAR
question_text TEXT
explanation TEXT NULL
difficulty VARCHAR NULL
default_points NUMERIC
version INTEGER
status VARCHAR
created_by UUID FK users.id
created_at TIMESTAMP
updated_at TIMESTAMP
```

## question_options

```text
id UUID PK
question_id UUID FK questions.id
option_text TEXT
position INTEGER
is_correct BOOLEAN
created_at TIMESTAMP
```

Untuk soal yang membutuhkan struktur jawaban khusus, gunakan kolom `answer_data JSONB` pada `questions`.

---

# 5.12 Quiz

## quizzes

```text
id UUID PK
course_id UUID FK courses.id
section_id UUID NULL FK course_sections.id
title VARCHAR
description TEXT
instructions TEXT
time_limit_seconds INTEGER NULL
attempt_limit INTEGER
passing_score NUMERIC
start_at TIMESTAMP NULL
end_at TIMESTAMP NULL
shuffle_questions BOOLEAN
shuffle_options BOOLEAN
show_result BOOLEAN
status VARCHAR
created_by UUID FK users.id
created_at TIMESTAMP
updated_at TIMESTAMP
```

## quiz_questions

```text
id UUID PK
quiz_id UUID FK quizzes.id
question_id UUID FK questions.id
position INTEGER
points NUMERIC
question_snapshot JSONB
created_at TIMESTAMP

UNIQUE(quiz_id, position)
```

`question_snapshot` digunakan agar histori quiz tidak berubah ketika question bank diedit.

## quiz_attempts

```text
id UUID PK
quiz_id UUID FK quizzes.id
student_id UUID FK student_profiles.id
attempt_number INTEGER
status VARCHAR
started_at TIMESTAMP
submitted_at TIMESTAMP NULL
score NUMERIC NULL
percentage NUMERIC NULL
passed BOOLEAN NULL
created_at TIMESTAMP
updated_at TIMESTAMP

UNIQUE(quiz_id, student_id, attempt_number)
```

## quiz_answers

```text
id UUID PK
attempt_id UUID FK quiz_attempts.id
quiz_question_id UUID FK quiz_questions.id
answer_data JSONB
is_correct BOOLEAN NULL
score NUMERIC NULL
graded_at TIMESTAMP NULL
graded_by UUID NULL FK users.id
created_at TIMESTAMP
updated_at TIMESTAMP

UNIQUE(attempt_id, quiz_question_id)
```

---

# 5.13 Gradebook

## grade_items

```text
id UUID PK
course_id UUID FK courses.id
source_type VARCHAR
source_id UUID NULL
title VARCHAR
weight NUMERIC
max_score NUMERIC
created_at TIMESTAMP
updated_at TIMESTAMP
```

`source_type`:

```text
assignment
quiz
manual
```

## grades

```text
id UUID PK
grade_item_id UUID FK grade_items.id
student_id UUID FK student_profiles.id
score NUMERIC
feedback TEXT NULL
graded_by UUID FK users.id
graded_at TIMESTAMP
created_at TIMESTAMP
updated_at TIMESTAMP

UNIQUE(grade_item_id, student_id)
```

---

# 5.14 Attendance

## attendance_sessions

```text
id UUID PK
course_id UUID FK courses.id
title VARCHAR
session_date DATE
start_at TIMESTAMP
end_at TIMESTAMP
created_by UUID FK users.id
created_at TIMESTAMP
```

## attendance_records

```text
id UUID PK
session_id UUID FK attendance_sessions.id
student_id UUID FK student_profiles.id
status VARCHAR
note TEXT NULL
recorded_by UUID FK users.id
created_at TIMESTAMP
updated_at TIMESTAMP

UNIQUE(session_id, student_id)
```

---

# 5.15 Discussion

## discussion_threads

```text
id UUID PK
course_id UUID FK courses.id
lesson_id UUID NULL FK lessons.id
title VARCHAR
created_by UUID FK users.id
is_pinned BOOLEAN
is_locked BOOLEAN
created_at TIMESTAMP
updated_at TIMESTAMP
```

## discussion_posts

```text
id UUID PK
thread_id UUID FK discussion_threads.id
parent_id UUID NULL FK discussion_posts.id
author_id UUID FK users.id
body TEXT
created_at TIMESTAMP
updated_at TIMESTAMP
deleted_at TIMESTAMP NULL
```

---

# 5.16 Announcement

## announcements

```text
id UUID PK
title VARCHAR
body TEXT
scope_type VARCHAR
scope_id UUID NULL
created_by UUID FK users.id
publish_at TIMESTAMP
expires_at TIMESTAMP NULL
status VARCHAR
created_at TIMESTAMP
updated_at TIMESTAMP
```

---

# 5.17 Notifications

## notifications

```text
id UUID PK
user_id UUID FK users.id
type VARCHAR
title VARCHAR
message TEXT
data JSONB NULL
read_at TIMESTAMP NULL
created_at TIMESTAMP
```

Index:

```text
(user_id, read_at)
(user_id, created_at)
```

---

# 5.18 Calendar

## calendar_events

```text
id UUID PK
title VARCHAR
description TEXT
event_type VARCHAR
start_at TIMESTAMP
end_at TIMESTAMP
location TEXT NULL
url TEXT NULL
created_by UUID FK users.id
scope_type VARCHAR
scope_id UUID NULL
created_at TIMESTAMP
updated_at TIMESTAMP
```

---

# 5.19 Certificates

## certificates

```text
id UUID PK
certificate_number VARCHAR UNIQUE
student_id UUID FK student_profiles.id
course_id UUID FK courses.id
final_score NUMERIC NULL
issued_at TIMESTAMP
verification_token VARCHAR UNIQUE
status VARCHAR
created_at TIMESTAMP
```

---

# 5.20 Audit Logs

## audit_logs

```text
id UUID PK
actor_id UUID NULL FK users.id
action VARCHAR
resource_type VARCHAR
resource_id UUID NULL
metadata JSONB NULL
ip_address INET NULL
user_agent TEXT NULL
created_at TIMESTAMP
```

Audit log sebaiknya append-only.

---

# 5.21 School Exam Center Tables

## exam_rooms
Master ruangan laboratorium/kelas untuk pelaksanaan ujian sekolah terpusat.

```text
id UUID PK DEFAULT gen_random_uuid()
name VARCHAR(100) NOT NULL
room_code VARCHAR(30) NOT NULL UNIQUE
capacity INT NOT NULL DEFAULT 36
location VARCHAR(150)
description TEXT
is_active BOOLEAN NOT NULL DEFAULT true
created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
```

## exam_sessions
Master sesi waktu pelaksanaan per hari (contoh: Sesi 1: 07.30 - 09.30).

```text
id UUID PK DEFAULT gen_random_uuid()
name VARCHAR(100) NOT NULL
session_code VARCHAR(30) NOT NULL UNIQUE
start_time VARCHAR(10) NOT NULL
end_time VARCHAR(10) NOT NULL
description TEXT
created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
```

## exam_events
Induk rangkaian kegiatan ujian formal (PTS, PAS, PAT, US, Tryout, ANBK) berlaku lintas rombel.

```text
id UUID PK DEFAULT gen_random_uuid()
academic_year_id UUID NOT NULL FK academic_years.id ON DELETE CASCADE
semester_id UUID NOT NULL FK semesters.id ON DELETE CASCADE
title VARCHAR(150) NOT NULL
exam_type VARCHAR(20) NOT NULL DEFAULT 'pas' CHECK (pts, pas, pat, us, tryout, anbk)
start_date DATE NOT NULL
end_date DATE NOT NULL
status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (draft, ready, active, ongoing, completed, archived)
description TEXT
created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
```

## exam_event_classes
Rombel kelas yang didaftarkan mengikuti induk kegiatan ujian.

```text
event_id UUID NOT NULL FK exam_events.id ON DELETE CASCADE
class_id UUID NOT NULL FK classes.id ON DELETE CASCADE
created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
PRIMARY KEY (event_id, class_id)
```

## exam_event_allocations
Alokasi tetap meja peserta per event (ruangan, sesi, nomor meja 1..N) berlaku sepekan penuh.

```text
id UUID PK DEFAULT gen_random_uuid()
event_id UUID NOT NULL FK exam_events.id ON DELETE CASCADE
student_id UUID NOT NULL FK student_profiles.id ON DELETE CASCADE
room_id UUID NOT NULL FK exam_rooms.id ON DELETE CASCADE
session_id UUID NOT NULL FK exam_sessions.id ON DELETE CASCADE
seat_number INT NOT NULL
notes TEXT
created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
UNIQUE (event_id, student_id)
UNIQUE (event_id, room_id, session_id, seat_number)
```

## exam_schedules
Jadwal mata pelajaran di dalam event yang menautkan Bank Soal guru riil dan konfigurasi bobot.

```text
id UUID PK DEFAULT gen_random_uuid()
event_id UUID NOT NULL FK exam_events.id ON DELETE CASCADE
subject_id UUID NOT NULL FK subjects.id ON DELETE CASCADE
bank_soal_id UUID NULL FK question_banks.id ON DELETE SET NULL
exam_date DATE NOT NULL
start_time VARCHAR(10) NOT NULL
end_time VARCHAR(10) NOT NULL
duration_minutes INT NOT NULL DEFAULT 90
min_duration_minutes INT NOT NULL DEFAULT 35
passing_grade NUMERIC(5,2) NOT NULL DEFAULT 75.00
mc_weight NUMERIC(5,2) NOT NULL DEFAULT 100.00
essay_weight NUMERIC(5,2) NOT NULL DEFAULT 0.00
randomize_questions BOOLEAN NOT NULL DEFAULT true
randomize_options BOOLEAN NOT NULL DEFAULT true
allow_student_review BOOLEAN NOT NULL DEFAULT false
status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (draft, scheduled, ready, ongoing, completed, archived)
instructions TEXT
is_grades_recapitulated BOOLEAN NOT NULL DEFAULT false
grades_recapitulated_at TIMESTAMPTZ NULL
recapitulated_by_user_id UUID NULL FK users.id ON DELETE SET NULL
created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
```

## exam_schedule_classes
Rombel sasaran spesifik untuk masing-masing jadwal mata pelajaran.

```text
schedule_id UUID NOT NULL FK exam_schedules.id ON DELETE CASCADE
class_id UUID NOT NULL FK classes.id ON DELETE CASCADE
created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
PRIMARY KEY (schedule_id, class_id)
```

## exam_schedule_rooms
Kontrol ruangan, sesi, penugasan guru pengawas, token 6 huruf unik, dan berita acara pelaksanaan (BAP) digital.

```text
id UUID PK DEFAULT gen_random_uuid()
schedule_id UUID NOT NULL FK exam_schedules.id ON DELETE CASCADE
room_id UUID NOT NULL FK exam_rooms.id ON DELETE CASCADE
session_id UUID NOT NULL FK exam_sessions.id ON DELETE CASCADE
proctor_teacher_id UUID NULL FK teacher_profiles.id ON DELETE SET NULL
room_token VARCHAR(20) NOT NULL
is_token_released BOOLEAN NOT NULL DEFAULT false
token_released_at TIMESTAMPTZ NULL
room_status VARCHAR(20) NOT NULL DEFAULT 'standby' CHECK (standby, in_progress, completed, closed)
bap_notes TEXT NULL
bap_signed_at TIMESTAMPTZ NULL
created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
UNIQUE (schedule_id, room_id, session_id)
```

## student_exam_attempts
Lembar kerja pengerjaan CBT siswa, catatan sisa waktu, skoring otomatis PG, koreksi esai, dan data audit sesi.

```text
id UUID PK DEFAULT gen_random_uuid()
schedule_id UUID NOT NULL FK exam_schedules.id ON DELETE CASCADE
student_id UUID NOT NULL FK student_profiles.id ON DELETE CASCADE
room_id UUID NOT NULL FK exam_rooms.id ON DELETE CASCADE
session_id UUID NOT NULL FK exam_sessions.id ON DELETE CASCADE
attendance_status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (pending, present, absent, sick, permit, excused)
attempt_status VARCHAR(20) NOT NULL DEFAULT 'not_started' CHECK (not_started, in_progress, locked_disconnect, submitted, terminated, disqualified)
remaining_seconds INT NOT NULL DEFAULT 5400
total_questions INT NOT NULL DEFAULT 0
total_answered INT NOT NULL DEFAULT 0
mc_correct_count INT NOT NULL DEFAULT 0
mc_incorrect_count INT NOT NULL DEFAULT 0
mc_unanswered_count INT NOT NULL DEFAULT 0
mc_score NUMERIC(5,2) NOT NULL DEFAULT 0.00
essay_score NUMERIC(5,2) NOT NULL DEFAULT 0.00
raw_score NUMERIC(5,2) NOT NULL DEFAULT 0.00
final_score NUMERIC(5,2) NOT NULL DEFAULT 0.00
is_passed BOOLEAN NOT NULL DEFAULT false
started_at TIMESTAMPTZ NULL
finished_at TIMESTAMPTZ NULL
submitted_at TIMESTAMPTZ NULL
student_answers JSONB NULL
ip_address VARCHAR(45) NULL
user_agent TEXT NULL
device_session_token VARCHAR(100) NULL
device_fingerprint VARCHAR(150) NULL
notes TEXT NULL
proctor_action_notes TEXT NULL
created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
UNIQUE (schedule_id, student_id)
```

---

# 6. Logical ERD

```text
users
 ├── user_roles ── roles ── role_permissions ── permissions
 │
 ├── student_profiles
 │       ├── enrollments ── courses
 │       ├── lesson_progress ── lessons
 │       ├── assignment_submissions ── assignments
 │       ├── quiz_attempts ── quizzes
 │       ├── grades
 │       ├── attendance_records
 │       ├── certificates
 │       ├── exam_event_allocations ── exam_events
 │       └── student_exam_attempts ── exam_schedules
 │
 ├── teacher_profiles
 │       ├── course_instructors ── courses
 │       └── exam_schedule_rooms (sebagai pengawas bertugas)
 │
 └── parent_profiles
         └── parent_student ── student_profiles

academic_years
 └── semesters
       └── exam_events
             ├── exam_event_classes ── classes
             ├── exam_event_allocations ── student_profiles & exam_rooms & exam_sessions
             └── exam_schedules ── subjects & question_banks
                   ├── exam_schedule_classes ── classes
                   ├── exam_schedule_rooms ── exam_rooms & exam_sessions & teacher_profiles
                   └── student_exam_attempts ── student_profiles & exam_rooms & exam_sessions

courses
 ├── course_sections
 │      └── lessons
 │            └── content_items
 │                   └── content_files ── files
 │
 ├── assignments
 │      └── assignment_submissions
 │
 ├── quizzes
 │      ├── quiz_questions ── questions
 │      └── quiz_attempts
 │             └── quiz_answers
 │
 ├── question_banks
 │      └── questions
 │             └── question_options
 ├── grade_items
 ├── attendance_sessions
 └── discussion_threads
        └── discussion_posts
```

---

# 7. Database Index Strategy

Index minimum:

```text
users.email
users.username

courses.code
courses.status

enrollments.course_id
enrollments.student_id
enrollments(course_id, student_id)

lessons.section_id
content_items.lesson_id

lesson_progress.enrollment_id
lesson_progress.lesson_id

assignments.course_id
assignments.due_at

assignment_submissions.assignment_id
assignment_submissions.student_id

quizzes.course_id
quiz_attempts.quiz_id
quiz_attempts.student_id

questions.question_bank_id

grades.grade_item_id
grades.student_id

attendance_records.session_id
attendance_records.student_id

notifications.user_id
notifications(user_id, read_at)

audit_logs.actor_id
audit_logs(resource_type, resource_id)
```

---

# 8. Technical Architecture

## 8.1 Recommended Architecture

Gunakan **modular monolith** terlebih dahulu.

```text
                 ┌────────────────────┐
                 │     Web Client     │
                 │  Vue / TypeScript  │
                 └─────────┬──────────┘
                           │ HTTPS
                           ▼
                 ┌────────────────────┐
                 │     Reverse Proxy │
                 │       Nginx       │
                 └─────────┬──────────┘
                           │
                           ▼
              ┌─────────────────────────┐
              │      LMS Backend        │
              │       Go API            │
              │                         │
              │ Auth                    │
              │ Users                   │
              │ Academic                │
              │ Courses                 │
              │ Learning                │
              │ Assignment              │
              │ Quiz                    │
              │ Gradebook               │
              │ Attendance              │
              │ Discussion              │
              │ Notification            │
              │ Reporting               │
              └───────┬─────────┬───────┘
                      │         │
             ┌────────▼───┐   ┌─▼─────────────┐
             │ PostgreSQL │   │ Object Storage │
             │            │   │ Files/Media    │
             └────────────┘   └───────────────┘
```

---

# 9. Backend

## Recommendation

```text
Language: Go
API: REST
Database: PostgreSQL
Cache: Redis (optional initially)
Queue: Redis / PostgreSQL-backed job queue
Storage: S3-compatible object storage
```

Go backend dipilih untuk:

- Performance
- Low memory overhead
- Strong typing
- Concurrency
- Simple deployment
- Good API ecosystem

---

# 10. Backend Architecture

Gunakan clean/modular architecture.

```text
backend/
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── auth/
│   ├── users/
│   ├── roles/
│   ├── academic/
│   ├── courses/
│   ├── enrollment/
│   ├── learning/
│   ├── assignments/
│   ├── questions/
│   ├── quizzes/
│   ├── grades/
│   ├── attendance/
│   ├── discussions/
│   ├── announcements/
│   ├── notifications/
│   ├── calendar/
│   ├── certificates/
│   ├── reports/
│   ├── files/
│   └── audit/
│
├── pkg/
│   ├── database/
│   ├── logger/
│   ├── validator/
│   ├── storage/
│   └── http/
│
├── migrations/
├── configs/
└── tests/
```

Setiap module idealnya memiliki:

```text
handler
service
repository
model
dto
validator
```

Contoh:

```text
internal/courses/
├── handler.go
├── service.go
├── repository.go
├── model.go
├── dto.go
└── validator.go
```

---

# 11. Frontend Architecture

## Recommendation

```text
Vue 3
TypeScript
Vite
Vue Router
Pinia
```

Struktur:

```text
frontend/
├── src/
│   ├── app/
│   ├── components/
│   ├── layouts/
│   ├── pages/
│   ├── features/
│   │   ├── auth/
│   │   ├── courses/
│   │   ├── assignments/
│   │   ├── quizzes/
│   │   ├── grades/
│   │   └── attendance/
│   ├── stores/
│   ├── services/
│   ├── composables/
│   ├── types/
│   └── router/
```

Gunakan feature-based organization agar modul mudah dikembangkan.

---

# 12. API Design

Base:

```text
/api/v1
```

Authentication:

```text
POST   /api/v1/auth/login
POST   /api/v1/auth/logout
POST   /api/v1/auth/refresh
POST   /api/v1/auth/forgot-password
POST   /api/v1/auth/reset-password
```

Users:

```text
GET    /api/v1/users
POST   /api/v1/users
GET    /api/v1/users/:id
PATCH  /api/v1/users/:id
DELETE /api/v1/users/:id
```

Courses:

```text
GET    /api/v1/courses
POST   /api/v1/courses
GET    /api/v1/courses/:id
PATCH  /api/v1/courses/:id
DELETE /api/v1/courses/:id

POST   /api/v1/courses/:id/publish
POST   /api/v1/courses/:id/enroll
```

Lessons:

```text
GET    /api/v1/courses/:id/sections
POST   /api/v1/courses/:id/sections

GET    /api/v1/sections/:id/lessons
POST   /api/v1/sections/:id/lessons

GET    /api/v1/lessons/:id
PATCH  /api/v1/lessons/:id
```

Assignments:

```text
GET    /api/v1/assignments
POST   /api/v1/assignments
GET    /api/v1/assignments/:id
PATCH  /api/v1/assignments/:id

POST   /api/v1/assignments/:id/submit
GET    /api/v1/assignments/:id/submissions
POST   /api/v1/submissions/:id/grade
```

Quiz:

```text
GET    /api/v1/quizzes/:id
POST   /api/v1/quizzes
POST   /api/v1/quizzes/:id/start
POST   /api/v1/attempts/:id/answer
POST   /api/v1/attempts/:id/submit
GET    /api/v1/attempts/:id/result
```

---

# 13. API Rules

Semua API harus:

- Versioned.
- JSON.
- Validated.
- Authenticated sesuai kebutuhan.
- Authorized sesuai permission.
- Paginated untuk collection besar.

Response standard:

```json
{
  "data": {},
  "meta": {},
  "error": null
}
```

Error:

```json
{
  "data": null,
  "meta": {},
  "error": {
    "code": "COURSE_NOT_FOUND",
    "message": "Course tidak ditemukan"
  }
}
```

HTTP status:

```text
200 OK
201 Created
204 No Content
400 Bad Request
401 Unauthorized
403 Forbidden
404 Not Found
409 Conflict
422 Unprocessable Entity
429 Too Many Requests
500 Internal Server Error
```

---

# 14. Authentication Architecture

Untuk web app, gunakan salah satu pendekatan konsisten:

### Option A — Secure HTTP-only Cookie

Recommended untuk first-party web application.

```text
Browser
  ↓
HTTP-only secure cookie
  ↓
Backend session/token
```

### Option B — Access + Refresh Token

Jika API akan digunakan oleh mobile app/external client.

```text
Access token
Short lifetime

Refresh token
Longer lifetime
Rotatable
Revocable
```

Jangan menyimpan token sensitif di `localStorage` jika dapat dihindari.

---

# 15. Authorization Flow

```text
Request
  ↓
Authentication
  ↓
Identify user
  ↓
Load roles
  ↓
Check permission
  ↓
Resource ownership / scope check
  ↓
Service
```

Contoh:

Guru tidak cukup memiliki permission:

```text
assignment.update
```

Backend juga harus memastikan assignment tersebut memang berada pada course yang boleh dikelola guru tersebut.

---

# 16. File Upload Architecture

```text
Client
  ↓
Backend authorization
  ↓
Upload validation
  ↓
Object Storage
  ↓
File metadata → PostgreSQL
```

Validasi:

- MIME type
- Extension
- Size
- Filename sanitization
- Malware scanning jika tersedia
- Access permission

File privat tidak boleh menggunakan URL publik permanen.

Gunakan signed URL jika object storage mendukung.

---

# 17. Background Jobs

Gunakan background worker untuk:

- Email
- Notification
- Certificate generation
- Report generation
- File processing
- Video metadata
- Cleanup
- Scheduled reminders

Contoh:

```text
API
 ↓
Job Queue
 ↓
Worker
 ↓
Process
```

Jangan menjalankan pekerjaan berat di request HTTP utama.

---

# 18. Real-Time

Real-time tidak wajib untuk MVP.

Jika diperlukan:

```text
WebSocket
```

Gunakan untuk:

- Notification
- Live activity
- Discussion updates
- Teacher grading updates

Jangan menggunakan polling agresif.

---

# 19. Caching

Redis opsional.

Gunakan untuk:

- Session
- Rate limit
- Frequently accessed configuration
- Short-lived cache
- Job queue

Jangan menjadikan Redis sebagai source of truth untuk data akademik.

PostgreSQL tetap menjadi source of truth.

---

# 20. Observability

Minimum:

### Logging

Structured JSON logging.

Fields:

```text
timestamp
level
request_id
user_id
method
path
status
duration
error
```

### Metrics

Pantau:

- Request count
- Request latency
- Error rate
- Database latency
- Queue size
- Active users
- File upload rate

### Health endpoints

```text
GET /health
GET /ready
```

---

# 21. Security Architecture

Wajib:

```text
HTTPS
Password hashing
RBAC
Input validation
SQL parameterization
Rate limiting
CORS
CSRF protection jika cookie auth
Secure cookies
Security headers
File validation
Audit logging
```

Tambahan:

- Account lock/rate limit setelah login gagal berulang.
- Tidak membocorkan apakah email tertentu terdaftar pada forgot-password.
- Jangan mengirim password melalui email.
- Jangan menyimpan secret di source code.
- Gunakan environment variables/secret manager.

---

# 22. Deployment

## Development

```text
Docker Compose

services:
  frontend
  backend
  postgres
  redis
```

Redis dapat dimatikan jika belum diperlukan.

## Production

```text
Internet
   ↓
Nginx
   ↓
Frontend static files
   +
Go API
   ↓
PostgreSQL
   +
Object Storage
   +
Redis
```

Backup:

```text
PostgreSQL daily backup
Object storage backup/versioning jika tersedia
```

---

# 23. Environment Configuration

Contoh:

```text
APP_ENV=production
APP_PORT=8080

DATABASE_URL=...

REDIS_URL=...

JWT_SECRET=...

STORAGE_PROVIDER=s3
STORAGE_BUCKET=...
STORAGE_ENDPOINT=...
STORAGE_ACCESS_KEY=...
STORAGE_SECRET_KEY=...

SMTP_HOST=...
SMTP_PORT=...
SMTP_USERNAME=...
SMTP_PASSWORD=...
```

Secret tidak boleh masuk Git.

Sediakan:

```text
.env.example
```

tanpa credential nyata.

---

# 24. Testing Strategy

## Backend

- Unit test
- Repository test
- Service test
- Handler/API test
- Authorization test
- Integration test

## Frontend

- Component test
- Feature test
- E2E test

## Critical E2E

Minimal:

```text
Login
→ Student opens course
→ Student opens lesson
→ Student submits assignment
→ Teacher grades assignment
→ Student sees grade

Teacher creates quiz
→ Student starts quiz
→ Student submits quiz
→ System grades
→ Student sees result
```

---

# 25. Data Integrity Rules

1. Enrollment harus unik per student/course.
2. Attempt number harus unik per student/quiz.
3. Grade harus unik per student/grade item.
4. Attendance record harus unik per student/session.
5. Lesson progress harus unik per enrollment/lesson.
6. Role dan permission harus menggunakan foreign key.
7. Delete parent entity harus mempertimbangkan dependent records.
8. Histori nilai dan quiz attempt tidak boleh berubah secara diam-diam.
9. Operasi grading harus transactional.
10. Perubahan question bank tidak boleh mengubah histori attempt lama.

---

# 26. Transaction Boundaries

Gunakan database transaction untuk operasi seperti:

### Quiz submission

```text
BEGIN
  Save answers
  Calculate score
  Save attempt
  Save grades
COMMIT
```

### Assignment grading

```text
BEGIN
  Save grade
  Save feedback
  Create notification
COMMIT
```

### Course enrollment

```text
BEGIN
  Validate course
  Validate student
  Create enrollment
  Create notification
COMMIT
```

---

# 27. MVP Scope

MVP harus fokus pada:

```text
Authentication
User
Role & Permission

Academic:
  Year
  Semester
  Class
  Subject

Course:
  Course
  Section
  Lesson
  Enrollment

Content:
  Rich text
  File

Learning:
  Progress

Assessment:
  Assignment
  Quiz
  Question Bank
  Gradebook

Dashboard:
  Admin
  Teacher
  Student

Notification
Basic Reporting
Audit Log
```

MVP belum perlu:

```text
AI
Gamification
Live Video
Mobile App
Marketplace
Advanced Analytics
Adaptive Learning
```

---

# 28. Recommended Development Order & Roadmap Progress

## Phase 0 — Foundation & UI Design (Selesai 100%)
- Repository setup & konfigurasi direktori
- Template UI Admin, Guru & Siswa, CSS/JS global
- Tipografi resmi Lexend & Plus Jakarta Sans
- Docker PostgreSQL & environment configuration

## Phase 1 — Database & DDL Migration (Selesai 100%)
- 25 tabel PostgreSQL 18 terintegrasi
- 20 trigger otomatis (update timestamps & auto sequences)
- 4 Role sistem (superadmin, teacher, student, parent) & Permissions
- Seeder institusi SMP aktif

## Phase 2 — Backend Core, Auth JWT & RBAC (Selesai 100%)
- REST API Go Chi modular (`/api/v1/auth`)
- Password hashing bcrypt (cost 12), token JWT 24h
- Middleware autentikasi & otorisasi RBAC berbasis context
- Structured logging & standard JSON response envelope

## Phase 3A — Frontend SPA & User Management (Selesai 100%)
- Vue 3 + Vite + Tailwind CSS + Pinia store
- CRUD Pengguna `/api/v1/users` dengan pencarian multikolom
- Impor massal CSV siswa & guru dengan auto-enrollment kelas
- Manajemen profil siswa & guru

## Phase 3B — Academic Structure & Class Promotion (Selesai 100%)
- Tahun Ajaran & Semester aktif
- Rombel kelas (VII/VIII/IX) dengan tab isolasi Siswa Aktif vs Riwayat Alumni
- CRUD Mata Pelajaran, Departemen & Ketua Program dinamis
- Mesin Promosi Kenaikan Kelas & Kelulusan siswa
- DataTable Jejak Audit Promosi dengan multi-filter & paginasi

## Phase 4 — Courses, Syllabus & Learning Materials (Selesai 100%)
- Kursus terhubung rombel (`courses`) & silabus bab
- Studio editor materi luas (full-width workspace)
- Dukungan rumus Matematika & Fisika LaTeX/KaTeX (`$...$` & `$$...$$`)
- Tipografi aksara Arab otomatis (font Amiri, pembesaran skala 1.25x, isolasi BiDi RTL)
- Auto-enrollment peserta rombel ke kursus

## Clean-UI Standardization — Centralized Layout & Modals (Selesai 100%)
- Layout Admin Statis & TeacherLayout: Sidebar & Navbar terkunci, konten `main` scroll mandiri
- Komponen `BaseModal.vue` universal (animasi backdrop, ESC key, click outside)
- Komponen `ConfirmModal.vue` & `useConfirmStore` asinkron berbasis Promise
- Migrasi 100% modal sistem ke BaseModal, eliminasi Teleport manual

## Phase 5A & 5B — Master Bank Soal & Word .docx Import-Export (Selesai 100%)
- CRUD Bank Soal terpusat, filter rombel, proteksi jadwal aktif
- Butir Soal PG (opsi A-E dengan gambar) & Esai, pembahasan, duplikasi instan
- Rendering KaTeX & Aksara Arab otomatis
- Impor & Ekspor Naskah Word (.docx) Mandiri berbasis template resmi 2-tabel (Tabel 1: PG JENIS=1, Tabel 2: Esai JENIS=2) dengan algoritma depth-tracking slice replacement, embedding media gambar otomatis, dan 100% round-trip compatible
- Konverter Rumus Word Equation (OMML) ke LaTeX KaTeX rekursif (`\frac`, `\sqrt`, `{x}^{n}`, matriks, sigma, integral, vektor)
- Ekstraksi Tabel Bersarang (Nested Tables `<w:tbl>`) ke Markdown table
- Jaminan Urutan Monotonik Butir Soal 100% identik dengan naskah Word
- Mode Impor Fleksibel (Append vs Replace) disertai pembersihan berkas yatim

## Phase 5D — School Exam Center 2.0 & Print Studio (Selesai 100%)
- Struktur Database 2-Tingkat: Induk Event Ujian & Jadwal Mata Pelajaran
- Konfigurasi Jadwal: Durasi Total & Durasi Minimal Pengerjaan (Anti-Submit Cepat)
- Plotting Meja Siswa Silang Rombel (Interleaved Seat Assignment)
- Plotting Guru Pengawas Ruangan Mandiri (Hanya menampilkan ruang/sesi terisi)
- Studio Cetak Administrasi Ujian Mandiri (`/admin/exam-center/print`): 5 jenis dokumen resmi (Kartu Peserta 8/A4, Label Meja, Presensi, BAP, Daftar Hadir Pengawas Sepekan) berbasis browser native vector print engine

## Phase 5E-Grading — Exam Grading & Essay Correction (Selesai 100%)
- Halaman Penilaian Mandiri (`ExamGradingView.vue`) dengan filter berjenjang (Event -> Rombel -> Mapel)
- Skoring otomatis PG dengan pemetaan kunci deterministik
- Modal Koreksi Esai interaktif dengan skor preset (0-100) dan navigasi cepat antar siswa
- Pengesahan Rekapitulasi Nilai & Kunci Jadwal (`is_grades_recapitulated = true`)
- Prinsip Raw CBT Score otentik pada modul pengerjaan siswa

## Phase 5C-1 — Admin Exam Monitoring Command Center (Selesai 100%)
- War Room Monitoring Real-Time (`ExamMonitoringView.vue`)
- Zero-click context event aktif, filter cerdas mapel hari ini
- Dropdown master ruangan dan sesi murni tanpa duplikasi
- Rilis token fleksibel (per ruangan, per mapel, atau serentak)
- 5 Stat Cards real-time, live datatable siswa, dan auto-sync background 15 detik

## Phase 5C-2 — Student CBT Engine & Proctor Console (Selesai 100%)
- Portal Siswa Layar Penuh Kiosk (`StudentExamWorkspaceView`)
- Single-Flight Atomic Finish (`POST /finish`) membawa seluruh jawaban final
- Preloading Media & Offline CacheStorage (dukungan offline saat lembar kerja terbuka)
- Pengacakan Deterministik CRC32 butir soal dan opsi jawaban
- Strict Integrity Lockout membekukan pengerjaan saat siswa beralih tab/jendela
- Guru Proctor Console (`ProctorConsoleView.vue`) dengan denah meja & pembukaan kunci integritas

## Phase 5E-Report - Gradebook Rekap Rapor & Normalisasi Katrol Nilai (Selesai 100%)
- Migrasi Database Buku Nilai (`010_create_gradebook_enhancements.sql`): `course_grade_settings`, ekspansi `grade_items` dan `grades` (nilai murni raw_score vs olahan katrol is_curved)
- Backend Gradebook Engine (`gradebook_repository.go`, `gradebook_service.go`, `gradebook_handler.go`): CRUD komponen, batch inline saving, tarik nilai CBT dan tugas
- Mesin Katrol Nilai (Score Curve Normalization): Katrol Linier KKM proporsional, Tambah Bonus Poin Flat, Remedial Cap, dan Reset ke Nilai Murni Raw Score
- Antarmuka Interaktif Guru & Admin (`GradebookView.vue`): Grid ledger multi-level formatif/sumatif, kalkulasi real-time NA dan predikat, filter rombel/mapel, status kunci buku nilai, serta ekspor spreadsheet Excel CSV (UTF-8 BOM)

## Phase 6 — Operational, Daily Attendance & Audit Log (Menunggu)
- Presensi pertemuan harian kelas & jurnal guru
- Notifikasi terpadu (broadcast & personal)
- Audit log operasional sistem mendalam

## Phase 7 — Production Hardening & E2E Testing (Menunggu)
- Pengujian E2E skenario ujian massal
- Audit keamanan sistem & penetrasi
- Container deployment VPS & monitoring backup

---

# 29. AI Coding Agent Rules

Dokumen ini harus diperlakukan sebagai baseline architecture.

Antigravity harus:

1. Tidak mengubah database architecture tanpa alasan teknis yang terdokumentasi.
2. Tidak menghapus feature/module yang sudah selesai tanpa persetujuan.
3. Tidak mengubah API contract secara diam-diam.
4. Menggunakan migration untuk perubahan database.
5. Tidak membuat hard-coded authorization.
6. Tidak menaruh business logic penting di frontend.
7. Backend menjadi source of truth.
8. Setiap feature harus memiliki validation.
9. Setiap perubahan penting harus memiliki test.
10. Jangan mengimplementasikan seluruh LMS sekaligus.
11. Kerjakan satu phase/module pada satu waktu.
12. Sebelum coding, periksa struktur repository yang sudah ada.
13. Jangan overwrite kode existing tanpa memahami dependency.
14. Jika requirement ambigu dan berdampak pada data model, tandai sebagai decision yang membutuhkan konfirmasi.
15. Setelah implementasi, jalankan test/build/lint yang relevan.

---

# 30. Definition of Done

Sebuah feature dianggap selesai apabila:

```text
[ ] Database migration selesai
[ ] Model/domain selesai
[ ] Repository selesai
[ ] Service/business logic selesai
[ ] API selesai
[ ] Authorization selesai
[ ] Validation selesai
[ ] Frontend selesai
[ ] Loading state selesai
[ ] Empty state selesai
[ ] Error handling selesai
[ ] Audit/event jika diperlukan
[ ] Unit test selesai
[ ] Integration/E2E test untuk flow penting
[ ] Documentation diperbarui
[ ] Build berhasil
[ ] Lint berhasil
```

---

# 31. Architectural Principles

Gunakan prinsip berikut:

### 1. Modular

Setiap domain memiliki batas yang jelas.

### 2. Backend First

Business rule berada di backend.

### 3. Database Integrity

Gunakan constraint dan transaction.

### 4. API Contract

Frontend dan backend berkomunikasi melalui contract yang jelas.

### 5. Security by Default

Permission, validation, dan audit bukan fitur tambahan.

### 6. Progressive Complexity

Mulai modular monolith.

Jangan memecah menjadi microservices sebelum benar-benar diperlukan.

### 7. Replaceable Infrastructure

Storage, email, queue, dan cache harus memiliki abstraction agar provider dapat diganti.

### 8. History Preservation

Data akademik dan assessment adalah data historis.

Jangan mengubah histori hanya karena data master berubah.

---

# 32. Future Architecture

Jika skala meningkat signifikan:

```text
                 Load Balancer
                       │
              ┌────────┴────────┐
              │                 │
          LMS API 1         LMS API 2
              │                 │
              └────────┬────────┘
                       │
                  PostgreSQL
                       │
              ┌────────┴────────┐
              │                 │
           Redis             Workers
              │                 │
              └────────┬────────┘
                       │
                 Object Storage
```

Microservices baru dipertimbangkan hanya jika terdapat kebutuhan nyata seperti:

- Scaling independen
- Team ownership
- Deployment independence
- Resource isolation
- Operational requirement

---

# 33. Initial Repository Structure

```text
lms/
├── docs/
│   ├── LMS-PRD-DB-ARCHITECTURE.md
│   ├── API.md
│   ├── DATABASE.md
│   ├── SECURITY.md
│   └── ROADMAP.md
│
├── backend/
│   ├── cmd/
│   ├── internal/
│   ├── pkg/
│   ├── migrations/
│   └── tests/
│
├── frontend/
│   ├── src/
│   ├── public/
│   └── tests/
│
├── docker/
├── scripts/
├── .env.example
├── docker-compose.yml
├── README.md
└── .gitignore
```

---

# 34. First Implementation Milestone

Antigravity **jangan langsung membuat seluruh LMS**.

Milestone pertama:

```text
1. Initialize repository
2. Setup Go backend
3. Setup Vue + TypeScript frontend
4. Setup PostgreSQL
5. Setup migrations
6. Setup Docker Compose
7. Setup configuration
8. Setup structured logging
9. Setup error handling
10. Implement users
11. Implement roles
12. Implement permissions
13. Implement authentication
14. Implement authorization middleware
15. Create basic Admin dashboard
16. Create basic Teacher dashboard
17. Create basic Student dashboard
18. Write tests
19. Run build/lint/test
20. Document completed work
```

Setelah milestone tersebut stabil, lanjut ke Academic Management.

---

# 35. Final Architecture Decision

Untuk versi pertama LMS:

| Area | Decision |
|---|---|
| Backend | Go |
| API | REST API |
| Frontend | Vue 3 + TypeScript |
| Database | PostgreSQL |
| Cache | Redis, optional |
| Queue | Redis/job worker, optional |
| File Storage | S3-compatible |
| Reverse Proxy | Nginx |
| Deployment | Docker |
| Architecture | Modular Monolith |
| Authentication | Secure session atau access/refresh token |
| Authorization | RBAC + resource ownership |
| API Version | `/api/v1` |
| Primary Key | UUID/UUIDv7 |
| Timestamp | UTC |
| Testing | Unit + Integration + E2E |
| Documentation | Markdown |

---

# 36. Important Implementation Constraint

**Jangan menganggap dokumen ini sebagai instruksi untuk menghasilkan seluruh kode sekaligus.**

Urutan kerja yang benar:

```text
PRD
 ↓
Architecture
 ↓
Database migration
 ↓
Backend module
 ↓
API
 ↓
Frontend
 ↓
Testing
 ↓
Review
 ↓
Next module
```

Setiap phase harus menghasilkan software yang tetap dapat dijalankan.

**End of document**

