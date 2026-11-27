-- =============================================================================
-- Migration: 009_create_system_settings.sql
-- Description: Singleton System Settings & School Profile (Identitas Sekolah,
--              Kop Dokumen Resmi Ujian, Pejabat Penanggung Jawab & Branding)
-- Dialect: PostgreSQL 14+
-- =============================================================================

CREATE TABLE IF NOT EXISTS system_settings (
    id VARCHAR(50) PRIMARY KEY DEFAULT 'default',

    -- 1. Identitas Lembaga & Satuan Pendidikan (Kop Surat Resmi)
    school_name VARCHAR(255) NOT NULL DEFAULT 'SMP Negeri 1 Indonesia',
    parent_entity VARCHAR(255) DEFAULT 'PEMERINTAH DAERAH - DINAS PENDIDIKAN',
    npsn VARCHAR(50) DEFAULT '20102030',
    accreditation VARCHAR(20) DEFAULT 'A',
    address TEXT DEFAULT 'Jl. Pendidikan No. 1, Komplek Persekolahan',
    subdistrict VARCHAR(100) DEFAULT '',
    city VARCHAR(100) DEFAULT 'Kota',
    province VARCHAR(100) DEFAULT 'Provinsi',
    postal_code VARCHAR(20) DEFAULT '12345',
    phone VARCHAR(50) DEFAULT '(021) 12345678',
    email VARCHAR(100) DEFAULT 'info@sekolah.sch.id',
    website VARCHAR(100) DEFAULT 'https://sekolah.sch.id',
    logo_url TEXT DEFAULT '',

    -- 2. Pejabat & Penanggung Jawab (Tanda Tangan & Pengesahan Dokumen)
    principal_name VARCHAR(255) DEFAULT 'Drs. H. Ahmad Sudrajat, M.Pd.',
    principal_nip VARCHAR(100) DEFAULT '19750815 200003 1 002',
    exam_committee_name VARCHAR(255) DEFAULT 'Budi Santoso, S.Pd.',
    exam_committee_nip VARCHAR(100) DEFAULT '19820412 200801 1 015',
    city_sign VARCHAR(100) DEFAULT 'Kota',

    -- 3. Identitas Aplikasi LMS & Konfigurasi Fleksibel
    app_name VARCHAR(100) DEFAULT 'EduPlatform LMS',
    app_slogan VARCHAR(255) DEFAULT 'Sistem Pembelajaran & Ujian Berbasis Komputer',
    extra_config JSONB DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Seed baris default jika belum ada
INSERT INTO system_settings (
    id, school_name, parent_entity, npsn, accreditation, address, subdistrict,
    city, province, postal_code, phone, email, website, logo_url,
    principal_name, principal_nip, exam_committee_name, exam_committee_nip, city_sign,
    app_name, app_slogan, extra_config
) VALUES (
    'default',
    'SMP Negeri 1 Indonesia',
    'PEMERINTAH DAERAH - DINAS PENDIDIKAN',
    '20102030',
    'A',
    'Jl. Pendidikan No. 1, Komplek Persekolahan',
    'Kecamatan Pendidikan',
    'Kota Pelajar',
    'Provinsi Pendidikan',
    '12345',
    '(021) 12345678',
    'info@sekolah.sch.id',
    'https://sekolah.sch.id',
    '',
    'Drs. H. Ahmad Sudrajat, M.Pd.',
    '19750815 200003 1 002',
    'Budi Santoso, S.Pd.',
    '19820412 200801 1 015',
    'Kota Pelajar',
    'EduPlatform LMS',
    'Sistem Pembelajaran & Ujian Berbasis Komputer',
    '{}'::jsonb
) ON CONFLICT (id) DO NOTHING;
