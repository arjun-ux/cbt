-- =============================================================================
-- Schema: schema_cbt_sqlite.sql
-- Description: Skema Basis Data SQLite Murni Khusus Asesmen & Ujian CBT
--              (Bebas dari Modul LMS Kursus, Tugas, Kuis, & Gradebook Rapor)
-- Dialect: SQLite 3.35+ (Didukung oleh driver modernc.org/sqlite)
-- =============================================================================

PRAGMA foreign_keys = ON;

-- -----------------------------------------------------------------------------
-- 1. Table: users (Identitas Pengguna)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    username TEXT NOT NULL UNIQUE,
    email TEXT,
    password_hash TEXT NOT NULL,
    full_name TEXT NOT NULL,
    phone TEXT,
    avatar_url TEXT,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
    email_verified_at DATETIME,
    last_login_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);

-- -----------------------------------------------------------------------------
-- 2. Table: roles (Peran Akun)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS roles (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE, -- 'super_admin', 'teacher', 'student'
    display_name TEXT NOT NULL,
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- -----------------------------------------------------------------------------
-- 3. Table: user_roles (Pemetaan Pengguna & Peran)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS user_roles (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id TEXT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    assigned_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX IF NOT EXISTS idx_user_roles_user ON user_roles(user_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_role ON user_roles(role_id);

-- -----------------------------------------------------------------------------
-- 4. Table: teacher_profiles (Profil Guru / Pengawas Ruangan)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS teacher_profiles (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    user_id TEXT NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    employee_number TEXT UNIQUE, -- NIP
    specialization TEXT,
    bio TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_teacher_profiles_user ON teacher_profiles(user_id);

-- -----------------------------------------------------------------------------
-- 5. Table: student_profiles (Profil Siswa Peserta Ujian)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS student_profiles (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    user_id TEXT NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    student_number TEXT UNIQUE, -- NISN
    gender TEXT CHECK (gender IN ('L', 'P')),
    birth_date TEXT,
    address TEXT,
    current_grade_level INTEGER NOT NULL DEFAULT 7, -- Fleksibel SD, SMP, SMA (1-13)
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_student_profiles_user ON student_profiles(user_id);
CREATE INDEX IF NOT EXISTS idx_student_profiles_nisn ON student_profiles(student_number);
CREATE INDEX IF NOT EXISTS idx_student_profiles_grade ON student_profiles(current_grade_level);

-- -----------------------------------------------------------------------------
-- 6. Table: academic_years (Tahun Ajaran)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS academic_years (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE, -- e.g. "2026/2027"
    start_date TEXT NOT NULL,
    end_date TEXT NOT NULL,
    is_active INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- -----------------------------------------------------------------------------
-- 7. Table: semesters (Semester)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS semesters (
    id TEXT PRIMARY KEY,
    academic_year_id TEXT NOT NULL REFERENCES academic_years(id) ON DELETE CASCADE,
    name TEXT NOT NULL CHECK (name IN ('Ganjil', 'Genap')),
    start_date TEXT NOT NULL,
    end_date TEXT NOT NULL,
    is_active INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (academic_year_id, name)
);

CREATE INDEX IF NOT EXISTS idx_semesters_ay ON semesters(academic_year_id);

-- -----------------------------------------------------------------------------
-- 8. Table: classes (Rombongan Belajar)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS classes (
    id TEXT PRIMARY KEY,
    semester_id TEXT NOT NULL REFERENCES semesters(id) ON DELETE CASCADE,
    homeroom_teacher_id TEXT REFERENCES teacher_profiles(id) ON DELETE SET NULL,
    grade_level INTEGER NOT NULL,
    name TEXT NOT NULL, -- e.g. "7A", "10-MIPA-1"
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (semester_id, name)
);

CREATE INDEX IF NOT EXISTS idx_classes_semester ON classes(semester_id);
CREATE INDEX IF NOT EXISTS idx_classes_grade ON classes(grade_level);

-- -----------------------------------------------------------------------------
-- 9. Table: class_students (Daftar Siswa dalam Rombel)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS class_students (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    class_id TEXT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    student_id TEXT NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    academic_status TEXT NOT NULL DEFAULT 'active',
    enrolled_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (class_id, student_id)
);

CREATE INDEX IF NOT EXISTS idx_class_students_class ON class_students(class_id);
CREATE INDEX IF NOT EXISTS idx_class_students_student ON class_students(student_id);

-- -----------------------------------------------------------------------------
-- 10. Table: subjects (Mata Pelajaran)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS subjects (
    id TEXT PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    grade_level INTEGER, -- Nullable (NULL = mata pelajaran universal/semua tingkat kelas)
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_subjects_code ON subjects(code);

-- -----------------------------------------------------------------------------
-- 11. Table: question_banks (Bank Naskah Soal)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS question_banks (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    subject_id TEXT NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    grade_level INTEGER, -- Tingkat kelas target bank soal (misal: 7, 8, 9)
    class_id TEXT REFERENCES classes(id) ON DELETE SET NULL,
    teacher_id TEXT REFERENCES teacher_profiles(id) ON DELETE SET NULL,
    created_by_user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    description TEXT,
    mc_weight REAL NOT NULL DEFAULT 100.0,
    essay_weight REAL NOT NULL DEFAULT 0.0,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'rilis', 'archived')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_qb_subject ON question_banks(subject_id);
CREATE INDEX IF NOT EXISTS idx_qb_grade ON question_banks(grade_level);
CREATE INDEX IF NOT EXISTS idx_qb_status ON question_banks(status);

-- -----------------------------------------------------------------------------
-- 12. Table: questions (Butir Pertanyaan: PG & Esai, LaTeX, Media)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS questions (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    bank_id TEXT NOT NULL REFERENCES question_banks(id) ON DELETE CASCADE,
    type TEXT NOT NULL CHECK (type IN ('multiple_choice', 'essay')),
    prompt TEXT NOT NULL,
    options TEXT, -- JSON Array: [{"key":"A","text":"...","image_url":"","is_correct":true}]
    explanation TEXT,
    media_type TEXT NOT NULL DEFAULT 'none' CHECK (media_type IN ('none', 'image', 'audio')),
    media_url TEXT,
    media_settings TEXT, -- JSON String
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_questions_bank ON questions(bank_id);

-- -----------------------------------------------------------------------------
-- 13. Table: exam_rooms (Master Ruangan Ujian)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_rooms (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    name TEXT NOT NULL,
    room_code TEXT NOT NULL UNIQUE,
    capacity INTEGER NOT NULL DEFAULT 36,
    location TEXT,
    description TEXT,
    is_active INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- -----------------------------------------------------------------------------
-- 14. Table: exam_sessions (Master Sesi Waktu Ujian)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_sessions (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    name TEXT NOT NULL,
    session_code TEXT NOT NULL UNIQUE,
    start_time TEXT NOT NULL, -- e.g. "07:30"
    end_time TEXT NOT NULL,   -- e.g. "09:30"
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- -----------------------------------------------------------------------------
-- 15. Table: exam_events (Induk Kegiatan Ujian Sekolah: PTS, PAS, PAT, US, ANBK)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_events (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    academic_year_id TEXT NOT NULL REFERENCES academic_years(id) ON DELETE CASCADE,
    semester_id TEXT NOT NULL REFERENCES semesters(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    exam_type TEXT NOT NULL CHECK (exam_type IN ('pts', 'pas', 'pat', 'us', 'tryout', 'anbk')),
    start_date TEXT NOT NULL,
    end_date TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'ready', 'active', 'ongoing', 'completed', 'archived')),
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ee_ay_sem ON exam_events(academic_year_id, semester_id);
CREATE INDEX IF NOT EXISTS idx_ee_status ON exam_events(status);

-- -----------------------------------------------------------------------------
-- 16. Table: exam_event_classes (Rombel Sasaran Event Ujian)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_event_classes (
    event_id TEXT NOT NULL REFERENCES exam_events(id) ON DELETE CASCADE,
    class_id TEXT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (event_id, class_id)
);

CREATE INDEX IF NOT EXISTS idx_eec_event ON exam_event_classes(event_id);
CREATE INDEX IF NOT EXISTS idx_eec_class ON exam_event_classes(class_id);

-- -----------------------------------------------------------------------------
-- 17. Table: exam_event_allocations (Plotting Meja Siswa Tetap Sepekan)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_event_allocations (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    event_id TEXT NOT NULL REFERENCES exam_events(id) ON DELETE CASCADE,
    student_id TEXT NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    room_id TEXT NOT NULL REFERENCES exam_rooms(id) ON DELETE CASCADE,
    session_id TEXT NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    seat_number INTEGER NOT NULL,
    notes TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (event_id, student_id),
    UNIQUE (event_id, room_id, session_id, seat_number)
);

CREATE INDEX IF NOT EXISTS idx_eea_event ON exam_event_allocations(event_id);
CREATE INDEX IF NOT EXISTS idx_eea_student ON exam_event_allocations(student_id);
CREATE INDEX IF NOT EXISTS idx_eea_room_session ON exam_event_allocations(room_id, session_id);

-- -----------------------------------------------------------------------------
-- 18. Table: exam_schedules (Jadwal Mata Pelajaran di Dalam Event)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_schedules (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    event_id TEXT NOT NULL REFERENCES exam_events(id) ON DELETE CASCADE,
    subject_id TEXT NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    bank_soal_id TEXT REFERENCES question_banks(id) ON DELETE SET NULL,
    exam_date TEXT NOT NULL,
    order_index INTEGER NOT NULL DEFAULT 1,
    duration_minutes INTEGER NOT NULL DEFAULT 90,
    min_duration_minutes INTEGER NOT NULL DEFAULT 35,
    passing_grade REAL NOT NULL DEFAULT 75.0,
    mc_weight REAL NOT NULL DEFAULT 100.0,
    essay_weight REAL NOT NULL DEFAULT 0.0,
    randomize_questions INTEGER NOT NULL DEFAULT 1,
    randomize_options INTEGER NOT NULL DEFAULT 1,
    allow_student_review INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'scheduled', 'ready', 'ongoing', 'completed', 'archived')),
    instructions TEXT,
    is_grades_recapitulated INTEGER NOT NULL DEFAULT 0,
    grades_recapitulated_at DATETIME,
    recapitulated_by_user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_es_event ON exam_schedules(event_id);
CREATE INDEX IF NOT EXISTS idx_es_subject ON exam_schedules(subject_id);
CREATE INDEX IF NOT EXISTS idx_es_date ON exam_schedules(exam_date);

-- -----------------------------------------------------------------------------
-- 19. Table: exam_schedule_classes (Rombel yang Mengikuti Jadwal Mapel)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_schedule_classes (
    schedule_id TEXT NOT NULL REFERENCES exam_schedules(id) ON DELETE CASCADE,
    class_id TEXT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (schedule_id, class_id)
);

CREATE INDEX IF NOT EXISTS idx_esc_schedule ON exam_schedule_classes(schedule_id);
CREATE INDEX IF NOT EXISTS idx_esc_class ON exam_schedule_classes(class_id);

-- -----------------------------------------------------------------------------
-- 20. Table: exam_schedule_rooms (Kontrol Ruangan, Pengawas & Token Ujian)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_schedule_rooms (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    schedule_id TEXT NOT NULL REFERENCES exam_schedules(id) ON DELETE CASCADE,
    room_id TEXT NOT NULL REFERENCES exam_rooms(id) ON DELETE CASCADE,
    session_id TEXT NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    proctor_teacher_id TEXT REFERENCES teacher_profiles(id) ON DELETE SET NULL,
    room_token TEXT NOT NULL,
    is_token_released INTEGER NOT NULL DEFAULT 0,
    token_released_at DATETIME,
    room_status TEXT NOT NULL DEFAULT 'standby' CHECK (room_status IN ('standby', 'in_progress', 'completed', 'closed')),
    bap_notes TEXT,
    bap_signed_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (schedule_id, room_id, session_id)
);

CREATE INDEX IF NOT EXISTS idx_esr_schedule ON exam_schedule_rooms(schedule_id);
CREATE INDEX IF NOT EXISTS idx_esr_room_sess ON exam_schedule_rooms(room_id, session_id);
CREATE INDEX IF NOT EXISTS idx_esr_proctor ON exam_schedule_rooms(proctor_teacher_id);

-- -----------------------------------------------------------------------------
-- 21. Table: student_exam_attempts (Lembar Pengerjaan, Timer, Jawaban & Nilai Siswa)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS student_exam_attempts (
    id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    schedule_id TEXT NOT NULL REFERENCES exam_schedules(id) ON DELETE CASCADE,
    student_id TEXT NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    room_id TEXT NOT NULL REFERENCES exam_rooms(id) ON DELETE CASCADE,
    session_id TEXT NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    attendance_status TEXT NOT NULL DEFAULT 'pending' CHECK (attendance_status IN ('pending', 'present', 'absent', 'sick', 'permit', 'excused')),
    attempt_status TEXT NOT NULL DEFAULT 'not_started' CHECK (attempt_status IN ('not_started', 'in_progress', 'locked_disconnect', 'submitted', 'terminated', 'disqualified')),
    remaining_seconds INTEGER NOT NULL DEFAULT 5400,
    sync_version INTEGER NOT NULL DEFAULT 1, -- Optimistic Locking
    total_questions INTEGER NOT NULL DEFAULT 0,
    total_answered INTEGER NOT NULL DEFAULT 0,
    mc_correct_count INTEGER NOT NULL DEFAULT 0,
    mc_incorrect_count INTEGER NOT NULL DEFAULT 0,
    mc_unanswered_count INTEGER NOT NULL DEFAULT 0,
    mc_score REAL NOT NULL DEFAULT 0.0,
    essay_score REAL NOT NULL DEFAULT 0.0,
    raw_score REAL NOT NULL DEFAULT 0.0,
    final_score REAL NOT NULL DEFAULT 0.0,
    is_passed INTEGER NOT NULL DEFAULT 0,
    started_at DATETIME,
    finished_at DATETIME,
    submitted_at DATETIME,
    student_answers TEXT, -- JSON Array [{question_id, selected_key, student_answer, is_doubtful, answered_at}]
    ip_address TEXT,
    user_agent TEXT,
    device_session_token TEXT,
    device_fingerprint TEXT,
    notes TEXT,
    proctor_action_notes TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (schedule_id, student_id)
);

CREATE INDEX IF NOT EXISTS idx_sea_sched_student ON student_exam_attempts(schedule_id, student_id);
CREATE INDEX IF NOT EXISTS idx_sea_room_sess ON student_exam_attempts(room_id, session_id);
CREATE INDEX IF NOT EXISTS idx_sea_status ON student_exam_attempts(attempt_status);

-- -----------------------------------------------------------------------------
-- 22. Table: system_settings (Identitas Satuan Pendidikan & Kop Resmi Cetak)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS system_settings (
    id TEXT PRIMARY KEY DEFAULT 'default',
    school_name TEXT NOT NULL DEFAULT 'SMP Negeri 1 Indonesia',
    parent_entity TEXT DEFAULT 'PEMERINTAH DAERAH - DINAS PENDIDIKAN',
    npsn TEXT DEFAULT '20102030',
    accreditation TEXT DEFAULT 'A',
    address TEXT DEFAULT 'Jl. Pendidikan No. 1, Komplek Persekolahan',
    subdistrict TEXT DEFAULT '',
    city TEXT DEFAULT 'Kota',
    province TEXT DEFAULT 'Provinsi',
    postal_code TEXT DEFAULT '12345',
    phone TEXT DEFAULT '(021) 12345678',
    email TEXT DEFAULT 'info@sekolah.sch.id',
    website TEXT DEFAULT 'https://sekolah.sch.id',
    logo_url TEXT DEFAULT '',
    principal_name TEXT DEFAULT 'Drs. H. Ahmad Sudrajat, M.Pd.',
    principal_nip TEXT DEFAULT '19750815 200003 1 002',
    exam_committee_name TEXT DEFAULT 'Budi Santoso, S.Pd.',
    exam_committee_nip TEXT DEFAULT '19820412 200801 1 015',
    city_sign TEXT DEFAULT 'Kota Pelajar',
    app_name TEXT DEFAULT 'CBT Exam Center',
    app_slogan TEXT DEFAULT 'Sistem Ujian Berbasis Komputer Modern',
    extra_config TEXT DEFAULT '{}',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
