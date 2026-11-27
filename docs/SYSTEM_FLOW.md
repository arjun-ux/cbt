# Alur Kerja Sistem (System Flow) Learning Management System (LMS)

Dokumen ini mendokumentasikan diagram alur bisnis, siklus hidup data, dan diagram sekuens teknis dari seluruh interaksi pengguna di dalam sistem LMS.

---

## 1. Arsitektur Komunikasi Sistem

Secara keseluruhan, arsitektur sistem berbasis **REST API Modular Monolith**:

```mermaid
flowchart TD
    Client["Browser Klien (HTML5 + Tailwind + JS Modular)"]
    Proxy["Web Server / Reverse Proxy"]
    Router["API Gateway / Router (/api/v1)"]
    AuthMid["Middleware Autentikasi & RBAC Guard"]
    
    subgraph Services["Modul Layanan Backend"]
        AuthSvc["Auth Service"]
        UserSvc["User & Profile Service"]
        AcadSvc["Academic Service"]
        CourseSvc["Course & Content Service"]
        AssessSvc["Assessment & Grade Service"]
        AuditSvc["Audit & Log Service"]
    end
    
    DB[(Basis Data PostgreSQL)]
    Storage[(Penyimpanan Berkas / Storage)]

    Client -->|HTTPS Request| Proxy
    Proxy --> Router
    Router --> AuthMid
    AuthMid --> Services
    
    AuthSvc --> DB
    UserSvc --> DB
    AcadSvc --> DB
    CourseSvc --> DB
    CourseSvc --> Storage
    AssessSvc --> DB
    AssessSvc --> Storage
    AuditSvc --> DB
```

---

## 2. Alur 1: Autentikasi & Otorisasi RBAC

Proses verifikasi identitas pengguna dan pembatasan hak akses berbasis peran (*Role-Based Access Control*):

```mermaid
sequenceDiagram
    autonumber
    actor Pengguna as Pengguna (Admin / Guru / Siswa)
    participant UI as Halaman Login (login.html)
    participant API as Auth Controller (/api/v1/auth/login)
    participant DB as Basis Data (PostgreSQL)

    Pengguna->>UI: Memasukkan Email/Username & Kata Sandi
    UI->>API: POST /api/v1/auth/login
    API->>DB: Query user berdasarkan email/username
    alt Pengguna tidak ditemukan / status tidak aktif
        DB-->>API: Data kosong / status != active
        API-->>UI: 401 Unauthorized ("Kredensial tidak valid")
        UI-->>Pengguna: Tampilkan Toast Notifikasi Error
    else Pengguna ditemukan
        DB-->>API: Return user, password_hash, status
        API->>API: Verifikasi hash kata sandi (bcrypt/argon2)
        alt Kata sandi salah
            API-->>UI: 401 Unauthorized ("Kredensial tidak valid")
            UI-->>Pengguna: Tampilkan Toast Notifikasi Error
        else Kata sandi benar
            API->>DB: Query peran & izin (user_roles -> roles -> permissions)
            DB-->>API: Return roles list & permissions list
            API->>DB: UPDATE users SET last_login_at = NOW()
            API->>API: Generate Access Token / Secure Session Cookie
            API-->>UI: 200 OK (token, user_profile, role)
            UI->>UI: Simpan token & role di local storage / cookie
            UI-->>Pengguna: Redirect otomatis ke Dashboard sesuai Peran
        end
    end
```

---

## 3. Alur 2: Pengelolaan Data Master Akademik

Alur persiapan institusi oleh Administrator sebelum pembelajaran dapat diselenggarakan:

```mermaid
flowchart TD
    Start([Mulai Inisialisasi Akademik]) --> Step1[1. Input Tahun Ajaran Baru e.g. 2026/2027]
    Step1 --> Step2[2. Tentukan Semester Aktif: Ganjil / Genap]
    Step2 --> Step3[3. Daftarkan Master Jurusan & Mata Pelajaran]
    Step3 --> Step4[4. Daftarkan Akun Guru & Profil Guru]
    Step4 --> Step5[5. Daftarkan Akun Siswa & Profil Siswa]
    Step5 --> Step6[6. Bentuk Rombongan Belajar e.g. X-RPL-1]
    Step6 --> Step7[7. Tunjuk Wali Kelas dari Profil Guru]
    Step7 --> Step8[8. Masukkan Siswa ke dalam Rombel 'class_students']
    Step8 --> Ready([Struktur Akademik Siap untuk Kursus])
```

---

## 4. Alur 3: Siklus Kursus & Pembelajaran Siswa

Bagaimana guru menyiapkan materi dan siswa menuntaskan bahan ajar:

```mermaid
sequenceDiagram
    autonumber
    actor Guru
    actor Siswa
    participant CourseMod as Modul Kursus (Backend)
    participant DB as Basis Data (PostgreSQL)

    Guru->>CourseMod: Buat Kursus Baru (Pilih Mapel & Target Rombel)
    CourseMod->>DB: INSERT into courses
    CourseMod->>DB: Auto-enroll seluruh siswa rombel ke tabel 'enrollments'
    CourseMod-->>Guru: Kursus berhasil diterbitkan

    Guru->>CourseMod: Buat Bab/Modul ('course_sections')
    Guru->>CourseMod: Buat Pelajaran & Unggah Lampiran ('lessons' & 'attachments')
    CourseMod->>DB: Simpan materi pembelajaran

    Note over Siswa: Siswa login dan membuka Kursus Saya
    Siswa->>CourseMod: GET /api/v1/courses/{id}/lessons/{lesson_id}
    CourseMod->>DB: Query konten materi & status progress
    CourseMod-->>Siswa: Tampilkan materi pelajaran
    Siswa->>CourseMod: POST /api/v1/lessons/{id}/complete
    CourseMod->>DB: INSERT / UPDATE lesson_progress (is_completed = true)
    CourseMod-->>Siswa: Progress terbarui (Persentase kursus meningkat)
```

---

## 5. Alur 4: Siklus Penugasan (Assignment)

Alur penugasan dari penerbitan hingga pemberian nilai dan masukan:

```mermaid
sequenceDiagram
    autonumber
    actor Guru
    actor Siswa
    participant AssignMod as Modul Tugas
    participant DB as Basis Data (PostgreSQL)

    Guru->>AssignMod: POST /api/v1/courses/{id}/assignments (Instruksi, Deadline, Bobot)
    AssignMod->>DB: INSERT into assignments
    AssignMod-->>Guru: Tugas berhasil dipublikasikan
    AssignMod->>DB: Broadcast notifikasi ke seluruh siswa terdaftar

    Note over Siswa: Siswa melihat daftar tugas aktif
    Siswa->>AssignMod: POST /api/v1/assignments/{id}/submit (Teks & Berkas Dokumen)
    AssignMod->>DB: INSERT into assignment_submissions (submitted_at = NOW())
    AssignMod-->>Siswa: Konfirmasi tugas berhasil dikirim

    Note over Guru: Guru memeriksa kiriman tugas siswa
    Guru->>AssignMod: GET /api/v1/assignments/{id}/submissions
    AssignMod-->>Guru: Daftar berkas kiriman seluruh siswa
    Guru->>AssignMod: POST /api/v1/submissions/{id}/grade (Nilai Angka & Masukan Feedback)
    AssignMod->>DB: UPDATE assignment_submissions (score, feedback, graded_at)
    AssignMod->>DB: UPDATE grades (Buku Nilai Siswa)
    AssignMod-->>Siswa: Notifikasi: Tugas telah dinilai oleh Guru
```

---

## 6. Alur 5: Kuis Online & Penilaian Otomatis

Alur pengerjaan kuis terjadwal dengan auto-grading:

```mermaid
flowchart TD
    A([Guru Membuat Bank Soal]) --> B[Input Butir Soal: Opsi Pilihan Ganda & Kunci Jawaban]
    B --> C[Buat Kuis Terjadwal: Durasi, Waktu Buka, Acak Soal]
    C --> D[Siswa Membuka Kuis pada Jadwal yang Ditentukan]
    D --> E[Sistem Membuat Record 'quiz_attempts' & Mulai Timer]
    E --> F[Siswa Menjawab Soal & Submit Jawaban Sebelum Waktu Habis]
    F --> G{Pemeriksaan Tipe Soal}
    G -->|Pilihan Ganda| H[Auto-Grading: Bandingkan Jawaban Siswa dengan Kunci Jawaban]
    G -->|Esai / Uraian| I[Ditandai untuk Penilaian Manual oleh Guru]
    H --> J[Kalkulasi Skor Otomatis]
    I --> K[Guru Input Nilai Esai]
    J --> L[Kompilasi Total Nilai Kuis]
    K --> L
    L --> M[Nilai Tersimpan di 'quiz_attempts' & Masuk ke Buku Nilai]
    M --> N([Siswa Melihat Hasil Kuis & Ulasan Pembahasan])
```

---

## 7. Alur 6: Rekapitulasi Nilai Akhir (Gradebook)

Struktur perhitungan nilai akhir rapor atau transkrip kursus:

```mermaid
flowchart LR
    subgraph KomponenNilai["Komponen Penilaian Terbobot"]
        A["Rata-rata Tugas (Bobot e.g. 30%)"]
        B["Rata-rata Kuis (Bobot e.g. 30%)"]
        C["Ujian Tengah Semester (Bobot e.g. 20%)"]
        D["Ujian Akhir Semester (Bobot e.g. 20%)"]
    end

    subgraph Kalkulator["Kalkulator Buku Nilai"]
        Formula["Nilai Akhir = SUM (Nilai Komponen x Bobot)"]
    end

    subgraph Output["Laporan Akhir"]
        Rapor["Rekap Nilai Siswa & Ekspor Transkrip"]
    end

    A --> Formula
    B --> Formula
    C --> Formula
    D --> Formula
    Formula --> Rapor
```

---

## 8. Alur 7: Kenaikan Kelas & Kelulusan Siswa (Promotion Flow)

Siklus transisi siswa antar tingkat kelas pada pergantian tahun ajaran baru (Semester Genap -> Ganjil):

```mermaid
flowchart TD
    Start([Akhir Tahun Ajaran / Rapat Dewan Guru]) --> Review[Wali Kelas & Admin Meninjau Nilai Akhir & Absensi Rombel]
    Review --> Panel[Buka Panel Kenaikan Kelas di Menu Akademik]
    Panel --> ActionChoice{Pilih Jenis Tindakan Siswa}

    ActionChoice -->|Siswa Kelas 10 & 11: Lulus Syarat| Promote[Status: Naik Kelas 'promoted']
    ActionChoice -->|Siswa Kelas 10 & 11: Belum Memenuhi| Retain[Status: Tinggal Kelas 'retained']
    ActionChoice -->|Siswa Kelas 12: Menuntaskan Studi| Graduate[Status: Lulus Sekolah 'graduated']

    Promote --> TargetClass[Tentukan Rombel Baru di Tahun Ajaran Baru e.g. X RPL 1 ke XI RPL 1]
    Retain --> StayClass[Tetap di Tingkat yang Sama pada Rombel Tahun Ajaran Baru]
    Graduate --> AlumniStatus[Perbarui Profil Siswa: enrollment_status = 'graduated']

    TargetClass --> Commit[Eksekusi Kenaikan Kelas Massal]
    StayClass --> Commit
    AlumniStatus --> Commit

    Commit --> LogHistory[(Simpan Riwayat di 'student_promotions' & 'class_students')]
    LogHistory --> Finish([Riwayat Nilai Rombel Lama Tetap Utuh & Siswa Aktif di Kelas Baru])
```

### Aturan Bisnis Kenaikan Kelas:
1. **Preservasi Riwayat Akademik:** Data nilai tugas, kuis, dan presensi siswa di kelas lama **tidak pernah dihapus atau ditimpa**. Record di `class_students` kelas lama diperbarui statusnya menjadi `promoted`.
2. **Penempatan Rombel Baru:** Siswa yang naik kelas dibuatkan record baru di tabel `class_students` untuk kelas baru pada tahun ajaran dan semester yang baru.
3. **Siswa Tinggal Kelas:** Siswa didaftarkan kembali pada rombel tingkat yang sama di tahun ajaran baru dengan penanda riwayat `retained`.
4. **Kelulusan Siswa Akhir (Kelas 12):** Siswa tingkat akhir yang lulus diubah status profilnya menjadi `graduated`. Akun tetap dapat login untuk mengunduh transkrip/sertifikat, namun tidak lagi didaftarkan ke rombel kelas aktif baru.

---

## 9. Alur 8: Impor & Ekspor Butir Soal Massal (Question Bank Import & Export)

Arsitektur pertukaran data butir soal antara spreadsheet Excel, paket ZIP multimedia, dan basis data LMS:

```mermaid
flowchart TD
    subgraph UnduhTemplate["1. Persiapan Template"]
        ModalImport["Buka Modal Impor Soal di Detail Bank Soal"]
        DownloadZip["Klik Unduh Paket Template Resmi (.zip)"]
        ZipContent["Arsip memuat: template_impor_soal.xlsx, PETUNJUK.txt, folder gambar/"]
        ModalImport --> DownloadZip --> ZipContent
    end

    subgraph UnggahValidasi["2. Tahap Unggah & Validasi Dry-Run"]
        SelectFile["Pilih berkas .xlsx murni atau paket .zip dengan gambar"]
        PostValidate["POST /api/v1/question-banks/{id}/import/validate"]
        UnpackZip["Ekstrak gambar ke uploads/tmp_import/{session_id}/gambar/"]
        ParseExcel["Baca lembar kerja Excel & validasi baris: teks, opsi, kunci, gambar"]
        DryRunPreview["Tampilkan tabel pratinjau, badge valid/galat, detail error per baris"]
        SelectFile --> PostValidate --> UnpackZip --> ParseExcel --> DryRunPreview
    end

    subgraph EksekusiSimpan["3. Tahap Eksekusi Simpan"]
        UserChoice{"Opsi: Lewati baris galat?"}
        DryRunPreview --> UserChoice
        UserChoice -->|Ya| CommitBatch["Eksekusi simpan baris valid ke database"]
        UserChoice -->|Tidak & Ada Galat| Block["Tombol simpan dinonaktifkan hingga berkas diperbaiki"]
        CommitBatch --> TransferImg["Pindahkan gambar valid ke uploads/questions/img-uuid.ext"]
        TransferImg --> DbTx["Batch INSERT questions dalam transaksi PostgreSQL atomik"]
        DbTx --> CleanTmp["Hapus folder uploads/tmp_import/{session_id}/"]
        CleanTmp --> DoneImport["Tampilkan statistik hasil impor & muat ulang bank soal"]
    end

    subgraph EksporExcel["4. Alur Ekspor Soal ke Excel"]
        TableAction["Klik tombol Ekspor Excel di tabel / kartu katalog Bank Soal"]
        GetExport["GET /api/v1/question-banks/{id}/export"]
        GenerateXlsx["Query seluruh butir soal & build .xlsx via excelize"]
        StreamDownload["Unduh langsung berkas bank_soal_judul.xlsx di browser"]
        TableAction --> GetExport --> GenerateXlsx --> StreamDownload
    end
```

### Aturan Bisnis Impor & Ekspor Soal:
1. **Dukungan Format Fleksibel:** Pengguna dapat mengunggah file spreadsheet `.xlsx` langsung jika butir soal murni berupa teks dan formula matematika KaTeX LaTeX, atau mengunggah paket arsip `.zip` jika memuat stimulus dan opsi gambar di folder `gambar/`.
2. **Validasi Dry-Run Pra-Simpan:** Seluruh baris diverifikasi sebelum data dimasukkan ke PostgreSQL. Pengguna dapat melihat daftar galat secara transparan per nomor baris.
3. **Pencegahan Berkas Sampah (*Transient Cleanup*):** Folder staging sementara otomatis dihapus setelah eksekusi selesai atau jika proses dibatalkan.
4. **Pusat Akses Template & Ekspor:** Tombol unduh template resmi dipusatkan di dalam Modal Impor Soal (Langkah 1), sedangkan tombol ekspor Excel diletakkan secara terpusat pada baris tabel dan kartu katalog bank soal.

---

## 10. Alur 9: Pusat Kegiatan Ujian & Plotting CBT (Exam Center Lifecycle)

Alur komprehensif penyelenggaraan ujian bersama tingkat sekolah (PTS/PAS/US) dari penyiapan logistik, alokasi kursi, penugasan pengawas, hingga pelaksanaan CBT:

```mermaid
flowchart TD
    subgraph Tahap1["1. Penyiapan Master & Kegiatan"]
        M1["Master Ruang Lab e.g. Lab 1, Lab 2"]
        M2["Master Sesi Waktu e.g. Sesi 1 Pagi, Sesi 2 Siang"]
        Event["Buat Kegiatan Ujian e.g. PTS Ganjil"]
        Event --> SelectClasses["Pilih Rombel Sasaran e.g. 7A, 8A, 9A"]
        M1 --> Event
        M2 --> Event
    end

    subgraph Tahap2["2. Plotting Siswa & Silang Rombel"]
        SelectClasses --> AutoAlloc["Eksekusi Plotting Otomatis"]
        AutoAlloc --> Interleaved["Algoritma Interleaved: 1 dr 7A, 1 dr 8A, 1 dr 9A bergantian"]
        Interleaved --> SeatAssigned["Terbentuk Meja 1..N di Lab & Sesi"]
        SeatAssigned --> ManualAlloc["Opsi: Plot Manual / Lepas Meja jika mutasi"]
    end

    subgraph Tahap3["3. Jadwal Mapel & Durasi Minimal"]
        Event --> SchedCreate["Buat Jadwal Mata Pelajaran"]
        SchedCreate --> LinkQB["Tautkan Bank Soal Guru/Sekolah"]
        SchedCreate --> MinDur["Set Durasi Total & Durasi Minimal default 35 mnt"]
        MinDur --> SchedList["Daftar Jadwal terurut tanggal pelaksanaan"]
    end

    subgraph Tahap4["4. Plotting Guru Pengawas"]
        SchedList & SeatAssigned --> GenSlots["Sistem generate slot otomatis: Mapel x Ruang x Sesi"]
        GenSlots --> ProctorFilter["Filter: Ruangan, Sesi, Kelas; Urut tanggal"]
        ProctorFilter --> AssignProc["Tugaskan Guru Satuan atau Centang Banyak / Batch Assign"]
        AssignProc --> ProcReady["Slot Pengawas Terplot & Independen dr Reset Siswa"]
    end

    subgraph Tahap5["5. Cetak Dokumen Administrasi"]
        SeatAssigned & SchedList --> PrintCenter["Tab Cetak Dokumen"]
        PrintCenter --> Doc1["Kartu Peserta Ujian + Akun Login"]
        PrintCenter --> Doc2["Label Nomor Meja Komputer"]
        PrintCenter --> Doc3["Daftar Hadir Presensi Fisik per Lab/Sesi"]
        PrintCenter --> Doc4["Berita Acara Pelaksanaan BAP"]
    end

    subgraph Tahap6["6. Hari Pelaksanaan Ujian CBT & Pengawasan Live"]
        ProcReady --> DateCheck{"Verifikasi Tanggal Sesi = Hari Ini?"}
        DateCheck -->|Bukan Hari Ini| PastOrUpcoming["Tampilkan Arsip BAP Selesai / Jadwal Mendatang & Sembunyikan Menu Sidebar"]
        DateCheck -->|Hari Ini| ProctorConsole["Pengawas Buka Konsol Live (DataTable Meja & Siswa)"]
        ProctorConsole --> ReleaseToken["Pengawas Rilis Token Ruangan 6-Digit"]
        ProctorConsole --> AttendanceAction["Verifikasi Kehadiran Siswa (Satuan / Batch Tandai Semua Hadir)"]
        ReleaseToken --> StudentLogin["Siswa Login & Masukkan Token di Lab Komputer"]
        StudentLogin --> CBTExam["Siswa Kerjakan Soal: Timer & Proteksi Disiplin"]
        CBTExam --> LockCheck{"Terjadi Pelanggaran Layar?"}
        LockCheck -->|Ya| HardLock["Layar Siswa Terkunci (Hard Lockout) & Notifikasi Merah di Konsol"]
        HardLock --> ProctorAction["Pengawas Verifikasi Meja & Buka Kunci / Reset Login"]
        ProctorAction --> CBTExam
        LockCheck -->|Tidak| MinDurCheck{"Waktu pengerjaan >= Durasi Minimal?"}
        MinDurCheck -->|Belum| LockSubmit["Tombol Submit Terkunci"]
        MinDurCheck -->|Sudah| AllowSubmit["Siswa Mengumpulkan Jawaban (Single-Flight Finish)"]
        AllowSubmit --> AutoScore["Skor Pilihan Ganda Otomatis Terhitung"]
        AutoScore --> SubmitBAP["Pengawas Sahkan Berita Acara Pelaksanaan (BAP Digital)"]
    end
```

### Aturan Bisnis & Prinsip Operasional Exam Center:
1. **Pemisahan Entitas Siswa & Pengawas:**
   - Meja siswa disimpan di tabel `exam_event_allocations`.
   - Penugasan pengawas dan token disimpan di tabel `exam_schedule_rooms`.
   - Menjalankan aksi "Reset Semua Meja" hanya mengosongkan nomor kursi siswa, dan **tidak menghapus** data guru pengawas yang telah ditugaskan.
2. **Pengamanan Ganda Naskah Soal:**
   - Siswa yang masuk ke laboratorium yang sama pada sesi berbeda dilindungi oleh token acak 6 karakter unik per mata pelajaran, ruang, dan sesi waktu.
   - Tombol "Selesai Ujian" di antarmuka CBT siswa dikunci hingga durasi pengerjaan mencapai batas durasi minimal (default 35 menit) untuk menjaga kualitas dan ketertiban asesmen.
3. **Penyaringan Fleksibel Pengawas:**
   - Administrator dapat menyaring daftar pengawas berdasarkan Ruang, Sesi, dan Rombel Kelas, serta menugaskan guru yang sama untuk beberapa sesi sekaligus menggunakan fitur penugasan massal (*batch assign*).
4. **Pembatasan Konsol Pengawas Berdasarkan Tanggal (Date-Scoped Duty):**
   - Konsol workstation live dan rilis token hanya aktif pada hari pelaksanaan ujian yang dijadwalkan (`exam_date = CURRENT_DATE`).
   - Di luar hari penugasan aktif, menu "Pengawasan Ujian" di sidebar guru otomatis disembunyikan untuk menjaga kebersihan antarmuka.
   - Jika guru mengakses konsol di luar jadwal, sistem menyajikan kartu ramah "Tidak Ada Jadwal Pengawasan Hari Ini" disertai arsip riwayat sesi yang telah selesai dan dokumen BAP resmi.
5. **Standarisasi DataTable & Denah Meja Interaktif:**
   - Konsol pengawas menggunakan arsitektur DataTable terpadu yang memadukan input pencarian cepat multikolom (nama siswa, NISN, nomor meja, kelas), filter status kehadiran, filter status CBT, dan pemilih baris per halaman.
   - Tampilan Denah Meja (Grid View) dan Daftar Tabel (Table View) tersinkronisasi penuh terhadap state filter dan paginasi yang sama.


