# Roadmap Pengembangan Learning Management System (LMS)

Dokumen ini memetakan tahapan implementasi teknis LMS secara terstruktur, terukur, dan bertahap dari fondasi data hingga sistem siap produksi.

---

## 1. Ikhtisar & Prinsip Pengembangan

Pengembangan LMS menganut prinsip bertahap (incremental delivery). Setiap fase menghasilkan modul yang dapat diuji dan berfungsi secara mandiri (runnable software) sebelum melangkah ke modul berikutnya.

### Matriks Fase Pengembangan

| Fase | Fokus Modul | Status | Ketergantungan |
|---|---|---|---|
| Fase 0 | Fondasi, Desain DB, & Dokumentasi Teknis | Selesai (100%) | Dokumen PRD |
| Fase 1 | Skema Database & Migrasi (PostgreSQL 18) | Selesai (100%) | Fase 0 |
| Fase 2 | Backend Core, Autentikasi & Otorisasi RBAC (Go Chi) | Selesai (100%) | Fase 1 |
| Setup FE | Frontend Foundation (Vue 3 + Vite + Tailwind + Pinia) | Selesai (100%) | Fase 2 |
| Fase 3A | Manajemen Pengguna & Kredensial SMP | Selesai (100%) | Setup FE |
| Fase 3B | Struktur Akademik & Mesin Kenaikan Kelas | Selesai (100%) | Fase 3A |
| Fase 4 | Manajemen Kursus, Silabus & Materi Pembelajaran | Selesai (100%) | Fase 3B |
| Standardisasi Clean-UI | Komponen Terpusat (BaseModal, ConfirmModal) & Layout Statis | Selesai (100%) | Fase 4 |
| Fase 5 | Asesmen Terpadu & School Exam Center (Tugas, Bank Soal, CBT Workspace, Logistik Ujian, Protokol Integritas, Gradebook) | Sedang Berjalan (Sub 5A-5D & 5C-2 Selesai 100%, Menunggu 5E Gradebook) | Standardisasi Clean-UI |
| Fase 6 | Presensi, Notifikasi, Audit Log & Dashboard Metrik | Menunggu Fase 5 | Fase 5 |
| Fase 7 | Pengujian Menyeluruh (E2E), Optimasi & Rilis MVP | Menunggu Fase 6 | Fase 6 |

---

## 2. Rincian dan Status Tiap Fase

### Fase 0: Fondasi Proyek, Desain Sistem & UI
- **Status:** Selesai
- **Deliverables:**
  - Antarmuka pengguna lengkap di `templates/`: Dashboard, Pengguna, Akademik, Kursus, Login, dan Modal Form/Konfirmasi.
  - Global CSS dan JS modular (`assets/css/app.css` dan `assets/js/app.js`).
  - Standar visual: Palet institusi (Forest Green & Sand Gold), tipografi Lexend & Plus Jakarta Sans.
  - Dokumen teknis: `docs/ROADMAP.md`, `docs/DATABASE.md`, dan `docs/SYSTEM_FLOW.md`.

---

### Fase 1: Skema Database & Sistem Migrasi (PostgreSQL 18)
- **Status:** Selesai
- **Pencapaian:**
  - Database `lms_db` terpasang di PostgreSQL 18.6 (port 5432).
  - Skrip migrasi terbagi modular (`001_create_core_identity_and_rbac.sql` s/d `007_create_indexes_and_triggers.sql`) serta dikompilasi ke master `database/schema.sql`.
  - Terdiri dari 25 tabel relasional, 20 trigger otomatis `update_updated_at_column`, 4 role dasar, dan 14 permission granular.
  - Seeder institusi SMP terpasang: 3 program (Reguler, Billingual, Tahfidz), 10 mata pelajaran, 4 rombel kelas (VII-A, VII-B, VIII-A, IX-A), serta akun awal (Super Admin, 2 Guru SMP, 3 Siswa SMP).

---

### Fase 2: Backend Core, Autentikasi & RBAC Middleware (Golang)
- **Status:** Selesai
- **Pencapaian:**
  - Server REST API Go 1.27 modular di `backend/` menggunakan router Chi v5 dan connection pool `pgxpool/v5`.
  - Endpoint Autentikasi:
    - `POST /api/v1/auth/login`: Mendukung multi-identifier (Email, Username, NIP Guru, NISN Siswa) dengan verifikasi password hash bcrypt cost 12 dan penerbitan JWT token 24 jam.
    - `GET /api/v1/auth/me`: Mengambil profil pengguna yang terotentikasi.
    - `POST /api/v1/auth/logout`: Menghapus sesi akun.
    - `PUT /api/v1/auth/password`: Mengubah kata sandi pengguna.
  - Middleware Keamanan:
    - `AuthMiddleware`: Validasi header `Authorization: Bearer <token>`.
    - `RequireRole` & `RequirePermission`: Pengecekan otorisasi granular dengan bypass Super Admin.
  - CORS terkonfigurasi untuk integrasi client browser.

---

### Setup Frontend: Vue 3 Single Page Application (SPA)
- **Status:** Selesai
- **Pencapaian:**
  - Proyek di `frontend/` menggunakan Vite 8, Vue 3 (Composition API dengan `<script setup>`, JavaScript murni).
  - Tailwind CSS 3.4 terkonfigurasi dengan palet brand institusi (`brand-dark`, `brand-primary`, `brand-gold`, `brand-sand`, `brand-cream`) dan tipografi edukasi (`Lexend`, `Plus Jakarta Sans`).
  - Animasi loader institusi (`.loader`, `.loader-md`, `.loader-pine`).
  - Pinia state management (`useAuthStore` dan `useToastStore`).
  - Sistem toast notifikasi terpusat di pojok kanan atas dengan animasi slide-in.
  - Vue Router 4 dengan navigation guard berbasis RBAC.
  - Layanan API Axios dengan proxy otomatis ke backend port 8080.
  - Halaman terintegrasi: `LoginView.vue`, `DashboardView.vue` (dispatcher peran), `AdminLayout.vue`, `AdminDashboardView.vue`, `TeacherDashboardView.vue`, `StudentDashboardView.vue`.

---

### Fase 3A: Modul Manajemen Pengguna & Kredensial SMP
- **Status:** Selesai
- **Pencapaian:**
  - **Backend API (`/api/v1/users`):**
    - `GET /api/v1/users`: List pengguna dinamis dengan pagination, filter peran (Admin/Guru/Siswa), dan pencarian realtime.
    - `POST /api/v1/users`: Pendaftaran akun dengan transaksi multi-tabel (`users`, `user_roles`, `teacher_profiles`, `student_profiles`). Email kini berstatus opsional (siswa dapat login via NISN).
    - `GET /api/v1/users/{id}`: Detail profil lengkap beserta nomor induk dan spesialisasi.
    - `PUT /api/v1/users/{id}`: Pembaruan data diri, status akun (Aktif/Nonaktif/Ditangguhkan), profil akademik, dan reset kata sandi.
    - `DELETE /api/v1/users/{id}`: Soft delete operasional akun.
    - `POST /api/v1/users/batch-delete`: Penghapusan massal akun terpilih dengan proteksi sesi akun sendiri.
    - `POST /api/v1/users/batch-status`: Pembaruan status massal (Aktif/Nonaktif/Ditangguhkan).
    - `POST /api/v1/users/import/validate`: Validasi *dry-run* berkas CSV dengan pengecekan format dan keunikan identitas di database.
    - `POST /api/v1/users/import/execute`: Eksekusi pendaftaran massal akun Siswa dan Guru dengan toleransi baris galat.
    - `GET /api/v1/users/import/template`: Pengunduhan template resmi CSV Siswa dan Guru dengan encoding UTF-8 BOM.
    - Proteksi Keamanan: Pencegahan penghapusan atau penonaktifan akun diri sendiri yang sedang aktif (self-deletion guard tunggal maupun massal).
  - **Frontend UI (`UsersView.vue`):**
    - Tabel dinamis dengan filter peran, pencarian, dan pagination.
    - Kotak centang seleksi baris (*selectbox*) & *select-all* dengan status *indeterminate*.
    - Bilah aksi massal interaktif (*Batch Selection Action Bar*): Hapus Terpilih, Ubah Status Terpilih, Ekspor Terpilih, dan Batalkan Pilihan.
    - Ekspor data pengguna ke CSV (seluruh data terfilter atau akun terpilih) dengan dukungan UTF-8 BOM untuk Microsoft Excel.
    - Modal Wizard Impor Massal CSV 3 Tahap: Unggah Berkas & Kategori, Pratinjau & Validasi Otomatis Baris per Baris, serta Rekapitulasi Hasil Impor.
    - Penanda khusus "(Akun Anda)" dan proteksi tombol hapus.
    - Modal Pendaftaran Pengguna Baru (input dinamis Guru/Siswa).
    - Modal Edit Data & Status Pengguna (ubah status Aktif/Nonaktif).
    - Modal Konfirmasi Penghapusan data tunggal maupun massal.
    - Modal Ubah Status Massal dan Modal Rincian Pengguna.
    - Seluruh modal terintegrasi `<Teleport to="body">` untuk cakupan penuh *overlay backdrop*.

---

### Fase 3B: Struktur Akademik & Mesin Kenaikan Kelas (SMP Promotion Engine)
- **Status:** Selesai
- **Pencapaian:**
  - **Backend REST API (`/api/v1/academic`):**
    - `GET /api/v1/academic/years`: Daftar tahun ajaran beserta semester aktif dan arsip periode.
    - `POST /api/v1/academic/years`: Pembuatan tahun ajaran baru dengan otomatisasi inisialisasi 2 semester (Ganjil & Genap).
    - `PUT /api/v1/academic/years/{id}/activate`: Pengaktifan tahun ajaran aktif secara atomik.
    - `PUT /api/v1/academic/semesters/{id}/activate`: Pengaktifan semester aktif dengan sinkronisasi tahun ajaran.
    - `GET /api/v1/academic/departments` & `/programs`: Daftar program sekolah SMP (Reguler, Bilingual, Tahfidz) beserta rekapitulasi rombel dan total siswa.
    - `GET /api/v1/academic/classes`: Daftar rombel kelas SMP (VII, VIII, IX) terfilter tingkat dan program, lengkap dengan nama wali kelas, NIP, semester, dan jumlah siswa.
    - `POST /api/v1/academic/classes`: Pendaftaran rombel kelas baru dengan validasi jenjang SMP (7-9).
    - `PUT /api/v1/academic/classes/{id}`: Pembaruan data nama rombel dan penugasan wali kelas.
    - `DELETE /api/v1/academic/classes/{id}`: Soft delete rombel kelas.
    - `GET /api/v1/academic/classes/{id}/students`: Daftar seluruh siswa dalam rombel bersangkutan.
    - `DELETE /api/v1/academic/classes/{id}/students/{student_id}`: Pengeluaran siswa dari rombel.
    - `GET /api/v1/academic/subjects`: Daftar 10 mata pelajaran kurikulum nasional SMP Fase D.
    - `GET /api/v1/academic/promotions/candidates`: Mengambil siswa dari rombel asal yang siap dievaluasi kenaikan kelasnya.
    - `POST /api/v1/academic/promotions/execute`: Mesin kenaikan kelas & kelulusan SMP berbasis transaksi PostgreSQL:
      - Multi-action: Naik Kelas (`promote`), Tinggal Kelas (`retain`), Kelulusan SMP (`graduate`).
      - Pembaruan tingkat kelas siswa (`student_profiles.current_grade_level` dan status kelulusan).
      - Pendaftaran otomatis ke rombel tujuan di tahun ajaran baru.
      - Pencatatan permanen jejak audit di tabel `student_promotions`.
    - `GET /api/v1/academic/promotions/history`: Riwayat jejak audit promosi siswa lintas tahun ajaran (limit hingga 1000 catatan).
    - Validasi Dependensi Penghapusan Rombel: Pengecekan pra-eksekusi (*pre-flight check*) yang ramah manusia untuk mencegah error mentah saat kelas masih memiliki siswa aktif, kursus, atau rekam jejak kelulusan resmi.
  - **Frontend UI (`AcademicView.vue`):**
    - Terintegrasi penuh dengan `AdminLayout.vue` dan router `/admin/academic`.
    - 5 Tab Navigasi Interaktif:
      1. Rombongan Belajar (Rombel): Kartu rombel visual, filter tingkat (Semua/7/8/9), filter program, modal tambah/edit rombel, dan modal daftar siswa rombel dengan tab pemisah **Siswa Aktif** dan **Riwayat / Alumni** (mencegah penumpukan data pasca kelulusan).
      2. Tahun Ajaran & Semester: Showcase kartu periode aktif, pengaktifan semester instan, arsip periode, dan modal periode baru.
      3. Program Sekolah SMP: Informasi program Reguler, Bilingual, dan Tahfidz beserta statistik siswa dan penugasan kepala program.
      4. Mata Pelajaran SMP: DataTable 10 mapel SMP Fase D dengan pencarian dan pengurutan kode/nama.
      5. Riwayat Kenaikan & Kelulusan: **DataTable Interaktif Penuh** dengan kartu ringkasan metrik (Total, Naik Kelas, Lulus, Tinggal Kelas), pencarian multikolom, filter tipe keputusan, filter tahun ajaran, filter rombel asal, paginasi dinamis, dan pengurutan kolom.
    - Modal Wizard Mesin Kenaikan Kelas (SMP Promotion Wizard) 4 langkah dengan seleksi massal checkbox dan eksekusi transaksi instan.

---

### Fase 4: Modul Manajemen Kursus, Silabus & Materi Pembelajaran
- **Status:** Selesai (100%)
- **Tujuan:** Menyediakan wadah belajar utama yang kaya konten bagi guru dan siswa SMP.
- **Pencapaian Deliverables:**
  - **Backend REST API (`/api/v1/courses`):**
    - `GET /api/v1/courses`: Katalog kursus dengan filter mata pelajaran, kelas rombel, dan status (Draft, Published, Archived).
    - `POST /api/v1/courses`: Pembuatan kursus baru yang langsung melakukan pendaftaran otomatis (*auto-enroll*) seluruh siswa aktif di rombel sasaran.
    - `GET /api/v1/courses/{id}`: Detail kursus lengkap dengan pohon silabus bab (`sections`), materi (`lessons`), dan statistik peserta.
    - `PUT /api/v1/courses/{id}`: Pembaruan metadata kursus, guru pengampu, dan status publikasi.
    - `DELETE /api/v1/courses/{id}`: Hard delete permanen kursus beserta seluruh bab dan materinya secara *cascade*.
    - `POST /api/v1/courses/{id}/sections`: Penambahan bab silabus baru.
    - `PUT & DELETE /api/v1/courses/sections/{section_id}`: Pengubahan judul urutan bab dan hard delete bab.
    - `POST /api/v1/courses/lessons`: Pembuatan materi pembelajaran baru.
    - `GET, PUT & DELETE /api/v1/courses/lessons/{lesson_id}`: Pengambilan, pembaruan, dan penghapusan materi.
    - `POST /api/v1/courses/{id}/sync-enrollments`: Sinkronisasi instan roster siswa rombel ke tabel keikutsertaan kursus (`enrollments`).
  - **Frontend UI (`CoursesView.vue`, `CourseDetailView.vue`, `LessonEditorView.vue`):**
    - **Manajemen Kursus (`CoursesView.vue`):** Tampilan tabel dan kartu grid, filter komprehensif, pencarian judul/guru, tombol sinkronisasi peserta, dan modal CRUD kursus dengan *teleport backdrop* penuh.
    - **Kelola Silabus (`CourseDetailView.vue`):** Tampilan halaman lebar penuh (*full-width layout*), kartu ringkasan mata pelajaran & guru pengampu, capaian progres silabus bar, daftar bab terstruktur, dan aksi materi.
    - **Studio Pembuatan & Edit Materi Halaman Penuh (`LessonEditorView.vue`):**
      - Dibangun pada halaman mandiri `/admin/courses/:id/lessons/create` dan `/admin/courses/:id/lessons/:lessonId/edit` agar penulisan materi leluasa tanpa batasan modal dialog.
      - Mendukung 4 format materi: Teks/Artikel Interaktif, Video Pembelajaran (YouTube/Vimeo/Direct), Dokumen Pembelajaran (PDF/DOCX), dan Embed Aplikasi Edukasi.
      - Editor teks format kaya (*Markdown Preview*) dengan tab Editor dan Pratinjau Siswa real-time.
      - **Dukungan Penuh Rumus Matematika & Fisika (KaTeX / LaTeX):** Rendering persamaan inline (`$...$`) dan display block (`$$...$$`), dilengkapi modal panduan sintaks LaTeX serta bilah tombol pintasan simbol cepat (Pecahan, Akar Kuadrat, Pangkat/Subskrip, Simbol Yunani, Matriks, Hukum Gravitasi & Gerak).
      - **Manajemen Gambar Materi Cerdas (Client-Side Staging & Deferred Upload):**
        - **Staging di Memori Browser:** Gambar yang ditempel (*Ctrl + V*), diseret (*Drag-and-Drop*), atau dipilih via modal ditampung terlebih dahulu di memori browser lokal via Blob Object URL. Pratinjau visual muncul instan (0 ms) tanpa membebani lalu lintas jaringan.
        - **Pengunggahan Tertunda (*Deferred Upload*):** Gambar baru benar-benar dikirim ke backend server saat guru menekan tombol **"Simpan Perubahan"** atau **"Publikasikan Materi"**. Jika guru membatalkan draf atau menutup tab, **nol byte** terkirim ke server, menjamin tidak ada berkas sampah yatim (*uncommitted orphan files*).
        - **Penggantian URL Otomatis:** Saat materi disimpan, sistem otomatis mengunggah berkas yang ada di draf, memetakan tautan `blob:` ke URL server permanen (`/uploads/lessons/img-xxx.png`), dan membersihkan memori browser.
        - Dukungan penyematan tautan URL gambar web eksternal secara langsung.
        - Penyisipan tag Markdown dan rumus KaTeX berbasis titik kursor aktif penulisan guru.
      - **Pembersihan Berkas Fisik Otomatis (Hook Cleanup on Delete/Update):**
        - Saat materi, bab silabus, atau kursus dihapus permanen, sistem secara cerdas mendeteksi seluruh rujukan gambar di dalamnya dan menghapus berkas fisik terkait dari disk server (`uploads/lessons/`) jika sudah tidak digunakan oleh materi lain.
        - Mencegah penumpukan berkas yatim (*orphan files*) saat teks materi diperbarui dan gambar dihapus dari draf.
      - Lebar kontainer penuh (*full-width*) yang serasi dengan layout dasbor.

---

### Standardisasi Arsitektur Clean-UI, Komponen Terpusat & Tata Letak
- **Status:** Selesai
- **Pencapaian Deliverables:**
  - **Tata Letak Admin Statis:**
    - Sidebar dan Navbar atas terkunci statis (*fixed layout*), hanya area konten utama (`main`) yang memiliki scroll mandiri (*independent scroll container*).
  - **Harmonisasi Desain Antarmuka:**
    - Penyeragaman gaya DataTable Pengguna dengan tabel Kursus dan Akademik (header bernuansa lembut, badge peran rapi, aksi terstruktur).
  - **Komponen Universal BaseModal (`BaseModal.vue`):**
    - Memusatkan transisi animasi fade/scale, tombol penutup keyboard (ESC), deteksi klik di luar dialog (*backdrop click*), penguncian scroll body, dan ukuran modal (sm, md, lg, xl, 2xl, full).
  - **Komponen ConfirmModal & Pinia Store (`ConfirmModal.vue`, `useConfirmStore`):**
    - Dialog konfirmasi asinkron berbasis Promise (`const ok = await confirm({ ... })`) yang seragam di seluruh aplikasi, menggantikan `window.confirm` maupun dialog buatan tangan berulang.
  - **Migrasi 100% Seluruh Modal Aplikasi:**
    - Refaktorisasi tuntas pada [`UsersView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/admin/UsersView.vue), [`AcademicView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/admin/AcademicView.vue), [`CoursesView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/admin/CoursesView.vue), [`CourseDetailView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/admin/CourseDetailView.vue), [`LessonEditorView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/admin/LessonEditorView.vue), dan [`AdminLayout.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/layouts/AdminLayout.vue).
    - Mengeliminasi tag `<Teleport>` manual yang tercecer, menyelesaikan inkonsistensi ukuran tipografi tombol footer dan judul header.
  - **Arsitektur Layout Guru Mandiri (`TeacherLayout.vue`) & Standarisasi Dasbor Pendidik:**
    - Pembuatan layout khusus guru [`TeacherLayout.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/layouts/TeacherLayout.vue) identik dengan `AdminLayout`: Sidebar modul pengajaran (Dasbor, Kursus, Bank Soal, Panduan), Topbar tahun ajaran aktif, menu dropdown akun guru, modal konfirmasi logout via `useConfirmStore`, serta drawer responsif mobile.
    - Menghilangkan ratusan baris duplikasi navbar/drawer inline pada [`TeacherDashboardView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/teacher/TeacherDashboardView.vue) (mematuhi prinsip DRY).
    - **Pembersihan Elemen UI Redundan (Anti-Slop):**
      - Menghapus tombol *Segarkan Data* pada Dasbor Admin ([`AdminDashboardView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/admin/AdminDashboardView.vue)).
      - Menghapus tombol *Panduan Sistem* di header Dasbor Guru (karena sudah tersedia di sidebar navigasi).
      - Menyederhanakan toolbar rombel guru dengan menghapus pil filter kelas (*Semua, Kelas 7, Kelas 8, Kelas 9*) dan memusatkan filter pada *instant search*.
    - **Integritas Bisnis Rombel Binaan (Homeroom Class Integrity):**
      - Mengunci logika kueri backend di [`dashboard_repository.go`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/backend/internal/repository/dashboard_repository.go) agar rombel binaan murni hanya menarik kelas di mana guru secara sah menjadi wali kelas (`c.homeroom_teacher_id = tp.id`), mencegah kebocoran rombel kursus mapel (`courses`) ke dasbor wali kelas.
      - Menghilangkan *fallback* liar ke seluruh rombel sekolah pada akun guru jika guru tidak ditugaskan sebagai wali kelas.
      - Menampilkan *empty state* yang ramah dan presisi saat guru belum ditugaskan sebagai wali kelas.

---

### Kebijakan Arsitektur: Standarisasi Hard Delete Permanen di Seluruh Sistem
- **Status Ketetapan:** Dipatenkan untuk Seluruh Sistem (Database & Aplikasi).
- **Ketentuan:**
  1. Meniadakan mekanisme soft-delete operasional untuk menjamin efisiensi ruang simpan dan kepastian data.
  2. Relasi anak (seperti `class_students`, `courses`, `course_sections`, `lessons`, `attachments`, `enrollments`) dikonfigurasi dengan `ON DELETE CASCADE`.
  3. Relasi referensial opsional (seperti `teacher_id` pada kursus atau wali kelas pada rombel) menggunakan `ON DELETE SET NULL`.
  4. Rombel yang memiliki jejak audit resmi dilindungi dengan validasi dependensi human-friendly untuk menjaga integritas rapor.
  5. Seluruh aktivitas penghapusan penting dicatat jejaknya pada tabel `audit_logs`.

---

### Fase 5: Modul Asesmen Terpadu, School Exam Center & Buku Nilai (Gradebook)
- **Status:** Sedang Berjalan (Sub-Modul 5A, 5B, 5C Sisi Admin Selesai 100%)
- **Konsep & Arsitektur Penilaian:**
  Sistem membagi ranah evaluasi ke dalam dua domain yang terintegrasi:
  1. **Asesmen Formatif Harian:** Dikelola langsung oleh guru mata pelajaran di ruang kursus masing-masing (fleksibel waktu, penugasan per bab materi, kuis mandiri kelas).
  2. **Asesmen Sumatif Bersama (School Exam Center):** Penyelenggaraan ujian terpusat skala sekolah (PTS, PAS, PAT, Ujian Sekolah) yang terikat langsung dengan Tahun Ajaran dan Semester aktif, melibatkan banyak rombel paralel, penjadwalan sesi dan ruang laboratorium komputer, serta kelengkapan administrasi fisik resmi.
- **Rincian Sub-Modul & Pencapaian:**
  - **Sub-Modul 5A: Tugas Pembelajaran Harian (Assignments & Submissions) - Sisi Admin Selesai (100%):**
    - Penugasan di bab kursus dengan judul, instruksi teks kaya, batas waktu pengumpulan (*due date*), dan nilai maksimal (skala 100).
    - Terintegrasi langsung pada pohon silabus [`CourseDetailView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/admin/CourseDetailView.vue) via modal `BaseModal.vue`.
    - Modal rekapitulasi roster pengumpulan siswa rombel dan antarmuka penilaian nilai (skor 0-100 dan catatan feedback guru).
  - **Sub-Modul 5B: Bank Soal Terpusat (Question Banks & Questions) - Sisi Admin Selesai (100%):**
    - Menu navigasi & katalog bank soal [`QuestionBanksView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/admin/QuestionBanksView.vue) dengan dropdown filter per rombel kelas target (`class_id`) dan pencarian multikolom.
    - Studio butir soal [`QuestionBankDetailView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/admin/QuestionBankDetailView.vue) mendukung format Pilihan Ganda (opsi dinamis A s/d E dengan upload gambar per opsi dan penanda kunci jawaban benar), Esai, serta duplikasi butir soal instan.
    - Dukungan rendering rumus matematika/fisika LaTeX KaTeX interaktif (`$...$` dan `$$...$$`) dengan bilah pintasan simbol cepat.
    - Dukungan stimulus multimedia: Unggah gambar stimulus (diagram/peta) dan audio listening bahasa dengan pemutar audio HTML5.
    - **Pembersihan Media Otomatis (*Automatic Media Cleanup*):** Penghapusan bank soal maupun butir soal secara otomatis mendeteksi dan menghapus berkas fisik gambar/audio dari hard drive server (`uploads/questions/` dan `uploads/audio/`) jika sudah tidak memiliki rujukan aktif.
    - **Seeder Awal Terintegrasi:** Seeder data master bank soal dan butir instrumen evaluasi matematika, IPA, dan bahasa Inggris pada `001_seed_initial_data.sql`.
    - **Modul Impor & Ekspor Butir Soal Massal (Selesai 100%):**
      - *Unduh Paket Template Resmi (.zip):* Mengunduh berkas ZIP resmi berisi `template_impor_soal.xlsx` (kolom A s/d P dengan styling dan contoh PG & Esai), panduan teks `PETUNJUK.txt`, dan folder `gambar/` untuk kemudahan stimulus visual. Tombol unduh dipusatkan di dalam modal impor butir soal.
      - *Validasi Dry-Run 3 Langkah:* Menganalisis berkas spreadsheet `.xlsx` murni (teks & formula KaTeX LaTeX `$x^2$`) atau paket `.zip` (dengan gambar stimulus), mendeteksi kelengkapan baris, format opsi, kunci jawaban, dan keberadaan berkas gambar di folder staging, serta menampilkan pratinjau tabel interaktif dengan badge status valid/galat dan opsi "Lewati baris galat".
      - *Pilihan Mode Impor (Append vs Replace/Overwrite):* Dilengkapi sakelar pilihan mode pada modal impor:
        1. **Mode Tambah (Append) [Bawaan]:** Menambahkan butir soal baru tanpa menghapus soal lama (cocok untuk pengisian bertahap / mencicil soal).
        2. **Mode Timpa (Replace / Overwrite):** Mengosongkan butir soal lama di bank soal bersangkutan dan menggantinya secara bersih dengan naskah baru (mencegah duplikasi). Dilengkapi kotak peringatan risiko serta pembersihan otomatis (*media cleanup*) berkas stimulus gambar/audio lama yang tidak lagi dirujuk.
      - *Eksekusi Simpan Atomik:* Mengimpor butir soal valid secara massal ke database PostgreSQL menggunakan transaksi batch atomik (`replaceExisting`), memindahkan gambar ke penyimpanan permanen (`uploads/questions/`), dan membersihkan direktori sementara server secara otomatis.
      - *Ekspor Butir Soal ke Excel (.xlsx):* Pengunduhan instan seluruh butir soal bank soal aktif ke berkas spreadsheet Excel berformat rapi langsung dari kolom aksi tabel maupun kartu katalog bank soal di [`QuestionBanksView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/admin/QuestionBanksView.vue).
    - **Toggle Tampilan Daftar Butir Soal (Table vs Cards View Mode - Selesai 100%):**
      - Tombol sakelar view mode pada toolbar daftar soal [`QuestionBankDetailView.vue`](file:///D:/6.%20PORTOFOLIO%20CODING/1.%20On%20Progress/6.%20Lms/frontend/src/views/admin/QuestionBankDetailView.vue) yang konsisten dengan desain DataTable Kursus.
      - *Mode Tabel (Ringkas):* Menampilkan nomor urut, badge tipe soal, cuplikan pertanyaan & formula KaTeX inline, badge stimulus media, badge kunci jawaban benar (beserta cuplikan teks opsi), serta tombol aksi cepat (Duplikasi, Edit, Hapus).
      - *Mode Kartu (Detail):* Menampilkan kartu soal mendalam lengkap dengan visualisasi seluruh opsi jawaban A s/d E, pemutar audio listening, gambar stimulus, dan kotak pembahasan guru.
  - **Sub-Modul 5C: Kuis Mandiri Kelas & Mesin CBT (Quiz & CBT Engine) - Sisi Admin Selesai (100%):**
    - Pembuatan kuis di bab silabus kursus: durasi pengerjaan (menit), waktu buka/tutup, toggle acak soal, dan deskripsi tata tertib.
    - Antarmuka penautan butir soal kuis dari Bank Soal mata pelajaran terkait dengan pengaturan bobot poin per nomor soal.
  - **Sub-Modul 5D: School Exam Center (Manajemen Logistik & Administrasi Ujian Sekolah) - Selesai (100%):**
    - **Keterikatan Periode Akademik:** Ujian bersama terikat langsung ke Tahun Ajaran dan Semester aktif (`academic_years` & `semesters`) untuk seluruh rombel paralel (Tingkat VII, VIII, IX).
    - **Master Ruang & Sesi Ujian (`exam_rooms` & `exam_sessions`):** Pendataan kapasitas laboratorium komputer (`exam_rooms`) dan pembagian gelombang sesi waktu (`exam_sessions`) dengan validasi durasi otomatis.
    - **Mesin Plotting Siswa & Silang Rombel (`exam_event_allocations`):**
      - *Algoritma Interleaved:* Pembagian meja secara bergantian antarkelas (1 siswa dari Rombel A, 1 dari B, 1 dari C, dst.) sehingga siswa satu kelas tidak duduk bersebelahan di laboratorium komputer.
      - *Plotting Manual & Modifikasi Meja:* Dukungan penempatan manual untuk siswa yang belum terplot, perpindahan nomor meja, serta pelepasan meja satuan.
      - *Reset Meja Aman:* Fitur "Reset Semua Meja" mengosongkan alokasi nomor meja siswa tanpa menghapus data jadwal mata pelajaran maupun data guru pengawas.
    - **Jadwal Mata Pelajaran & Durasi Minimal (`exam_schedules`):**
      - Penjadwalan naskah per tanggal pelaksanaan ujian yang ditautkan ke master Bank Soal sekolah.
      - *Durasi Minimal Pengerjaan (Default 35 Menit):* Penambahan kolom `min_duration_minutes` untuk mengunci tombol "Selesai Ujian" pada antarmuka CBT siswa agar siswa tidak terburu-buru mengumpulkan jawaban.
      - *Penyaringan & Pengurutan Jadwal:* Toolbar filter spesifik (Mata Pelajaran, Tanggal Pelaksanaan, Rombel Sasaran) dengan pengurutan data murni berdasarkan tanggal pelaksanaan ujian (`exam_date` ASC).
    - **Plotting Guru Pengawas Ruangan (`exam_schedule_rooms`):**
      - Sistem otomatis membentuk slot pengawas untuk setiap kombinasi: Tanggal Jadwal + Mata Pelajaran + Ruang Lab + Sesi Waktu.
      - *Penyaringan Fleksibel:* Filter berdasarkan Ruang Lab, Sesi Waktu, dan Rombel Kelas, serta diurutkan berdasarkan tanggal pelaksanaan.
      - *Penugasan Cepat & Massal:* Penugasan perorangan atau seleksi massal (*checkbox batch assign*) untuk menugaskan satu guru ke beberapa sesi laboratorium sekaligus.
      - *Independensi Data:* Penugasan pengawas tetap utuh dan tersimpan aman meskipun alokasi meja siswa direset.
    - **Print Studio Terpusat & Cetak Dokumen Fisik Resmi (Print-Ready A4) - Selesai (100%):**
      - *Penyaringan Reaktif:* Filter Kelas Rombel dan Ruang Lab pada header Print Studio dan bilah modal yang secara langsung menyaring konten keempat dokumen fisik.
      - *Komponen Kop Surat Standar DRY (`OfficialKopSurat.vue`):* Format kop surat kedinasan/sekolah terstandar menampilkan instansi pembina, nama satuan pendidikan, NPSN, akreditasi, alamat kontak, dan garis ganda resmi.
      - *Kartu Peserta Ujian Sepekan:* Dilengkapi logo sekolah, jadwal ujian sepekan, nomor meja, ruang, sesi, serta titimangsa pengesahan Kepala Sekolah.
      - *Label Meja Komputer:* Identitas sekolah, nomor meja peserta, nama siswa, NISN, kelas, dan ruang sesi.
      - *Daftar Hadir Fisik:* Lembar presensi tanda tangan basah siswa per ruang dan sesi, dilengkapi kotak catatan dan tanda tangan Pengawas Ruang.
      - *Berita Acara Pelaksanaan Ujian (BAP):* Dokumen rekapitulasi kehadiran resmi, catatan kejadian, serta pengesahan ganda (Ketua Panitia Ujian dan Pengawas Ruang).
      - *Isolasi Cetak Kertas A4:* Tata letak cetak terisolasi (`@media print`) dengan kontrol pemotongan halaman (`page-break-after: always`).
    - **Modul Pengaturan Sistem & Profil Sekolah (System Settings) - Selesai (100%):**
      - *Database & Model:* Tabel `system_settings` (PostgreSQL `009_create_system_settings.sql`) untuk konfigurasi profil sekolah, pejabat pengesahan, dan identitas aplikasi.
      - *Backend REST API:* Endpoint `/api/v1/settings` (`GET` & `PUT`) dengan handler Go Chi terpusat.
      - *Frontend UI:* Halaman `SettingsView.vue` di rute `/admin/settings` dengan 3 tab konfigurasi (Profil Sekolah, Pejabat & Legalitas, Identitas Aplikasi), fitur unggah berkas logo resmi sekolah (PNG, JPG, WEBP, SVG hingga 5 MB), dan pratinjau langsung kop surat resmi.
    - **Sub-Modul 5C-2: Mesin CBT Siswa & Protokol Integritas Pengawas (CBT Workspace & Proctor Integrity Enforcement):**
      - *Dasbor & Portal Siswa:* Antarmuka fokus ujian tanpa sidebar, kartu ujian dinamis (tanggal, jam sesi, ruang, meja, durasi minimal, tombol token).
      - *Lembar Soal CBT Hybrid Offline-First (`StudentExamWorkspaceView.vue`):* Zero-Write Math Timer terikat batas sesi, autosave lokal seketika per ketukan tombol, debounced sync 4 detik untuk pilihan ganda, periodic jitter sync 35-45 detik, dan navigasi kisi nomor responsif.
      - *Dasbor Konsol Pengawas Real-Time (`ProctorConsoleView.vue`):* Rilis token ruangan berkala (6 karakter unik), visualisasi denah meja dan tabel, pemantauan kehadiran serta progres siswa secara langsung, pengesahan BAP digital, dan aksi reset login.
      - *Peta Peningkatan & Penguatan Integritas CBT (CBT Hardening & Integrity Roadmap):*
        1. **Pengumpulan Jawaban Atomik Tunggal (Atomic Single-Flight Finish) - Selesai (100%):**
           - Menggabungkan request `sync-batch` dan `finish` menjadi satu panggilan atomik tunggal ke `POST /finish` yang membawa seluruh data jawaban final (`{ answers: allAnswers, violation_count: ... }`).
           - Meniadakan latensi ganda serial dan mengeliminasi risiko jawaban terakhir tercecer saat koneksi tersendat.
           - Menjaga data di `localStorage` jika request finalisasi gagal (tidak menghapus cache sebelum server merespons sukses 200 OK).
           - Menghentikan seluruh timer debounce dan periodic sebelum submit agar tidak timbul request zombie yang terlambat tiba di server.
        2. **Preloading Aset Media & Cache Offline (Offline Media Caching) - Selesai (100%):**
           - Background preloading seluruh gambar stimulus (`media_url` dan `opt.image_url`) ke memori cache peramban dan CacheStorage API saat `getExamSheet` selesai dimuat.
           - Menjamin butir soal bergambar tetap tampil utuh dan bebas galat gambar pecah meskipun koneksi WiFi sekolah padam total di tengah ujian.
           - Penambahan header HTTP `Cache-Control: public, max-age=86400, immutable` pada server statis Go `/uploads/*` dan `/assets/*`.
           - Mekanisme penanganan galat gambar cerdas (`@error`) yang secara otomatis menarik berkas dari CacheStorage blob jika request jaringan gagal.
        3. **Pengacakan Opsi Pilihan Ganda Deterministik (Randomize Options):**
           - Penerapan pengacakan susunan opsi di backend Go saat `randomizeOptions` aktif menggunakan benih deterministik `crc32(attemptID + rq.ID)`.
        4. **Aktivasi Layar Penuh Mulus (Seamless Fullscreen Transition) - Selesai (100%):**
           - Memicu `document.documentElement.requestFullscreen()` langsung pada event klik tombol token atau mulai ujian di dasbor siswa sebelum navigasi rute.
           - Mengeliminasi modal konfirmasi layar penuh yang mengganggu di awal lembar ujian, dilengkapi bilah pemulihan non-blocking dan tombol cepat di header jika fullscreen terlepas.
        5. **Protokol Kunci Integritas Pelanggaran Ujian (Strict Integrity Lockout) - Selesai (100%):**
           - Mengganti modal peringatan lunak dengan sistem 2-tahap disiplin: Peringatan Pertama (modal hitung mundur 3 detik dengan batas toleransi terakhir) dan *Hard Lockout Screen* seketika jika melanggar kembali atau mengakses pintasan terlarang.
           - *Hard Lockout Screen* berupa overlay penuh yang membekukan seluruh interaksi siswa tanpa tombol tutup mandiri, menampilkan nomor meja, identitas siswa, dan alasan penguncian.
           - Status pengerjaan di basis data PostgreSQL otomatis diperbarui ke `locked_disconnect` dan catatan log pelanggaran dicatat.
           - Kartu meja siswa pada Konsol Pengawas (`ProctorConsoleView`) dan War Room Monitoring (`ExamMonitoringView`) otomatis menampilkan badge peringatan berkedip merah dan tombol cepat *"Buka Kunci Ujian"*. Pengawas juga dapat membekukan sesi secara manual jika menemukan kecurangan di ruangan.
           - Klien siswa mendeteksi pembukaan kunci melalui heartbeat polling otomatis (3 detik), lalu secara mulus memulihkan tampilan, mengaktifkan kembali layar penuh, dan melanjutkan ujian.
        6. **Konsol Pengawas Ujian Terikat Tanggal Hari Ini (Date-Scoped Proctoring Console & Assignment Filter) - Selesai (100%):**
           - Parameter backend `?date=today` pada `GET /api/v1/exam-center/proctor/assignments` yang membatasi kueri jadwal bertugas pengawas ke tanggal hari ini (`es.exam_date = CURRENT_DATE`).
           - Visibilitas dinamis menu sidebar guru di `TeacherLayout.vue`: Menu "Pengawasan Ujian" otomatis disembunyikan jika guru tidak memiliki penugasan pengawas yang aktif pada hari ini (`date: today`).
           - Kategorisasi 3-kondisi reaktif di `ProctorConsoleView.vue`:
             - *Kondisi 1 (Ada Sesi Hari Ini):* Konsol live, rilis token ruangan, denah meja interaktif, dan auto-refresh polling 15 detik aktif.
             - *Kondisi 2 (Tidak Ada Sesi Hari Ini):* Polling dan workstation dinonaktifkan secara aman; menyajikan kartu ramah "Tidak Ada Jadwal Pengawasan Hari Ini", jadwal pengawasan mendatang, dan tabel arsip riwayat pengawasan selesai beserta pratinjau Berita Acara Pelaksanaan (BAP Digital).
             - *Kondisi 3 (Belum Pernah Ditugaskan):* Banner informatif dan tautan kembali ke dasbor guru.
        7. **Standarisasi DataTable Lengkap pada Konsol Pengawasan Guru (Unified Proctor DataTable & Desk Plan) - Selesai (100%):**
           - Mengintegrasikan toolbar kontrol DataTable: pencarian instan nama/NISN/username/kelas/meja dengan tombol reset (`X`), filter status kehadiran (Hadir/Absen), filter status CBT (Sedang Mengerjakan, Terkunci/Pelanggaran, Selesai, Belum Mulai), dan pemilih baris per halaman (10, 20, 50, Semua).
           - Aksi cepat kehadiran massal *"Tandai Semua Hadir"* dengan modal konfirmasi.
           - Sinkronisasi dua mode tampilan: **Denah Meja (Grid)** dan **Daftar Tabel (List)** yang berbagi status pencarian, penyaringan, dan paginasi yang sama.
           - Header tabel yang dapat diurutkan (*sortable column headers*) dengan indikator arah (`ArrowUpDown`) selaras dengan monitoring admin: No Meja, Nama Siswa (dengan NISN & Rombel Kelas), Kehadiran, Status CBT (dengan badge pelanggaran inline), Waktu Mulai, Waktu Selesai, Sisa Waktu, Progres Jawaban, dan Aksi Pengawas.
           - Standardisasi tombol aksi pengawas: Tombol prioritas (*Buka Kunci Layar* jika terkunci atau *Reset Login* jika perangkat mati/berganti PC) berdampingan dengan menu dropdown titik tiga (*MoreVertical*) untuk aksi lanjutan: *Buka Kunci Layar (Pelanggaran)*, *Kunci Layar (Pelanggaran)*, *Reset Login (Lepas Perangkat)*, *Selesaikan Ujian (Submit)*, dan *Reset Ujian dari Awal*.
           - Paginasi dinamis dengan informasi rentang data aktif dan tombol navigasi halaman.
  - **Sub-Modul 5E: Buku Nilai (Gradebook Engine: Harian + PTS + PAS):**
    - Konfigurasi bobot komponen nilai per mata pelajaran (`grade_items`), misalnya: Tugas 30%, Kuis/UH 20%, PTS 25%, PAS 25%.
    - Aliran nilai otomatis: Nilai dari tugas kursus, kuis mandiri, dan ujian School Exam Center (PTS/PAS) langsung mengisi buku nilai rombel.
    - Matriks rekapitulasi nilai akhir semester per siswa untuk persiapan rapor.
    - Ekspor lembar nilai format Excel/CSV siap cetak.

---

### Fase 6: Presensi, Notifikasi, Audit Log & Dashboard Analitik
- **Status:** Menunggu Fase 5
- **Tujuan:** Rekap kehadiran, pengumuman sekolah, serta pencatatan audit sistem.
- **Rencana Deliverables:**
  - Presensi pertemuan kelas (Hadir, Sakit, Izin, Alpa).
  - Sistem pengumuman dan notifikasi real-time.
  - Audit log aktivitas penting.
  - Integrasi metrik riil pada Dasbor Administrator, Guru, dan Siswa.

---

### Fase 7: Pengujian Menyeluruh (E2E), Optimasi & Rilis MVP
- **Status:** Menunggu Fase 6
- **Tujuan:** Stabilitas, keamanan, dan kesiapan rilis produksi.
- **Rencana Deliverables:**
  - Pengujian alur utuh (Admin -> Guru -> Siswa).
  - Optimasi query PostgreSQL dan caching.
  - Konfigurasi Docker compose untuk produksi.
