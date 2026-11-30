# MASTERPLAN PEROMBAKAN SISTEM: PURE CBT ENGINE
**Dokumen Arsitektur & Rencana Perombakan Komprehensif**  
**Role:** Senior Software Engineer (Zero-Trust & Field-Reality Driven)  
**Target:** Transformasi LMS Monolitik menjadi *Pure CBT Platform* Berbasis SQLite yang Ringkas, Bebas Hardcode, Tangguh di VPS RAM Rendah (1–2 GB), dan Teruji di Lapangan.

---

## 1. Prakata Senior Software Engineer: Realitas Lapangan vs Teori Pengujian

Pengujian nyata yang telah Anda lakukan di lapangan adalah **aset paling berharga**. Banyak software engineer merancang sistem yang terlihat elegan di atas kertas dan lulus unit test di laptop pengembang (*happy path*), namun **tumbang total saat diterapkan di laboratorium sekolah sungguhan**.

Kondisi lapangan yang nyata selalu menghadirkan anomali:
1. **Jaringan WiFi/LAN Sekolah yang Fluktuatif:** Siswa tiba-tiba terputus, IP berganti, router lab *choking* saat ratusan perangkat aktif bersamaan.
2. **Spesifikasi Perangkat Klien Rendah & Variatif:** Lab sekolah sering menggunakan PC tua (Intel Celeron / Core 2 Duo, RAM 2 GB, Windows 7/8, browser Chrome lawas) atau Chromebook murah yang memorinya mudah habis (*tab crash*).
3. **Perilaku Siswa yang Tidak Terduga:** Mengklik tombol berkali-kali secara panik saat lemot, menekan F5 berulang-ulang, mencoba membuka tab baru, atau mematikan paksa monitor.
4. **Kompetensi Teknis Guru Pengawas Terbatas:** Guru membutuhkan antarmuka yang sangat jelas: 1 klik *Rilis Token*, 1 klik *Reset Login*, 1 klik *Cetak BAP*.

Namun, sebagai Senior Software Engineer, saya **wajib bersikap kritis dan realistis**. Pengujian lapangan skala kecil (misal 1 ruangan atau 30–40 siswa) sering memberikan **ilusi kestabilan semu** (*The Survivorship Bias of Low-Concurrency Tests*). Masalah sesungguhnya baru meledak saat sistem dihadapkan pada **Hari-H Ujian Serentak (200–500 siswa di 5–10 lab bersamaan)**.

Berikut adalah evaluasi logis, bantahan teknis, dan rancangan solusi definitif untuk sistem baru Anda.

---

## 2. Analisis Kritis & Debat Teknis: SQLite pada VPS RAM Rendah

### 2.1 Mengapa Ide SQLite Anda Sangat Masuk Akal
Untuk VPS murah (1 vCPU, RAM 1 GB – 2 GB), menggantikan PostgreSQL dengan **SQLite adalah keputusan cerdas dan tepat**, dengan alasan:
- **Bebas dari Bahaya Linux OOM (Out Of Memory) Killer:** PostgreSQL membutuhkan 150–350 MB RAM dasar + 5–10 MB per koneksi aktif. Di VPS 1 GB, lonjakan koneksi siswa saat bel ujian berbunyi sering memicu kernel Linux membunuh proses Postgres secara tiba-tiba. SQLite berjalan *in-process* di dalam binary Go, hanya memakan memori ~30–60 MB total!
- **Portabilitas Offline Lab:** Jika internet sekolah mati total di hari ujian, file `cbt.db` dan single binary `server.exe` dapat langsung disalin ke laptop guru / mini-PC lab dalam hitungan detik tanpa perlu instalasi database server.

### 2.2 Di Mana Risiko Fatal SQLite (Bantahan & Catatan Logis)
Jika Anda hanya sekadar mengubah driver dari PostgreSQL ke SQLite tanpa merombak arsitektur penulisan (*write architecture*), **sistem akan mengalami bencana *deadlock* di lapangan**.

> **Fakta Teknis SQLite:**  
> SQLite menerapkan **Single-Writer Lock**. Pada satu saat, **hanya satu proses/goroutine yang diizinkan menulis ke berkas basis data**.

**Skenario Bencana di Hari-H (The Peak-Load Shock):**
- Saat bel tanda ujian selesai berbunyi, 300 siswa mengklik "Selesai Ujian" dalam rentang waktu 3 detik yang sama.
- Sistem menerima 300 request `FinishStudentExam` serentak.
- Setiap request mencoba melakukan `UPDATE student_exam_attempts`.
- Tanpa strategi arsitektur yang tepat, 299 request akan saling bertubrukan memperebutkan lock disk, memicu error: `SQLITE_BUSY: database is locked (5)`. Siswa akan panik karena lembar ujian mereka gagal terkirim!

### 2.3 Solusi Definitif: Arsitektur "Dual-Pool + WAL + Client Jitter"
Agar SQLite sanggup melayani 500+ siswa konkuren di VPS RAM 1 GB tanpa *lock contention*, sistem **wajib** dibangun dengan arsitektur berikut:

```mermaid
flowchart TD
    subgraph CLIENT["500+ Siswa di Lab (Frontend Vue 3)"]
        S1["Siswa 1..N"]
        JITTER["Random Jitter Sync<br/>(Interval acak 20-35s, bukan pas 30s)"]
        DELTA["Delta Payload<br/>(Hanya kirim nomor yang baru dijawab)"]
    end

    subgraph BACKEND["Backend Go (In-Process)"]
        ROUTER["Router Chi v5"]
        READ_POOL["Pool Baca (dbRead)<br/>MaxOpenConns: 50<br/>PRAGMA journal_mode = WAL"]
        WRITE_POOL["Pool Tulis (dbWrite)<br/>MaxOpenConns: 1 (Single Writer Queue)<br/>PRAGMA synchronous = NORMAL"]
    end

    subgraph DISK["Penyimpanan (Local Storage)"]
        DB[("cbt.db (SQLite)")]
        WAL_FILE[("cbt.db-wal")]
    end

    S1 --> JITTER --> DELTA --> ROUTER
    ROUTER -->|Ambil Soal / Status| READ_POOL
    ROUTER -->|Simpan Jawaban / Submit| WRITE_POOL
    READ_POOL -->|Membaca bebas tanpa lock| DB
    WRITE_POOL -->|Menulis sekuensial mikrodetik| WAL_FILE
```

1. **`PRAGMA journal_mode = WAL;`**: Pembaca (*readers*) tidak memblokir penulis (*writers*), dan penulis tidak memblokir pembaca.
2. **`PRAGMA synchronous = NORMAL;`**: Menghilangkan disk flush berlebih. Kecepatan tulis melonjak dari ~50 tps menjadi **~3.500+ tps**.
3. **Pemisahan Pool Go (`dbRead` vs `dbWrite`):**
   - Pool Baca dibuka banyak (`SetMaxOpenConns(50)`).
   - Pool Tulis dikunci ke **tepat 1 koneksi (`SetMaxOpenConns(1)`)**. Antrean penulisan diatur rapi di memori Go dalam hitungan mikrodetik, sehingga query di disk tidak pernah bertubrukan memicu `SQLITE_BUSY`.
4. **Client-Side Sync Jitter:** Interval auto-sync diacak (misal 20–35 detik per klien) agar 300 PC tidak mengirim sinyal sinkronisasi di detik yang sama.

---

## 3. Hasil Audit Kode Sumber Baris demi Baris: Daftar Hardcode & Masalah Tersembunyi

Setelah membaca berkas kode backend dan frontend baris demi baris, ditemukan daftar *hardcode*, *magic numbers*, dan *code smells* yang harus dibersihkan secara tuntas:

### 3.1 Backend Code Smells & Hardcoded Values

1. **Hardcoded Tingkat Kelas SMP (Fatal untuk SMA/SD):**
   - Lokasi: [user_service.go:356-361](backend/internal/service/user_service.go#L356-L361)
   - Masalah: Kode memvalidasi `if err != nil || (grade != 7 && grade != 8 && grade != 9) { grade = 7 }`. Jika sekolah SMA mengimpor siswa kelas 10, 11, atau 12, sistem secara otomatis memaksa mereka menjadi kelas 7!
   - Solusi: Buat dinamis berdasarkan konfigurasi jenjang sekolah (1–13).
2. **Hardcoded Kata Sandi Default:**
   - Lokasi: [user_service.go:350](backend/internal/service/user_service.go#L350) dan [user_service.go:405](backend/internal/service/user_service.go#L405)
   - Masalah: `password = "Siswa2026!"` dan `password = "Guru2026!"` ditanam mati dalam kode.
   - Solusi: Ambil dari konfigurasi `.env` atau kolom default di pengaturan sistem.
3. **Hardcoded Bypass Role di Middleware:**
   - Lokasi: [middleware/auth.go:108-112](backend/internal/middleware/auth.go#L108-L112)
   - Masalah: `if role == "teacher" && (requiredPerm == "academic.view" || requiredPerm == "courses.view")` di-hardcode untuk meloloskan akses guru karena izin di database tidak konsisten.
   - Solusi: Sederhanakan RBAC menjadi sistem berbasis *Role* murni (`super_admin`, `proctor`/guru, `student`).
4. **Hidden Dependency ke Tabel LMS:**
   - Lokasi: [exam_center_repository.go:1254](backend/internal/repository/exam_center_repository.go#L1254)
   - Masalah: Query fallback mencari rombel: `c.id IN (SELECT class_id FROM courses WHERE subject_id = $2)`. Ini menghubungkan CBT ke tabel LMS `courses`.
   - Solusi: Ganti murni berdasarkan rombel yang terdaftar di event ujian.
5. **Boilerplate Duplikasi Validasi Student Profile:**
   - Lokasi: [exam_center_handler.go:761-775](backend/internal/handler/exam_center_handler.go#L761-L775), [exam_center_handler.go:795-810](backend/internal/handler/exam_center_handler.go#L795-L810), dan 2 tempat lainnya.
   - Masalah: Kode pengecekan `GetStudentProfileIDByUserID` diulang persis 4 kali sepanjang 15 baris setiap endpoint.
   - Solusi: Buat fungsi helper tunggal `resolveStudentID(r, authUser)`.
6. **Ketiadaan Database Transaction pada Submit Ujian:**
   - Lokasi: [exam_center_repository.go:4140-4350](backend/internal/repository/exam_center_repository.go#L4140-L4350)
   - Masalah: `SELECT`, perhitungan skor PG, dan `UPDATE` dijalankan terpisah tanpa `BeginTx` / commit. Sangat rentan *race condition* jika siswa mengklik tombol submit berkali-kali.

---

### 3.2 Frontend Code Smells & Client Memory Bloat

1. **Monolitik Komponen Siswa (2.031 Baris):**
   - Lokasi: [StudentExamWorkspaceView.vue](frontend/src/views/student/StudentExamWorkspaceView.vue)
   - Masalah: 7 buah `setInterval` aktif bersamaan (timer ujian, durasi minimal, auto-sync, offline media preloader, heartbeat lockout, warning countdown). Di PC lab berspesifikasi rendah, pembersihan interval yang tidak sempurna menyebabkan *memory leak* dan browser *freeze*.
   - Solusi: Dekomposisi menjadi Vue Composables yang terisolasi dengan siklus hidup *clean on unmount*.
2. **Re-rendering Rumus KaTeX Tanpa Cache:**
   - Lokasi: [mathRenderer.js:58-94](frontend/src/utils/mathRenderer.js#L58-L94)
   - Masalah: Setiap kali siswa berpindah nomor soal, teks soal diparsing ulang oleh KaTeX secara sinkron di main thread CPU. Pada soal ujian Matematika/IPA yang berisi puluhan rumus, ini menimbulkan jeda rendering (lag 100–300 ms).
   - Solusi: Tambahkan LRU cache di memori JavaScript (`Map<string, string>`) agar rumus yang sudah pernah di-render langsung diambil instan (0 ms).
3. **Hardcoded Tahun Pelajaran di Layout & Tampilan:**
   - Lokasi: [AdminLayout.vue:35](frontend/src/layouts/AdminLayout.vue#L35) dan [TeacherLayout.vue:35](frontend/src/layouts/TeacherLayout.vue#L35)
   - Masalah: `const activeAcademicYear = ref('2026/2027')` dan `activeSemester = ref('Ganjil')`.
   - Solusi: Ambil dinamis dari state store/API setting.
4. **Teks Login Masih Promosi LMS:**
   - Lokasi: [LoginView.vue:76-92](frontend/src/views/LoginView.vue#L76-L92)
   - Masalah: Masih menampilkan *"LMSchool - Sistem Manajemen Pembelajaran: Akses silabus kursus, tugas, dan rekap presensi"*.
   - Solusi: Ganti total menjadi antarmuka formal *"CBT School Exam Center"* yang dinamis membaca identitas sekolah.

---

## 4. Arsitektur Basis Data SQLite Murni (22 Tabel)

Seluruh tabel LMS (kursus, bab, materi, tugas, pengumpulan berkas, kuis formatif, buku nilai katrol rapor, absensi harian, kenaikan kelas, dan jurusan) **dihapus**. Sistem disederhanakan menjadi **22 tabel SQLite** sesuai `database/schema_cbt_sqlite.sql` dan database aktual `database/cbt.db`. (Angka "13 tabel" pada draf awal sudah dikoreksi; DDL di dokumen ini sendiri juga berisi 22 tabel.)

```sql
-- 1. IDENTITAS & OTORISASI AKUN
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    email TEXT,
    password_hash TEXT NOT NULL,
    full_name TEXT NOT NULL,
    phone TEXT,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE roles (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE, -- 'super_admin', 'teacher', 'student'
    display_name TEXT NOT NULL
);

CREATE TABLE user_roles (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id TEXT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE teacher_profiles (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    employee_number TEXT UNIQUE, -- NIP
    specialization TEXT,
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE student_profiles (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    student_number TEXT UNIQUE, -- NISN
    gender TEXT CHECK (gender IN ('L', 'P')),
    birth_date TEXT,
    current_grade_level INTEGER NOT NULL DEFAULT 7,
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- 2. STRUKTUR MASTER AKADEMIK UJIAN
CREATE TABLE academic_years (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE, -- e.g. "2026/2027"
    is_active INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE semesters (
    id TEXT PRIMARY KEY,
    academic_year_id TEXT NOT NULL REFERENCES academic_years(id) ON DELETE CASCADE,
    name TEXT NOT NULL CHECK (name IN ('Ganjil', 'Genap')),
    is_active INTEGER NOT NULL DEFAULT 0,
    UNIQUE (academic_year_id, name)
);

CREATE TABLE classes (
    id TEXT PRIMARY KEY,
    semester_id TEXT NOT NULL REFERENCES semesters(id) ON DELETE CASCADE,
    grade_level INTEGER NOT NULL, -- Mendukung SD, SMP, SMA (1-13)
    name TEXT NOT NULL, -- "7A", "10-IPA-1"
    homeroom_teacher_id TEXT REFERENCES teacher_profiles(id) ON DELETE SET NULL,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (semester_id, name)
);

CREATE TABLE class_students (
    id TEXT PRIMARY KEY,
    class_id TEXT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    student_id TEXT NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    UNIQUE (class_id, student_id)
);

CREATE TABLE subjects (
    id TEXT PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- 3. BANK NASKAH SOAL (Mendukung Formula LaTeX & Audio)
CREATE TABLE question_banks (
    id TEXT PRIMARY KEY,
    subject_id TEXT NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    created_by_user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    description TEXT,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'rilis', 'archived')),
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE questions (
    id TEXT PRIMARY KEY,
    bank_id TEXT NOT NULL REFERENCES question_banks(id) ON DELETE CASCADE,
    type TEXT NOT NULL CHECK (type IN ('multiple_choice', 'essay')),
    prompt TEXT NOT NULL,
    options TEXT, -- JSON Array [{key, text, image_url, is_correct}]
    explanation TEXT,
    media_type TEXT NOT NULL DEFAULT 'none' CHECK (media_type IN ('none', 'image', 'audio')),
    media_url TEXT,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- 4. PUSAT UJIAN SEKOLAH (EXAM CENTER 2.0)
CREATE TABLE exam_rooms (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    room_code TEXT NOT NULL UNIQUE,
    capacity INTEGER NOT NULL DEFAULT 36,
    location TEXT
);

CREATE TABLE exam_sessions (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    session_code TEXT NOT NULL UNIQUE,
    start_time TEXT NOT NULL, -- "07:30"
    end_time TEXT NOT NULL    -- "09:30"
);

CREATE TABLE exam_events (
    id TEXT PRIMARY KEY,
    academic_year_id TEXT NOT NULL REFERENCES academic_years(id) ON DELETE CASCADE,
    semester_id TEXT NOT NULL REFERENCES semesters(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    exam_type TEXT NOT NULL CHECK (exam_type IN ('pts', 'pas', 'pat', 'us', 'tryout', 'anbk')),
    start_date TEXT NOT NULL,
    end_date TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'ready', 'active', 'completed')),
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE exam_event_classes (
    event_id TEXT NOT NULL REFERENCES exam_events(id) ON DELETE CASCADE,
    class_id TEXT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    PRIMARY KEY (event_id, class_id)
);

-- Plotting Meja Siswa Tetap Sepekan (Interleaved Seat Assignment)
CREATE TABLE exam_event_allocations (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL REFERENCES exam_events(id) ON DELETE CASCADE,
    student_id TEXT NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    room_id TEXT NOT NULL REFERENCES exam_rooms(id) ON DELETE CASCADE,
    session_id TEXT NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    seat_number INTEGER NOT NULL,
    UNIQUE (event_id, student_id),
    UNIQUE (event_id, room_id, session_id, seat_number)
);

CREATE TABLE exam_schedules (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL REFERENCES exam_events(id) ON DELETE CASCADE,
    subject_id TEXT NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    bank_soal_id TEXT REFERENCES question_banks(id) ON DELETE SET NULL,
    exam_date TEXT NOT NULL,
    start_time TEXT NOT NULL,
    end_time TEXT NOT NULL,
    duration_minutes INTEGER NOT NULL DEFAULT 90,
    min_duration_minutes INTEGER NOT NULL DEFAULT 35,
    passing_grade REAL NOT NULL DEFAULT 75.0,
    mc_weight REAL NOT NULL DEFAULT 100.0,
    essay_weight REAL NOT NULL DEFAULT 0.0,
    randomize_questions INTEGER NOT NULL DEFAULT 1,
    randomize_options INTEGER NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'scheduled', 'ongoing', 'completed')),
    instructions TEXT,
    is_grades_recapitulated INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE exam_schedule_classes (
    schedule_id TEXT NOT NULL REFERENCES exam_schedules(id) ON DELETE CASCADE,
    class_id TEXT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    PRIMARY KEY (schedule_id, class_id)
);

-- Ruangan, Pengawas & Token Masuk
CREATE TABLE exam_schedule_rooms (
    id TEXT PRIMARY KEY,
    schedule_id TEXT NOT NULL REFERENCES exam_schedules(id) ON DELETE CASCADE,
    room_id TEXT NOT NULL REFERENCES exam_rooms(id) ON DELETE CASCADE,
    session_id TEXT NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    proctor_teacher_id TEXT REFERENCES teacher_profiles(id) ON DELETE SET NULL,
    room_token TEXT NOT NULL,
    is_token_released INTEGER NOT NULL DEFAULT 0,
    room_status TEXT NOT NULL DEFAULT 'standby' CHECK (room_status IN ('standby', 'in_progress', 'completed')),
    bap_notes TEXT,
    bap_signed_at TEXT,
    UNIQUE (schedule_id, room_id, session_id)
);

-- Sesi Pengerjaan Siswa (Lembar Jawaban, Timer, & Skor)
CREATE TABLE student_exam_attempts (
    id TEXT PRIMARY KEY,
    schedule_id TEXT NOT NULL REFERENCES exam_schedules(id) ON DELETE CASCADE,
    student_id TEXT NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    room_id TEXT NOT NULL REFERENCES exam_rooms(id) ON DELETE CASCADE,
    session_id TEXT NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    attendance_status TEXT NOT NULL DEFAULT 'pending' CHECK (attendance_status IN ('pending', 'present', 'absent', 'sick', 'permit')),
    attempt_status TEXT NOT NULL DEFAULT 'not_started' CHECK (attempt_status IN ('not_started', 'in_progress', 'locked_disconnect', 'submitted', 'disqualified')),
    remaining_seconds INTEGER NOT NULL DEFAULT 5400,
    sync_version INTEGER NOT NULL DEFAULT 1, -- Optimistic Locking
    total_questions INTEGER NOT NULL DEFAULT 0,
    total_answered INTEGER NOT NULL DEFAULT 0,
    mc_correct_count INTEGER NOT NULL DEFAULT 0,
    mc_score REAL NOT NULL DEFAULT 0.0,
    essay_score REAL NOT NULL DEFAULT 0.0,
    final_score REAL NOT NULL DEFAULT 0.0,
    is_passed INTEGER NOT NULL DEFAULT 0,
    started_at TEXT,
    submitted_at TEXT,
    student_answers TEXT, -- JSON Array [{question_id, selected_key, student_answer, is_doubtful, answered_at}]
    notes TEXT,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (schedule_id, student_id)
);

-- 5. PENGATURAN KOP RESMI SEKOLAH & STUDIO CETAK
CREATE TABLE system_settings (
    id TEXT PRIMARY KEY DEFAULT 'default',
    school_name TEXT NOT NULL DEFAULT 'SMP Negeri 1 Indonesia',
    parent_entity TEXT DEFAULT 'PEMERINTAH DAERAH - DINAS PENDIDIKAN',
    npsn TEXT DEFAULT '20102030',
    address TEXT DEFAULT 'Jl. Pendidikan No. 1',
    city TEXT DEFAULT 'Kota Pelajar',
    phone TEXT DEFAULT '(021) 12345678',
    logo_url TEXT DEFAULT '',
    principal_name TEXT DEFAULT 'Drs. H. Ahmad Sudrajat, M.Pd.',
    principal_nip TEXT DEFAULT '19750815 200003 1 002',
    exam_committee_name TEXT DEFAULT 'Budi Santoso, S.Pd.',
    exam_committee_nip TEXT DEFAULT '19820412 200801 1 015',
    city_sign TEXT DEFAULT 'Kota Pelajar',
    app_name TEXT DEFAULT 'CBT Exam Center',
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);
```

---

## 5. Rencana Dekomposisi Frontend: Menghapus Beban Memori Klien

Untuk mencegah *tab browser crash* di PC klien lab sekolah, berkas `StudentExamWorkspaceView.vue` (2.031 baris) didekomposisi menjadi arsitektur berbasis *composables*:

```
frontend/src/views/student/workspace/
├── StudentExamWorkspaceView.vue    (< 250 baris: Layout orkestrator murni)
├── composables/
│   ├── useExamTimer.js            (Zero-Write Math Timer, sisa durasi, limit sesi)
│   ├── useExamSync.js             (Delta sync, optimistic lock, localStorage cache, offline state)
│   ├── useExamAntiCheat.js        (Fullscreen lock, blur/visibilitychange detection, lockout)
│   └── useMediaPreload.js         (Preload audio/gambar soal bertahap)
└── components/
    ├── QuestionPalette.vue        (Drawer nomor soal, filter ragu-ragu/belum dijawab)
    ├── QuestionDisplay.vue        (Render teks KaTeX ber-cache, audio player, opsi jawaban)
    ├── ExamHeaderBar.vue          (Timer, koneksi status online/offline, tombol fullscreen)
    └── FinishConfirmModal.vue     (Validasi sisa soal kosong & durasi minimal pengerjaan)
```

---

## 6. Rencana Roadmap Eksekusi Bertahap (Non-Destructive)

Eksekusi perombakan akan dijalankan melalui 5 langkah disiplin:

```mermaid
flowchart LR
    F0["Fase 0<br/>Backup & Git VCS"] --> F1["Fase 1<br/>Database SQLite Engine"]
    F1 --> F2["Fase 2<br/>Refactor Backend Go"]
    F2 --> F3["Fase 3<br/>Refactor Frontend Vue"]
    F3 --> F4["Fase 4<br/>Automated Testing & Stress Test"]
```

### Fase 0: Pengamanan Aset & Inisialisasi Version Control (VCS) — SELESAI
- Arsip cadangan dibuat: **`Lms_backup_pre_cleanup.zip`** (56,06 MB / 929 entri, tanpa `node_modules`).
- Git sudah terinisialisasi; commit baseline aktual: **`37c132c` `"baseline: initial state before CBT overhaul"`** (bukan pesan yang direncanakan pada draf awal).
- Working tree sebelum cleanup diamankan dengan commit `08f5d08`.

### Fase 1: Implementasi Engine SQLite & Pembersihan Skema
- Pasang driver SQLite pure-Go (`modernc.org/sqlite` atau `github.com/mattn/go-sqlite3`). Driver pure-Go direkomendasikan karena tidak memerlukan CGo compiler (gcc/mingw) saat cross-compile `server.exe`.
- Tulis konektor database `internal/database/sqlite.go` yang menerapkan PRAGMA WAL, busy_timeout 10000, dan pemisahan pool (`dbRead` vs `dbWrite`).
- Buat runner seeder data awal `cmd/seed/main.go` khusus SQLite.

### Fase 2: Perombakan Backend Core (Pembersihan Modul LMS)
- Hapus direktori/berkas LMS:
  - `handler/course_handler.go`, `service/course_service.go`, `repository/course_repository.go`
  - `handler/gradebook_handler.go`, `service/gradebook_service.go`, `repository/gradebook_repository.go`
  - Rute tugas & kuis di `assessment_*`.
- Sederhanakan `assessment_*` menjadi `question_bank_*`.
- Perbaiki `exam_center_repository.go`:
  - Hapus query fallback ke tabel `courses`.
  - ~~Pasang transaksi database `BeginTx` pada `FinishStudentExam`.~~ **Selesai.**
  - ~~Pasang verifikasi `sync_version` pada `SyncStudentAnswersBatch`.~~ **Selesai** (HTTP 409 + snapshot terbaru).
- Hapus seluruh *hardcode*:
  - Jadikan tingkat kelas fleksibel (1–13) di `user_service.go`.
  - Buat helper reusable `resolveStudentID`.
  - Hapus bypass role di `middleware/auth.go`.

### Fase 3: Perombakan Frontend (Vue 3 Pure CBT)
- Hapus rute dan view LMS dari `router/index.js` (`CoursesView`, `CourseDetailView`, `LessonEditorView`, `GradebookView`).
- Hapus 5 komponen anak LMS di `views/student/components/`.
- Sederhanakan `AdminLayout.vue` dan `TeacherLayout.vue` dari menu kursus, materi, dan rapor.
- Perbarui `LoginView.vue` agar dinamis dan murni bertema CBT Sekolah.
- Dekomposisi `StudentExamWorkspaceView.vue` ke composables dan pasang LRU cache pada `mathRenderer.js`.

### Fase 4: Pembangunan Test Suite Otomatis (Unit & Concurrency Tests)
- Tulis unit test Go (`*_test.go`) untuk:
  - Konsistensi pengacakan opsi CRC32 (`shuffleOptionsDeterministically`).
  - Kalkulasi skor otomatis PG dan bobot esai.
  - Parsing OMML to LaTeX pada rumus matematika naskah Word.
- Buat skrip simulasi konkurensi (Go goroutine runner) untuk mensimulasikan 300 siswa submit ujian secara bersamaan dalam 1 detik guna membuktikan SQLite bebas dari `database is locked`.

### Status Implementasi per 30 November 2026

| Fase | Status | Keterangan |
|---|---|---|
| Fase 0 | **Selesai** | Backup + commit baseline + commit pengamanan WIP |
| Fase 1 | **Selesai** | Driver pure-Go, WAL, dual-pool, seeder SQLite aktif |
| Fase 2 | **Sebagian** | Modul/rute LMS sudah hilang; transaksi `FinishStudentExam` dan verifikasi `sync_version` selesai; **belum**: helper `resolveStudentID`, penghapusan bypass teacher, password CSV hardcoded |
| Fase 3 | **Sebagian** | UI/rute CBT aktif; **belum**: dekomposisi `StudentExamWorkspaceView.vue` dan LRU cache KaTeX |
| Fase 4 | **Sebagian** | `sqlite_test.go` + `shuffle_test.go` + smoke test `cmd/test_cbt_flow`; **belum**: unit test skor/OMML dan stress test 300 siswa |

Detail utang teknis dan urutan prioritas ada di `docs/ROADMAP_CBT.md`.

---

## 7. Pernyataan Penutup Senior Software Engineer

Rencana di atas telah menyeimbangkan **keunggulan pengujian lapangan yang telah Anda rasakan** dengan **ketatnya disiplin arsitektur software engineering**. Sistem baru yang akan kita bangun akan:
1. **Lebih Ringkas:** Menghilangkan ribuan baris kode dead-weight dan seluruh tabel LMS yang tidak terpakai.
2. **Sangat Hemat Biaya:** Berjalan mulus di VPS RAM 1 GB seharga murah tanpa khawatir PostgreSQL crash.
3. **Bebas Hardcode:** Fleksibel untuk SD, SMP, SMA, maupun SMK di seluruh Indonesia.
4. **Teruji Secara Ilmiah:** Dilengkapi unit test dan stress test sebelum diterjunkan kembali ke lapangan.
