-- =============================================================================
-- Seed: 001_seed_cbt_sqlite.sql
-- Description: Data Awal Standar untuk Pusat Ujian Sekolah CBT (SQLite)
-- Identitas Sekolah: SMP ROUDLOTUSSALAM
-- Password Default Akun Super Administrator: Admin123!
-- =============================================================================

-- 1. System Settings (Identitas Resmi Satuan Pendidikan)
INSERT OR REPLACE INTO system_settings (
    id, school_name, parent_entity, npsn, accreditation, address,
    city, phone, email, website, principal_name, principal_nip,
    exam_committee_name, exam_committee_nip, city_sign, app_name, app_slogan
) VALUES (
    'default', 'SMP ROUDLOTUSSALAM', 'DINAS PENDIDIKAN',
    '-', 'B', 'Jl. Patoman Watukebo, Blimbingsari',
    'Banyuwangi', '-', 'smproudlotussalam01@gmail.com', '-',
    'Ahmad Fadil Ilhami, S.E', '19750815 200003 1 002',
    'Muhammad Fuad Humaidi, S.Pd', '19820412 200801 1 015',
    'Banyuwangi', 'CBT School', 'Sistem Ujian Berbasis Komputer Modern'
);

-- 2. Roles (Katalog Peran Sistem RBAC CBT - WAJIB ADA untuk Registrasi Guru & Siswa)
INSERT OR IGNORE INTO roles (id, name, display_name, description) VALUES
('00000000-0000-0000-0000-000000000001', 'super_admin', 'Super Administrator', 'Akses penuh ke seluruh konfigurasi sistem CBT'),
('00000000-0000-0000-0000-000000000002', 'teacher', 'Guru / Pengawas Ruang', 'Mengelola bank soal, mengawasi ruang ujian, dan menilai esai'),
('00000000-0000-0000-0000-000000000003', 'student', 'Siswa / Peserta Ujian', 'Mengakses lembar pengerjaan ujian dan melihat kartu peserta');

-- 3. Users (Akun Utama Super Administrator - Password: 'Admin123!')
INSERT INTO users (id, username, email, password_hash, full_name, phone, status, email_verified_at) VALUES
('10000000-0000-0000-0000-000000000001', 'superadmin', 'admin@cbt.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Super Administrator', '082336659202', 'active', datetime('now'))
ON CONFLICT (id) DO UPDATE SET
    username = excluded.username,
    email = excluded.email,
    phone = excluded.phone,
    full_name = excluded.full_name;

-- 4. User Roles (Penetapan Peran Super Administrator)
INSERT OR IGNORE INTO user_roles (user_id, role_id) VALUES
('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001');

-- 5. Academic Years & Semesters (Kalender Akademik)
INSERT OR IGNORE INTO academic_years (id, name, start_date, end_date, is_active) VALUES
('ay-2026', '2026/2027', '2026-07-15', '2027-06-25', 1);

INSERT OR IGNORE INTO semesters (id, academic_year_id, name, start_date, end_date, is_active) VALUES
('sem-2026-1', 'ay-2026', 'Ganjil', '2026-07-15', '2026-12-20', 1),
('sem-2026-2', 'ay-2026', 'Genap', '2027-01-05', '2027-06-25', 0);

-- 6. Classes (Rombongan Belajar Awal)
INSERT OR IGNORE INTO classes (id, semester_id, homeroom_teacher_id, grade_level, name) VALUES
('cls-7a', 'sem-2026-1', NULL, 7, '7A'),
('cls-8a', 'sem-2026-1', NULL, 8, '8A'),
('cls-9a', 'sem-2026-1', NULL, 9, '9A');

-- 7. Subjects (Master Mata Pelajaran Pokok Jenjang SMP)
INSERT OR REPLACE INTO subjects (id, code, name, description) VALUES
('sub-pai', 'PAI', 'Pendidikan Agama Islam dan Budi Pekerti', 'Pendidikan Agama Islam dan Budi Pekerti SMP'),
('sub-ppkn', 'PPKN', 'Pendidikan Pancasila', 'Pendidikan Pancasila dan Kewarganegaraan SMP'),
('sub-bind', 'BIND', 'Bahasa Indonesia', 'Bahasa Indonesia Kurikulum Merdeka SMP'),
('sub-mat', 'MAT', 'Matematika', 'Matematika Kurikulum Merdeka SMP'),
('sub-ipa', 'IPA', 'Ilmu Pengetahuan Alam', 'Ilmu Pengetahuan Alam (IPA) Terpadu SMP'),
('sub-ips', 'IPS', 'Ilmu Pengetahuan Sosial', 'Ilmu Pengetahuan Sosial (IPS) Terpadu SMP'),
('sub-bing', 'BING', 'Bahasa Inggris', 'Bahasa Inggris Kurikulum Merdeka SMP'),
('sub-inf', 'INF', 'Informatika', 'Informatika dan Berpikir Komputasional SMP'),
('sub-pjok', 'PJOK', 'PJOK', 'Pendidikan Jasmani, Olahraga, dan Kesehatan SMP'),
('sub-snb', 'SNB', 'Seni Budaya', 'Seni Budaya (Seni Rupa/Musik/Teater/Tari) SMP'),
('sub-prak', 'PRAK', 'Prakarya', 'Prakarya dan Kewirausahaan SMP'),
('sub-bjaw', 'BJAW', 'Bahasa Daerah (Jawa)', 'Muatan Lokal Bahasa Jawa SMP'),
('sub-cod', 'COD', 'CODING', 'Muatan Pilihan Coding & Pemrograman');

-- 8. Exam Rooms (Ruang Ujian Sekolah)
INSERT OR IGNORE INTO exam_rooms (id, name, room_code, capacity, location, is_active) VALUES
('rm-lab1', 'Lab Komputer 1', 'LAB-01', 36, 'Gedung A Lantai 2', 1),
('rm-lab2', 'Lab Komputer 2', 'LAB-02', 36, 'Gedung A Lantai 2', 1),
('rm-multimedia', 'Lab Multimedia', 'LAB-03', 30, 'Gedung B Lantai 1', 1);

-- 9. Exam Sessions (Sesi Waktu Pelaksanaan Ujian)
INSERT OR IGNORE INTO exam_sessions (id, name, session_code, start_time, end_time, description) VALUES
('ses-01', 'Sesi 1 (Pagi)', 'SESI-1', '07:30', '09:30', 'Sesi Utama Pagi Hari'),
('ses-02', 'Sesi 2 (Siang)', 'SESI-2', '10:00', '12:00', 'Sesi Kedua Menjelang Siang');
