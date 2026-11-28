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

-- 7. Subjects (Mata Pelajaran Jenjang SMP Lengkap Kelas 7, 8, 9)
INSERT OR REPLACE INTO subjects (id, code, name, description) VALUES
-- Kelas 7 (Fase D)
('sub-pai-7', 'PAI-7', 'Pendidikan Agama Islam dan Budi Pekerti Kelas 7', 'Pendidikan Agama Islam dan Budi Pekerti Kelas 7 SMP'),
('sub-ppkn-7', 'PPKN-7', 'Pendidikan Pancasila Kelas 7', 'Pendidikan Pancasila dan Kewarganegaraan Kelas 7 SMP'),
('sub-bind-7', 'BIND-7', 'Bahasa Indonesia Kelas 7', 'Bahasa Indonesia Kurikulum Merdeka Kelas 7 SMP'),
('sub-mat-7', 'MAT-7', 'Matematika Kelas 7', 'Matematika Kurikulum Merdeka Kelas 7 SMP'),
('sub-ipa-7', 'IPA-7', 'Ilmu Pengetahuan Alam Kelas 7', 'Ilmu Pengetahuan Alam (IPA) Terpadu Kelas 7 SMP'),
('sub-ips-7', 'IPS-7', 'Ilmu Pengetahuan Sosial Kelas 7', 'Ilmu Pengetahuan Sosial (IPS) Terpadu Kelas 7 SMP'),
('sub-bing-7', 'BING-7', 'Bahasa Inggris Kelas 7', 'Bahasa Inggris Kurikulum Merdeka Kelas 7 SMP'),
('sub-inf-7', 'INF-7', 'Informatika Kelas 7', 'Informatika dan Berpikir Komputasional Kelas 7 SMP'),
('sub-pjok-7', 'PJOK-7', 'PJOK Kelas 7', 'Pendidikan Jasmani, Olahraga, dan Kesehatan Kelas 7 SMP'),
('sub-snb-7', 'SNB-7', 'Seni Budaya Kelas 7', 'Seni Budaya (Seni Rupa/Musik/Teater/Tari) Kelas 7 SMP'),
('sub-prak-7', 'PRAK-7', 'Prakarya Kelas 7', 'Prakarya dan Kewirausahaan Kelas 7 SMP'),
('sub-bjaw-7', 'BJAW-7', 'Bahasa Daerah (Jawa) Kelas 7', 'Muatan Lokal Bahasa Jawa Kelas 7 SMP'),

-- Kelas 8 (Fase D)
('sub-pai-8', 'PAI-8', 'Pendidikan Agama Islam dan Budi Pekerti Kelas 8', 'Pendidikan Agama Islam dan Budi Pekerti Kelas 8 SMP'),
('sub-ppkn-8', 'PPKN-8', 'Pendidikan Pancasila Kelas 8', 'Pendidikan Pancasila dan Kewarganegaraan Kelas 8 SMP'),
('sub-bind-8', 'BIND-8', 'Bahasa Indonesia Kelas 8', 'Bahasa Indonesia Kurikulum Merdeka Kelas 8 SMP'),
('sub-mat-8', 'MAT-8', 'Matematika Kelas 8', 'Matematika Kurikulum Merdeka Kelas 8 SMP'),
('sub-ipa-8', 'IPA-8', 'Ilmu Pengetahuan Alam Kelas 8', 'Ilmu Pengetahuan Alam (IPA) Terpadu Kelas 8 SMP'),
('sub-ips-8', 'IPS-8', 'Ilmu Pengetahuan Sosial Kelas 8', 'Ilmu Pengetahuan Sosial (IPS) Terpadu Kelas 8 SMP'),
('sub-bing-8', 'BING-8', 'Bahasa Inggris Kelas 8', 'Bahasa Inggris Kurikulum Merdeka Kelas 8 SMP'),
('sub-inf-8', 'INF-8', 'Informatika Kelas 8', 'Informatika dan Berpikir Komputasional Kelas 8 SMP'),
('sub-pjok-8', 'PJOK-8', 'PJOK Kelas 8', 'Pendidikan Jasmani, Olahraga, dan Kesehatan Kelas 8 SMP'),
('sub-snb-8', 'SNB-8', 'Seni Budaya Kelas 8', 'Seni Budaya (Seni Rupa/Musik/Teater/Tari) Kelas 8 SMP'),
('sub-prak-8', 'PRAK-8', 'Prakarya Kelas 8', 'Prakarya dan Kewirausahaan Kelas 8 SMP'),
('sub-bjaw-8', 'BJAW-8', 'Bahasa Daerah (Jawa) Kelas 8', 'Muatan Lokal Bahasa Jawa Kelas 8 SMP'),

-- Kelas 9 (Fase D)
('sub-pai-9', 'PAI-9', 'Pendidikan Agama Islam dan Budi Pekerti Kelas 9', 'Pendidikan Agama Islam dan Budi Pekerti Kelas 9 SMP'),
('sub-ppkn-9', 'PPKN-9', 'Pendidikan Pancasila Kelas 9', 'Pendidikan Pancasila dan Kewarganegaraan Kelas 9 SMP'),
('sub-bind-9', 'BIND-9', 'Bahasa Indonesia Kelas 9', 'Bahasa Indonesia Kurikulum Merdeka Kelas 9 SMP'),
('sub-mat-9', 'MAT-9', 'Matematika Kelas 9', 'Matematika Kurikulum Merdeka Kelas 9 SMP'),
('sub-ipa-9', 'IPA-9', 'Ilmu Pengetahuan Alam Kelas 9', 'Ilmu Pengetahuan Alam (IPA) Terpadu Kelas 9 SMP'),
('sub-ips-9', 'IPS-9', 'Ilmu Pengetahuan Sosial Kelas 9', 'Ilmu Pengetahuan Sosial (IPS) Terpadu Kelas 9 SMP'),
('sub-bing-9', 'BING-9', 'Bahasa Inggris Kelas 9', 'Bahasa Inggris Kurikulum Merdeka Kelas 9 SMP'),
('sub-inf-9', 'INF-9', 'Informatika Kelas 9', 'Informatika dan Berpikir Komputasional Kelas 9 SMP'),
('sub-pjok-9', 'PJOK-9', 'PJOK Kelas 9', 'Pendidikan Jasmani, Olahraga, dan Kesehatan Kelas 9 SMP'),
('sub-snb-9', 'SNB-9', 'Seni Budaya Kelas 9', 'Seni Budaya (Seni Rupa/Musik/Teater/Tari) Kelas 9 SMP'),
('sub-prak-9', 'PRAK-9', 'Prakarya Kelas 9', 'Prakarya dan Kewirausahaan Kelas 9 SMP'),
('sub-bjaw-9', 'BJAW-9', 'Bahasa Daerah (Jawa) Kelas 9', 'Muatan Lokal Bahasa Jawa Kelas 9 SMP');

-- 8. Exam Rooms (Ruang Ujian Sekolah)
INSERT OR IGNORE INTO exam_rooms (id, name, room_code, capacity, location, is_active) VALUES
('rm-lab1', 'Lab Komputer 1', 'LAB-01', 36, 'Gedung A Lantai 2', 1),
('rm-lab2', 'Lab Komputer 2', 'LAB-02', 36, 'Gedung A Lantai 2', 1),
('rm-multimedia', 'Lab Multimedia', 'LAB-03', 30, 'Gedung B Lantai 1', 1);

-- 9. Exam Sessions (Sesi Waktu Pelaksanaan Ujian)
INSERT OR IGNORE INTO exam_sessions (id, name, session_code, start_time, end_time, description) VALUES
('ses-01', 'Sesi 1 (Pagi)', 'SESI-1', '07:30', '09:30', 'Sesi Utama Pagi Hari'),
('ses-02', 'Sesi 2 (Siang)', 'SESI-2', '10:00', '12:00', 'Sesi Kedua Menjelang Siang');
