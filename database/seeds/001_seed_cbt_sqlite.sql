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
('00000000-0000-0000-0000-000000000001', 'super_admin', 'Super Administrator', 'Akses penuh ke seluruh konfigurasi sistem CBT'),
('00000000-0000-0000-0000-000000000002', 'teacher', 'Guru / Pengawas Ruang', 'Mengelola bank soal, mengawasi ruang ujian, dan menilai esai'),
('00000000-0000-0000-0000-000000000003', 'student', 'Siswa / Peserta Ujian', 'Mengakses lembar pengerjaan ujian dan melihat kartu peserta');

-- 3. Users (Hash password 'Admin123!')
INSERT OR IGNORE INTO users (id, username, email, password_hash, full_name, phone, status, email_verified_at) VALUES
('10000000-0000-0000-0000-000000000001', 'superadmin', 'admin@cbtplatform.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Super Administrator', '081234567890', 'active', datetime('now')),
('10000000-0000-0000-0000-000000000002', 'budi.santoso', 'budi.santoso@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Drs. Budi Santoso, M.Pd.', '081234567891', 'active', datetime('now')),
('10000000-0000-0000-0000-000000000003', 'siti.aminah', 'siti.aminah@smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Siti Aminah, S.Pd.', '081234567892', 'active', datetime('now')),
('10000000-0000-0000-0000-000000000011', 'ahmad.rizki', 'ahmad.rizki@siswa.smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Ahmad Rizki Pratama', '085700000001', 'active', datetime('now')),
('10000000-0000-0000-0000-000000000012', 'aisyah.putri', 'aisyah.putri@siswa.smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Aisyah Putri Maharani', '085700000002', 'active', datetime('now')),
('10000000-0000-0000-0000-000000000013', 'bagas.saputra', 'bagas.saputra@siswa.smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Bagas Saputra', '085700000003', 'active', datetime('now')),
('10000000-0000-0000-0000-000000000014', 'dina.lestari', 'dina.lestari@siswa.smp.sch.id', '$2a$12$J7.I/TEwbPsyZ20bS59G3useAWgmPbtfbIaNfRC.Yra9oAEtUsLJe', 'Dina Lestari', '085700000004', 'active', datetime('now'));

-- 4. User Roles
INSERT OR IGNORE INTO user_roles (user_id, role_id) VALUES
('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001'),
('10000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000002'),
('10000000-0000-0000-0000-000000000003', '00000000-0000-0000-0000-000000000002'),
('10000000-0000-0000-0000-000000000011', '00000000-0000-0000-0000-000000000003'),
('10000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-000000000003'),
('10000000-0000-0000-0000-000000000013', '00000000-0000-0000-0000-000000000003'),
('10000000-0000-0000-0000-000000000014', '00000000-0000-0000-0000-000000000003');

-- 5. Teacher Profiles
INSERT OR IGNORE INTO teacher_profiles (id, user_id, employee_number, specialization, bio) VALUES
('20000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', '19820412 200801 1 015', 'Matematika', 'Guru Matematika & Ketua Panitia Ujian'),
('20000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000003', '19850620 201001 2 022', 'Bahasa Indonesia', 'Guru Bahasa Indonesia & Pengawas Lab');

-- 6. Student Profiles
INSERT OR IGNORE INTO student_profiles (id, user_id, student_number, gender, birth_date, current_grade_level) VALUES
('30000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000011', '0081234001', 'L', '2012-05-14', 7),
('30000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000012', '0081234002', 'P', '2012-08-22', 7),
('30000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000013', '0081234003', 'L', '2012-02-10', 7),
('30000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000014', '0081234004', 'P', '2012-11-05', 7);

-- 7. Academic Years & Semesters
INSERT OR IGNORE INTO academic_years (id, name, start_date, end_date, is_active) VALUES
('ay-2026', '2026/2027', '2026-07-15', '2027-06-25', 1);

INSERT OR IGNORE INTO semesters (id, academic_year_id, name, start_date, end_date, is_active) VALUES
('sem-2026-1', 'ay-2026', 'Ganjil', '2026-07-15', '2026-12-20', 1),
('sem-2026-2', 'ay-2026', 'Genap', '2027-01-05', '2027-06-25', 0);

-- 8. Classes (Rombel)
INSERT OR IGNORE INTO classes (id, semester_id, homeroom_teacher_id, grade_level, name) VALUES
('cls-7a', 'sem-2026-1', '20000000-0000-0000-0000-000000000001', 7, '7A'),
('cls-7b', 'sem-2026-1', '20000000-0000-0000-0000-000000000002', 7, '7B'),
('cls-8a', 'sem-2026-1', NULL, 8, '8A'),
('cls-9a', 'sem-2026-1', NULL, 9, '9A');

-- 9. Class Students
INSERT OR IGNORE INTO class_students (id, class_id, student_id, academic_status) VALUES
('cs-001', 'cls-7a', '30000000-0000-0000-0000-000000000001', 'active'),
('cs-002', 'cls-7a', '30000000-0000-0000-0000-000000000002', 'active'),
('cs-003', 'cls-7b', '30000000-0000-0000-0000-000000000003', 'active'),
('cs-004', 'cls-7b', '30000000-0000-0000-0000-000000000004', 'active');

-- 10. Subjects (Mata Pelajaran Jenjang SMP Lengkap Kelas 7, 8, 9)
INSERT OR REPLACE INTO subjects (id, code, name, description) VALUES
-- Kelas 7 (Fase D)
('sub-pai-7', 'PAI-7', 'Pendidikan Agama Islam dan Budi Pekerti Kelas 7', 'Pendidikan Agama Islam dan Budi Pekerti Kelas 7 SMP'),
('sub-ppkn-7', 'PPKN-7', 'Pendidikan Pancasila Kelas 7', 'Pendidikan Pancasila dan Kewarganegaraan Kelas 7 SMP'),
('sub-bind', 'BIND-7', 'Bahasa Indonesia Kelas 7', 'Bahasa Indonesia Kurikulum Merdeka Kelas 7 SMP'),
('sub-mat', 'MAT-7', 'Matematika Kelas 7', 'Matematika Kurikulum Merdeka Kelas 7 SMP'),
('sub-ipa', 'IPA-7', 'Ilmu Pengetahuan Alam Kelas 7', 'Ilmu Pengetahuan Alam (IPA) Terpadu Kelas 7 SMP'),
('sub-ips-7', 'IPS-7', 'Ilmu Pengetahuan Sosial Kelas 7', 'Ilmu Pengetahuan Sosial (IPS) Terpadu Kelas 7 SMP'),
('sub-bing', 'BING-7', 'Bahasa Inggris Kelas 7', 'Bahasa Inggris Kurikulum Merdeka Kelas 7 SMP'),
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

-- 11. Exam Rooms
INSERT OR IGNORE INTO exam_rooms (id, name, room_code, capacity, location, is_active) VALUES
('rm-lab1', 'Laboratorium Komputer 1', 'LAB-01', 36, 'Gedung A Lantai 2', 1),
('rm-lab2', 'Laboratorium Komputer 2', 'LAB-02', 36, 'Gedung A Lantai 2', 1),
('rm-multimedia', 'Laboratorium Multimedia', 'LAB-03', 30, 'Gedung B Lantai 1', 1);

-- 12. Exam Sessions
INSERT OR IGNORE INTO exam_sessions (id, name, session_code, start_time, end_time, description) VALUES
('ses-01', 'Sesi 1 (Pagi)', 'SESI-1', '07:30', '09:30', 'Sesi Utama Pagi Hari'),
('ses-02', 'Sesi 2 (Siang)', 'SESI-2', '10:00', '12:00', 'Sesi Kedua Menjelang Siang');

-- 13. Question Banks
INSERT OR IGNORE INTO question_banks (id, subject_id, class_id, teacher_id, created_by_user_id, title, description, status) VALUES
('qb-mat-01', 'sub-mat', 'cls-7a', '20000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', 'Bank Soal Asesmen Sumatif Matematika Kelas 7', 'Bank soal resmi PTS Matematika Kurikulum Merdeka', 'rilis'),
('qb-bind-01', 'sub-bind', 'cls-7a', '20000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000003', 'Bank Soal PTS Bahasa Indonesia Kelas 7', 'Bank soal asesmen sumatif Bahasa Indonesia', 'rilis');

-- 14. Questions
INSERT OR IGNORE INTO questions (id, bank_id, type, prompt, options, explanation) VALUES
('q-mat-01', 'qb-mat-01', 'multiple_choice', 'Hasil dari $2^3 + 3^2$ adalah ...', '[{"key":"A","text":"17","is_correct":true},{"key":"B","text":"15","is_correct":false},{"key":"C","text":"12","is_correct":false},{"key":"D","text":"18","is_correct":false}]', '2^3 = 8 dan 3^2 = 9. 8 + 9 = 17.'),
('q-mat-02', 'qb-mat-01', 'multiple_choice', 'Nilai dari $x$ pada persamaan $2x + 6 = 14$ adalah ...', '[{"key":"A","text":"4","is_correct":true},{"key":"B","text":"3","is_correct":false},{"key":"C","text":"5","is_correct":false},{"key":"D","text":"6","is_correct":false}]', '2x = 8 => x = 4.'),
('q-mat-03', 'qb-mat-01', 'multiple_choice', 'Bentuk paling sederhana dari pecahan $\frac{12}{18}$ adalah ...', '[{"key":"A","text":"\\frac{2}{3}","is_correct":true},{"key":"B","text":"\\frac{3}{4}","is_correct":false},{"key":"C","text":"\\frac{1}{2}","is_correct":false},{"key":"D","text":"\\frac{4}{6}","is_correct":false}]', 'Bagi pembilang dan penyebut dengan FPB(12, 18) = 6.'),
('q-bind-01', 'qb-bind-01', 'multiple_choice', 'Ide pokok paragraf pertama teks observasi di atas adalah ...', '[{"key":"A","text":"Pentingnya menjaga kebersihan lingkungan","is_correct":true},{"key":"B","text":"Jadwal piket mingguan","is_correct":false}]', 'Ide pokok terletak di awal kalimat utama paragraf.'),
('q-bind-02', 'qb-bind-01', 'essay', 'Jelaskan tiga struktur utama dalam teks laporan hasil observasi!', '[]', 'Struktur: Pernyataan umum, Deskripsi bagian, Deskripsi manfaat.');

-- 15. Exam Events
INSERT OR IGNORE INTO exam_events (id, academic_year_id, semester_id, title, exam_type, start_date, end_date, status, description) VALUES
('ev-pts-2026', 'ay-2026', 'sem-2026-1', 'Penilaian Tengah Semester (PTS) Ganjil 2026/2027', 'pts', '2026-09-15', '2026-09-22', 'active', 'Ujian Tengah Semester Terstandar CBT Sekolah');

-- 16. Exam Event Classes
INSERT OR IGNORE INTO exam_event_classes (event_id, class_id) VALUES
('ev-pts-2026', 'cls-7a'),
('ev-pts-2026', 'cls-7b');

-- 17. Exam Event Allocations (Plotting Meja Siswa)
INSERT OR IGNORE INTO exam_event_allocations (id, event_id, student_id, room_id, session_id, seat_number) VALUES
('alloc-s1', 'ev-pts-2026', '30000000-0000-0000-0000-000000000001', 'rm-lab1', 'ses-01', 1),
('alloc-s2', 'ev-pts-2026', '30000000-0000-0000-0000-000000000002', 'rm-lab1', 'ses-01', 2);

-- 18. Exam Schedules
INSERT OR IGNORE INTO exam_schedules (id, event_id, subject_id, bank_soal_id, exam_date, start_time, end_time, duration_minutes, min_duration_minutes, passing_grade, mc_weight, essay_weight, randomize_questions, randomize_options, status, instructions) VALUES
('sch-mat-01', 'ev-pts-2026', 'sub-mat', 'qb-mat-01', date('now'), '07:30', '09:30', 90, 30, 75.0, 100.0, 0.0, 1, 1, 'ready', 'Bacalah basmalah sebelum memulai ujian. Kerjakan secara tertib dan mandiri.'),
('sch-bind-01', 'ev-pts-2026', 'sub-bind', 'qb-bind-01', date('now'), '10:00', '11:30', 90, 30, 75.0, 70.0, 30.0, 1, 1, 'completed', 'Kerjakan soal esai dengan bahasa Indonesia baku dan terstruktur.');

-- 19. Exam Schedule Classes
INSERT OR IGNORE INTO exam_schedule_classes (schedule_id, class_id) VALUES
('sch-mat-01', 'cls-7a'),
('sch-bind-01', 'cls-7a');

-- 20. Exam Schedule Rooms (Kontrol Token & Pengawas Ruang)
INSERT OR IGNORE INTO exam_schedule_rooms (id, schedule_id, room_id, session_id, proctor_teacher_id, room_token, is_token_released, room_status) VALUES
('esr-01', 'sch-mat-01', 'rm-lab1', 'ses-01', '20000000-0000-0000-0000-000000000001', 'MAT7A', 1, 'in_progress'),
('esr-02', 'sch-bind-01', 'rm-lab2', 'ses-02', '20000000-0000-0000-0000-000000000002', 'BIN7A', 1, 'completed');
