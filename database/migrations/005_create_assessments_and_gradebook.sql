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
    section_id UUID REFERENCES course_sections(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    instructions TEXT,
    max_score NUMERIC(5,2) NOT NULL DEFAULT 100.00,
    due_date TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_assignments_course ON assignments (course_id);
CREATE INDEX IF NOT EXISTS idx_assignments_section ON assignments (section_id);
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
    media_type VARCHAR(20) NOT NULL DEFAULT 'none' CHECK (media_type IN ('none', 'image', 'audio')),
    media_url TEXT,
    media_settings JSONB,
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
    section_id UUID REFERENCES course_sections(id) ON DELETE CASCADE,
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
CREATE INDEX IF NOT EXISTS idx_quizzes_section ON quizzes (section_id);

-- -----------------------------------------------------------------------------
-- 6. Table: quiz_questions
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS quiz_questions (
    quiz_id UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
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
