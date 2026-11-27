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
