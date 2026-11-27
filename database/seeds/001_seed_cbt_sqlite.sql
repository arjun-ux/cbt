-- =============================================================================
-- Seed: 001_seed_cbt_sqlite.sql
-- Description: Data Awal Standar untuk Pusat Ujian Sekolah CBT (SQLite)
-- Password Default Seluruh Akun Seed: Admin123!
-- =============================================================================

-- 1. System Settings
INSERT OR IGNORE INTO system_settings (
    id, school_name, parent_entity, npsn, accreditation, address,
    city, phone, email, website, principal_name, principal_nip,
    exam_committee_name, exam_committee_nip, city_sign, app_name, app_slogan
) VALUES (
    'default', 'SMP Negeri 1 Indonesia', 'PEMERINTAH DAERAH - DINAS PENDIDIKAN',
    '20102030', 'A', 'Jl. Pendidikan No. 1, Komplek Persekolahan',
    'Kota Pelajar', '(021) 12345678', 'info@sekolah.sch.id', 'https://sekolah.sch.id',
    'Drs. H. Ahmad Sudrajat, M.Pd.', '19750815 200003 1 002',
    'Budi Santoso, S.Pd.', '19820412 200801 1 015',
    'Kota Pelajar', 'CBT Exam Center', 'Sistem Ujian Berbasis Komputer Modern'
);

-- 2. Roles
INSERT OR IGNORE INTO roles (id, name, display_name, description) VALUES
('role-001', 'super_admin', 'Super Administrator', 'Akses penuh ke seluruh konfigurasi sistem CBT'),
('role-002', 'teacher', 'Guru / Pengawas Ruang', 'Mengelola bank soal, mengawasi ruang ujian, dan menilai esai'),
('role-003', 'student', 'Siswa / Peserta Ujian', 'Mengakses lembar pengerjaan ujian dan melihat kartu peserta');

-- 3. Users (Hash password 'Admin123!')
INSERT OR IGNORE INTO users (id, username, email, password_hash, full_name, phone, status) VALUES
('usr-000', 'superadmin', 'admin@cbtplatform.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Super Administrator', '081234567890', 'active'),
('usr-001', 'budi.santoso', 'budi.santoso@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Drs. Budi Santoso, M.Pd.', '081234567891', 'active'),
('usr-002', 'siti.aminah', 'siti.aminah@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Siti Aminah, S.Pd.', '081234567892', 'active'),
('usr-011', 'ahmad.rizki', 'ahmad.rizki@siswa.smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Ahmad Rizki Pratama', '085700000001', 'active'),
('usr-012', 'aisyah.putri', 'aisyah.putri@siswa.smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Aisyah Putri Maharani', '085700000002', 'active'),
('usr-013', 'bagas.saputra', 'bagas.saputra@siswa.smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Bagas Saputra', '085700000003', 'active'),
('usr-014', 'dina.lestari', 'dina.lestari@siswa.smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Dina Lestari', '085700000004', 'active');

-- 4. User Roles
INSERT OR IGNORE INTO user_roles (user_id, role_id) VALUES
('usr-000', 'role-001'),
('usr-001', 'role-002'),
('usr-002', 'role-002'),
('usr-011', 'role-003'),
('usr-012', 'role-003'),
('usr-013', 'role-003'),
('usr-014', 'role-003');

-- 5. Teacher Profiles
INSERT OR IGNORE INTO teacher_profiles (id, user_id, employee_number, specialization, bio) VALUES
('tp-001', 'usr-001', '19820412 200801 1 015', 'Matematika', 'Guru Matematika & Ketua Panitia Ujian'),
('tp-002', 'usr-002', '19850620 201001 2 022', 'Bahasa Indonesia', 'Guru Bahasa Indonesia & Pengawas Lab');

-- 6. Student Profiles
INSERT OR IGNORE INTO student_profiles (id, user_id, student_number, gender, birth_date, current_grade_level) VALUES
('sp-001', 'usr-011', '0081234001', 'L', '2012-05-14', 7),
('sp-002', 'usr-012', '0081234002', 'P', '2012-08-22', 7),
('sp-003', 'usr-013', '0081234003', 'L', '2012-02-10', 7),
('sp-004', 'usr-014', '0081234004', 'P', '2012-11-05', 7);

-- 7. Academic Years & Semesters
INSERT OR IGNORE INTO academic_years (id, name, start_date, end_date, is_active) VALUES
('ay-2026', '2026/2027', '2026-07-15', '2027-06-25', 1);

INSERT OR IGNORE INTO semesters (id, academic_year_id, name, start_date, end_date, is_active) VALUES
('sem-2026-1', 'ay-2026', 'Ganjil', '2026-07-15', '2026-12-20', 1),
('sem-2026-2', 'ay-2026', 'Genap', '2027-01-05', '2027-06-25', 0);

-- 8. Classes (Rombel)
INSERT OR IGNORE INTO classes (id, semester_id, homeroom_teacher_id, grade_level, name) VALUES
('cls-7a', 'sem-2026-1', 'tp-001', 7, '7A'),
('cls-7b', 'sem-2026-1', 'tp-002', 7, '7B'),
('cls-8a', 'sem-2026-1', NULL, 8, '8A'),
('cls-9a', 'sem-2026-1', NULL, 9, '9A');

-- 9. Class Students
INSERT OR IGNORE INTO class_students (id, class_id, student_id, academic_status) VALUES
('cs-001', 'cls-7a', 'sp-001', 'active'),
('cs-002', 'cls-7a', 'sp-002', 'active'),
('cs-003', 'cls-7b', 'sp-003', 'active'),
('cs-004', 'cls-7b', 'sp-004', 'active');

-- 10. Subjects
INSERT OR IGNORE INTO subjects (id, code, name, description) VALUES
('sub-mat', 'MAT-7', 'Matematika', 'Matematika Kurikulum Merdeka'),
('sub-bind', 'BIND-7', 'Bahasa Indonesia', 'Bahasa Indonesia Umum'),
('sub-bing', 'BING-7', 'Bahasa Inggris', 'Bahasa Inggris & Listening'),
('sub-ipa', 'IPA-7', 'Ilmu Pengetahuan Alam', 'IPA Terpadu');

-- 11. Exam Rooms
INSERT OR IGNORE INTO exam_rooms (id, name, room_code, capacity, location, is_active) VALUES
('rm-lab1', 'Laboratorium Komputer 1', 'LAB-01', 36, 'Gedung A Lantai 2', 1),
('rm-lab2', 'Laboratorium Komputer 2', 'LAB-02', 36, 'Gedung A Lantai 2', 1),
('rm-multimedia', 'Laboratorium Multimedia', 'LAB-03', 30, 'Gedung B Lantai 1', 1);

-- 12. Exam Sessions
INSERT OR IGNORE INTO exam_sessions (id, name, session_code, start_time, end_time, description) VALUES
('ses-01', 'Sesi 1 (Pagi)', 'SESI-1', '07:30', '09:30', 'Sesi Utama Pagi Hari'),
('ses-02', 'Sesi 2 (Siang)', 'SESI-2', '10:00', '12:00', 'Sesi Kedua Menjelang Siang');
