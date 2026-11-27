-- =============================================================================
-- Seed: 001_seed_initial_data.sql
-- Description: Master Seed Data Sekolah Menengah Pertama (SMP)
--              Kurikulum Merdeka: 3 Rombel (Kelas 7, 8, 9), Kursus Coding & TIK
--              Materi Lengkap Siap Pakai, Bank Soal PAS (0 Butir), Event PAS
--              dan Jadwal Ujian (1 Hari 1 Sesi 2 Mapel).
-- Dialect: PostgreSQL 14+
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Seed Roles
-- -----------------------------------------------------------------------------
INSERT INTO roles (id, name, display_name, description) VALUES
    ('00000000-0000-0000-0000-000000000001', 'super_admin', 'Super Administrator', 'Akses penuh ke seluruh konfigurasi, data institusi, dan audit sistem'),
    ('00000000-0000-0000-0000-000000000002', 'admin', 'Administrator Akademik', 'Pengelolaan pengguna, jadwal akademik, rombel SMP, dan kurikulum'),
    ('00000000-0000-0000-0000-000000000003', 'teacher', 'Guru / Pendidik SMP', 'Pengelolaan kursus, materi, penugasan, kuis, dan penilaian siswa SMP'),
    ('00000000-0000-0000-0000-000000000004', 'student', 'Siswa / Peserta Didik SMP', 'Mengikuti materi pembelajaran, mengumpulkan tugas, dan mengikuti ujian')
ON CONFLICT (name) DO UPDATE SET 
    display_name = EXCLUDED.display_name,
    description = EXCLUDED.description;

-- -----------------------------------------------------------------------------
-- 2. Seed Permissions
-- -----------------------------------------------------------------------------
INSERT INTO permissions (name, module, description) VALUES
    ('users.view', 'users', 'Melihat daftar dan detail pengguna'),
    ('users.create', 'users', 'Mendaftarkan pengguna baru'),
    ('users.edit', 'users', 'Mengubah data pengguna dan peran'),
    ('users.delete', 'users', 'Menonaktifkan atau menghapus akun pengguna'),
    ('academic.view', 'academic', 'Melihat struktur tahun ajaran, semester, dan rombel'),
    ('academic.manage', 'academic', 'Mengelola tahun ajaran, rombel, dan kenaikan kelas siswa'),
    ('courses.view', 'courses', 'Melihat daftar katalog kursus'),
    ('courses.create', 'courses', 'Membuat kelas kursus baru'),
    ('courses.edit', 'courses', 'Menyusun silabus, bab, dan materi kursus'),
    ('courses.delete', 'courses', 'Mengarsipkan atau menghapus kursus'),
    ('question_banks.view', 'assessments', 'Melihat daftar dan butir bank soal'),
    ('question_banks.manage', 'assessments', 'Mengelola bank soal dan butir pertanyaan'),
    ('assignments.view', 'assessments', 'Melihat daftar tugas pelajaran'),
    ('assignments.manage', 'assessments', 'Membuat dan mengoreksi tugas siswa'),
    ('quizzes.view', 'assessments', 'Melihat daftar kuis dan asesmen'),
    ('quizzes.manage', 'assessments', 'Mengelola kuis dan asesmen online'),
    ('grades.view', 'grades', 'Melihat rekap nilai siswa'),
    ('grades.manage', 'grades', 'Menginput bobot dan mempublikasikan buku nilai')
ON CONFLICT (name) DO NOTHING;

-- -----------------------------------------------------------------------------
-- 3. Map Permissions to Roles
-- -----------------------------------------------------------------------------
INSERT INTO role_permissions (role_id, permission_id)
SELECT '00000000-0000-0000-0000-000000000001', id FROM permissions
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT '00000000-0000-0000-0000-000000000002', id FROM permissions 
WHERE module IN ('users', 'academic', 'courses', 'grades', 'assessments')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT '00000000-0000-0000-0000-000000000003', id FROM permissions 
WHERE name IN (
    'academic.view', 'courses.view', 'courses.edit',
    'question_banks.view', 'question_banks.manage',
    'assignments.view', 'assignments.manage',
    'quizzes.view', 'quizzes.manage',
    'grades.view', 'grades.manage'
)
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT '00000000-0000-0000-0000-000000000004', id FROM permissions 
WHERE name IN ('courses.view', 'assignments.view', 'quizzes.view', 'grades.view')
ON CONFLICT DO NOTHING;

-- -----------------------------------------------------------------------------
-- 4. Seed Akun Pengguna Awal
-- Password default seluruh akun seed: Admin123!
-- -----------------------------------------------------------------------------
INSERT INTO users (id, username, email, password_hash, full_name, phone, status, email_verified_at) VALUES
    -- 1. Administrator Utama
    ('10000000-0000-0000-0000-000000000001', 'superadmin', 'admin@eduplatform.ac.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Super Administrator SMP', '081234567890', 'active', CURRENT_TIMESTAMP),
    
    -- 2. Dewan Guru / Pendidik SMP (5 Guru Bidang Studi)
    ('10000000-0000-0000-0000-000000000002', 'budi.santoso', 'budi.santoso@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Drs. Budi Santoso, M.Pd.', '081234567891', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000003', 'siti.aminah', 'siti.aminah@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Siti Aminah, S.Pd.', '081234567892', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000014', 'ahmad.fauzi', 'ahmad.fauzi@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Ahmad Fauzi, S.Pd.', '081234567820', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000015', 'endang.wahyuni', 'endang.wahyuni@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Dra. Endang Wahyuni', '081234567821', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000016', 'rizky.pratama', 'rizky.pratama@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Rizky Pratama, S.Kom.', '081234567822', 'active', CURRENT_TIMESTAMP),

    -- 3. Siswa Rombel Kelas 7 (8 Siswa)
    ('10000000-0000-0000-0000-000000000004', 'ahmad.rizki', 'ahmad.rizki@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Ahmad Rizki Pratama', '081234567893', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000005', 'zahra.aulia', 'zahra.aulia@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Zahra Aulia Putri', '081234567894', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000009', 'bayu.nugroho', 'bayu.nugroho@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Bayu Nugroho', '081234567898', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000017', 'cantika.dewi', 'cantika.dewi@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Cantika Dewi', '081234567831', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000018', 'doni.kurniawan', 'doni.kurniawan@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Doni Kurniawan', '081234567832', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000019', 'farida.hanum', 'farida.hanum@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Farida Hanum', '081234567833', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000020', 'gilang.ramadhan', 'gilang.ramadhan@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Gilang Ramadhan', '081234567834', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000021', 'hesti.puspitasari', 'hesti.puspitasari@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Hesti Puspitasari', '081234567835', 'active', CURRENT_TIMESTAMP),

    -- 4. Siswa Rombel Kelas 8 (8 Siswa)
    ('10000000-0000-0000-0000-000000000006', 'dimas.setiawan', 'dimas.setiawan@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Dimas Setiawan', '081234567895', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000010', 'nabila.putri', 'nabila.putri@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Nabila Putri', '081234567899', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000011', 'kevin.sanjaya', 'kevin.sanjaya@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Kevin Sanjaya', '081234567810', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000028', 'olivia.zalianty', 'olivia.zalianty@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Olivia Zalianty', '081234567842', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000007', 'rian.pratama', 'rian.pratama@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Rian Pratama', '081234567896', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000008', 'siti.nurhaliza', 'siti.nurhaliza@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Siti Nurhaliza', '081234567897', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000022', 'irfan.hakim', 'irfan.hakim@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Irfan Hakim', '081234567836', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000023', 'jessica.mila', 'jessica.mila@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Jessica Mila', '081234567837', 'active', CURRENT_TIMESTAMP),

    -- 5. Siswa Rombel Kelas 9 (8 Siswa)
    ('10000000-0000-0000-0000-000000000012', 'diki.wahyudi', 'diki.wahyudi@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Diki Wahyudi', '081234567811', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000013', 'anisa.rahmawati', 'anisa.rahmawati@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Anisa Rahmawati', '081234567812', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000029', 'randy.pangalila', 'randy.pangalila@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Randy Pangalila', '081234567843', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000030', 'tiara.andini', 'tiara.andini@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Tiara Andini', '081234567844', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000024', 'kurnia.sandy', 'kurnia.sandy@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Kurnia Sandy', '081234567838', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000025', 'larasati.putri', 'larasati.putri@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Larasati Putri', '081234567839', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000026', 'muhammad.ilham', 'muhammad.ilham@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Muhammad Ilham', '081234567840', 'active', CURRENT_TIMESTAMP),
    ('10000000-0000-0000-0000-000000000027', 'nadya.shafa', 'nadya.shafa@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Nadya Shafa', '081234567841', 'active', CURRENT_TIMESTAMP)
ON CONFLICT (username) DO UPDATE SET 
    full_name = EXCLUDED.full_name,
    password_hash = EXCLUDED.password_hash;

-- Relasi Akun Pengguna ke Peran (user_roles)
INSERT INTO user_roles (user_id, role_id) VALUES
    ('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001'),
    ('10000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000003'),
    ('10000000-0000-0000-0000-000000000003', '00000000-0000-0000-0000-000000000003'),
    ('10000000-0000-0000-0000-000000000014', '00000000-0000-0000-0000-000000000003'),
    ('10000000-0000-0000-0000-000000000015', '00000000-0000-0000-0000-000000000003'),
    ('10000000-0000-0000-0000-000000000016', '00000000-0000-0000-0000-000000000003'),
    -- Siswa
    ('10000000-0000-0000-0000-000000000004', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000005', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000009', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000017', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000018', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000019', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000020', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000021', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000006', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000010', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000011', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000028', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000007', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000008', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000022', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000023', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000013', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000029', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000030', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000024', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000025', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000026', '00000000-0000-0000-0000-000000000004'),
    ('10000000-0000-0000-0000-000000000027', '00000000-0000-0000-0000-000000000004')
ON CONFLICT DO NOTHING;

-- -----------------------------------------------------------------------------
-- 5. Seed Profil Khusus Pendidik & Siswa SMP
-- -----------------------------------------------------------------------------
INSERT INTO teacher_profiles (id, user_id, employee_number, specialization, bio) VALUES
    ('11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', '197805122005011003', 'Matematika SMP', 'Pendidik bidang Matematika dan Pembina Prestasi Akademik SMP.'),
    ('11000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000003', '198503202009022005', 'Ilmu Pengetahuan Alam (IPA)', 'Pendidik bidang IPA Terpadu dan Pengelola Laboratorium Sains SMP.'),
    ('11000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000014', '198807152012011004', 'Bahasa Inggris SMP', 'Pendidik bidang Bahasa Inggris dan Pembina Literasi Bahasa Asing.'),
    ('11000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000015', '197211081998022001', 'Bahasa Indonesia SMP', 'Pendidik bidang Bahasa Indonesia dan Penggiat Literasi Sekolah.'),
    ('11000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000016', '199204252019031008', 'Informatika & Coding', 'Pendidik bidang Informatika & Coding, Koordinator Lab CBT Komputer.')
ON CONFLICT (user_id) DO UPDATE SET 
    specialization = EXCLUDED.specialization,
    bio = EXCLUDED.bio;

-- Profil Siswa SMP (Kelas 7, 8, dan 9)
INSERT INTO student_profiles (id, user_id, student_number, gender, birth_date, address, current_grade_level, enrollment_status) VALUES
    -- Siswa Kelas 7
    ('12000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000004', '0098765431', 'L', '2013-05-14', 'Jl. Merdeka No. 12', 7, 'active'),
    ('12000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000005', '0098765432', 'P', '2013-08-22', 'Jl. Melati Indah No. 45', 7, 'active'),
    ('12000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000009', '0098765435', 'L', '2013-09-09', 'Jl. Anggrek No. 5', 7, 'active'),
    ('12000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000017', '0098765436', 'P', '2013-10-10', 'Jl. Cempaka No. 14', 7, 'active'),
    ('12000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000018', '0098765437', 'L', '2013-11-05', 'Jl. Dahlia No. 20', 7, 'active'),
    ('12000000-0000-0000-0000-000000000006', '10000000-0000-0000-0000-000000000019', '0098765438', 'P', '2013-12-12', 'Jl. Wijaya Kusuma No. 8', 7, 'active'),
    ('12000000-0000-0000-0000-000000000007', '10000000-0000-0000-0000-000000000020', '0098765439', 'L', '2013-02-14', 'Jl. Nusa Indah No. 11', 7, 'active'),
    ('12000000-0000-0000-0000-000000000008', '10000000-0000-0000-0000-000000000021', '0098765440', 'P', '2013-03-30', 'Jl. Sakura No. 19', 7, 'active'),

    -- Siswa Kelas 8
    ('12000000-0000-0000-0000-000000000009', '10000000-0000-0000-0000-000000000006', '0087654321', 'L', '2012-03-10', 'Jl. Sudirman No. 88', 8, 'active'),
    ('12000000-0000-0000-0000-000000000010', '10000000-0000-0000-0000-000000000010', '0087654322', 'P', '2012-11-12', 'Jl. Mawar No. 34', 8, 'active'),
    ('12000000-0000-0000-0000-000000000011', '10000000-0000-0000-0000-000000000011', '0087654323', 'L', '2012-07-07', 'Jl. Cendrawasih No. 18', 8, 'active'),
    ('12000000-0000-0000-0000-000000000012', '10000000-0000-0000-0000-000000000028', '0087654324', 'P', '2012-09-19', 'Jl. Garuda No. 31', 8, 'active'),
    ('12000000-0000-0000-0000-000000000013', '10000000-0000-0000-0000-000000000007', '0087654325', 'L', '2012-01-18', 'Jl. Kenanga No. 10', 8, 'active'),
    ('12000000-0000-0000-0000-000000000014', '10000000-0000-0000-0000-000000000008', '0087654326', 'P', '2012-04-25', 'Jl. Flamboyan No. 22', 8, 'active'),
    ('12000000-0000-0000-0000-000000000015', '10000000-0000-0000-0000-000000000022', '0087654327', 'L', '2012-06-21', 'Jl. Teratai No. 16', 8, 'active'),
    ('12000000-0000-0000-0000-000000000016', '10000000-0000-0000-0000-000000000023', '0087654328', 'P', '2012-07-04', 'Jl. Kamboja No. 9', 8, 'active'),

    -- Siswa Kelas 9
    ('12000000-0000-0000-0000-000000000017', '10000000-0000-0000-0000-000000000012', '0076543211', 'L', '2011-06-03', 'Jl. Pahlawan No. 7', 9, 'active'),
    ('12000000-0000-0000-0000-000000000018', '10000000-0000-0000-0000-000000000013', '0076543212', 'P', '2011-10-15', 'Jl. Kartini No. 40', 9, 'active'),
    ('12000000-0000-0000-0000-000000000019', '10000000-0000-0000-0000-000000000029', '0076543213', 'L', '2011-08-24', 'Jl. Diponegoro No. 15', 9, 'active'),
    ('12000000-0000-0000-0000-000000000020', '10000000-0000-0000-0000-000000000030', '0076543214', 'P', '2011-12-01', 'Jl. Imam Bonjol No. 28', 9, 'active'),
    ('12000000-0000-0000-0000-000000000021', '10000000-0000-0000-0000-000000000024', '0076543215', 'L', '2011-08-15', 'Jl. Kemuning No. 27', 9, 'active'),
    ('12000000-0000-0000-0000-000000000022', '10000000-0000-0000-0000-000000000025', '0076543216', 'P', '2011-09-28', 'Jl. Bougenville No. 3', 9, 'active'),
    ('12000000-0000-0000-0000-000000000023', '10000000-0000-0000-0000-000000000026', '0076543217', 'L', '2011-10-09', 'Jl. Seroja No. 12', 9, 'active'),
    ('12000000-0000-0000-0000-000000000024', '10000000-0000-0000-0000-000000000027', '0076543218', 'P', '2011-11-17', 'Jl. Sedap Malam No. 5', 9, 'active')
ON CONFLICT (user_id) DO UPDATE SET 
    student_number = EXCLUDED.student_number,
    current_grade_level = EXCLUDED.current_grade_level;

-- -----------------------------------------------------------------------------
-- 6. Seed Struktur Akademik SMP (Tahun Ajaran, Semester, Program, 3 Rombel)
-- -----------------------------------------------------------------------------
INSERT INTO academic_years (id, name, start_date, end_date, is_active) VALUES
    ('20000000-0000-0000-0000-000000000001', '2026/2027', '2026-07-15', '2027-06-25', true)
ON CONFLICT (name) DO UPDATE SET is_active = EXCLUDED.is_active;

INSERT INTO semesters (id, academic_year_id, name, start_date, end_date, is_active) VALUES
    ('21000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000001', 'Ganjil', '2026-07-15', '2026-12-20', true),
    ('21000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000001', 'Genap', '2027-01-05', '2027-06-25', false)
ON CONFLICT (academic_year_id, name) DO UPDATE SET is_active = EXCLUDED.is_active;

INSERT INTO departments (id, code, name, description) VALUES
    ('30000000-0000-0000-0000-000000000001', 'SMP', 'Sekolah Menengah Pertama', 'Kurikulum Nasional Merdeka untuk jenjang SMP')
ON CONFLICT (code) DO NOTHING;

-- Tiga Rombel Utama: Kelas 7, Kelas 8, Kelas 9
INSERT INTO classes (id, semester_id, department_id, homeroom_teacher_id, grade_level, name) VALUES
    ('50000000-0000-0000-0000-000000000001', '21000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000001', 7, 'Kelas 7'),
    ('50000000-0000-0000-0000-000000000002', '21000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000002', 8, 'Kelas 8'),
    ('50000000-0000-0000-0000-000000000003', '21000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000003', 9, 'Kelas 9')
ON CONFLICT (semester_id, name) DO UPDATE SET 
    homeroom_teacher_id = EXCLUDED.homeroom_teacher_id,
    grade_level = EXCLUDED.grade_level;

-- Roster Penempatan Siswa ke 3 Rombel (class_students)
INSERT INTO class_students (class_id, student_id, academic_status) VALUES
    -- Kelas 7 (8 Siswa)
    ('50000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000001', 'active'),
    ('50000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000002', 'active'),
    ('50000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000003', 'active'),
    ('50000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000004', 'active'),
    ('50000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000005', 'active'),
    ('50000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000006', 'active'),
    ('50000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000007', 'active'),
    ('50000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000008', 'active'),

    -- Kelas 8 (8 Siswa)
    ('50000000-0000-0000-0000-000000000002', '12000000-0000-0000-0000-000000000009', 'active'),
    ('50000000-0000-0000-0000-000000000002', '12000000-0000-0000-0000-000000000010', 'active'),
    ('50000000-0000-0000-0000-000000000002', '12000000-0000-0000-0000-000000000011', 'active'),
    ('50000000-0000-0000-0000-000000000002', '12000000-0000-0000-0000-000000000012', 'active'),
    ('50000000-0000-0000-0000-000000000002', '12000000-0000-0000-0000-000000000013', 'active'),
    ('50000000-0000-0000-0000-000000000002', '12000000-0000-0000-0000-000000000014', 'active'),
    ('50000000-0000-0000-0000-000000000002', '12000000-0000-0000-0000-000000000015', 'active'),
    ('50000000-0000-0000-0000-000000000002', '12000000-0000-0000-0000-000000000016', 'active'),

    -- Kelas 9 (8 Siswa)
    ('50000000-0000-0000-0000-000000000003', '12000000-0000-0000-0000-000000000017', 'active'),
    ('50000000-0000-0000-0000-000000000003', '12000000-0000-0000-0000-000000000018', 'active'),
    ('50000000-0000-0000-0000-000000000003', '12000000-0000-0000-0000-000000000019', 'active'),
    ('50000000-0000-0000-0000-000000000003', '12000000-0000-0000-0000-000000000020', 'active'),
    ('50000000-0000-0000-0000-000000000003', '12000000-0000-0000-0000-000000000021', 'active'),
    ('50000000-0000-0000-0000-000000000003', '12000000-0000-0000-0000-000000000022', 'active'),
    ('50000000-0000-0000-0000-000000000003', '12000000-0000-0000-0000-000000000023', 'active'),
    ('50000000-0000-0000-0000-000000000003', '12000000-0000-0000-0000-000000000024', 'active')
ON CONFLICT (class_id, student_id) DO NOTHING;

-- -----------------------------------------------------------------------------
-- 7. Seed Mata Pelajaran (33 Mapel: 11 Mapel per Tingkat Kelas 7, 8, 9)
-- -----------------------------------------------------------------------------
INSERT INTO subjects (id, code, name, description) VALUES
    -- Jenjang Kelas 7
    ('40000000-0000-0000-0000-000000000001', 'MTK-7', 'Matematika', 'Aljabar, bilangan bulat pecahan, geometri, dan statistika dasar SMP Kelas 7'),
    ('40000000-0000-0000-0000-000000000002', 'IPA-7', 'Ilmu Pengetahuan Alam (IPA)', 'Hakikat sains, pengukuran, zat, kalor, dan klasifikasi makhluk hidup Kelas 7'),
    ('40000000-0000-0000-0000-000000000003', 'IPS-7', 'Ilmu Pengetahuan Sosial (IPS)', 'Keluarga awal kehidupan, interaksi sosial, geografi, dan ekonomi Kelas 7'),
    ('40000000-0000-0000-0000-000000000004', 'BIN-7', 'Bahasa Indonesia', 'Teks deskripsi, fabel, puisi rakyat, surat resmi, dan literasi Kelas 7'),
    ('40000000-0000-0000-0000-000000000005', 'BING-7', 'Bahasa Inggris', 'Greeting, self-introduction, descriptive text, and daily conversation Kelas 7'),
    ('40000000-0000-0000-0000-000000000006', 'INF-7', 'Informatika', 'Berpikir komputasional, sistem komputer, pengolah dokumen, dan TIK Kelas 7'),
    ('40000000-0000-0000-0000-000000000007', 'PAI-7', 'Pendidikan Agama dan Budi Pekerti', 'Al-Quran, akhlak mulia, sejarah peradaban Islam, dan toleransi Kelas 7'),
    ('40000000-0000-0000-0000-000000000008', 'PPKN-7', 'Pendidikan Pancasila', 'Kelahiran Pancasila, norma dan UUD 1945, kesatuan Indonesia Kelas 7'),
    ('40000000-0000-0000-0000-000000000009', 'PJOK-7', 'Pendidikan Jasmani & Kesehatan', 'Permainan bola besar/kecil, atletik, kebugaran jasmani, dan pola hidup sehat Kelas 7'),
    ('40000000-0000-0000-0000-000000000010', 'SNB-7', 'Seni Budaya & Prakarya', 'Seni rupa daerah, ragam hias, seni musik nusantara, dan kerajinan kreatif Kelas 7'),
    ('40000000-0000-0000-0000-000000000011', 'COD-7', 'Coding', 'Pemrograman visual blok, logika flowchart, perulangan, dan game interaktif Kelas 7'),

    -- Jenjang Kelas 8
    ('40000000-0000-0000-0000-000000000012', 'MTK-8', 'Matematika', 'Pola bilangan, koordinat kartesius, relasi fungsi, SPLDV, dan teorema Pythagoras Kelas 8'),
    ('40000000-0000-0000-0000-000000000013', 'IPA-8', 'Ilmu Pengetahuan Alam (IPA)', 'Sistem pencernaan, gerak benda, tekanan zat, getaran, gelombang, dan bunyi Kelas 8'),
    ('40000000-0000-0000-0000-000000000014', 'IPS-8', 'Ilmu Pengetahuan Sosial (IPS)', 'Kondisi geografis Indonesia, keunggulan iklim, mobilitas sosial, dan perdagangan antardaerah Kelas 8'),
    ('40000000-0000-0000-0000-000000000015', 'BIN-8', 'Bahasa Indonesia', 'Teks berita, iklan sarana komunikasi, teks eksposisi, dan puisi Kelas 8'),
    ('40000000-0000-0000-0000-000000000016', 'BING-8', 'Bahasa Inggris', 'Recount text, past tense, invitations, notices, and short messages Kelas 8'),
    ('40000000-0000-0000-0000-000000000017', 'INF-8', 'Informatika', 'Jaringan komputer, internet, keamanan siber, dan analisis data spreadsheet Kelas 8'),
    ('40000000-0000-0000-0000-000000000018', 'PAI-8', 'Pendidikan Agama dan Budi Pekerti', 'Iman kepada kitab Allah, perilaku terpuji, ibadah salat sunah, dan sujud Kelas 8'),
    ('40000000-0000-0000-0000-000000000019', 'PPKN-8', 'Pendidikan Pancasila', 'Kedudukan dan fungsi Pancasila, bentuk kedaulatan negara, tata urutan peraturan Kelas 8'),
    ('40000000-0000-0000-0000-000000000020', 'PJOK-8', 'Pendidikan Jasmani & Kesehatan', 'Keterampilan bola voli/basket, senam lantai, kebugaran daya tahan kardio Kelas 8'),
    ('40000000-0000-0000-0000-000000000021', 'SNB-8', 'Seni Budaya & Prakarya', 'Menggambar model, ilustrasi, musik tradisional, dan karya kriya bahan limbah Kelas 8'),
    ('40000000-0000-0000-0000-000000000022', 'COD-8', 'Coding', 'Pemrograman tekstual Python dasar, variabel, percabangan if-else, looping, dan list Kelas 8'),

    -- Jenjang Kelas 9
    ('40000000-0000-0000-0000-000000000023', 'MTK-9', 'Matematika', 'Perpangkatan dan bentuk akar, fungsi kuadrat, transformasi geometri, dan bangun ruang lengkung Kelas 9'),
    ('40000000-0000-0000-0000-000000000024', 'IPA-9', 'Ilmu Pengetahuan Alam (IPA)', 'Sistem reproduksi, pewarisan sifat, kelistrikan statis/dinamis, kemagnetan, dan bioteknologi Kelas 9'),
    ('40000000-0000-0000-0000-000000000025', 'IPS-9', 'Ilmu Pengetahuan Sosial (IPS)', 'Interaksi antarnegara benua Asia dan benua lain, perubahan sosial budaya, dan globalisasi Kelas 9'),
    ('40000000-0000-0000-0000-000000000026', 'BIN-9', 'Bahasa Indonesia', 'Teks laporan percobaan, pidato persuasif, cerpen, teks tanggapan kritis, dan diskusi Kelas 9'),
    ('40000000-0000-0000-0000-000000000027', 'BING-9', 'Bahasa Inggris', 'Narrative text, report text, procedure text, passive voice, and analytical literacy Kelas 9'),
    ('40000000-0000-0000-0000-000000000028', 'INF-9', 'Informatika', 'Dampak sosial informatika, etika AI, keamanan informasi, enkripsi, dan rekayasa data Kelas 9'),
    ('40000000-0000-0000-0000-000000000029', 'PAI-9', 'Pendidikan Agama dan Budi Pekerti', 'Iman kepada hari akhir, zakat fitrah & mal, haji & umrah, serta tradisi nusantara Kelas 9'),
    ('40000000-0000-0000-0000-000000000030', 'PPKN-9', 'Pendidikan Pancasila', 'Dinamika perwujudan Pancasila sebagai dasar negara, kedaulatan NKRI, harmoni keberagaman Kelas 9'),
    ('40000000-0000-0000-0000-000000000031', 'PJOK-9', 'Pendidikan Jasmani & Kesehatan', 'Taktik penyerangan/pertahanan olahraga beregu, senam aerobik, dan pencegahan PTM Kelas 9'),
    ('40000000-0000-0000-0000-000000000032', 'SNB-9', 'Seni Budaya & Prakarya', 'Seni lukis gaya modern, seni patung, pameran seni rupa, dan musik modern nusantara Kelas 9'),
    ('40000000-0000-0000-0000-000000000033', 'COD-9', 'Coding', 'Pengembangan web HTML5 semantik, CSS Flexbox modern, dan DOM manipulasi JavaScript Kelas 9')
ON CONFLICT (code) DO NOTHING;

-- -----------------------------------------------------------------------------
-- 8. Seed Kursus Pembelajaran: 1 Coding & 1 TIK per Kelas (7, 8, 9 SMP)
-- Disertai Silabus Modul (Sections) dan Materi Teks Lengkap (Lessons) Siap Pakai
-- -----------------------------------------------------------------------------
INSERT INTO courses (id, subject_id, class_id, teacher_id, title, description, status) VALUES
    -- 1. Kursus Coding Kelas 7
    (
        '60000000-0000-0000-0000-000000000001',
        '40000000-0000-0000-0000-000000000011',
        '50000000-0000-0000-0000-000000000001',
        '11000000-0000-0000-0000-000000000005',
        'Coding & Pemrograman Visual Kelas 7',
        'Pembelajaran berpikir komputasional, algoritma diagram alir (flowchart), dan pembuatan proyek game interaktif menggunakan visual blok kode.',
        'published'
    ),
    -- 2. Kursus TIK / Informatika Kelas 7
    (
        '60000000-0000-0000-0000-000000000002',
        '40000000-0000-0000-0000-000000000006',
        '50000000-0000-0000-0000-000000000001',
        '11000000-0000-0000-0000-000000000005',
        'Informatika & Literasi Digital Kelas 7',
        'Pengenalan arsitektur perangkat keras, sistem operasi komputer, pemformatan dokumen pengolah kata, serta etika berinternet (netiket).',
        'published'
    ),
    -- 3. Kursus Coding Kelas 8
    (
        '60000000-0000-0000-0000-000000000003',
        '40000000-0000-0000-0000-000000000022',
        '50000000-0000-0000-0000-000000000002',
        '11000000-0000-0000-0000-000000000005',
        'Coding & Algoritma Python Dasar Kelas 8',
        'Transisi pemrograman blok visual ke kode teks Python: variabel, tipe data, struktur keputusan if-else, perulangan for/while, dan manipulasi list.',
        'published'
    ),
    -- 4. Kursus TIK / Informatika Kelas 8
    (
        '60000000-0000-0000-0000-000000000004',
        '40000000-0000-0000-0000-000000000017',
        '50000000-0000-0000-0000-000000000002',
        '11000000-0000-0000-0000-000000000005',
        'Informatika, Jaringan & Spreadsheet Kelas 8',
        'Konsep jaringan komputer LAN/WAN, internetworking, protokol web, serta pengolahan data statistik numerik dan visualisasi grafik spreadsheet.',
        'published'
    ),
    -- 5. Kursus Coding Kelas 9
    (
        '60000000-0000-0000-0000-000000000005',
        '40000000-0000-0000-0000-000000000033',
        '50000000-0000-0000-0000-000000000003',
        '11000000-0000-0000-0000-000000000005',
        'Coding & Pengembangan Web Interaktif Kelas 9',
        'Fondasi teknologi web modern: HTML5 semantik, tata letak antarmuka fleksibel CSS3 Flexbox, serta manipulasi DOM interaktif dengan JavaScript.',
        'published'
    ),
    -- 6. Kursus TIK / Informatika Kelas 9
    (
        '60000000-0000-0000-0000-000000000006',
        '40000000-0000-0000-0000-000000000028',
        '50000000-0000-0000-0000-000000000003',
        '11000000-0000-0000-0000-000000000005',
        'Informatika, Keamanan Siber & Analisis Data Kelas 9',
        'Prinsip keamanan informasi siber, pencegahan malware/phishing, kriptografi dasar, etika pemanfaatan kecerdasan buatan (AI), dan verifikasi fakta digital.',
        'published'
    )
ON CONFLICT (id) DO NOTHING;

-- Bab / Modul Kursus (course_sections)
INSERT INTO course_sections (id, course_id, title, order_index) VALUES
    -- Kursus Coding 7
    ('70000000-0000-0000-0000-000000000001', '60000000-0000-0000-0000-000000000001', 'Bab 1: Fondasi Berpikir Komputasional & Flowchart', 1),
    ('70000000-0000-0000-0000-000000000002', '60000000-0000-0000-0000-000000000001', 'Bab 2: Pemrograman Visual Blok & Logika Interaktif', 2),
    -- Kursus TIK 7
    ('70000000-0000-0000-0000-000000000003', '60000000-0000-0000-0000-000000000002', 'Bab 1: Perangkat Keras & Sistem Operasi Komputer', 1),
    ('70000000-0000-0000-0000-000000000004', '60000000-0000-0000-0000-000000000002', 'Bab 2: Pemformatan Dokumen & Netiket Digital', 2),
    -- Kursus Coding 8
    ('70000000-0000-0000-0000-000000000005', '60000000-0000-0000-0000-000000000003', 'Bab 1: Pengenalan Bahasa Python & Variabel', 1),
    ('70000000-0000-0000-0000-000000000006', '60000000-0000-0000-0000-000000000003', 'Bab 2: Percabangan Kondisional & Perulangan', 2),
    -- Kursus TIK 8
    ('70000000-0000-0000-0000-000000000007', '60000000-0000-0000-0000-000000000004', 'Bab 1: Jaringan Komputer & Konektivitas Internet', 1),
    ('70000000-0000-0000-0000-000000000008', '60000000-0000-0000-0000-000000000004', 'Bab 2: Analisis Data Lanjutan dengan Spreadsheet', 2),
    -- Kursus Coding 9
    ('70000000-0000-0000-0000-000000000009', '60000000-0000-0000-0000-000000000005', 'Bab 1: Struktur Semantik Dokumen Web HTML5', 1),
    ('70000000-0000-0000-0000-000000000010', '60000000-0000-0000-0000-000000000005', 'Bab 2: Desain CSS Flexbox & Interaktivitas JS', 2),
    -- Kursus TIK 9
    ('70000000-0000-0000-0000-000000000011', '60000000-0000-0000-0000-000000000006', 'Bab 1: Keamanan Siber & Proteksi Data Informasi', 1),
    ('70000000-0000-0000-0000-000000000012', '60000000-0000-0000-0000-000000000006', 'Bab 2: Dampak Sosial Informatika & Etika AI', 2)
ON CONFLICT (id) DO NOTHING;

-- Materi Pelajaran Lengkap Siap Pakai (lessons)
INSERT INTO lessons (id, section_id, title, type, content, order_index, is_mandatory) VALUES
    -- Coding Kelas 7 - Bab 1
    (
        '80000000-0000-0000-0000-000000000001',
        '70000000-0000-0000-0000-000000000001',
        'Empat Pilar Berpikir Komputasional',
        'text',
        '### Empat Pilar Berpikir Komputasional (Computational Thinking)

Berpikir komputasional adalah metode pemecahan masalah dengan menerapkan teknik yang digunakan oleh ilmuwan komputer dalam merancang program.

Terdapat 4 pilar utama yang mendasari berpikir komputasional:

1. **Dekomposisi (Decomposition)**: Kemampuan memecah masalah besar yang kompleks menjadi bagian-bagian kecil yang lebih mudah dikelola dan diselesaikan.
2. **Pengenalan Pola (Pattern Recognition)**: Menemukan kesamaan, tren, atau keteraturan dari masalah-masalah kecil yang sudah dipecah.
3. **Abstraksi (Abstraction)**: Memusatkan perhatian pada informasi yang esensial dan penting, serta mengabaikan detail-detail yang tidak relevan.
4. **Perancangan Algoritma (Algorithm Design)**: Menyusun langkah-langkah instruksi runut dan teratur yang dapat diikuti oleh manusia maupun komputer untuk menyelesaikan masalah tersebut.',
        1,
        true
    ),
    (
        '80000000-0000-0000-0000-000000000002',
        '70000000-0000-0000-0000-000000000001',
        'Perancangan Algoritma & Notasi Flowchart',
        'text',
        '### Menggambar Diagram Alir (Flowchart) Standar

Diagram alir digunakan untuk menggambarkan jalannya logika program secara visual sebelum dituliskan ke dalam bahasa pemrograman.

Simbol-simbol dasar flowchart:
- **Terminator (Oval)**: Menandai awal (Start) atau akhir (End) dari sebuah prosedur algoritma.
- **Process (Persegi Panjang)**: Menyatakan langkah pemrosesan, perhitungan aritmatika, atau penetapan nilai variabel.
- **Input/Output (Jajar Genjang)**: Menerima data masukan dari pengguna atau menampilkan hasil ke layar.
- **Decision (Belah Ketupat)**: Titik pengambilan keputusan kondisional yang menghasilkan percabangan (Ya/Tidak, True/False).
- **Flowline (Garis Berpanah)**: Menunjukkan arah aliran eksekusi instruksi.',
        2,
        true
    ),
    -- Coding Kelas 7 - Bab 2
    (
        '80000000-0000-0000-0000-000000000003',
        '70000000-0000-0000-0000-000000000002',
        'Struktur Kontrol Visual Blok (If-Else & Looping)',
        'text',
        '### Logika Kendali pada Pemrograman Blok

Dalam lingkungan pemrograman visual seperti Scratch atau Blockly, logika algoritma disusun menggunakan kepingan blok yang saling mengunci.

Dua struktur kendali terpenting meliputi:
- **Percabangan (If - Then - Else)**: Memungkinkan karakter (sprite) melakukan aksi berbeda tergantung pada kondisi sensor. Misalnya: *Jika menyentuh batas dinding (touching edge), maka pantulkan.*
- **Perulangan (Looping)**:
  - `Repeat (N)`: Menjalankan serangkaian blok sebanyak angka tertentu.
  - `Forever`: Mengulang eksekusi terus-menerus selama program aktif, biasanya dipakai untuk mendengarkan tombol panah keyboard pergerakan pemain.',
        1,
        true
    ),

    -- TIK Kelas 7 - Bab 1
    (
        '80000000-0000-0000-0000-000000000004',
        '70000000-0000-0000-0000-000000000003',
        'Siklus Pemrosesan Informasi Komputer',
        'text',
        '### Arsitektur Sistem Komputer

Sebuah sistem komputer bekerja berdasarkan siklus pengolahan data terpadu:

1. **Perangkat Masukan (Input Device)**: Mengubah instruksi fisik manusia menjadi sinyal digital (Keyboard, Mouse, Scanner, Mikrofon).
2. **Unit Pemroses Sentral (CPU & Motherboard)**: Otak utama pemrosesan instruksi logika matematika (ALU) dan unit kontrol (CU).
3. **Penyimpanan Primer & Sekunder (Storage)**:
   - *RAM (Random Access Memory)*: Memori kerja sementara berkecepatan tinggi yang bersifat volatile.
   - *SSD/HDD*: Media penyimpanan permanen berkas sistem operasi dan data pengguna.
4. **Perangkat Keluaran (Output Device)**: Menerjemahkan data digital hasil proses ke bentuk yang dapat dipahami manusia (Monitor, Printer, Speaker).',
        1,
        true
    ),
    -- TIK Kelas 7 - Bab 2
    (
        '80000000-0000-0000-0000-000000000005',
        '70000000-0000-0000-0000-000000000004',
        'Etika Berinternet & Keamanan Identitas Digital',
        'text',
        '### Netiket dan Perlindungan Jejak Digital

Berkomunikasi di dunia maya memerlukan etika (netiket) yang setara dengan interaksi sosial nyata:
- Selalu gunakan bahasa yang santun dan hindari menyebarkan berita yang belum terverifikasi kebenarannya.
- Lindungi data pribadi: Jangan pernah membagikan Nomor Induk Kependudukan (NIK), alamat rumah lengkap, atau tanggal lahir secara terbuka di media sosial.
- Praktik Kata Sandi Kuat: Gunakan kombinasi minimal 12 karakter yang memuat huruf besar, huruf kecil, angka, dan simbol unik.',
        1,
        true
    ),

    -- Coding Kelas 8 - Bab 1
    (
        '80000000-0000-0000-0000-000000000006',
        '70000000-0000-0000-0000-000000000005',
        'Sintaks Dasar, Variabel, dan Tipe Data Python',
        'text',
        '### Mengenal Bahasa Pemrograman Python

Python adalah bahasa pemrograman tingkat tinggi yang mudah dibaca dan memiliki sintaks yang sangat bersih.

```python
# Contoh deklarasi variabel pada Python
nama_siswa = "Ahmad Rizki"
nilai_tugas = 85.5
jumlah_kehadiran = 14
apakah_lulus = True

print(f"Siswa: {nama_siswa}, Nilai: {nilai_tugas}")
```

Aturan dasar penulisan Python:
- **Case-Sensitive**: Huruf kapital dan kecil dibedakan (`Nilai` berbeda dengan `nilai`).
- **Indentasi Wajib**: Blok kode ditentukan oleh spasi indentasi (standar 4 spasi), bukan tanda kurung kurawal.',
        1,
        true
    ),
    -- Coding Kelas 8 - Bab 2
    (
        '80000000-0000-0000-0000-000000000007',
        '70000000-0000-0000-0000-000000000006',
        'Struktur Percabangan `if-elif-else` & Looping List',
        'text',
        '### Logika Keputusan & Iterasi Koleksi Data

```python
# Evaluasi predikat nilai akademik
nilai = 82

if nilai >= 90:
    predikat = "A (Sangat Baik)"
elif nilai >= 75:
    predikat = "B (Baik / Tuntas)"
else:
    predikat = "C (Perlu Remedial)"

print(f"Hasil Evaluasi: {predikat}")

# Mengolah koleksi daftar nilai
daftar_nilai = [80, 95, 78, 88, 92]
total = 0
for n in daftar_nilai:
    total += n

rata_rata = total / len(daftar_nilai)
print(f"Rata-rata kelas: {rata_rata:.2f}")
```',
        1,
        true
    ),

    -- TIK Kelas 8 - Bab 1
    (
        '80000000-0000-0000-0000-000000000008',
        '70000000-0000-0000-0000-000000000007',
        'Prinsip Jaringan Komputer & Topologi LAN',
        'text',
        '### Cara Kerja Jaringan Komputer

Jaringan komputer adalah interkoneksi antara dua atau lebih perangkat komputer untuk saling bertukar data dan berbagi sumber daya (*resource sharing*).

- **Local Area Network (LAN)**: Jaringan dengan jangkauan geografis terbatas, seperti ruang laboratorium komputer sekolah atau satu gedung.
- **Topologi Jaringan**:
  - *Topologi Star*: Seluruh node komputer terhubung ke satu perangkat konsentrator sentral (Switch). Keunggulannya adalah jika satu kabel putus, komputer lain tidak terganggu.
- **Alamat IP (IP Address)**: Pengenal numerik unik untuk setiap gawai dalam jaringan TCP/IP (contoh: `192.168.1.101`).',
        1,
        true
    ),
    -- TIK Kelas 8 - Bab 2
    (
        '80000000-0000-0000-0000-000000000009',
        '70000000-0000-0000-0000-000000000008',
        'Pengolahan Data Analitis Menggunakan Spreadsheet',
        'text',
        '### Rumus Statistik dan Lookup Spreadsheet

Aplikasi lembar kerja (Spreadsheet/Excel) merupakan alat penting dalam analisis data:

- `=SUM(A1:A10)`: Menghitung total penjumlahan angka dari sel A1 sampai A10.
- `=AVERAGE(B1:B20)`: Menghitung nilai rerata aritmatika.
- `=IF(C2 >= 75, "TUNTAS", "REMEDIAL")`: Evaluasi kondisi kelulusan logika bersyarat.
- `=VLOOKUP(D2, $G$2:$I$50, 2, FALSE)`: Menemukan nilai pada kolom tabel referensi secara vertikal berdasarkan kata kunci unik.',
        1,
        true
    ),

    -- Coding Kelas 9 - Bab 1
    (
        '80000000-0000-0000-0000-000000000010',
        '70000000-0000-0000-0000-000000000009',
        'Struktur Semantik Dokumen HTML5 Modern',
        'text',
        '### Membangun Fondasi Dokumen Web

HTML5 menyediakan elemen semantik yang memberikan makna terstruktur pada konten situs:

```html
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <title>Portofolio Digital Siswa SMP</title>
</head>
<body>
    <header>
        <h1>Portal Pembelajaran Digital</h1>
    </header>
    <main>
        <article>
            <h2>Belajar Logika Pemrograman</h2>
            <p>Materi pengenalan dasar pembuatan aplikasi web modern.</p>
        </article>
    </main>
    <footer>
        <p>&copy; 2026 Laboratorium CBT Sekolah</p>
    </footer>
</body>
</html>
```',
        1,
        true
    ),
    -- Coding Kelas 9 - Bab 2
    (
        '80000000-0000-0000-0000-000000000011',
        '70000000-0000-0000-0000-000000000010',
        'Tata Letak CSS Flexbox & Interaktivitas DOM JavaScript',
        'text',
        '### CSS Modern & Logika Interaktif DOM

CSS Flexbox memudahkan perataan elemen web secara dinamis:

```css
.card-container {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 16px;
}
```

JavaScript digunakan untuk menangani aksi interaktif pengguna:
```javascript
const tombolHitung = document.getElementById("btn-hitung");
tombolHitung.addEventListener("click", () => {
    alert("Tombol berhasil diklik!");
});
```',
        1,
        true
    ),

    -- TIK Kelas 9 - Bab 1
    (
        '80000000-0000-0000-0000-000000000012',
        '70000000-0000-0000-0000-000000000011',
        'Keamanan Siber, Ancaman Malware & Kriptografi',
        'text',
        '### Prinsip Keamanan Informasi Digital

Aspek esensial dalam keamanan informasi (CIA Triad):
- **Confidentiality (Kerahasiaan)**: Menjamin data hanya dapat diakses oleh pihak yang sah melalui otentikasi dan enkripsi.
- **Integrity (Integritas)**: Menjamin data tidak diubah, dirusak, atau dimanipulasi tanpa izin selama proses transmisi.
- **Availability (Ketersediaan)**: Memastikan layanan sistem dan data dapat diakses saat dibutuhkan.

Waspadai rekayasa sosial (*Social Engineering*) seperti pesan Phishing yang menyamar sebagai pihak berwenang untuk mencuri kredensial akun.',
        1,
        true
    ),
    -- TIK Kelas 9 - Bab 2
    (
        '80000000-0000-0000-0000-000000000013',
        '70000000-0000-0000-0000-000000000012',
        'Dampak Sosial Informatika & Etika Kecerdasan Buatan (AI)',
        'text',
        '### Literasi Digital di Era Kecerdasan Buatan

Perkembangan teknologi kecerdasan buatan (*Artificial Intelligence*) membuka peluang besar sekaligus tantangan etika:
- **Pemanfaatan Produktif**: Menggunakan alat bantu komputasi untuk riset referensi, otomatisasi tugas rutin, dan pendalaman materi sains.
- **Integritas Akademik**: Menghargai hak cipta intelektual (*intellectual property*) dan tidak melakukan plagiarisme tulisan.
- **Verifikasi Fakta (*Fact-Checking*)**: Selalu membandingkan informasi digital dengan sumber primer kredibel guna menghindari disinformasi dan hoaks.',
        1,
        true
    )
ON CONFLICT (id) DO NOTHING;

-- Tugas Pelajaran Siswa (assignments)
INSERT INTO assignments (id, course_id, section_id, title, instructions, max_score, due_date) VALUES
    (
        '90000000-0000-0000-0000-000000000001',
        '60000000-0000-0000-0000-000000000001',
        '70000000-0000-0000-0000-000000000001',
        'Latihan Mandiri 1: Membuat Diagram Alir Logika',
        'Gambarkan sebuah flowchart sederhana tentang proses pembuatan akun email atau pendaftaran ujian CBT sekolah di buku catatan masing-masing, lalu foto dan unggah di sini.',
        100.00,
        CURRENT_TIMESTAMP + INTERVAL '7 days'
    ),
    (
        '90000000-0000-0000-0000-000000000002',
        '60000000-0000-0000-0000-000000000003',
        '70000000-0000-0000-0000-000000000005',
        'Praktik Mandiri: Program Penghitung Nilai Python',
        'Tuliskan kode program Python sederhana yang meminta input nilai ujian siswa dan menampilkan status Kelulusan (Tuntas jika nilai >= 75). Unggah berkas .py atau tangkapan layar terminal.',
        100.00,
        CURRENT_TIMESTAMP + INTERVAL '7 days'
    ),
    (
        '90000000-0000-0000-0000-000000000003',
        '60000000-0000-0000-0000-000000000005',
        '70000000-0000-0000-0000-000000000009',
        'Proyek Mini: Halaman Web Profil Siswa HTML5',
        'Buatlah satu berkas index.html yang memuat struktur semantik header, artikel perkenalan diri, tabel jadwal pelajaran, dan footer sederhana.',
        100.00,
        CURRENT_TIMESTAMP + INTERVAL '7 days'
    )
ON CONFLICT (id) DO NOTHING;

-- Pendaftaran Siswa ke Kursus (enrollments)
INSERT INTO enrollments (course_id, student_id, status)
SELECT c.id, cs.student_id, 'active'
FROM courses c
JOIN class_students cs ON c.class_id = cs.class_id
ON CONFLICT (course_id, student_id) DO NOTHING;

-- -----------------------------------------------------------------------------
-- 9. Seed Bank Soal untuk Masing-masing Mapel dan Masing-masing Rombel (33 Bank Soal)
-- Sesuai Permintaan: Butir Pertanyaan Dibiarkan 0 (Kosong) Terlebih Dahulu
-- -----------------------------------------------------------------------------
INSERT INTO question_banks (id, subject_id, class_id, teacher_id, created_by_user_id, title, description, status) VALUES
    -- Rombel Kelas 7 (11 Mapel)
    ('a0000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000001', '50000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - Matematika Kelas 7', 'Naskah bank soal asesmen sumatif akhir semester Matematika Kelas 7.', 'draft'),
    ('a0000000-0000-0000-0000-000000000002', '40000000-0000-0000-0000-000000000002', '50000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000003', 'Bank Soal PAS - Ilmu Pengetahuan Alam (IPA) Kelas 7', 'Naskah bank soal asesmen sumatif akhir semester IPA Terpadu Kelas 7.', 'draft'),
    ('a0000000-0000-0000-0000-000000000003', '40000000-0000-0000-0000-000000000003', '50000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - Ilmu Pengetahuan Sosial (IPS) Kelas 7', 'Naskah bank soal asesmen sumatif akhir semester IPS Kelas 7.', 'draft'),
    ('a0000000-0000-0000-0000-000000000004', '40000000-0000-0000-0000-000000000004', '50000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000015', 'Bank Soal PAS - Bahasa Indonesia Kelas 7', 'Naskah bank soal asesmen sumatif akhir semester Bahasa Indonesia Kelas 7.', 'draft'),
    ('a0000000-0000-0000-0000-000000000005', '40000000-0000-0000-0000-000000000005', '50000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000014', 'Bank Soal PAS - Bahasa Inggris Kelas 7', 'Naskah bank soal asesmen sumatif akhir semester Bahasa Inggris Kelas 7.', 'draft'),
    ('a0000000-0000-0000-0000-000000000006', '40000000-0000-0000-0000-000000000006', '50000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000016', 'Bank Soal PAS - Informatika Kelas 7', 'Naskah bank soal asesmen sumatif akhir semester Informatika Kelas 7.', 'draft'),
    ('a0000000-0000-0000-0000-000000000007', '40000000-0000-0000-0000-000000000007', '50000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - Pendidikan Agama & Budi Pekerti Kelas 7', 'Naskah bank soal asesmen sumatif akhir semester PAI Kelas 7.', 'draft'),
    ('a0000000-0000-0000-0000-000000000008', '40000000-0000-0000-0000-000000000008', '50000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000015', 'Bank Soal PAS - Pendidikan Pancasila (PPKN) Kelas 7', 'Naskah bank soal asesmen sumatif akhir semester PPKN Kelas 7.', 'draft'),
    ('a0000000-0000-0000-0000-000000000009', '40000000-0000-0000-0000-000000000009', '50000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - PJOK Kelas 7', 'Naskah bank soal asesmen sumatif akhir semester PJOK Kelas 7.', 'draft'),
    ('a0000000-0000-0000-0000-000000000010', '40000000-0000-0000-0000-000000000010', '50000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000015', 'Bank Soal PAS - Seni Budaya & Prakarya Kelas 7', 'Naskah bank soal asesmen sumatif akhir semester Seni Budaya Kelas 7.', 'draft'),
    ('a0000000-0000-0000-0000-000000000011', '40000000-0000-0000-0000-000000000011', '50000000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000016', 'Bank Soal PAS - Coding Kelas 7', 'Naskah bank soal asesmen sumatif akhir semester Coding Kelas 7.', 'draft'),

    -- Rombel Kelas 8 (11 Mapel)
    ('a0000000-0000-0000-0000-000000000012', '40000000-0000-0000-0000-000000000012', '50000000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - Matematika Kelas 8', 'Naskah bank soal asesmen sumatif akhir semester Matematika Kelas 8.', 'draft'),
    ('a0000000-0000-0000-0000-000000000013', '40000000-0000-0000-0000-000000000013', '50000000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000003', 'Bank Soal PAS - Ilmu Pengetahuan Alam (IPA) Kelas 8', 'Naskah bank soal asesmen sumatif akhir semester IPA Terpadu Kelas 8.', 'draft'),
    ('a0000000-0000-0000-0000-000000000014', '40000000-0000-0000-0000-000000000014', '50000000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - Ilmu Pengetahuan Sosial (IPS) Kelas 8', 'Naskah bank soal asesmen sumatif akhir semester IPS Kelas 8.', 'draft'),
    ('a0000000-0000-0000-0000-000000000015', '40000000-0000-0000-0000-000000000015', '50000000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000015', 'Bank Soal PAS - Bahasa Indonesia Kelas 8', 'Naskah bank soal asesmen sumatif akhir semester Bahasa Indonesia Kelas 8.', 'draft'),
    ('a0000000-0000-0000-0000-000000000016', '40000000-0000-0000-0000-000000000016', '50000000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000014', 'Bank Soal PAS - Bahasa Inggris Kelas 8', 'Naskah bank soal asesmen sumatif akhir semester Bahasa Inggris Kelas 8.', 'draft'),
    ('a0000000-0000-0000-0000-000000000017', '40000000-0000-0000-0000-000000000017', '50000000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000016', 'Bank Soal PAS - Informatika Kelas 8', 'Naskah bank soal asesmen sumatif akhir semester Informatika Kelas 8.', 'draft'),
    ('a0000000-0000-0000-0000-000000000018', '40000000-0000-0000-0000-000000000018', '50000000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - Pendidikan Agama & Budi Pekerti Kelas 8', 'Naskah bank soal asesmen sumatif akhir semester PAI Kelas 8.', 'draft'),
    ('a0000000-0000-0000-0000-000000000019', '40000000-0000-0000-0000-000000000019', '50000000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000015', 'Bank Soal PAS - Pendidikan Pancasila (PPKN) Kelas 8', 'Naskah bank soal asesmen sumatif akhir semester PPKN Kelas 8.', 'draft'),
    ('a0000000-0000-0000-0000-000000000020', '40000000-0000-0000-0000-000000000020', '50000000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - PJOK Kelas 8', 'Naskah bank soal asesmen sumatif akhir semester PJOK Kelas 8.', 'draft'),
    ('a0000000-0000-0000-0000-000000000021', '40000000-0000-0000-0000-000000000021', '50000000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000015', 'Bank Soal PAS - Seni Budaya & Prakarya Kelas 8', 'Naskah bank soal asesmen sumatif akhir semester Seni Budaya Kelas 8.', 'draft'),
    ('a0000000-0000-0000-0000-000000000022', '40000000-0000-0000-0000-000000000022', '50000000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000016', 'Bank Soal PAS - Coding Kelas 8', 'Naskah bank soal asesmen sumatif akhir semester Coding Kelas 8.', 'draft'),

    -- Rombel Kelas 9 (11 Mapel)
    ('a0000000-0000-0000-0000-000000000023', '40000000-0000-0000-0000-000000000023', '50000000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - Matematika Kelas 9', 'Naskah bank soal asesmen sumatif akhir semester Matematika Kelas 9.', 'draft'),
    ('a0000000-0000-0000-0000-000000000024', '40000000-0000-0000-0000-000000000024', '50000000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000003', 'Bank Soal PAS - Ilmu Pengetahuan Alam (IPA) Kelas 9', 'Naskah bank soal asesmen sumatif akhir semester IPA Terpadu Kelas 9.', 'draft'),
    ('a0000000-0000-0000-0000-000000000025', '40000000-0000-0000-0000-000000000025', '50000000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - Ilmu Pengetahuan Sosial (IPS) Kelas 9', 'Naskah bank soal asesmen sumatif akhir semester IPS Kelas 9.', 'draft'),
    ('a0000000-0000-0000-0000-000000000026', '40000000-0000-0000-0000-000000000026', '50000000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000015', 'Bank Soal PAS - Bahasa Indonesia Kelas 9', 'Naskah bank soal asesmen sumatif akhir semester Bahasa Indonesia Kelas 9.', 'draft'),
    ('a0000000-0000-0000-0000-000000000027', '40000000-0000-0000-0000-000000000027', '50000000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000014', 'Bank Soal PAS - Bahasa Inggris Kelas 9', 'Naskah bank soal asesmen sumatif akhir semester Bahasa Inggris Kelas 9.', 'draft'),
    ('a0000000-0000-0000-0000-000000000028', '40000000-0000-0000-0000-000000000028', '50000000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000016', 'Bank Soal PAS - Informatika Kelas 9', 'Naskah bank soal asesmen sumatif akhir semester Informatika Kelas 9.', 'draft'),
    ('a0000000-0000-0000-0000-000000000029', '40000000-0000-0000-0000-000000000029', '50000000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - Pendidikan Agama & Budi Pekerti Kelas 9', 'Naskah bank soal asesmen sumatif akhir semester PAI Kelas 9.', 'draft'),
    ('a0000000-0000-0000-0000-000000000030', '40000000-0000-0000-0000-000000000030', '50000000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000015', 'Bank Soal PAS - Pendidikan Pancasila (PPKN) Kelas 9', 'Naskah bank soal asesmen sumatif akhir semester PPKN Kelas 9.', 'draft'),
    ('a0000000-0000-0000-0000-000000000031', '40000000-0000-0000-0000-000000000031', '50000000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal PAS - PJOK Kelas 9', 'Naskah bank soal asesmen sumatif akhir semester PJOK Kelas 9.', 'draft'),
    ('a0000000-0000-0000-0000-000000000032', '40000000-0000-0000-0000-000000000032', '50000000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000015', 'Bank Soal PAS - Seni Budaya & Prakarya Kelas 9', 'Naskah bank soal asesmen sumatif akhir semester Seni Budaya Kelas 9.', 'draft'),
    ('a0000000-0000-0000-0000-000000000033', '40000000-0000-0000-0000-000000000033', '50000000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000016', 'Bank Soal PAS - Coding Kelas 9', 'Naskah bank soal asesmen sumatif akhir semester Coding Kelas 9.', 'draft')
ON CONFLICT (id) DO UPDATE SET status = EXCLUDED.status;

-- -----------------------------------------------------------------------------
-- 10. Seed Master Ruang & Sesi Ujian (School Exam Center)
-- Menggunakan Ruangan & Sesi Standar yang Sudah Ada
-- -----------------------------------------------------------------------------
INSERT INTO exam_rooms (id, name, room_code, capacity, location, description, is_active) VALUES
    ('d0000000-0000-0000-0000-000000000001', 'Laboratorium Komputer 1', 'LAB-01', 36, 'Gedung A Lantai 2', 'Lab Komputer Utama CBT & ANBK', true),
    ('d0000000-0000-0000-0000-000000000002', 'Laboratorium Komputer 2', 'LAB-02', 36, 'Gedung A Lantai 2', 'Lab Komputer Pendukung CBT', true),
    ('d0000000-0000-0000-0000-000000000003', 'Ruang Multimedia', 'R-MM', 30, 'Gedung B Lantai 1', 'Ruang Kelas Komputer Multimedia', true)
ON CONFLICT (id) DO UPDATE SET 
    name = EXCLUDED.name,
    capacity = EXCLUDED.capacity,
    is_active = EXCLUDED.is_active;

INSERT INTO exam_sessions (id, name, session_code, start_time, end_time, description) VALUES
    ('e0000000-0000-0000-0000-000000000001', 'Sesi 1 (Pagi)', 'SESI-1', '07:30', '09:30', 'Sesi waktu ujian pagi hari'),
    ('e0000000-0000-0000-0000-000000000002', 'Sesi 2 (Siang)', 'SESI-2', '10:00', '12:00', 'Sesi waktu ujian siang hari')
ON CONFLICT (id) DO UPDATE SET 
    name = EXCLUDED.name,
    start_time = EXCLUDED.start_time,
    end_time = EXCLUDED.end_time;

-- -----------------------------------------------------------------------------
-- 11. Seed Induk Kegiatan Ujian Sekolah (Exam Events: PAS / Penilaian Akhir Semester)
-- -----------------------------------------------------------------------------
INSERT INTO exam_events (id, academic_year_id, semester_id, title, exam_type, start_date, end_date, status, description) VALUES
    (
        'e1000000-0000-0000-0000-000000000001',
        '20000000-0000-0000-0000-000000000001',
        '21000000-0000-0000-0000-000000000001',
        'Penilaian Akhir Semester (PAS) Ganjil 2026/2027',
        'pas',
        CURRENT_DATE + INTERVAL '1 day',
        CURRENT_DATE + INTERVAL '7 days',
        'ready',
        'Asesmen Sumatif Penilaian Akhir Semester (PAS) Ganjil Tahun Pelajaran 2026/2027 Berbasis CBT Komputer Laboratorium Sekolah.'
    )
ON CONFLICT (id) DO UPDATE SET 
    title = EXCLUDED.title,
    status = EXCLUDED.status,
    start_date = EXCLUDED.start_date,
    end_date = EXCLUDED.end_date;

-- Daftarkan Seluruh Rombel (Kelas 7, Kelas 8, Kelas 9) ke Event PAS
INSERT INTO exam_event_classes (event_id, class_id) VALUES
    ('e1000000-0000-0000-0000-000000000001', '50000000-0000-0000-0000-000000000001'), -- Kelas 7
    ('e1000000-0000-0000-0000-000000000001', '50000000-0000-0000-0000-000000000002'), -- Kelas 8
    ('e1000000-0000-0000-0000-000000000001', '50000000-0000-0000-0000-000000000003')  -- Kelas 9
ON CONFLICT (event_id, class_id) DO NOTHING;

-- -----------------------------------------------------------------------------
-- 12. Seed Plotting Meja Siswa Ujian (exam_event_allocations)
-- Alokasi 24 Siswa SMP (Kelas 7, 8, 9) ke Laboratorium Komputer 1, Sesi 1 (Meja #1 s/d #24)
-- -----------------------------------------------------------------------------
INSERT INTO exam_event_allocations (id, event_id, student_id, room_id, session_id, seat_number, notes) VALUES
    -- Siswa Kelas 7 (Meja 1 - 8)
    ('e5000000-0000-0000-0000-000000000001', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 1, 'Baris 1 Meja 1'),
    ('e5000000-0000-0000-0000-000000000002', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 2, 'Baris 1 Meja 2'),
    ('e5000000-0000-0000-0000-000000000003', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000003', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 3, 'Baris 1 Meja 3'),
    ('e5000000-0000-0000-0000-000000000004', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000004', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 4, 'Baris 1 Meja 4'),
    ('e5000000-0000-0000-0000-000000000005', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000005', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 5, 'Baris 2 Meja 5'),
    ('e5000000-0000-0000-0000-000000000006', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000006', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 6, 'Baris 2 Meja 6'),
    ('e5000000-0000-0000-0000-000000000007', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000007', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 7, 'Baris 2 Meja 7'),
    ('e5000000-0000-0000-0000-000000000008', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000008', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 8, 'Baris 2 Meja 8'),

    -- Siswa Kelas 8 (Meja 9 - 16)
    ('e5000000-0000-0000-0000-000000000009', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000009', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 9, 'Baris 3 Meja 9'),
    ('e5000000-0000-0000-0000-000000000010', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000010', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 10, 'Baris 3 Meja 10'),
    ('e5000000-0000-0000-0000-000000000011', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000011', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 11, 'Baris 3 Meja 11'),
    ('e5000000-0000-0000-0000-000000000012', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000012', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 12, 'Baris 3 Meja 12'),
    ('e5000000-0000-0000-0000-000000000013', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000013', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 13, 'Baris 4 Meja 13'),
    ('e5000000-0000-0000-0000-000000000014', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000014', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 14, 'Baris 4 Meja 14'),
    ('e5000000-0000-0000-0000-000000000015', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000015', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 15, 'Baris 4 Meja 15'),
    ('e5000000-0000-0000-0000-000000000016', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000016', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 16, 'Baris 4 Meja 16'),

    -- Siswa Kelas 9 (Meja 17 - 24)
    ('e5000000-0000-0000-0000-000000000017', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000017', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 17, 'Baris 5 Meja 17'),
    ('e5000000-0000-0000-0000-000000000018', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000018', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 18, 'Baris 5 Meja 18'),
    ('e5000000-0000-0000-0000-000000000019', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000019', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 19, 'Baris 5 Meja 19'),
    ('e5000000-0000-0000-0000-000000000020', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000020', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 20, 'Baris 5 Meja 20'),
    ('e5000000-0000-0000-0000-000000000021', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000021', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 21, 'Baris 6 Meja 21'),
    ('e5000000-0000-0000-0000-000000000022', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000022', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 22, 'Baris 6 Meja 22'),
    ('e5000000-0000-0000-0000-000000000023', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000023', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 23, 'Baris 6 Meja 23'),
    ('e5000000-0000-0000-0000-000000000024', 'e1000000-0000-0000-0000-000000000001', '12000000-0000-0000-0000-000000000024', 'd0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 24, 'Baris 6 Meja 24')
ON CONFLICT (event_id, student_id) DO UPDATE SET 
    room_id = EXCLUDED.room_id,
    session_id = EXCLUDED.session_id,
    seat_number = EXCLUDED.seat_number;

-- -----------------------------------------------------------------------------
-- 13. Seed Jadwal Ujian Mata Pelajaran PAS (1 Hari 1 Sesi 2 Mapel)
-- Rangkaian 6 Hari Ujian untuk 11 Mata Pelajaran x 3 Tingkatan Kelas (Total 33 Jadwal)
-- Masing-masing Jenjang Memiliki Bank Soal dan Sasaran Rombel Tersendiri
--   Sesi 1 Pagi: Mapel Pertama (07:30 - 09:00) & Mapel Kedua (09:30 - 11:00)
-- -----------------------------------------------------------------------------
INSERT INTO exam_schedules (
    id, event_id, subject_id, bank_soal_id, exam_date, start_time, end_time,
    duration_minutes, min_duration_minutes, passing_grade, mc_weight, essay_weight,
    randomize_questions, randomize_options, allow_student_review, status, instructions
) VALUES
    -- =========================================================================
    -- JADWAL UJIAN KELAS 7 (11 Jadwal Mapel Kelas 7)
    -- =========================================================================
    -- Hari 1: Bahasa Indonesia (07:30 - 09:00) & PAI (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000001', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000004', CURRENT_DATE + INTERVAL '1 day', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Bacalah teks bacaan dengan teliti. Dilarang bekerja sama atau membuka catatan.'),
    ('e2000000-0000-0000-0000-000000000002', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000007', 'a0000000-0000-0000-0000-000000000007', CURRENT_DATE + INTERVAL '1 day', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Kerjakan butir penilaian dengan jujur, mandiri, dan teliti.'),

    -- Hari 2: Matematika (07:30 - 09:00) & PPKN (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000003', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', CURRENT_DATE + INTERVAL '2 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Hitunglah setiap soal dengan cermat di kertas buram yang disediakan pengawas.'),
    ('e2000000-0000-0000-0000-000000000004', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000008', 'a0000000-0000-0000-0000-000000000008', CURRENT_DATE + INTERVAL '2 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Jawablah pertanyaan wawasan kebangsaan dan norma hukum dengan tepat.'),

    -- Hari 3: IPA (07:30 - 09:00) & Bahasa Inggris (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000005', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000002', CURRENT_DATE + INTERVAL '3 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Analisis konsep sains, pengukuran, dan fenomena lingkungan hidup.'),
    ('e2000000-0000-0000-0000-000000000006', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000005', CURRENT_DATE + INTERVAL '3 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Read descriptive texts and answer literacy questions carefully.'),

    -- Hari 4: IPS (07:30 - 09:00) & Informatika (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000007', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000003', CURRENT_DATE + INTERVAL '4 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Pahami konsep interaksi ruang, sejarah nusantara, dan ekonomi.'),
    ('e2000000-0000-0000-0000-000000000008', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000006', CURRENT_DATE + INTERVAL '4 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Evaluasi sistem komputer, jaringan internet, dan literasi digital.'),

    -- Hari 5: Coding (07:30 - 09:00) & Seni Budaya (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000009', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000011', 'a0000000-0000-0000-0000-000000000011', CURRENT_DATE + INTERVAL '5 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Ujian logika algoritma, diagram alir flowchart, dan struktur kode pemrograman visual.'),
    ('e2000000-0000-0000-0000-000000000010', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000010', 'a0000000-0000-0000-0000-000000000010', CURRENT_DATE + INTERVAL '5 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Penilaian apresiasi karya seni rupa daerah, musik nusantara, dan ragam kriya.'),

    -- Hari 6: PJOK (07:30 - 09:00)
    ('e2000000-0000-0000-0000-000000000011', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000009', 'a0000000-0000-0000-0000-000000000009', CURRENT_DATE + INTERVAL '6 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Penilaian pemahaman teori kebugaran jasmani, permainan bola besar/kecil, dan pola hidup sehat.'),

    -- =========================================================================
    -- JADWAL UJIAN KELAS 8 (11 Jadwal Mapel Kelas 8)
    -- =========================================================================
    -- Hari 1: Bahasa Indonesia (07:30 - 09:00) & PAI (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000012', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000015', 'a0000000-0000-0000-0000-000000000015', CURRENT_DATE + INTERVAL '1 day', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Teks berita, iklan, eksposisi, dan apresiasi puisi.'),
    ('e2000000-0000-0000-0000-000000000013', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000018', 'a0000000-0000-0000-0000-000000000018', CURRENT_DATE + INTERVAL '1 day', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Iman kepada kitab Allah, perilaku terpuji, dan ibadah salat sunah.'),

    -- Hari 2: Matematika (07:30 - 09:00) & PPKN (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000014', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000012', 'a0000000-0000-0000-0000-000000000012', CURRENT_DATE + INTERVAL '2 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Pola bilangan, sistem koordinat kartesius, relasi fungsi, dan SPLDV.'),
    ('e2000000-0000-0000-0000-000000000015', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000019', 'a0000000-0000-0000-0000-000000000019', CURRENT_DATE + INTERVAL '2 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Kedudukan dan fungsi Pancasila, bentuk kedaulatan negara, tata urutan peraturan.'),

    -- Hari 3: IPA (07:30 - 09:00) & Bahasa Inggris (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000016', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000013', 'a0000000-0000-0000-0000-000000000013', CURRENT_DATE + INTERVAL '3 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Sistem pencernaan manusia, gerak benda, tekanan zat, dan gelombang bunyi.'),
    ('e2000000-0000-0000-0000-000000000017', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000016', 'a0000000-0000-0000-0000-000000000016', CURRENT_DATE + INTERVAL '3 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Recount text, past tense, invitations, and analytical short messages.'),

    -- Hari 4: IPS (07:30 - 09:00) & Informatika (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000018', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000014', 'a0000000-0000-0000-0000-000000000014', CURRENT_DATE + INTERVAL '4 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Kondisi geografis Indonesia, mobilitas sosial, dan perdagangan antardaerah.'),
    ('e2000000-0000-0000-0000-000000000019', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000017', 'a0000000-0000-0000-0000-000000000017', CURRENT_DATE + INTERVAL '4 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Jaringan komputer LAN/WAN, internetworking, dan pengolahan data spreadsheet.'),

    -- Hari 5: Coding (07:30 - 09:00) & Seni Budaya (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000020', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000022', 'a0000000-0000-0000-0000-000000000022', CURRENT_DATE + INTERVAL '5 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Algoritma tekstual Python dasar: sintaks, variabel, percabangan if-else, looping.'),
    ('e2000000-0000-0000-0000-000000000021', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000021', 'a0000000-0000-0000-0000-000000000021', CURRENT_DATE + INTERVAL '5 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Menggambar model ilustrasi, seni musik tradisional, dan kerajinan limbah organik.'),

    -- Hari 6: PJOK (07:30 - 09:00)
    ('e2000000-0000-0000-0000-000000000022', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000020', 'a0000000-0000-0000-0000-000000000020', CURRENT_DATE + INTERVAL '6 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Keterampilan bola voli/basket, senam lantai, kebugaran kardiovaskular.'),

    -- =========================================================================
    -- JADWAL UJIAN KELAS 9 (11 Jadwal Mapel Kelas 9)
    -- =========================================================================
    -- Hari 1: Bahasa Indonesia (07:30 - 09:00) & PAI (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000023', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000026', 'a0000000-0000-0000-0000-000000000026', CURRENT_DATE + INTERVAL '1 day', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Teks laporan percobaan, pidato persuasif, cerpen, dan teks tanggapan kritis.'),
    ('e2000000-0000-0000-0000-000000000024', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000029', 'a0000000-0000-0000-0000-000000000029', CURRENT_DATE + INTERVAL '1 day', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Iman kepada hari akhir, zakat fitrah & mal, haji umrah, dan toleransi sosial.'),

    -- Hari 2: Matematika (07:30 - 09:00) & PPKN (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000025', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000023', 'a0000000-0000-0000-0000-000000000023', CURRENT_DATE + INTERVAL '2 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Perpangkatan bentuk akar, fungsi kuadrat, transformasi geometri, dan bangun lengkung.'),
    ('e2000000-0000-0000-0000-000000000026', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000030', 'a0000000-0000-0000-0000-000000000030', CURRENT_DATE + INTERVAL '2 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Dinamika perwujudan Pancasila, kedaulatan NKRI, dan harmoni keberagaman masyarakat.'),

    -- Hari 3: IPA (07:30 - 09:00) & Bahasa Inggris (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000027', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000024', 'a0000000-0000-0000-0000-000000000024', CURRENT_DATE + INTERVAL '3 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Sistem reproduksi, pewarisan sifat genetika, listrik statis/dinamis, kemagnetan.'),
    ('e2000000-0000-0000-0000-000000000028', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000027', 'a0000000-0000-0000-0000-000000000027', CURRENT_DATE + INTERVAL '3 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Narrative text, report text, procedure text, passive voice, and analytical comprehension.'),

    -- Hari 4: IPS (07:30 - 09:00) & Informatika (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000029', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000025', 'a0000000-0000-0000-0000-000000000025', CURRENT_DATE + INTERVAL '4 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Interaksi antarnegara benua Asia, perubahan sosial budaya modern, dan globalisasi.'),
    ('e2000000-0000-0000-0000-000000000030', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000028', 'a0000000-0000-0000-0000-000000000028', CURRENT_DATE + INTERVAL '4 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Keamanan siber, enkripsi data, etika pemanfaatan kecerdasan buatan, validasi fakta.'),

    -- Hari 5: Coding (07:30 - 09:00) & Seni Budaya (09:30 - 11:00)
    ('e2000000-0000-0000-0000-000000000031', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000033', 'a0000000-0000-0000-0000-000000000033', CURRENT_DATE + INTERVAL '5 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Pengembangan web HTML5 semantik, CSS Flexbox modern, dan DOM manipulasi JavaScript.'),
    ('e2000000-0000-0000-0000-000000000032', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000032', 'a0000000-0000-0000-0000-000000000032', CURRENT_DATE + INTERVAL '5 days', '09:30', '11:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Seni lukis gaya modern, seni patung nusantara, pameran seni rupa, dan musik modern.'),

    -- Hari 6: PJOK (07:30 - 09:00)
    ('e2000000-0000-0000-0000-000000000033', 'e1000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000031', 'a0000000-0000-0000-0000-000000000031', CURRENT_DATE + INTERVAL '6 days', '07:30', '09:00', 90, 35, 75.00, 100.00, 0.00, true, true, false, 'draft', 'Taktik penyerangan pertahanan olahraga beregu, senam aerobik, dan pencegahan PTM.')
ON CONFLICT (id) DO UPDATE SET 
    exam_date = EXCLUDED.exam_date,
    start_time = EXCLUDED.start_time,
    end_time = EXCLUDED.end_time,
    status = EXCLUDED.status;

-- Hubungkan Masing-masing Jadwal Ujian ke Rombel Sasaran yang Tepat (Sesuai Bank Soal Rombel)
INSERT INTO exam_schedule_classes (schedule_id, class_id)
SELECT es.id, qb.class_id
FROM exam_schedules es
JOIN question_banks qb ON es.bank_soal_id = qb.id
WHERE es.event_id = 'e1000000-0000-0000-0000-000000000001'
ON CONFLICT (schedule_id, class_id) DO NOTHING;

-- -----------------------------------------------------------------------------
-- 14. Seed Lembar Ujian Siswa Awal (student_exam_attempts)
-- Menghubungkan Siswa Terplot ke Jadwal Ujian PAS Sesuai Rombel Masing-masing
-- -----------------------------------------------------------------------------
INSERT INTO student_exam_attempts (
    schedule_id, student_id, room_id, session_id,
    attendance_status, attempt_status, remaining_seconds, total_questions
)
SELECT 
    es.id,
    eea.student_id,
    eea.room_id,
    eea.session_id,
    'pending',
    'not_started',
    es.duration_minutes * 60,
    0 -- Butir soal 0 sesuai instruksi
FROM exam_schedules es
JOIN exam_schedule_classes esc ON es.id = esc.schedule_id
JOIN class_students cs ON esc.class_id = cs.class_id AND cs.academic_status = 'active'
JOIN exam_event_allocations eea ON es.event_id = eea.event_id AND cs.student_id = eea.student_id
WHERE es.event_id = 'e1000000-0000-0000-0000-000000000001'
ON CONFLICT (schedule_id, student_id) DO NOTHING;

-- -----------------------------------------------------------------------------
-- 15. Seed Kontrol Ruangan, Pengawas & Token Ujian (exam_schedule_rooms)
-- Otomatis Terbentuk HANYA untuk Kombinasi Ruang dan Sesi yang Memuat Siswa Teralokasi
-- -----------------------------------------------------------------------------
INSERT INTO exam_schedule_rooms (
    schedule_id, room_id, session_id, proctor_teacher_id,
    room_token, is_token_released, token_released_at, room_status
)
SELECT DISTINCT
    sea.schedule_id,
    sea.room_id,
    sea.session_id,
    '11000000-0000-0000-0000-000000000001'::uuid, -- Drs. Budi Santoso, M.Pd.
    UPPER(SUBSTRING(MD5(sea.schedule_id::text || sea.room_id::text) FROM 1 FOR 6)),
    false,
    NULL::timestamptz,
    'standby'
FROM student_exam_attempts sea
JOIN exam_schedules es ON sea.schedule_id = es.id
WHERE es.event_id = 'e1000000-0000-0000-0000-000000000001'
ON CONFLICT (schedule_id, room_id, session_id) DO NOTHING;

-- -----------------------------------------------------------------------------
-- 16. Seed Pengaturan Sistem Sekolah (system_settings)
-- -----------------------------------------------------------------------------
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
    'info@smpnegeri1.sch.id',
    'https://smpnegeri1.sch.id',
    '',
    'Drs. H. Ahmad Sudrajat, M.Pd.',
    '19750815 200003 1 002',
    'Drs. Budi Santoso, M.Pd.',
    '19780512 200501 1 003',
    'Kota Pelajar',
    'EduPlatform LMS',
    'Sistem Pembelajaran & Ujian CBT Berbasis Komputer',
    '{}'::jsonb
)
ON CONFLICT (id) DO UPDATE SET 
    school_name = EXCLUDED.school_name,
    parent_entity = EXCLUDED.parent_entity,
    principal_name = EXCLUDED.principal_name,
    exam_committee_name = EXCLUDED.exam_committee_name,
    city_sign = EXCLUDED.city_sign;
