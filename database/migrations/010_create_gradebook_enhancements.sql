-- =============================================================================
-- Migration: 010_create_gradebook_enhancements.sql
-- Description: Gradebook Engine, Score Curve Normalization, Component Weights & Settings
-- Dialect: PostgreSQL 14+
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Table: course_grade_settings (Konfigurasi Bobot & Status Kunci Buku Nilai)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS course_grade_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL UNIQUE REFERENCES courses(id) ON DELETE CASCADE,
    kkm NUMERIC(5,2) NOT NULL DEFAULT 75.00,
    formative_weight NUMERIC(5,2) NOT NULL DEFAULT 40.00,
    summative_weight NUMERIC(5,2) NOT NULL DEFAULT 60.00,
    calculation_mode VARCHAR(30) NOT NULL DEFAULT 'weighted' CHECK (calculation_mode IN ('weighted', 'simple_average')),
    is_locked BOOLEAN NOT NULL DEFAULT false,
    locked_at TIMESTAMPTZ,
    locked_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_cgs_course ON course_grade_settings (course_id);

-- -----------------------------------------------------------------------------
-- 2. Alter Table: grade_items (Ekspansi Komponen Nilai Buku Nilai)
-- -----------------------------------------------------------------------------
DO $$
BEGIN
    -- Menambahkan item_type jika belum ada
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'grade_items' AND column_name = 'item_type') THEN
        ALTER TABLE grade_items ADD COLUMN item_type VARCHAR(50) NOT NULL DEFAULT 'manual' CHECK (item_type IN ('manual', 'assignment', 'cbt_exam'));
    END IF;

    -- Menambahkan source_id (merujuk ke assignment_id atau schedule_id)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'grade_items' AND column_name = 'source_id') THEN
        ALTER TABLE grade_items ADD COLUMN source_id UUID NULL;
    END IF;

    -- Menambahkan category ('formative' atau 'summative')
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'grade_items' AND column_name = 'category') THEN
        ALTER TABLE grade_items ADD COLUMN category VARCHAR(30) NOT NULL DEFAULT 'formative' CHECK (category IN ('formative', 'summative'));
    END IF;

    -- Menambahkan kkm per item
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'grade_items' AND column_name = 'kkm') THEN
        ALTER TABLE grade_items ADD COLUMN kkm NUMERIC(5,2) NOT NULL DEFAULT 75.00;
    END IF;

    -- Menambahkan order_index
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'grade_items' AND column_name = 'order_index') THEN
        ALTER TABLE grade_items ADD COLUMN order_index INT NOT NULL DEFAULT 1;
    END IF;

    -- Menambahkan metadata JSONB untuk menyimpan parameter katrol nilai atau info sumber
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'grade_items' AND column_name = 'metadata') THEN
        ALTER TABLE grade_items ADD COLUMN metadata JSONB NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_grade_items_type ON grade_items (item_type);
CREATE INDEX IF NOT EXISTS idx_grade_items_source ON grade_items (source_id);
CREATE INDEX IF NOT EXISTS idx_grade_items_cat ON grade_items (category);

-- -----------------------------------------------------------------------------
-- 3. Alter Table: grades (Ekspansi Nilai Murni vs Olahan Katrol)
-- -----------------------------------------------------------------------------
DO $$
BEGIN
    -- Menambahkan raw_score (nilai asli/murni sebelum katrol)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'grades' AND column_name = 'raw_score') THEN
        ALTER TABLE grades ADD COLUMN raw_score NUMERIC(5,2) NOT NULL DEFAULT 0.00;
        -- Salin nilai awal dari score jika ada data lama
        UPDATE grades SET raw_score = score WHERE raw_score = 0.00 AND score > 0;
    END IF;

    -- Menambahkan penanda is_curved (apakah nilai ini hasil penyesuaian/katrol)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'grades' AND column_name = 'is_curved') THEN
        ALTER TABLE grades ADD COLUMN is_curved BOOLEAN NOT NULL DEFAULT false;
    END IF;

    -- Menambahkan graded_by (guru/admin yang menilai atau menginput)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'grades' AND column_name = 'graded_by') THEN
        ALTER TABLE grades ADD COLUMN graded_by UUID REFERENCES users(id) ON DELETE SET NULL;
    END IF;

    -- Menambahkan graded_at
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'grades' AND column_name = 'graded_at') THEN
        ALTER TABLE grades ADD COLUMN graded_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_grades_graded_by ON grades (graded_by);
