-- =============================================================================
-- Migration: 008_create_school_exam_center.sql
-- Description: Master Ruang, Sesi, Induk Event Ujian, Alokasi Meja Tetap Sepekan,
--              Jadwal Mapel, Kontrol Token Ruangan & Proctoring Sesi Siswa (CBT/PAS/ANBK)
-- Dialect: PostgreSQL 14+
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Table: exam_rooms (Master Ruangan Ujian)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    room_code VARCHAR(30) NOT NULL UNIQUE,
    capacity INT NOT NULL DEFAULT 36,
    location VARCHAR(150),
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_exam_rooms_active ON exam_rooms (is_active);

-- -----------------------------------------------------------------------------
-- 2. Table: exam_sessions (Master Sesi Waktu Pelaksanaan)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    session_code VARCHAR(30) NOT NULL UNIQUE,
    start_time VARCHAR(10) NOT NULL,
    end_time VARCHAR(10) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- -----------------------------------------------------------------------------
-- 3. Table: exam_events (Induk Kegiatan Ujian Sekolah)
-- Wadah utama (PTS, PAS, PAT, US, Simulasi ANBK) berlaku lintas rombel
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    academic_year_id UUID NOT NULL REFERENCES academic_years(id) ON DELETE CASCADE,
    semester_id UUID NOT NULL REFERENCES semesters(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    exam_type VARCHAR(20) NOT NULL DEFAULT 'pas' CHECK (exam_type IN ('pts', 'pas', 'pat', 'us', 'tryout', 'anbk')),
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'ready', 'active', 'ongoing', 'completed', 'archived')),
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ee_ay_sem ON exam_events (academic_year_id, semester_id);
CREATE INDEX IF NOT EXISTS idx_ee_status ON exam_events (status);
CREATE INDEX IF NOT EXISTS idx_ee_dates ON exam_events (start_date, end_date);

-- -----------------------------------------------------------------------------
-- 4. Table: exam_event_classes (Rombel yang Mengikuti Event)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_event_classes (
    event_id UUID NOT NULL REFERENCES exam_events(id) ON DELETE CASCADE,
    class_id UUID NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (event_id, class_id)
);

CREATE INDEX IF NOT EXISTS idx_eec_class ON exam_event_classes (class_id);

-- -----------------------------------------------------------------------------
-- 5. Table: exam_event_allocations (Plotting Ruang, Sesi, dan Kursi Meja per Event)
-- Berlaku tetap untuk seluruh pekan ujian di event ini
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_event_allocations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES exam_events(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    room_id UUID NOT NULL REFERENCES exam_rooms(id) ON DELETE CASCADE,
    session_id UUID NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    seat_number INT NOT NULL,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (event_id, student_id),
    UNIQUE (event_id, room_id, session_id, seat_number)
);

CREATE INDEX IF NOT EXISTS idx_eea_event ON exam_event_allocations (event_id);
CREATE INDEX IF NOT EXISTS idx_eea_student ON exam_event_allocations (student_id);
CREATE INDEX IF NOT EXISTS idx_eea_room_session ON exam_event_allocations (room_id, session_id);

-- -----------------------------------------------------------------------------
-- 6. Table: exam_schedules (Jadwal Mata Pelajaran di Dalam Event)
-- Menautkan ke Bank Soal Guru
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES exam_events(id) ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    bank_soal_id UUID REFERENCES question_banks(id) ON DELETE SET NULL,
    exam_date DATE NOT NULL,
    start_time VARCHAR(10) NOT NULL,
    end_time VARCHAR(10) NOT NULL,
    duration_minutes INT NOT NULL DEFAULT 90,
    min_duration_minutes INT NOT NULL DEFAULT 35,
    passing_grade NUMERIC(5,2) NOT NULL DEFAULT 75.00,
    mc_weight NUMERIC(5,2) NOT NULL DEFAULT 100.00,
    essay_weight NUMERIC(5,2) NOT NULL DEFAULT 0.00,
    randomize_questions BOOLEAN NOT NULL DEFAULT true,
    randomize_options BOOLEAN NOT NULL DEFAULT true,
    allow_student_review BOOLEAN NOT NULL DEFAULT false,
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'scheduled', 'ready', 'ongoing', 'completed', 'archived')),
    instructions TEXT,
    is_grades_recapitulated BOOLEAN NOT NULL DEFAULT false,
    grades_recapitulated_at TIMESTAMPTZ,
    recapitulated_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_es_event ON exam_schedules (event_id);
CREATE INDEX IF NOT EXISTS idx_es_subject ON exam_schedules (subject_id);
CREATE INDEX IF NOT EXISTS idx_es_date ON exam_schedules (exam_date);

-- -----------------------------------------------------------------------------
-- 6b. Table: exam_schedule_classes (Rombel Sasaran per Jadwal Mata Pelajaran)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_schedule_classes (
    schedule_id UUID NOT NULL REFERENCES exam_schedules(id) ON DELETE CASCADE,
    class_id UUID NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (schedule_id, class_id)
);

CREATE INDEX IF NOT EXISTS idx_esc_schedule ON exam_schedule_classes (schedule_id);
CREATE INDEX IF NOT EXISTS idx_esc_class ON exam_schedule_classes (class_id);


-- -----------------------------------------------------------------------------
-- 7. Table: exam_schedule_rooms (Kontrol Ruangan, Pengawas & Token per Jadwal Mapel)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS exam_schedule_rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    schedule_id UUID NOT NULL REFERENCES exam_schedules(id) ON DELETE CASCADE,
    room_id UUID NOT NULL REFERENCES exam_rooms(id) ON DELETE CASCADE,
    session_id UUID NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    proctor_teacher_id UUID REFERENCES teacher_profiles(id) ON DELETE SET NULL,
    room_token VARCHAR(20) NOT NULL,
    is_token_released BOOLEAN NOT NULL DEFAULT false,
    token_released_at TIMESTAMPTZ,
    room_status VARCHAR(20) NOT NULL DEFAULT 'standby' CHECK (room_status IN ('standby', 'in_progress', 'completed', 'closed')),
    bap_notes TEXT,
    bap_signed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (schedule_id, room_id, session_id)
);

CREATE INDEX IF NOT EXISTS idx_esr_sched ON exam_schedule_rooms (schedule_id);
CREATE INDEX IF NOT EXISTS idx_esr_room_sess ON exam_schedule_rooms (room_id, session_id);
CREATE INDEX IF NOT EXISTS idx_esr_proctor ON exam_schedule_rooms (proctor_teacher_id);

-- -----------------------------------------------------------------------------
-- 8. Table: student_exam_attempts (Sesi Ujian & Lembar Jawaban Siswa)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS student_exam_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    schedule_id UUID NOT NULL REFERENCES exam_schedules(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES student_profiles(id) ON DELETE CASCADE,
    room_id UUID NOT NULL REFERENCES exam_rooms(id) ON DELETE CASCADE,
    session_id UUID NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    attendance_status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (attendance_status IN ('pending', 'present', 'absent', 'sick', 'permit', 'excused')),
    attempt_status VARCHAR(20) NOT NULL DEFAULT 'not_started' CHECK (attempt_status IN ('not_started', 'in_progress', 'locked_disconnect', 'submitted', 'terminated', 'disqualified')),
    remaining_seconds INT NOT NULL DEFAULT 5400,
    total_questions INT NOT NULL DEFAULT 0,
    total_answered INT NOT NULL DEFAULT 0,
    mc_correct_count INT NOT NULL DEFAULT 0,
    mc_incorrect_count INT NOT NULL DEFAULT 0,
    mc_unanswered_count INT NOT NULL DEFAULT 0,
    mc_score NUMERIC(5,2) NOT NULL DEFAULT 0.00,
    essay_score NUMERIC(5,2) NOT NULL DEFAULT 0.00,
    raw_score NUMERIC(5,2) NOT NULL DEFAULT 0.00,
    final_score NUMERIC(5,2) NOT NULL DEFAULT 0.00,
    is_passed BOOLEAN NOT NULL DEFAULT false,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    submitted_at TIMESTAMPTZ,
    student_answers JSONB,
    ip_address VARCHAR(45),
    user_agent TEXT,
    device_session_token VARCHAR(100),
    device_fingerprint VARCHAR(150),
    notes TEXT,
    proctor_action_notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (schedule_id, student_id)
);

CREATE INDEX IF NOT EXISTS idx_sea_sched ON student_exam_attempts (schedule_id);
CREATE INDEX IF NOT EXISTS idx_sea_student ON student_exam_attempts (student_id);
CREATE INDEX IF NOT EXISTS idx_sea_room_sess ON student_exam_attempts (room_id, session_id);
CREATE INDEX IF NOT EXISTS idx_sea_attempt_status ON student_exam_attempts (attempt_status);
