-- =============================================================================
-- LEARNING MANAGEMENT SYSTEM (LMS)
-- Master Complete Database Schema & Initial Seeder
-- Engine: PostgreSQL 14+
-- Generated automatically from modular migrations
-- =============================================================================



-- >>> START MIGRATION: 001_create_core_identity_and_rbac.sql <<<

-- =============================================================================
-- Migration: 001_create_core_identity_and_rbac.sql
-- Description: Core Users, Roles, Permissions, and RBAC Mapping Tables
-- Dialect: PostgreSQL 14+
-- =============================================================================

-- Pastikan ekstensi UUID aktif (bawaan PostgreSQL 13+ sudah mendukung gen_random_uuid())
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- -----------------------------------------------------------------------------
-- 1. Table: users
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(100),
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    avatar_url TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
    email_verified_at TIMESTAMPTZ,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email ON users (LOWER(email)) WHERE deleted_at IS NULL AND email IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_username ON users (LOWER(username)) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_users_status ON users (status) WHERE deleted_at IS NULL;

-- -----------------------------------------------------------------------------
-- 2. Table: roles
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(50) NOT NULL UNIQUE,
    display_name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- -----------------------------------------------------------------------------
-- 3. Table: permissions
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    module VARCHAR(50) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_permissions_module ON permissions (module);

-- -----------------------------------------------------------------------------
-- 4. Table: user_roles
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles (role_id);

-- -----------------------------------------------------------------------------
-- 5. Table: role_permissions
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS role_permissions (
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (role_id, permission_id)
);

CREATE INDEX IF NOT EXISTS idx_role_permissions_permission_id ON role_permissions (permission_id);


-- >>> END MIGRATION: 001_create_core_identity_and_rbac.sql <<<


-- >>> START MIGRATION: 002_create_profiles.sql <<<

-- =============================================================================
-- Migration: 002_create_profiles.sql
-- Description: Teacher and Student Specific Profile Tables
-- Dialect: PostgreSQL 14+
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Table: teacher_profiles
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS teacher_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    employee_number VARCHAR(50) UNIQUE,
    specialization VARCHAR(100),
    bio TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_teacher_profiles_emp_no ON teacher_profiles (employee_number);

-- -----------------------------------------------------------------------------
-- 2. Table: student_profiles
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS student_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    student_number VARCHAR(50) UNIQUE,
    gender VARCHAR(10) CHECK (gender IN ('L', 'P')),
    birth_date DATE,
    address TEXT,
    current_grade_level INT NOT NULL DEFAULT 7 CHECK (current_grade_level BETWEEN 1 AND 13),
    enrollment_status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (enrollment_status IN ('active', 'graduated', 'transferred', 'dropped_out')),
    graduation_date DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_student_profiles_student_no ON student_profiles (student_number);
CREATE INDEX IF NOT EXISTS idx_student_profiles_grade ON student_profiles (current_grade_level);
CREATE INDEX IF NOT EXISTS idx_student_profiles_status ON student_profiles (enrollment_status);


-- >>> END MIGRATION: 002_create_profiles.sql <<<


-- >>> START MIGRATION: 003_create_academic_structure.sql <<<

-- =============================================================================
-- Migration: 003_create_academic_structure.sql
-- Description: Academic Years, Semesters, Departments, Classes, Roster, Subjects & Promotions
-- Dialect: PostgreSQL 14+
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Table: academic_years
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS academic_years (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(20) NOT NULL UNIQUE,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_academic_years_active ON academic_years (is_active);

-- -----------------------------------------------------------------------------
-- 2. Table: semesters
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS semesters (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    academic_year_id UUID NOT NULL REFERENCES academic_years(id) ON DELETE CASCADE,
    name VARCHAR(20) NOT NULL CHECK (name IN ('Ganjil', 'Genap')),
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (academic_year_id, name)
);

CREATE INDEX IF NOT EXISTS idx_semesters_active ON semesters (is_active);

-- -----------------------------------------------------------------------------
-- 3. Table: departments
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS departments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(20) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- -----------------------------------------------------------------------------
-- 4. Table: classes (Rombongan Belajar)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS classes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    semester_id UUID NOT NULL REFERENCES semesters(id) ON DELETE RESTRICT,
    department_id UUID NOT NULL REFERENCES departments(id) ON DELETE RESTRICT,
    homeroom_teacher_id UUID REFERENCES teacher_profiles(id) ON DELETE SET NULL,
    grade_level INT NOT NULL CHECK (grade_level BETWEEN 1 AND 13),
    name VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    UNIQUE (semester_id, name)
);

CREATE INDEX IF NOT EXISTS idx_classes_semester ON classes (semester_id);
CREATE INDEX IF NOT EXISTS idx_classes_department ON classes (department_id);
CREATE INDEX IF NOT EXISTS idx_classes_grade ON classes (grade_level);

-- -----------------------------------------------------------------------------
-- 5. Table: class_students
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS class_students (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    class_id UUID NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    academic_status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (academic_status IN ('active', 'promoted', 'retained', 'graduated', 'transferred')),
    enrolled_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    promoted_at TIMESTAMPTZ,
    notes TEXT,
    UNIQUE (class_id, student_id)
);

CREATE INDEX IF NOT EXISTS idx_class_students_class ON class_students (class_id);
CREATE INDEX IF NOT EXISTS idx_class_students_student ON class_students (student_id);
CREATE INDEX IF NOT EXISTS idx_class_students_status ON class_students (academic_status);

-- -----------------------------------------------------------------------------
-- 6. Table: student_promotions (Riwayat Kenaikan & Kelulusan)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS student_promotions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id UUID NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    academic_year_id UUID NOT NULL REFERENCES academic_years(id) ON DELETE RESTRICT,
    from_class_id UUID NOT NULL REFERENCES classes(id) ON DELETE RESTRICT,
    to_class_id UUID REFERENCES classes(id) ON DELETE RESTRICT,
    action_type VARCHAR(20) NOT NULL CHECK (action_type IN ('promote', 'retain', 'graduate')),
    decision_date DATE NOT NULL DEFAULT CURRENT_DATE,
    processed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_student_promotions_student ON student_promotions (student_id);
CREATE INDEX IF NOT EXISTS idx_student_promotions_year ON student_promotions (academic_year_id);

-- -----------------------------------------------------------------------------
-- 7. Table: subjects
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS subjects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(20) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);


-- >>> END MIGRATION: 003_create_academic_structure.sql <<<


-- >>> START MIGRATION: 004_create_courses_and_curriculum.sql <<<

-- =============================================================================
-- Migration: 004_create_courses_and_curriculum.sql
-- Description: Courses, Syllabus Sections, Lessons, Attachments, Enrollments & Progress
-- Dialect: PostgreSQL 14+
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Table: courses
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS courses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subject_id UUID NOT NULL REFERENCES subjects(id) ON DELETE RESTRICT,
    class_id UUID NOT NULL REFERENCES classes(id) ON DELETE RESTRICT,
    teacher_id UUID NOT NULL REFERENCES teacher_profiles(id) ON DELETE RESTRICT,
    title VARCHAR(150) NOT NULL,
    description TEXT,
    thumbnail_url TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    UNIQUE (subject_id, class_id)
);

CREATE INDEX IF NOT EXISTS idx_courses_subject ON courses (subject_id);
CREATE INDEX IF NOT EXISTS idx_courses_class ON courses (class_id);
CREATE INDEX IF NOT EXISTS idx_courses_teacher ON courses (teacher_id);
CREATE INDEX IF NOT EXISTS idx_courses_status ON courses (status) WHERE deleted_at IS NULL;

-- -----------------------------------------------------------------------------
-- 2. Table: course_sections (Bab / Modul)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS course_sections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    order_index INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_course_sections_course ON course_sections (course_id, order_index);

-- -----------------------------------------------------------------------------
-- 3. Table: lessons (Materi Pelajaran)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS lessons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    section_id UUID NOT NULL REFERENCES course_sections(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'text' CHECK (type IN ('text', 'video', 'document', 'embed')),
    content TEXT,
    order_index INT NOT NULL DEFAULT 1,
    is_mandatory BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_lessons_section ON lessons (section_id, order_index);

-- -----------------------------------------------------------------------------
-- 4. Table: attachments
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lesson_id UUID REFERENCES lessons(id) ON DELETE CASCADE,
    file_name VARCHAR(255) NOT NULL,
    file_path TEXT NOT NULL,
    file_size BIGINT NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_attachments_lesson ON attachments (lesson_id);

-- -----------------------------------------------------------------------------
-- 5. Table: enrollments
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS enrollments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed', 'dropped')),
    enrolled_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMPTZ,
    UNIQUE (course_id, student_id)
);

CREATE INDEX IF NOT EXISTS idx_enrollments_course ON enrollments (course_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_student ON enrollments (student_id);

-- -----------------------------------------------------------------------------
-- 6. Table: lesson_progress
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS lesson_progress (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lesson_id UUID NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    is_completed BOOLEAN NOT NULL DEFAULT false,
    completed_at TIMESTAMPTZ,
    UNIQUE (lesson_id, student_id)
);

CREATE INDEX IF NOT EXISTS idx_lesson_progress_student ON lesson_progress (student_id);


-- >>> END MIGRATION: 004_create_courses_and_curriculum.sql <<<


-- >>> START MIGRATION: 005_create_assessments_and_gradebook.sql <<<

-- =============================================================================
-- Migration: 005_create_assessments_and_gradebook.sql
-- Description: Assignments, Submissions, Question Banks, Quizzes, Attempts & Gradebook
-- Dialect: PostgreSQL 14+
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Table: assignments (Tugas)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    instructions TEXT,
    max_score NUMERIC(5,2) NOT NULL DEFAULT 100.00,
    due_date TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_assignments_course ON assignments (course_id);
CREATE INDEX IF NOT EXISTS idx_assignments_due_date ON assignments (due_date);

-- -----------------------------------------------------------------------------
-- 2. Table: assignment_submissions (Pengumpulan Tugas Siswa)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS assignment_submissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assignment_id UUID NOT NULL REFERENCES assignments(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    submission_text TEXT,
    file_url TEXT,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    score NUMERIC(5,2),
    feedback TEXT,
    graded_at TIMESTAMPTZ,
    UNIQUE (assignment_id, student_id)
);

CREATE INDEX IF NOT EXISTS idx_assignment_submissions_assign ON assignment_submissions (assignment_id);
CREATE INDEX IF NOT EXISTS idx_assignment_submissions_student ON assignment_submissions (student_id);

-- -----------------------------------------------------------------------------
-- 3. Table: question_banks (Bank Soal)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS question_banks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subject_id UUID NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    class_id UUID REFERENCES classes(id) ON DELETE SET NULL,
    teacher_id UUID REFERENCES teacher_profiles(id) ON DELETE SET NULL,
    created_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    title VARCHAR(150) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'rilis', 'archived')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_question_banks_subject ON question_banks (subject_id);
CREATE INDEX IF NOT EXISTS idx_question_banks_class ON question_banks (class_id);
CREATE INDEX IF NOT EXISTS idx_question_banks_teacher ON question_banks (teacher_id);
CREATE INDEX IF NOT EXISTS idx_question_banks_created_by ON question_banks (created_by_user_id);
CREATE INDEX IF NOT EXISTS idx_question_banks_status ON question_banks (status);

-- -----------------------------------------------------------------------------
-- 4. Table: questions (Butir Pertanyaan)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bank_id UUID NOT NULL REFERENCES question_banks(id) ON DELETE CASCADE,
    type VARCHAR(20) NOT NULL CHECK (type IN ('multiple_choice', 'essay')),
    prompt TEXT NOT NULL,
    options JSONB,
    explanation TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_questions_bank ON questions (bank_id);

-- -----------------------------------------------------------------------------
-- 5. Table: quizzes (Kuis / Ujian Online)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS quizzes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    description TEXT,
    duration_minutes INT NOT NULL DEFAULT 60,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    shuffle_questions BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_quizzes_course ON quizzes (course_id);

-- -----------------------------------------------------------------------------
-- 6. Table: quiz_questions
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS quiz_questions (
    quiz_id UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE RESTRICT,
    points NUMERIC(5,2) NOT NULL DEFAULT 10.00,
    order_index INT NOT NULL DEFAULT 1,
    PRIMARY KEY (quiz_id, question_id)
);

-- -----------------------------------------------------------------------------
-- 7. Table: quiz_attempts (Sesi Pengerjaan Siswa)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS quiz_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    quiz_id UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    started_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    finished_at TIMESTAMPTZ,
    final_score NUMERIC(5,2),
    status VARCHAR(20) NOT NULL DEFAULT 'in_progress' CHECK (status IN ('in_progress', 'submitted', 'graded')),
    student_answers JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_quiz_attempts_quiz ON quiz_attempts (quiz_id);
CREATE INDEX IF NOT EXISTS idx_quiz_attempts_student ON quiz_attempts (student_id);

-- -----------------------------------------------------------------------------
-- 8. Table: grade_items (Komponen Buku Nilai)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS grade_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    weight NUMERIC(5,2) NOT NULL DEFAULT 1.00,
    max_score NUMERIC(5,2) NOT NULL DEFAULT 100.00,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_grade_items_course ON grade_items (course_id);

-- -----------------------------------------------------------------------------
-- 9. Table: grades (Buku Nilai Siswa)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS grades (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    grade_item_id UUID NOT NULL REFERENCES grade_items(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    score NUMERIC(5,2) NOT NULL DEFAULT 0.00,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (grade_item_id, student_id)
);

CREATE INDEX IF NOT EXISTS idx_grades_item ON grades (grade_item_id);
CREATE INDEX IF NOT EXISTS idx_grades_student ON grades (student_id);


-- >>> END MIGRATION: 005_create_assessments_and_gradebook.sql <<<


-- >>> START MIGRATION: 006_create_attendance_and_audit.sql <<<

-- =============================================================================
-- Migration: 006_create_attendance_and_audit.sql
-- Description: Attendance Sessions, Records, Announcements, Notifications & Audit Logs
-- Dialect: PostgreSQL 14+
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Table: attendance_sessions (Sesi Presensi Pertemuan)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS attendance_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    session_date DATE NOT NULL DEFAULT CURRENT_DATE,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_attendance_sessions_course ON attendance_sessions (course_id, session_date);

-- -----------------------------------------------------------------------------
-- 2. Table: attendance_records (Rekap Kehadiran Siswa)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS attendance_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID NOT NULL REFERENCES attendance_sessions(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'present' CHECK (status IN ('present', 'sick', 'permitted', 'absent')),
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    notes TEXT,
    UNIQUE (session_id, student_id)
);

CREATE INDEX IF NOT EXISTS idx_attendance_records_session ON attendance_records (session_id);
CREATE INDEX IF NOT EXISTS idx_attendance_records_student ON attendance_records (student_id);

-- -----------------------------------------------------------------------------
-- 3. Table: announcements (Pengumuman)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS announcements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    course_id UUID REFERENCES courses(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    content TEXT NOT NULL,
    is_pinned BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_announcements_course ON announcements (course_id);

-- -----------------------------------------------------------------------------
-- 4. Table: notifications (Notifikasi Personal)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    message TEXT NOT NULL,
    type VARCHAR(50) NOT NULL DEFAULT 'info',
    action_url TEXT,
    is_read BOOLEAN NOT NULL DEFAULT false,
    read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_notifications_user_read ON notifications (user_id, is_read);

-- -----------------------------------------------------------------------------
-- 5. Table: audit_logs (Jejak Aktivitas Sistem)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    entity VARCHAR(50) NOT NULL,
    entity_id UUID,
    details JSONB,
    ip_address VARCHAR(45),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_user_date ON audit_logs (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs (action);


-- >>> END MIGRATION: 006_create_attendance_and_audit.sql <<<


-- >>> START MIGRATION: 007_create_indexes_and_triggers.sql <<<

-- =============================================================================
-- Migration: 007_create_indexes_and_triggers.sql
-- Description: Automatic updated_at Triggers and Performance Helper Procedures
-- Dialect: PostgreSQL 14+
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Trigger Function: update_updated_at_column()
-- -----------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- -----------------------------------------------------------------------------
-- 2. Attach updated_at Triggers to All Relevant Tables
-- -----------------------------------------------------------------------------

DO $$
DECLARE
    tbl text;
    tables text[] := ARRAY[
        'users',
        'roles',
        'permissions',
        'teacher_profiles',
        'student_profiles',
        'academic_years',
        'semesters',
        'departments',
        'classes',
        'subjects',
        'courses',
        'course_sections',
        'lessons',
        'assignments',
        'question_banks',
        'questions',
        'quizzes',
        'grade_items',
        'grades',
        'announcements'
    ];
BEGIN
    FOREACH tbl IN ARRAY tables LOOP
        EXECUTE format('DROP TRIGGER IF EXISTS trg_update_updated_at ON %I;', tbl);
        EXECUTE format('
            CREATE TRIGGER trg_update_updated_at
            BEFORE UPDATE ON %I
            FOR EACH ROW
            EXECUTE FUNCTION update_updated_at_column();
        ', tbl);
    END LOOP;
END;
$$;


-- >>> END MIGRATION: 007_create_indexes_and_triggers.sql <<<


-- >>> START SEED: 001_seed_initial_data.sql <<<

-- =============================================================================
-- Seed: 001_seed_initial_data.sql
-- Description: Master Seed Data Kurikulum & Lingkungan Sekolah Menengah Pertama (SMP)
-- Dialect: PostgreSQL 14+
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Seed Roles
-- -----------------------------------------------------------------------------
INSERT INTO roles (id, name, display_name, description) VALUES
    ('00000000-0000-0000-0000-000000000001', 'super_admin', 'Super Administrator', 'Akses penuh ke seluruh konfigurasi, data institusi, dan audit sistem'),
    ('00000000-0000-0000-0000-000000000002', 'admin', 'Administrator Akademik', 'Pengelolaan pengguna, jadwal akademik, rombel SMP, dan kurikulum'),
    ('00000000-0000-0000-0000-000000000003', 'teacher', 'Guru / Pendidik SMP', 'Pengelolaan kursus, materi, penugasan, kuis, dan penilaian siswa SMP'),
    ('00000000-0000-0000-0000-000000000004', 'student', 'Siswa / Peserta Didik SMP', 'Mengikuti materi pembelajaran, mengumpulkan tugas, dan mengikuti kuis')
ON CONFLICT (name) DO UPDATE SET 
    display_name = EXCLUDED.display_name,
    description = EXCLUDED.description;

-- -----------------------------------------------------------------------------
-- 2. Seed Permissions
-- -----------------------------------------------------------------------------
INSERT INTO permissions (name, module, description) VALUES
    -- Modul Pengguna
    ('users.view', 'users', 'Melihat daftar dan detail pengguna'),
    ('users.create', 'users', 'Mendaftarkan pengguna baru'),
    ('users.edit', 'users', 'Mengubah data pengguna dan peran'),
    ('users.delete', 'users', 'Menonaktifkan atau menghapus akun pengguna'),
    -- Modul Akademik SMP
    ('academic.view', 'academic', 'Melihat struktur tahun ajaran, semester, dan rombel'),
    ('academic.manage', 'academic', 'Mengelola tahun ajaran, rombel, dan kenaikan kelas siswa'),
    -- Modul Kursus & Silabus
    ('courses.view', 'courses', 'Melihat daftar katalog kursus'),
    ('courses.create', 'courses', 'Membuat kelas kursus baru'),
    ('courses.edit', 'courses', 'Menyusun silabus, bab, dan materi kursus'),
    ('courses.delete', 'courses', 'Mengarsipkan atau menghapus kursus'),
    -- Modul Asesmen & Nilai
    ('assignments.manage', 'assessments', 'Membuat dan mengoreksi tugas siswa'),
    ('quizzes.manage', 'assessments', 'Mengelola bank soal dan kuis online'),
    ('grades.view', 'grades', 'Melihat rekap nilai siswa'),
    ('grades.manage', 'grades', 'Menginput bobot dan mempublikasikan buku nilai')
ON CONFLICT (name) DO NOTHING;

-- -----------------------------------------------------------------------------
-- 3. Map Permissions to Roles
-- -----------------------------------------------------------------------------
-- Super Admin: Semua izin
INSERT INTO role_permissions (role_id, permission_id)
SELECT '00000000-0000-0000-0000-000000000001', id FROM permissions
ON CONFLICT DO NOTHING;

-- Admin Akademik
INSERT INTO role_permissions (role_id, permission_id)
SELECT '00000000-0000-0000-0000-000000000002', id FROM permissions 
WHERE module IN ('users', 'academic', 'courses', 'grades')
ON CONFLICT DO NOTHING;

-- Guru SMP
INSERT INTO role_permissions (role_id, permission_id)
SELECT '00000000-0000-0000-0000-000000000003', id FROM permissions 
WHERE name IN ('courses.view', 'courses.edit', 'assignments.manage', 'quizzes.manage', 'grades.view', 'grades.manage')
ON CONFLICT DO NOTHING;

-- Siswa SMP
INSERT INTO role_permissions (role_id, permission_id)
SELECT '00000000-0000-0000-0000-000000000004', id FROM permissions 
WHERE name IN ('courses.view', 'grades.view')
ON CONFLICT DO NOTHING;

-- -----------------------------------------------------------------------------
-- 4. Seed Akun Pengguna Awal
-- Password default seluruh akun seed: Admin123!
-- -----------------------------------------------------------------------------
INSERT INTO users (id, username, email, password_hash, full_name, phone, status, email_verified_at) VALUES
    -- 1. Super Administrator
    ('10000000-0000-0000-0000-000000000001', 'superadmin', 'admin@eduplatform.ac.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Super Administrator SMP', '081234567890', 'active', CURRENT_TIMESTAMP),
    -- 2. Guru SMP: Drs. Budi Santoso, M.Pd. (Matematika)
    ('10000000-0000-0000-0000-000000000002', 'budi.santoso', 'budi.santoso@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Drs. Budi Santoso, M.Pd.', '081234567891', 'active', CURRENT_TIMESTAMP),
    -- 3. Guru SMP: Siti Aminah, S.Pd. (IPA)
    ('10000000-0000-0000-0000-000000000003', 'siti.aminah', 'siti.aminah@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Siti Aminah, S.Pd.', '081234567892', 'active', CURRENT_TIMESTAMP),
    -- 4. Siswa Kelas 7: Ahmad Rizki Pratama
    ('10000000-0000-0000-0000-000000000004', 'ahmad.rizki', 'ahmad.rizki@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Ahmad Rizki Pratama', '081234567893', 'active', CURRENT_TIMESTAMP),
    -- 5. Siswa Kelas 7: Zahra Aulia Putri
    ('10000000-0000-0000-0000-000000000005', 'zahra.aulia', 'zahra.aulia@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Zahra Aulia Putri', '081234567894', 'active', CURRENT_TIMESTAMP),
    -- 6. Siswa Kelas 8: Dimas Setiawan
    ('10000000-0000-0000-0000-000000000006', 'dimas.setiawan', 'dimas.setiawan@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Dimas Setiawan', '081234567895', 'active', CURRENT_TIMESTAMP)
ON CONFLICT (username) DO UPDATE SET full_name = EXCLUDED.full_name;

-- Relasi Akun Pengguna ke Peran (user_roles)
INSERT INTO user_roles (user_id, role_id) VALUES
    ('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001'), -- Super Admin
    ('10000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000003'), -- Guru Budi
    ('10000000-0000-0000-0000-000000000003', '00000000-0000-0000-0000-000000000003'), -- Guru Siti
    ('10000000-0000-0000-0000-000000000004', '00000000-0000-0000-0000-000000000004'), -- Siswa Ahmad (Kelas 7)
    ('10000000-0000-0000-0000-000000000005', '00000000-0000-0000-0000-000000000004'), -- Siswa Zahra (Kelas 7)
    ('10000000-0000-0000-0000-000000000006', '00000000-0000-0000-0000-000000000004')  -- Siswa Dimas (Kelas 8)
ON CONFLICT DO NOTHING;

-- -----------------------------------------------------------------------------
-- 5. Seed Profil Khusus Pendidik & Siswa SMP
-- -----------------------------------------------------------------------------
-- Profil Guru SMP
INSERT INTO teacher_profiles (id, user_id, employee_number, specialization, bio) VALUES
    ('11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', '197805122005011003', 'Matematika SMP', 'Pendidik bidang Matematika dan Pembina Olimpiade Sains SMP.'),
    ('11000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000003', '198503202009022005', 'Ilmu Pengetahuan Alam (IPA)', 'Pendidik bidang IPA Terpadu dan Kepala Laboratorium Sains SMP.')
ON CONFLICT (user_id) DO NOTHING;

-- Profil Siswa SMP (Kelas 7 dan 8)
INSERT INTO student_profiles (id, user_id, student_number, gender, birth_date, address, current_grade_level, enrollment_status) VALUES
    ('12000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000004', '0098765431', 'L', '2013-05-14', 'Jl. Merdeka No. 12', 7, 'active'),
    ('12000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000005', '0098765432', 'P', '2013-08-22', 'Jl. Melati Indah No. 45', 7, 'active'),
    ('12000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000006', '0087654321', 'L', '2012-03-10', 'Jl. Sudirman No. 88', 8, 'active')
ON CONFLICT (user_id) DO NOTHING;

-- -----------------------------------------------------------------------------
-- 6. Seed Struktur Akademik SMP (Tahun Ajaran, Semester, Program, Rombel)
-- -----------------------------------------------------------------------------
-- Tahun Ajaran 2026/2027
INSERT INTO academic_years (id, name, start_date, end_date, is_active) VALUES
    ('20000000-0000-0000-0000-000000000001', '2026/2027', '2026-07-15', '2027-06-25', true)
ON CONFLICT (name) DO UPDATE SET is_active = EXCLUDED.is_active;

-- Semester Ganjil 2026/2027 (Aktif)
INSERT INTO semesters (id, academic_year_id, name, start_date, end_date, is_active) VALUES
    ('21000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000001', 'Ganjil', '2026-07-15', '2026-12-20', true)
ON CONFLICT (academic_year_id, name) DO UPDATE SET is_active = EXCLUDED.is_active;

-- Semester Genap 2026/2027 (Inaktif)
INSERT INTO semesters (id, academic_year_id, name, start_date, end_date, is_active) VALUES
    ('21000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000001', 'Genap', '2027-01-05', '2027-06-25', false)
ON CONFLICT (academic_year_id, name) DO NOTHING;

-- Program Pembelajaran SMP (Departments)
INSERT INTO departments (id, code, name, description) VALUES
    ('30000000-0000-0000-0000-000000000001', 'REG', 'SMP Program Reguler', 'Kurikulum Nasional Merdeka untuk jenjang Sekolah Menengah Pertama'),
    ('30000000-0000-0000-0000-000000000002', 'BILING', 'SMP Program Bilingual', 'Kelas pengayaan bahasa asing dwibahasa dan sains internasional'),
    ('30000000-0000-0000-0000-000000000003', 'TAHFIDZ', 'SMP Program Keagamaan / Tahfidz', 'Program penguatan karakter, nilai religius, dan hafalan Al-Quran')
ON CONFLICT (code) DO NOTHING;

-- Mata Pelajaran SMP Lengkap (Kurikulum Merdeka)
INSERT INTO subjects (id, code, name, description) VALUES
    ('40000000-0000-0000-0000-000000000001', 'MTK-7', 'Matematika', 'Aljabar, bilangan, geometri, dan statistika dasar SMP'),
    ('40000000-0000-0000-0000-000000000002', 'IPA-7', 'Ilmu Pengetahuan Alam (IPA)', 'Biologi, fisika dasar, dan kimia lingkungan terpadu'),
    ('40000000-0000-0000-0000-000000000003', 'IPS-7', 'Ilmu Pengetahuan Sosial (IPS)', 'Geografi, sejarah nusantara, sosiologi, dan ekonomi kerakyatan'),
    ('40000000-0000-0000-0000-000000000004', 'BIN-7', 'Bahasa Indonesia', 'Literasi teks observasi, puisi rakyat, fabel, dan tata bahasa baku'),
    ('40000000-0000-0000-0000-000000000005', 'BING-7', 'Bahasa Inggris', 'Komunikasi lisan, teks deskriptif, naratif, dan percakapan harian'),
    ('40000000-0000-0000-0000-000000000006', 'INF-7', 'Informatika', 'Berpikir komputasional, algoritma dasar, dan pemanfaatan TIK'),
    ('40000000-0000-0000-0000-000000000007', 'PAI-7', 'Pendidikan Agama dan Budi Pekerti', 'Nilai ketuhanan, akhlak mulia, dan toleransi beragama'),
    ('40000000-0000-0000-0000-000000000008', 'PPKN-7', 'Pendidikan Pancasila', 'Wawasan kebangsaan, norma hukum, dan hak kewajiban warga negara'),
    ('40000000-0000-0000-0000-000000000009', 'PJOK-7', 'Pendidikan Jasmani & Kesehatan', 'Kebugaran jasmani, permainan bola besar/kecil, dan gaya hidup sehat'),
    ('40000000-0000-0000-0000-000000000010', 'SNB-7', 'Seni Budaya & Prakarya', 'Seni rupa daerah, seni musik, dan kerajinan tangan kreatif')
ON CONFLICT (code) DO NOTHING;

-- Rombongan Belajar SMP (Kelas 7, 8, dan 9)
INSERT INTO classes (id, semester_id, department_id, homeroom_teacher_id, grade_level, name) VALUES
    -- Kelas VII-A (Wali Kelas: Drs. Budi Santoso, M.Pd.)
    ('50000000-0000-0000-0000-000000000001', '21000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000001', 7, 'VII-A'),
    -- Kelas VII-B (Wali Kelas: Siti Aminah, S.Pd.)
    ('50000000-0000-0000-0000-000000000002', '21000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000002', 7, 'VII-B'),
    -- Kelas VIII-A
    ('50000000-0000-0000-0000-000000000003', '21000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', NULL, 8, 'VIII-A'),
    -- Kelas IX-A
    ('50000000-0000-0000-0000-000000000004', '21000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', NULL, 9, 'IX-A')
ON CONFLICT (semester_id, name) DO NOTHING;

-- Roster Penempatan Siswa ke Rombel (class_students)
INSERT INTO class_students (class_id, student_id, academic_status) VALUES
    ('50000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000001', 'active'), -- Ahmad di VII-A
    ('50000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000002', 'active'), -- Zahra di VII-A
    ('50000000-0000-0000-0000-000000000003', '12000000-0000-0000-0000-000000000003', 'active')  -- Dimas di VIII-A
ON CONFLICT (class_id, student_id) DO NOTHING;

-- -----------------------------------------------------------------------------
-- 7. Seed Kursus Pembelajaran SMP Awal
-- -----------------------------------------------------------------------------
INSERT INTO courses (id, subject_id, class_id, teacher_id, title, description, status) VALUES
    -- Kursus Matematika VII-A
    (
        '60000000-0000-0000-0000-000000000001',
        '40000000-0000-0000-0000-000000000001',
        '50000000-0000-0000-0000-000000000001',
        '11000000-0000-0000-0000-000000000001',
        'Matematika Kelas VII-A',
        'Pembelajaran Matematika jenjang SMP Kelas 7 Semester Ganjil mencakup bilangan bulat, aljabar, dan persamaan linear satu variabel.',
        'published'
    ),
    -- Kursus IPA VII-A
    (
        '60000000-0000-0000-0000-000000000002',
        '40000000-0000-0000-0000-000000000002',
        '50000000-0000-0000-0000-000000000001',
        '11000000-0000-0000-0000-000000000002',
        'Ilmu Pengetahuan Alam (IPA) VII-A',
        'Pembelajaran IPA Terpadu Kelas 7 mencakup metode ilmiah, zat dan perubahannya, suhu dan kalor, serta ekosistem lingkungan.',
        'published'
    )
ON CONFLICT (subject_id, class_id) DO NOTHING;

-- Pendaftaran Siswa ke Kursus (Enrollments)
INSERT INTO enrollments (course_id, student_id, status) VALUES
    ('60000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000001', 'active'), -- Ahmad di MTK
    ('60000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000002', 'active'), -- Zahra di MTK
    ('60000000-0000-0000-0000-000000000002', '12000000-0000-0000-0000-000000000001', 'active'), -- Ahmad di IPA
    ('60000000-0000-0000-0000-000000000002', '12000000-0000-0000-0000-000000000002', 'active')  -- Zahra di IPA
ON CONFLICT (course_id, student_id) DO NOTHING;

-- Silabus / Bab Kursus Matematika VII-A
INSERT INTO course_sections (id, course_id, title, order_index) VALUES
    ('70000000-0000-0000-0000-000000000001', '60000000-0000-0000-0000-000000000001', 'Bab 1: Bilangan Bulat dan Pecahan', 1),
    ('70000000-0000-0000-0000-000000000002', '60000000-0000-0000-0000-000000000001', 'Bab 2: Bentuk Aljabar Sederhana', 2)
ON CONFLICT DO NOTHING;

-- Materi Pelajaran Matematika
INSERT INTO lessons (id, section_id, title, type, content, order_index, is_mandatory) VALUES
    (
        '80000000-0000-0000-0000-000000000001',
        '70000000-0000-0000-0000-000000000001',
        'Pengenalan dan Sifat Operasi Bilangan Bulat',
        'text',
        'Bilangan bulat terdiri atas bilangan bulat positif, nol, dan bilangan bulat negatif. Operasi penjumlahan, pengurangan, perkalian, dan pembagian memiliki aturan tanda khusus yang harus dipahami.',
        1,
        true
    )
ON CONFLICT DO NOTHING;

-- Tugas Matematika Siswa
INSERT INTO assignments (id, course_id, title, instructions, max_score, due_date) VALUES
    (
        '90000000-0000-0000-0000-000000000001',
        '60000000-0000-0000-0000-000000000001',
        'Latihan Mandiri 1: Operasi Hitung Campuran',
        'Kerjakan 5 soal latihan bilangan bulat pada buku paket halaman 15 di buku catatan masing-masing, lalu foto dan unggah hasilnya di sini.',
        100.00,
        CURRENT_TIMESTAMP + INTERVAL '7 days'
    )
ON CONFLICT DO NOTHING;


-- >>> END SEED: 001_seed_initial_data.sql <<<
