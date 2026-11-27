<script setup>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import AdminLayout from '@/layouts/AdminLayout.vue'
import TeacherLayout from '@/layouts/TeacherLayout.vue'
import {
  Search,
  ArrowRight,
  ChevronRight,
  X,
  FileText,
  HelpCircle,
  Layers,
  CheckCircle2,
  BookOpen
} from 'lucide-vue-next'

const router = useRouter()
const authStore = useAuthStore()

const isSuperAdmin = computed(() => authStore.isSuperAdmin)
const currentLayout = computed(() => {
  return authStore.isSuperAdmin ? AdminLayout : TeacherLayout
})

const activeTab = ref('all') // 'all' | 'pipeline' | 'admin' | 'teacher' | 'faq'
const searchQuery = ref('')

// Data 8 Modul Sistem Lengkap & Terkini
const systemModules = [
  {
    id: 'users',
    number: '01',
    roleTag: 'Administrator',
    roleBadgeClass: 'bg-blue-100 text-blue-800 border-blue-200',
    title: 'Manajemen Pengguna & Kredensial',
    route: '/admin/users',
    summary: 'Pusat pengelolaan akun seluruh warga sekolah: Siswa, Guru, dan Staf Tata Usaha.',
    purpose: 'Mendaftarkan akun resmi sekolah agar pengguna dapat masuk ke portal sistem sesuai hak aksesnya (RBAC).',
    prerequisites: 'Daftar data induk sekolah (NIP untuk guru, NISN untuk siswa, dan penetapan rombel kelas).',
    workflowSteps: [
      {
        title: 'Pendaftaran Akun Manual',
        desc: 'Gunakan tombol "Tambah Pengguna Baru" untuk menginput satu akun guru, siswa, atau staf secara spesifik.'
      },
      {
        title: 'Impor Massal Siswa & Guru via CSV',
        desc: 'Unduh template resmi CSV, isi data nama lengkap, nomor identitas (NISN/NIP), dan kode rombel, lalu unggah. Siswa otomatis terhubung ke rombel kelas terkait.'
      },
      {
        title: 'Pencarian & Penataan Status',
        desc: 'Cari pengguna melalui kolom pencarian cerdas (nama, email, NISN, NIP). Sistem membedakan data Siswa Aktif dan Riwayat Alumni.'
      }
    ],
    rules: [
      'Setiap akun siswa wajib memiliki NISN unik, dan setiap guru wajib memiliki NIP unik.',
      'Alamat email bersifat opsional bagi siswa sekolah untuk mempermudah pendaftaran siswa yang belum memiliki email pribadi.',
      'Menghapus akun pengguna bersifat permanen (Hard Delete) dan membersihkan data terkait.'
    ]
  },
  {
    id: 'academic',
    number: '02',
    roleTag: 'Administrator',
    roleBadgeClass: 'bg-emerald-100 text-emerald-800 border-emerald-200',
    title: 'Struktur Akademik & Rombel',
    route: '/admin/academic',
    summary: 'Pengaturan pondasi waktu sekolah: Tahun Ajaran, Semester, Departemen, dan Rombongan Belajar.',
    purpose: 'Menentukan wadah kalender aktif dan kelompok rombel kelas tempat siswa belajar serta guru mengajar.',
    prerequisites: 'Tahun Ajaran aktif telah dibuat, dan akun guru wali kelas telah didaftarkan di modul Pengguna.',
    workflowSteps: [
      {
        title: 'Aktivasi Tahun Ajaran & Semester',
        desc: 'Pastikan 1 Tahun Ajaran (contoh: 2026/2027) dan 1 Semester (Ganjil/Genap) disetel ke status "Aktif". Seluruh transaksi kelas mengacu pada periode ini.'
      },
      {
        title: 'Pembentukan Rombongan Belajar (Rombel)',
        desc: 'Buat kelas rombel (VII-A, VIII-B, IX-C) dengan memilih tingkat kelas, program keahlian/departemen, dan menunjuk guru wali kelas.'
      },
      {
        title: 'Penempatan Siswa ke Rombel',
        desc: 'Buka tab Rombel, klik "Kelola Siswa", lalu pilih siswa aktif yang akan dimasukkan ke rombel tersebut.'
      },
      {
        title: 'Mesin Kenaikan Kelas (Promotion Engine)',
        desc: 'Pada akhir semester genap, buka tombol "Kenaikan Kelas" untuk memproses siswa naik kelas, tinggal kelas, atau lulus. Jejak mutasi otomatis tercatat pada riwayat promosi.'
      }
    ],
    rules: [
      'Rombel yang masih memiliki siswa aktif tidak dapat dihapus langsung untuk melindungi integritas nilai siswa.',
      'Siswa hanya dapat terdaftar aktif pada 1 rombel dalam semester yang sama.',
      'Kenaikan kelas memerlukan rapat pleno dewan guru sebelum dieksekusi di sistem.'
    ]
  },
  {
    id: 'courses',
    number: '03',
    roleTag: 'Guru & Administrator',
    roleBadgeClass: 'bg-purple-100 text-purple-800 border-purple-200',
    title: 'Kursus, Silabus & Materi Pembelajaran',
    route: '/admin/courses',
    summary: 'Ruang belajar daring per mata pelajaran dan rombel: susun silabus bab, materi interaktif, dan kuis.',
    purpose: 'Menyediakan bahan ajar digital terstruktur yang dapat dibaca dan dipelajari oleh siswa di rombel terkait.',
    prerequisites: 'Rombel kelas sudah dibentuk dan guru pengampu mata pelajaran telah terdaftar.',
    workflowSteps: [
      {
        title: 'Pembuatan Kursus Mata Pelajaran',
        desc: 'Admin atau Guru membuat kursus dengan memilih mata pelajaran, rombel sasaran, dan guru pengampu. Siswa rombel otomatis terdaftar.'
      },
      {
        title: 'Penyusunan Bab Silabus',
        desc: 'Di halaman detail kursus, buat struktur Bab (contoh: Bab 1 Bilangan Bulat, Bab 2 Aljabar) untuk mengelompokkan materi.'
      },
      {
        title: 'Penulisan Materi Pembelajaran Luas',
        desc: 'Gunakan editor materi untuk menulis penjelasan. Teks Arab otomatis diformat font Amiri dan BiDi, rumus matematika didukung penuh oleh KaTeX ($...$), serta dapat disisipkan gambar dan video.'
      },
      {
        title: 'Penetapan Materi Wajib',
        desc: 'Aktifkan tanda "Materi Wajib" agar siswa diharuskan membuka materi ini untuk melengkapi syarat tuntas kompetensi.'
      }
    ],
    rules: [
      'Siswa hanya dapat mengakses kursus yang ditugaskan untuk rombel kelasnya.',
      'Guru pengampu memiliki hak penuh mengedit materi dan silabus pada kursus yang diampunya.',
      'Materi yang dihapus akan menghapus lampiran dokumen terkait secara permanen.'
    ]
  },
  {
    id: 'question-banks',
    number: '04',
    roleTag: 'Guru, Admin & Panitia',
    roleBadgeClass: 'bg-amber-100 text-amber-800 border-amber-200',
    title: 'Bank Soal Terpusat & Impor/Ekspor',
    route: '/admin/question-banks',
    summary: 'Gudang penyimpanan butir soal terstandarisasi untuk kuis harian kelas dan ujian sekolah bersama.',
    purpose: 'Menyusun naskah soal berkualitas (Pilihan Ganda & Esai) yang dapat digunakan berulang kali tanpa input ulang.',
    prerequisites: 'Mata pelajaran telah terdaftar di sistem.',
    workflowSteps: [
      {
        title: 'Pembuatan Master Bank Soal',
        desc: 'Tentukan judul bank soal, pilih mata pelajaran terkait, dan tetapkan target kelas atau opsi terpusat sekolah.'
      },
      {
        title: 'Penyusunan Butir Soal (PG & Esai)',
        desc: 'Isi stimulus teks, gambar/audio jika ada, opsi A sampai E, kunci jawaban, dan pembahasan soal. Dilengkapi dukungan KaTeX dan aksara Arab.'
      },
      {
        title: 'Impor Massal via Template ZIP',
        desc: 'Unduh paket ZIP template resmi, isi naskah di file Excel dan masukkan gambar ke folder "gambar/", lalu unggah. Sistem melakukan validasi 3 tahap sebelum data disimpan.'
      },
      {
        title: 'Ekspor Naskah Soal ke Excel',
        desc: 'Klik tombol "Ekspor Soal (.xlsx)" pada daftar bank soal untuk mengunduh naskah lengkap ke komputer sebagai arsip fisik sekolah.'
      }
    ],
    rules: [
      'Setiap soal pilihan ganda wajib memiliki minimal 2 opsi dan 1 kunci jawaban benar.',
      'Penghapusan butir soal otomatis membersihkan berkas gambar fisik dari server storage jika tidak digunakan lagi.',
      'Format rumus matematika ditulis di antara tanda dollar ($...$), dan teks Arab dideteksi otomatis.'
    ]
  },
  {
    id: 'assessment-link',
    number: '05',
    roleTag: 'Guru & Panitia Ujian',
    roleBadgeClass: 'bg-indigo-100 text-indigo-800 border-indigo-200',
    title: 'Penautan Soal ke Kuis & Asesmen Kelas',
    route: '/admin/courses',
    summary: 'Pemanfaatan butir soal dari Bank Soal ke dalam Kuis Kelas Harian maupun Ujian Formatif.',
    purpose: 'Mengevaluasi capaian belajar siswa secara otomatis dengan koreksi mandiri dan pembobotan nilai.',
    prerequisites: 'Butir pertanyaan telah siap di dalam Bank Soal mata pelajaran.',
    workflowSteps: [
      {
        title: 'Pembuatan Kuis Harian di Kursus',
        desc: 'Buka kursus kelas, buat kuis pada bab tertentu, tentukan batas waktu pengerjaan dan durasi menit.'
      },
      {
        title: 'Penautan Butir Soal dari Bank Soal',
        desc: 'Klik tombol kelola soal pada kuis, pilih bank soal yang relevan, lalu pilih nomor-nomor soal yang ingin diujikan beserta poinnya.'
      },
      {
        title: 'Pengerjaan CBT oleh Siswa',
        desc: 'Siswa mengerjakan kuis melalui antarmuka ujian online dengan timer hitung mundur dan penyimpanan jawaban otomatis.'
      },
      {
        title: 'Penerbitan Nilai ke Buku Nilai (Gradebook)',
        desc: 'Soal pilihan ganda dinilai otomatis oleh sistem. Nilai langsung masuk ke komponen kuis di buku nilai kelas.'
      }
    ],
    rules: [
      'Ketika soal ditautkan ke kuis, sistem membuat salinan aman (snapshot). Jika bank soal diedit di kemudian hari, naskah kuis yang telah dikerjakan siswa tidak berubah.',
      'Ujian Bersama Sekolah (PAS/PAT/US) menggunakan master bank soal sekolah yang didistribusikan ke seluruh rombel paralel oleh Panitia Ujian.'
    ]
  },
  {
    id: 'exam-center',
    number: '06',
    roleTag: 'Administrator & Panitia Ujian',
    roleBadgeClass: 'bg-rose-100 text-rose-800 border-rose-200',
    title: 'Pusat Ujian Sekolah 2.0 (School Exam Center)',
    route: '/admin/exam-center',
    summary: 'Pengelolaan operasional ujian serentak: PTS/PAS/PAT/US, ruang lab, sesi waktu, plotting meja silang rombel, jadwal mapel durasi minimal, dan tab mandiri plotting pengawas.',
    purpose: 'Menyelenggarakan asesmen sumatif serentak yang tertib, anti-kecurangan, terdata rapi, dan terintegrasi langsung dengan Bank Soal sekolah.',
    prerequisites: 'Tahun Ajaran aktif, rombel dan siswa terdaftar, master ruang lab dan sesi telah dibuat, serta naskah soal siap di Bank Soal.',
    workflowSteps: [
      {
        title: 'Penyiapan Ruang Lab & Sesi Waktu',
        desc: 'Daftarkan ruang laboratorium komputer beserta kapasitas mejanya, serta sesi waktu ujian (pagi/siang).'
      },
      {
        title: 'Pembuatan Induk Event Ujian',
        desc: 'Buat kegiatan ujian (contoh: PTS Ganjil 2026/2027) dengan menentukan rentang tanggal pelaksanaan dan memilih rombel kelas peserta.'
      },
      {
        title: 'Plotting Kursi Silang Rombel (Interleaved)',
        desc: 'Jalankan algoritma selang-seling rombel otomatis agar siswa sekelas tidak duduk berdampingan. Tersedia alokasi manual dan pelepasan nomor meja.'
      },
      {
        title: 'Penjadwalan Mapel & Durasi Minimal',
        desc: 'Atur jadwal mata pelajaran, tautkan master bank soal, dan tetapkan durasi minimal pengerjaan (default 35 menit) pengunci submit CBT siswa.'
      },
      {
        title: 'Plotting Guru Pengawas Ruangan (Tab Mandiri)',
        desc: 'Gunakan tab mandiri Pengawas untuk menugaskan guru per ruangan dan sesi waktu, lengkap dengan fitur batch assign kotak centang massal.'
      }
    ],
    rules: [
      'Reset plotting siswa hanya mengosongkan alokasi nomor meja siswa pada event tanpa menghapus jadwal mapel maupun penugasan guru pengawas.',
      'Durasi minimal pengerjaan mencegah siswa mengumpulkan lembar jawaban terburu-buru sebelum batas waktu terlampaui.',
      'Rombel sasaran jadwal mapel otomatis tercentang berdasarkan jenjang kelas kode mata pelajaran.'
    ]
  },
  {
    id: 'exam-print',
    number: '07',
    roleTag: 'Administrator & Panitia Ujian',
    roleBadgeClass: 'bg-teal-100 text-teal-800 border-teal-200',
    title: 'Studio Cetak Administrasi Ujian Resmi',
    route: '/admin/exam-print',
    summary: 'Pusat pencetakan seluruh berkas fisik administrasi resmi: Kartu Peserta (8 kartu/A4), Label Meja, Presensi Siswa, BAP, dan Daftar Hadir Pengawas Sepekan.',
    purpose: 'Menghasilkan dokumen fisik terstandarisasi siap cetak dengan Kop Surat Resmi lembaga dan format kertas A4 presisi.',
    prerequisites: 'Event ujian telah dibuat, meja siswa telah diplot, jadwal mapel telah disusun, dan guru pengawas telah ditugaskan.',
    workflowSteps: [
      {
        title: 'Cetak Kartu Peserta Ujian Sepekan',
        desc: 'Cetak kartu peserta dalam format hemat 8 kartu per lembar A4 (2 kolom x 4 baris) berisi foto resmi, NISN, ruang, sesi, dan akun login siswa. Berlaku untuk seluruh pekan ujian.'
      },
      {
        title: 'Cetak Label Meja Komputer',
        desc: 'Cetak stiker nomor meja per ruang laboratorium dan sesi waktu untuk ditempelkan pada monitor atau meja lab komputer.'
      },
      {
        title: 'Cetak Presensi Fisik Siswa & Berita Acara (BAP)',
        desc: 'Cetak lembar daftar hadir siswa per ruang/sesi/mapel dan formulir Berita Acara Pelaksanaan (BAP) untuk diisi pengawas ruangan.'
      },
      {
        title: 'Cetak Daftar Hadir Pengawas Sepekan',
        desc: 'Buka tab Daftar Hadir Pengawas untuk mencetak lembar presensi pengawas harian sepekan penuh dalam sekali klik, lengkap dengan tata tertib dan tanda tangan zig-zag resmi.'
      },
      {
        title: 'Cetak Presisi Browser Native',
        desc: 'Klik tombol Cetak Dokumen Resmi untuk memanggil dialog cetak browser (Ctrl+P). Output berbasis CSS @media print menghasilkan teks vector tajam dan bebas pergeseran.'
      }
    ],
    rules: [
      'Studio cetak memiliki menu sidebar mandiri "Cetak Administrasi" pada rute /admin/exam-print.',
      'Filter mapel otomatis sinkron dengan ruang lab dan rombel kelas yang dipilih (smart dynamic filter).',
      'Format Kartu Peserta dikunci pada ukuran proporsional 8 kartu per lembar A4 untuk efisiensi kertas sekolah.',
      'Dokumen presensi pengawas otomatis dikelompokkan per hari pelaksanaan ujian dengan pemisah halaman cetak (page break).'
    ]
  },
  {
    id: 'settings',
    number: '08',
    roleTag: 'Administrator',
    roleBadgeClass: 'bg-slate-100 text-slate-800 border-slate-200',
    title: 'Pengaturan Sistem & Profil Sekolah',
    route: '/admin/settings',
    summary: 'Pusat identitas resmi lembaga: profil sekolah, kop surat dokumen fisik, nama pejabat penandatangan, dan branding aplikasi.',
    purpose: 'Memastikan seluruh dokumen cetak (Kartu Ujian, Label Meja, Daftar Hadir, BAP) serta header aplikasi menampilkan identitas resmi sekolah secara otomatis.',
    prerequisites: 'Data legalitas sekolah (NPSN, akreditasi, logo sekolah, nama kepala sekolah & ketua panitia ujian).',
    workflowSteps: [
      {
        title: 'Pengisian Profil Satuan Pendidikan',
        desc: 'Isi nama resmi sekolah, instansi pembina/yayasan, NPSN, akreditasi, alamat lengkap, kontak telepon, email, dan logo sekolah.'
      },
      {
        title: 'Penetapan Pejabat & Titimangsa Surat',
        desc: 'Tentukan nama Kepala Sekolah (beserta NIP) untuk pengesahan Kartu Ujian, nama Ketua Panitia Ujian untuk BAP & Presensi Pengawas, serta kota titimangsa.'
      },
      {
        title: 'Pratinjau Langsung Kop Surat Dokumen',
        desc: 'Periksa kotak simulasi kop surat resmi kertas A4 di bagian atas halaman pengaturan untuk memastikan tata letak kop surat proporsional dan siap cetak.'
      }
    ],
    rules: [
      'Data profil sekolah terhubung langsung secara reaktif ke modul Studio Cetak Administrasi Ujian.',
      'Perubahan logo dan nama sekolah berlaku seketika di seluruh pratinjau dokumen fisik tanpa perlu memuat ulang server.',
      'Garis ganda pada kop surat mengikuti tata naskah dinas resmi Republik Indonesia.'
    ]
  }
]

// Pipeline 7 Tahap Rantai Dependensi Alur Sistem
const pipelineStages = [
  {
    step: '1',
    name: 'Fondasi Akademik',
    subtext: 'Tahun Ajaran & Semester Aktif',
    desc: 'Wadah waktu utama sistem. Tanpa tahun ajaran aktif, rombel tidak dapat dibentuk.',
    module: 'Struktur Akademik',
    link: '/admin/academic'
  },
  {
    step: '2',
    name: 'Data Pengguna',
    subtext: 'Akun Guru, Siswa & Staf',
    desc: 'Pendaftaran seluruh akun pengguna sekolah dengan identitas resmi NIP dan NISN.',
    module: 'Pengguna',
    link: '/admin/users'
  },
  {
    step: '3',
    name: 'Rombongan Belajar',
    subtext: 'Kelas Rombel & Wali Kelas',
    desc: 'Pengelompokan siswa ke dalam rombel (VII-A, VIII-B) dengan penunjukan guru wali kelas.',
    module: 'Struktur Akademik',
    link: '/admin/academic'
  },
  {
    step: '4',
    name: 'Kursus & Silabus',
    subtext: 'Mata Pelajaran & Materi',
    desc: 'Wadah pembelajaran per rombel untuk menyajikan bab, modul teks, KaTeX, dan Arab.',
    module: 'Kursus dan Mapel',
    link: '/admin/courses'
  },
  {
    step: '5',
    name: 'Bank Soal & Asesmen',
    subtext: 'Gudang Soal, Kuis & Ujian',
    desc: 'Repositori soal PG/Esai yang ditautkan ke Kuis Harian guru serta naskah PTS/PAS sekolah.',
    module: 'Bank Soal',
    link: '/admin/question-banks'
  },
  {
    step: '6',
    name: 'Pusat Ujian (Exam Center 2.0)',
    subtext: 'Jadwal, Pengawas & Meja Silang',
    desc: 'Penyelenggaraan ujian semester atau asesmen sekolah dengan sistem silang rombel, durasi minimal, dan tab mandiri pengawas.',
    module: 'Pusat Ujian (Exam Center)',
    link: '/admin/exam-center'
  },
  {
    step: '7',
    name: 'Studio Cetak Administrasi',
    subtext: '5 Berkas Dokumen Resmi Siap Cetak',
    desc: 'Pencetakan Kartu Peserta (8/A4), Label Meja, Presensi Siswa, BAP, dan Daftar Hadir Pengawas Sepekan berbasis native vector print.',
    module: 'Cetak Administrasi',
    link: '/admin/exam-print'
  }
]

// Checklist Berdasarkan Peran: Administrator (7 Langkah)
const adminChecklist = [
  {
    step: 1,
    title: 'Konfigurasi Periode Akademik Berjalan',
    desc: 'Masuk ke menu Struktur Akademik, pastikan Tahun Ajaran (contoh: 2026/2027) dan Semester (Ganjil) berstatus aktif.',
    actionLabel: 'Buka Struktur Akademik',
    to: '/admin/academic'
  },
  {
    step: 2,
    title: 'Daftarkan Tenaga Pendidik & Siswa',
    desc: 'Masuk ke menu Pengguna, daftarkan akun guru lengkap dengan NIP serta akun siswa (manual atau impor massal CSV).',
    actionLabel: 'Buka Pengguna',
    to: '/admin/users'
  },
  {
    step: 3,
    title: 'Bentuk Rombel Kelas & Tunjuk Wali Kelas',
    desc: 'Buat kelas rombel sesuai tingkatan (Kelas VII, VIII, IX) dan pilih guru wali kelas untuk setiap rombel.',
    actionLabel: 'Buka Rombel',
    to: '/admin/academic'
  },
  {
    step: 4,
    title: 'Buat Kursus Mata Pelajaran Rombel',
    desc: 'Masuk ke menu Kursus, pasangkan mata pelajaran, kelas rombel sasaran, dan guru pengampu yang bertugas.',
    actionLabel: 'Buka Kursus',
    to: '/admin/courses'
  },
  {
    step: 5,
    title: 'Susun Master Bank Soal Terpusat',
    desc: 'Pastikan guru atau panitia telah mengisi naskah soal PG dan Esai di Bank Soal terpusat untuk keperluan asesmen.',
    actionLabel: 'Buka Bank Soal',
    to: '/admin/question-banks'
  },
  {
    step: 6,
    title: 'Kelola Ujian Sekolah di Exam Center 2.0',
    desc: 'Buat event ujian PTS/PAS, lakukan plotting silang rombel meja lab, buat jadwal mapel berdurasi minimal, dan tugaskan pengawas ruangan di tab mandiri.',
    actionLabel: 'Buka Pusat Ujian',
    to: '/admin/exam-center'
  },
  {
    step: 7,
    title: 'Cetak Berkas Administrasi Resmi di Studio Cetak',
    desc: 'Buka menu Cetak Administrasi untuk mencetak Kartu Peserta (8/A4), Label Meja Komputer, Presensi Fisik Siswa, BAP, dan Daftar Hadir Pengawas Sepekan.',
    actionLabel: 'Buka Cetak Administrasi',
    to: '/admin/exam-print'
  }
]

// Checklist Berdasarkan Peran: Guru Pengampu (5 Langkah)
const teacherChecklist = [
  {
    step: 1,
    title: 'Periksa Kelas & Kursus yang Anda Ampu',
    desc: 'Buka menu Kursus untuk melihat daftar rombel kelas tempat Anda ditugaskan sebagai pengampu mata pelajaran.',
    actionLabel: 'Lihat Kursus Saya',
    to: '/admin/courses'
  },
  {
    step: 2,
    title: 'Susun Bab Silabus & Bahan Belajar',
    desc: 'Buka detail kursus, buat bab materi pembelajaran baru, lalu tulis rangkuman materi lengkap dengan rumus KaTeX atau aksara Arab.',
    actionLabel: 'Kelola Silabus',
    to: '/admin/courses'
  },
  {
    step: 3,
    title: 'Susun Bank Soal Mata Pelajaran Anda',
    desc: 'Buka menu Bank Soal, buat bank soal baru atau gunakan template impor ZIP untuk mendaftarkan naskah soal PG dan Esai.',
    actionLabel: 'Kelola Bank Soal',
    to: '/admin/question-banks'
  },
  {
    step: 4,
    title: 'Tautkan Soal ke Kuis Bab untuk Evaluasi Siswa',
    desc: 'Di dalam silabus kursus, buat kuis evaluasi harian lalu tautkan butir-butir pertanyaan pilihan dari Bank Soal Anda.',
    actionLabel: 'Tautkan Soal Kuis',
    to: '/admin/courses'
  },
  {
    step: 5,
    title: 'Hadir Mengawas Ujian & Tanda Tangani Presensi Pengawas',
    desc: 'Cek jadwal pengawasan Anda di lembar presensi pengawas ruang. Hadir 15 menit sebelum ujian dimulai dan tanda tangani daftar hadir pengawas.',
    actionLabel: 'Cek Jadwal Pengawas',
    to: '/admin/exam-print'
  }
]

// FAQ Operasional Komprehensif
const faqs = [
  {
    q: 'Mengapa menu Cetak Administrasi memiliki halaman tersendiri di sidebar?',
    a: 'Studio Cetak Administrasi dibuatkan menu mandiri pada rute /admin/exam-print agar panitia ujian memiliki ruang kerja khusus dokumen yang lega, fokus, dan tidak terdistraksi oleh pengaturan teknis plotting. Panitia dapat dengan mudah memilih event dan beralih antar 5 jenis berkas resmi.'
  },
  {
    q: 'Berapa banyak kartu peserta ujian yang dimuat dalam 1 lembar kertas A4?',
    a: 'Format Kartu Peserta Ujian diset hemat dan proporsional menjadi 8 kartu per lembar A4 (tata letak 2 kolom x 4 baris). Setiap kartu memuat foto resmi, NISN, nama peserta, ruang lab, sesi waktu, serta kredensial akun login CBT siswa.'
  },
  {
    q: 'Bagaimana cara mencetak daftar hadir pengawas ruang selama sepekan pelaksanaan ujian?',
    a: 'Masuk ke menu Cetak Administrasi, pilih event ujian yang sedang berlangsung, lalu klik tab "Daftar Hadir Pengawas". Sistem secara otomatis mengelompokkan penugasan pengawas per hari tanggal ujian lengkap dengan Kop Surat Resmi, tata tertib pengawas, dan tanda tangan zig-zag resmi.'
  },
  {
    q: 'Mengapa disarankan menggunakan tombol "Cetak Dokumen Resmi" (native print browser) daripada unduh PDF pihak ketiga?',
    a: 'Dialog cetak native browser (Ctrl+P) menggunakan styling CSS @media print murni. Metode ini menghasilkan dokumen berbasis teks vector yang 100% tajam, tidak pecah saat diperbesar, bebas risiko pergeseran tata letak (layout shift), dan tidak menyebabkan lag memori pada browser.'
  },
  {
    q: 'Mengapa filter mata pelajaran di Studio Cetak berubah saat memilih ruang lab atau kelas tertentu?',
    a: 'Studio Cetak menerapkan filter cerdas reaktif. Ketika Anda memfilter ruang lab atau kelas rombel tertentu, dropdown mata pelajaran hanya menampilkan jadwal yang benar-benar dialokasikan untuk ruang atau kelas tersebut sehingga Anda tidak akan mendapati dokumen kosong.'
  },
  {
    q: 'Apakah jika saya mereset plotting meja siswa di Exam Center, data jadwal dan penugasan pengawas akan terhapus?',
    a: 'Tidak terhapus. Reset alokasi meja siswa hanya mengosongkan penempatan nomor kursi siswa pada tabel exam_event_allocations. Data jadwal mata pelajaran, bank soal, dan penugasan guru pengawas pada tabel exam_schedule_rooms tetap tersimpan dengan aman.'
  },
  {
    q: 'Apa fungsi durasi minimal pengerjaan pada jadwal ujian?',
    a: 'Durasi minimal (default 35 menit) berfungsi mengunci tombol "Selesai Ujian" pada antarmuka CBT siswa. Siswa tidak diizinkan mengumpulkan lembar jawaban secara terburu-buru sebelum durasi minimal tercapai demi menjaga mutu dan ketertiban pengerjaan soal.'
  },
  {
    q: 'Bagaimana cara kerja plotting silang rombel (interleaved)?',
    a: 'Algoritma sistem menyusun antrean siswa secara bergantian antarkelas (contoh: 1 siswa Kelas 7, 1 siswa Kelas 8, 1 siswa Kelas 9, dst.) lalu mengisi kursi ruang laboratorium secara berurutan, sehingga siswa dalam satu kelas tidak duduk bersebelahan di dalam ruang ujian.'
  },
  {
    q: 'Bagaimana cara menugaskan satu guru pengawas untuk beberapa ruang atau sesi sekaligus?',
    a: 'Buka menu Pusat Ujian, masuk ke detail event, lalu buka tab "Pengawas". Centang kotak baris (checkbox) pada penugasan ruang/sesi yang diinginkan, lalu gunakan tombol "Tugaskan Pengawas" di pojok kanan atas untuk penugasan massal (batch assign) dalam sekali aksi.'
  },
  {
    q: 'Mengapa nama guru atau rombel tidak muncul saat saya ingin membuat kursus?',
    a: 'Nama guru hanya muncul jika akun guru tersebut telah didaftarkan di menu Pengguna dengan peran Guru. Nama rombel hanya muncul jika rombel telah dibuat di menu Struktur Akademik pada Tahun Ajaran dan Semester yang berstatus Aktif.'
  },
  {
    q: 'Apa perbedaan mendasar antara Bank Soal dan Kuis?',
    a: 'Bank Soal adalah repositori atau gudang naskah butir soal (satu tempat untuk menyimpan ratusan soal). Kuis adalah kegiatan ujian nyata di dalam kursus yang memiliki durasi waktu, batas pengerjaan, dan diikuti oleh siswa di rombel tertentu dengan mengambil soal dari Bank Soal.'
  },
  {
    q: 'Bagaimana cara menulis soal dengan rumus matematika, fisika, atau kimia?',
    a: 'Apit rumus menggunakan tanda dollar ($). Contohnya: ketik $f(x) = ax^2 + bx + c$ untuk rumus sebaris (inline), atau gunakan blok $$...$$ untuk rumus tengah yang terisolasi. Anda juga dapat menggunakan tombol pintasan rumus KaTeX di toolbar editor.'
  },
  {
    q: 'Bagaimana cara menulis soal bahasa Arab atau ayat Al-Quran?',
    a: 'Anda cukup mengetik atau menempelkan (copy-paste) teks Arab secara langsung. Sistem secara otomatis mengenali aksara Arab, menerapkan font Amiri, mengatur arah teks dari kanan ke kiri (BiDi), dan memperbesar ukuran huruf 1.25x lipat agar harakat jelas terlihat.'
  },
  {
    q: 'Jika sebuah butir soal di Bank Soal diubah atau dihapus, apakah nilai kuis siswa yang sudah selesai akan rusak?',
    a: 'Tidak. Ketika soal ditautkan ke kuis, sistem menyimpan salinan aman (snapshot). Perubahan pada master Bank Soal di kemudian hari tidak akan mengubah naskah atau merusak riwayat jawaban ujian yang telah dikerjakan siswa.'
  },
  {
    q: 'Mengapa sistem menolak saat administrator mencoba menghapus rombel kelas?',
    a: 'Sistem menerapkan perlindungan integritas data siswa. Rombel yang masih menampung siswa aktif tidak boleh dihapus agar riwayat belajar siswa tidak hilang. Pindahkan atau keluarkan siswa dari rombel terlebih dahulu sebelum menghapus rombel tersebut.'
  }
]

// Mesin Pencarian Reaktif Pintar
const queryClean = computed(() => searchQuery.value.toLowerCase().trim())
const hasActiveSearch = computed(() => queryClean.value.length > 0)

const matchString = (str, query) => {
  if (!str) return false
  return String(str).toLowerCase().includes(query)
}

// 1. Filter Modul Sistem
const filteredModules = computed(() => {
  let list = systemModules

  if (activeTab.value === 'admin') {
    list = list.filter(m => m.roleTag.includes('Administrator') || m.roleTag.includes('Admin'))
  } else if (activeTab.value === 'teacher') {
    list = list.filter(m => m.roleTag.includes('Guru'))
  }

  const q = queryClean.value
  if (!q) return list

  return list.filter(m =>
    matchString(m.title, q) ||
    matchString(m.summary, q) ||
    matchString(m.purpose, q) ||
    matchString(m.prerequisites, q) ||
    matchString(m.roleTag, q) ||
    m.workflowSteps.some(s => matchString(s.title, q) || matchString(s.desc, q)) ||
    m.rules.some(r => matchString(r, q))
  )
})

// 2. Filter Rantai Dependensi (Pipeline Stages)
const filteredPipelineStages = computed(() => {
  const q = queryClean.value
  if (!q) return pipelineStages
  return pipelineStages.filter(s =>
    matchString(s.name, q) ||
    matchString(s.subtext, q) ||
    matchString(s.desc, q) ||
    matchString(s.module, q)
  )
})

// 3. Filter Checklist Administrator
const filteredAdminChecklist = computed(() => {
  const q = queryClean.value
  if (!q) return adminChecklist
  return adminChecklist.filter(item =>
    matchString(item.title, q) ||
    matchString(item.desc, q) ||
    matchString(item.actionLabel, q)
  )
})

// 4. Filter Checklist Guru
const filteredTeacherChecklist = computed(() => {
  const q = queryClean.value
  if (!q) return teacherChecklist
  return teacherChecklist.filter(item =>
    matchString(item.title, q) ||
    matchString(item.desc, q) ||
    matchString(item.actionLabel, q)
  )
})

// 5. Filter Tanya Jawab (FAQ)
const filteredFaqs = computed(() => {
  const q = queryClean.value
  if (!q) return faqs
  return faqs.filter(f =>
    matchString(f.q, q) ||
    matchString(f.a, q)
  )
})

// Total Hitung Hasil Pencarian Menyeluruh
const totalSearchMatches = computed(() => {
  if (!hasActiveSearch.value) return 0
  return (
    filteredModules.value.length +
    filteredPipelineStages.value.length +
    filteredAdminChecklist.value.length +
    filteredTeacherChecklist.value.length +
    filteredFaqs.value.length
  )
})
</script>

<template>
  <component :is="currentLayout">
    <!-- Konten Utama Panduan -->
    <div class="space-y-6">

      <!-- Header Halaman & Kontrol Pencarian -->
      <div class="bg-brand-surface rounded-lg p-5 sm:p-6 border border-brand-border shadow-xs space-y-4">
        <div class="pb-3 border-b border-brand-border/80 space-y-1">
          <h2 class="text-xl sm:text-2xl font-bold text-brand-dark">
            Peta Alur Kerja & Panduan Penggunaan Sistem
          </h2>
          <p class="text-xs sm:text-sm text-brand-muted max-w-3xl leading-relaxed">
            Panduan terstruktur untuk Administrator Sekolah dan Guru Pengampu: mulai dari penyiapan tahun ajaran, manajemen pengguna, pembentukan rombel, penyusunan kursus, bank soal, pelaksanaan ujian sekolah 2.0, hingga studio cetak administrasi resmi.
          </p>
        </div>

        <!-- Bilah Pencarian & Filter Peran -->
        <div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3 pt-1">
          <div class="relative flex-1 max-w-md">
            <Search class="w-4 h-4 text-brand-muted absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
            <input
              v-model="searchQuery"
              type="text"
              placeholder="Cari topik panduan... (contoh: pengawas, kartu, rombel, cetak, meja)"
              class="w-full pl-9 pr-8 py-1.5 rounded-md border border-brand-border bg-white text-xs text-brand-dark focus:outline-none focus:ring-1 focus:ring-brand-primary placeholder:text-brand-muted"
            />
            <button
              v-if="searchQuery"
              type="button"
              @click="searchQuery = ''"
              class="absolute right-2.5 top-1/2 -translate-y-1/2 text-brand-muted hover:text-brand-dark cursor-pointer p-0.5"
              title="Hapus pencarian"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          </div>

          <!-- Segmented Tab Navigation -->
          <div class="flex items-center gap-1 bg-brand-cream/60 p-1 rounded-md border border-brand-border overflow-x-auto text-xs font-semibold">
            <button
              type="button"
              @click="activeTab = 'all'"
              :class="activeTab === 'all' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark'"
              class="px-2.5 py-1 rounded transition-colors cursor-pointer shrink-0"
            >
              Semua Modul
            </button>
            <button
              type="button"
              @click="activeTab = 'pipeline'"
              :class="activeTab === 'pipeline' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark'"
              class="px-2.5 py-1 rounded transition-colors cursor-pointer shrink-0"
            >
              Rantai Dependensi
            </button>
            <button
              type="button"
              @click="activeTab = 'admin'"
              :class="activeTab === 'admin' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark'"
              class="px-2.5 py-1 rounded transition-colors cursor-pointer shrink-0"
            >
              Alur Administrator
            </button>
            <button
              type="button"
              @click="activeTab = 'teacher'"
              :class="activeTab === 'teacher' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark'"
              class="px-2.5 py-1 rounded transition-colors cursor-pointer shrink-0"
            >
              Alur Guru
            </button>
            <button
              type="button"
              @click="activeTab = 'faq'"
              :class="activeTab === 'faq' ? 'bg-brand-primary text-white shadow-xs' : 'text-brand-muted hover:text-brand-dark'"
              class="px-2.5 py-1 rounded transition-colors cursor-pointer shrink-0"
            >
              Tanya Jawab (FAQ)
            </button>
          </div>
        </div>

        <!-- Banner Indikator Hasil Pencarian Reaktif -->
        <div
          v-if="hasActiveSearch"
          class="p-3 rounded-lg bg-brand-cream border border-brand-border flex flex-col sm:flex-row sm:items-center justify-between gap-2 text-xs"
        >
          <div class="flex items-center gap-2 text-brand-dark">
            <Search class="w-4 h-4 text-brand-primary shrink-0" />
            <span>
              Hasil pencarian untuk <strong class="text-brand-primary">"{{ searchQuery }}"</strong>:
              <span class="font-bold ml-1">{{ totalSearchMatches }} topik ditemukan</span>
              <span class="text-brand-muted text-[11px] ml-1">
                ({{ filteredModules.length }} modul, {{ filteredPipelineStages.length }} alur, {{ filteredAdminChecklist.length + filteredTeacherChecklist.length }} langkah kerja, {{ filteredFaqs.length }} FAQ)
              </span>
            </span>
          </div>
          <button
            type="button"
            @click="searchQuery = ''"
            class="px-2.5 py-1 text-xs rounded bg-white border border-brand-border text-brand-dark hover:bg-stone-100 font-semibold cursor-pointer shrink-0 self-start sm:self-auto transition-colors"
          >
            Reset Pencarian
          </button>
        </div>

        <!-- Empty State Bila Tidak Ada Hasil Pencarian Sama Sekali -->
        <div
          v-if="hasActiveSearch && totalSearchMatches === 0"
          class="p-8 text-center text-xs text-brand-muted bg-white rounded-lg border border-brand-border space-y-2"
        >
          <HelpCircle class="w-8 h-8 text-brand-muted mx-auto" />
          <p class="font-bold text-brand-dark text-sm">Tidak ditemukan topik panduan untuk "{{ searchQuery }}"</p>
          <p class="max-w-md mx-auto text-brand-muted">
            Silakan coba kata kunci lain seperti: <strong>pengawas</strong>, <strong>kartu</strong>, <strong>cetak</strong>, <strong>meja</strong>, <strong>rombel</strong>, <strong>jadwal</strong>, <strong>katex</strong>, atau <strong>arab</strong>.
          </p>
        </div>
      </div>

      <!-- BAGIAN 1: RANTAI DEPENDENSI DATA (PIPELINE VISUAL) -->
      <div
        v-if="(activeTab === 'all' || activeTab === 'pipeline') && (!hasActiveSearch || filteredPipelineStages.length > 0)"
        class="bg-brand-surface rounded-lg p-5 sm:p-6 border border-brand-border shadow-xs space-y-5"
      >
        <div class="flex items-start justify-between gap-4">
          <div>
            <h3 class="text-sm sm:text-base font-bold text-brand-dark flex items-center gap-2">
              <Layers class="w-4 h-4 text-brand-primary" />
              <span>Hierarki & Rantai Dependensi Alur Sistem</span>
            </h3>
            <p class="text-xs text-brand-muted mt-1 leading-relaxed">
              Sistem bekerja berurutan dari Tahap 1 ke Tahap 7. Setiap tahap membutuhkan data dari tahap sebelumnya agar keterhubungan data sekolah terjaga utuh.
            </p>
          </div>
          <span class="text-[11px] font-bold px-2.5 py-1 rounded bg-brand-cream border border-brand-border text-brand-dark shrink-0">
            {{ filteredPipelineStages.length }} Tahap
          </span>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-7 gap-3 relative">
          <div
            v-for="stage in filteredPipelineStages"
            :key="stage.step"
            class="p-3.5 rounded-lg border border-brand-border bg-white flex flex-col justify-between gap-3 hover:border-brand-primary/60 transition-colors shadow-2xs"
          >
            <div>
              <div class="flex items-center justify-between mb-2">
                <span class="w-6 h-6 rounded-full bg-brand-cream border border-brand-border font-bold text-xs text-brand-primary flex items-center justify-center">
                  {{ stage.step }}
                </span>
                <span class="text-[10px] font-semibold text-brand-muted uppercase tracking-wider">
                  Tahap {{ stage.step }}
                </span>
              </div>
              <h4 class="font-bold text-xs text-brand-dark leading-snug">{{ stage.name }}</h4>
              <p class="text-[11px] font-semibold text-brand-primary mt-0.5">{{ stage.subtext }}</p>
              <p class="text-[11px] text-brand-muted mt-2 leading-relaxed">
                {{ stage.desc }}
              </p>
            </div>

            <div class="pt-2 border-t border-brand-border/60">
              <router-link
                v-if="isSuperAdmin"
                :to="stage.link"
                class="inline-flex items-center gap-1 text-[11px] font-semibold text-brand-primary hover:underline"
              >
                <span>Buka {{ stage.module }}</span>
                <ChevronRight class="w-3 h-3" />
              </router-link>
              <span v-else class="text-[11px] font-medium text-brand-muted">
                Modul: {{ stage.module }}
              </span>
            </div>
          </div>
        </div>

        <div class="p-3.5 rounded-lg bg-amber-50/70 border border-amber-200 text-xs text-amber-900 leading-relaxed">
          <strong class="font-semibold">Mengapa Urutan Ini Penting?</strong>
          Anda tidak dapat membuat rombel kelas jika Tahun Ajaran belum diaktifkan. Anda tidak dapat membuat kursus jika rombel belum ada. Anda tidak dapat menyusun jadwal ujian jika Bank Soal belum siap, dan dokumen administrasi hanya dapat dicetak setelah meja siswa dan pengawas selesai diplot.
        </div>
      </div>

      <!-- BAGIAN 2: CHECKLIST PERAN ADMINISTRATOR -->
      <div
        v-if="(activeTab === 'all' || activeTab === 'admin') && (!hasActiveSearch || filteredAdminChecklist.length > 0)"
        class="bg-brand-surface rounded-lg p-5 sm:p-6 border border-brand-border shadow-xs space-y-4"
      >
        <div class="flex items-start justify-between gap-4">
          <div>
            <h3 class="text-sm sm:text-base font-bold text-brand-dark flex items-center gap-2">
              <CheckCircle2 class="w-4 h-4 text-blue-700" />
              <span>Panduan Cepat: 7 Langkah Praktis Administrator Sekolah</span>
            </h3>
            <p class="text-xs text-brand-muted mt-1 leading-relaxed">
              Ikuti urutan langkah kerja ini saat menyiapkan data sekolah dan operasional ujian:
            </p>
          </div>
          <span class="text-[10px] font-bold px-2 py-0.5 rounded bg-blue-100 text-blue-800 border border-blue-200 shrink-0">
            Peran: Super Admin
          </span>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3.5">
          <div
            v-for="item in filteredAdminChecklist"
            :key="item.step"
            class="p-4 rounded-lg border border-brand-border bg-white flex flex-col justify-between gap-3 shadow-2xs"
          >
            <div>
              <div class="flex items-center gap-2 mb-1.5">
                <span class="w-5 h-5 rounded-full bg-blue-100 text-blue-800 font-bold text-xs flex items-center justify-center shrink-0">
                  {{ item.step }}
                </span>
                <h4 class="font-bold text-xs text-brand-dark">{{ item.title }}</h4>
              </div>
              <p class="text-xs text-brand-muted leading-relaxed">
                {{ item.desc }}
              </p>
            </div>

            <div v-if="isSuperAdmin" class="pt-2 border-t border-brand-border/60">
              <router-link
                :to="item.to"
                class="inline-flex items-center gap-1.5 text-xs font-semibold text-brand-primary hover:underline cursor-pointer"
              >
                <span>{{ item.actionLabel }}</span>
                <ArrowRight class="w-3.5 h-3.5" />
              </router-link>
            </div>
          </div>
        </div>
      </div>

      <!-- BAGIAN 3: CHECKLIST PERAN GURU PENGAMPU -->
      <div
        v-if="(activeTab === 'all' || activeTab === 'teacher') && (!hasActiveSearch || filteredTeacherChecklist.length > 0)"
        class="bg-brand-surface rounded-lg p-5 sm:p-6 border border-brand-border shadow-xs space-y-4"
      >
        <div class="flex items-start justify-between gap-4">
          <div>
            <h3 class="text-sm sm:text-base font-bold text-brand-dark flex items-center gap-2">
              <BookOpen class="w-4 h-4 text-emerald-700" />
              <span>Panduan Cepat: 5 Langkah Praktis untuk Guru Pengampu</span>
            </h3>
            <p class="text-xs text-brand-muted mt-1 leading-relaxed">
              Panduan bagi Bapak/Ibu Guru untuk mengelola bahan ajar, asesmen kelas, hingga pengawasan ujian sekolah:
            </p>
          </div>
          <span class="text-[10px] font-bold px-2 py-0.5 rounded bg-emerald-100 text-emerald-800 border border-emerald-200 shrink-0">
            Peran: Guru Pengampu
          </span>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5 gap-3.5">
          <div
            v-for="item in filteredTeacherChecklist"
            :key="item.step"
            class="p-4 rounded-lg border border-brand-border bg-white flex flex-col justify-between gap-3 shadow-2xs"
          >
            <div>
              <div class="flex items-center gap-2 mb-1.5">
                <span class="w-5 h-5 rounded-full bg-emerald-100 text-emerald-800 font-bold text-xs flex items-center justify-center shrink-0">
                  {{ item.step }}
                </span>
                <h4 class="font-bold text-xs text-brand-dark">{{ item.title }}</h4>
              </div>
              <p class="text-xs text-brand-muted leading-relaxed">
                {{ item.desc }}
              </p>
            </div>

            <div class="pt-2 border-t border-brand-border/60">
              <router-link
                v-if="isSuperAdmin"
                :to="item.to"
                class="inline-flex items-center gap-1.5 text-xs font-semibold text-brand-primary hover:underline cursor-pointer"
              >
                <span>{{ item.actionLabel }}</span>
                <ArrowRight class="w-3.5 h-3.5" />
              </router-link>
              <span v-else class="text-[11px] text-brand-muted font-medium">
                Dapat diakses di menu kursus
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- BAGIAN 4: RINCIAN PANDUAN LENGKAP PER MODUL SISTEM -->
      <div
        v-if="(activeTab === 'all' || activeTab === 'admin' || activeTab === 'teacher') && (!hasActiveSearch || filteredModules.length > 0)"
        class="space-y-4"
      >
        <div class="flex items-center justify-between pb-1 border-b border-brand-border">
          <h3 class="text-sm sm:text-base font-bold text-brand-dark flex items-center gap-2">
            <FileText class="w-4 h-4 text-brand-primary" />
            <span>Rincian Panduan Penggunaan Modul Sistem</span>
          </h3>
          <span class="text-xs text-brand-muted">
            Menampilkan {{ filteredModules.length }} dari {{ systemModules.length }} Modul
          </span>
        </div>

        <div class="space-y-4">
          <div
            v-for="mod in filteredModules"
            :key="mod.id"
            :id="`guide-${mod.id}`"
            class="bg-brand-surface rounded-lg p-5 sm:p-6 border border-brand-border shadow-xs space-y-4"
          >
            <!-- Header Kartu Modul -->
            <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-3 pb-3 border-b border-brand-border/70">
              <div>
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="text-[10px] font-bold text-brand-muted tracking-widest uppercase">Modul {{ mod.number }}</span>
                  <span class="text-[10px] font-bold px-2 py-0.5 rounded border" :class="mod.roleBadgeClass">
                    {{ mod.roleTag }}
                  </span>
                </div>
                <h4 class="text-base font-bold text-brand-dark mt-1">{{ mod.title }}</h4>
                <p class="text-xs text-brand-muted mt-1">{{ mod.summary }}</p>
              </div>

              <div v-if="isSuperAdmin" class="shrink-0">
                <router-link
                  :to="mod.route"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-brand-primary text-white text-xs font-semibold hover:bg-brand-primaryDark transition-colors cursor-pointer shadow-xs"
                >
                  <span>Buka Modul</span>
                  <ArrowRight class="w-3.5 h-3.5" />
                </router-link>
              </div>
            </div>

            <!-- Tujuan & Prasyarat -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
              <div class="p-3 rounded-md bg-brand-cream/30 border border-brand-border/60 space-y-1">
                <span class="font-bold text-brand-dark block">Tujuan & Fungsi:</span>
                <p class="text-brand-muted leading-relaxed">{{ mod.purpose }}</p>
              </div>
              <div class="p-3 rounded-md bg-brand-cream/30 border border-brand-border/60 space-y-1">
                <span class="font-bold text-brand-dark block">Prasyarat Sebelum Mengisi:</span>
                <p class="text-brand-muted leading-relaxed">{{ mod.prerequisites }}</p>
              </div>
            </div>

            <!-- Langkah demi Langkah -->
            <div class="space-y-2">
              <span class="text-xs font-bold text-brand-dark uppercase tracking-wider block">
                Langkah Alur Operasional:
              </span>
              <div class="grid grid-cols-1 md:grid-cols-3 gap-2.5">
                <div
                  v-for="(st, sIdx) in mod.workflowSteps"
                  :key="sIdx"
                  class="p-3 rounded-md border border-brand-border bg-white space-y-1"
                >
                  <div class="flex items-center gap-2">
                    <span class="w-4 h-4 rounded-full bg-brand-sand text-brand-dark font-bold text-[10px] flex items-center justify-center shrink-0">
                      {{ sIdx + 1 }}
                    </span>
                    <h5 class="font-bold text-xs text-brand-dark">{{ st.title }}</h5>
                  </div>
                  <p class="text-[11px] text-brand-muted leading-relaxed pl-6">
                    {{ st.desc }}
                  </p>
                </div>
              </div>
            </div>

            <!-- Aturan Penting Sistem -->
            <div class="p-3 rounded-md bg-stone-50 border border-stone-200 text-xs space-y-1.5">
              <span class="font-bold text-stone-900 block">
                Aturan & Kebijakan Sistem yang Perlu Diperhatikan:
              </span>
              <ul class="space-y-1 text-stone-700 pl-5 list-disc text-[11px] leading-relaxed">
                <li v-for="(rule, rIdx) in mod.rules" :key="rIdx">
                  {{ rule }}
                </li>
              </ul>
            </div>
          </div>
        </div>
      </div>

      <!-- BAGIAN 5: TANYA JAWAB OPERASIONAL (FAQ) -->
      <div
        v-if="(activeTab === 'all' || activeTab === 'faq') && (!hasActiveSearch || filteredFaqs.length > 0)"
        class="bg-brand-surface rounded-lg p-5 sm:p-6 border border-brand-border shadow-xs space-y-4"
      >
        <div class="flex items-start justify-between gap-4">
          <div>
            <h3 class="text-sm sm:text-base font-bold text-brand-dark flex items-center gap-2">
              <HelpCircle class="w-4 h-4 text-brand-primary" />
              <span>Tanya Jawab & Pemecahan Kendala Operasional (FAQ)</span>
            </h3>
            <p class="text-xs text-brand-muted mt-1 leading-relaxed">
              Jawaban ringkas dan lugas untuk pertanyaan yang sering muncul seputar operasional sekolah dan ujian:
            </p>
          </div>
          <span class="text-xs font-semibold text-brand-muted shrink-0">
            {{ filteredFaqs.length }} Tanya Jawab
          </span>
        </div>

        <div class="divide-y divide-brand-border/70">
          <div
            v-for="(faq, fIdx) in filteredFaqs"
            :key="fIdx"
            class="py-3.5 first:pt-1 last:pb-1 space-y-1.5"
          >
            <h4 class="text-xs sm:text-sm font-bold text-brand-dark flex items-start gap-2">
              <span class="w-4 h-4 rounded-full bg-brand-sand text-brand-dark font-bold text-[10px] flex items-center justify-center shrink-0 mt-0.5">
                Q
              </span>
              <span>{{ faq.q }}</span>
            </h4>
            <p class="text-xs text-brand-muted leading-relaxed pl-6">
              {{ faq.a }}
            </p>
          </div>
        </div>
      </div>

      <!-- Footer Info -->
      <div class="text-center py-4 border-t border-brand-border/70 text-xs text-brand-muted space-y-1">
        <p class="font-semibold text-brand-dark">LMSchool - Sistem Pembelajaran & Manajemen Evaluasi Sekolah Terpadu</p>
        <p class="text-[11px]">Dokumentasi operasional diperbarui secara berkala sesuai dengan kapabilitas modul aktif.</p>
      </div>

    </div>

  </component>
</template>
