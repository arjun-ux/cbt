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
