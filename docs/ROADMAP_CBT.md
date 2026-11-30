# Roadmap — CBT School Exam Center

Status dirangkum pada **2026-11-30** dari kode, skema, database aktual, dan Git.
Branch kerja: `feature/cbt-sqlite-overhaul` (belum di-merge ke `master`).

## 1. Riwayat dua generasi

| Generasi | Commit/branch | Karakter |
|---|---|---|
| 1 — LMS | `master` @ `37c132c` | Monolitik PostgreSQL; Course, Lesson, Assignment, Quiz, Gradebook, Parent |
| 2 — CBT | `feature/cbt-sqlite-overhaul` @ `28f10c2` + 6 commit cleanup | Pure CBT/SQLite; 22 tabel; UI dan API CBT |

Commit cleanup yang sudah masuk Branch:
- `08f5d08` — pengamanan working tree sebelum cleanup
- `66a27c1` — hapus `scratch/`, aset LMS, artifact dev, 450 upload 0-byte
- `e0a32e1` — hapus DTO/API LMS mati, config & helper seeder tak terpakai
- `ad5032c` — rebranding `lms_*` → `cbt_*`, `APP_SECRET` wajib, panduan ditulis ulang
- `52fdfd1` — arsip dokumen LMS, 4 dokumen CBT aktif, koreksi masterplan
- (langkah 6) — perbaikan & pengaman smoke test, koreksi dokumentasi

## 2. Status fase masterplan

| Fase | Status | Bukti |
|---|---|---|
| 0 — Backup & VCS | **Selesai** | `Lms_backup_pre_cleanup.zip` (56 MB), git aktif, baseline `37c132c` |
| 1 — Engine SQLite | **Selesai** | `modernc.org/sqlite`, WAL, dual-pool, seeder `--fresh` |
| 2 — Backend core | **Sebagian** | Modul LMS hilang; submit transaksional/idempoten dan `sync_version` sudah diverifikasi |
| 3 — Frontend | **Sebagian** | Rute LMS hilang; retry submit, recovery jawaban lokal, grace WiFi, dan indikator sync sudah; workspace masih monolitik & KaTeX tanpa cache |
| 4 — Testing | **Sebagian** | 10 unit test + 1 smoke test; stress submit 100 attempt dan uji konkurensi `sync_version` lulus (0 `SQLITE_BUSY`), target 300 belum |

## 3. Utang teknis prioritas

### P0 — sebelum produksi / ujian serentak
1. ~~**Transaksi submit ujian.**~~ **Selesai.** `FinishStudentExam` memakai satu
   transaksi dengan klaim atomik `UPDATE ... RETURNING`, retry idempoten (200 +
   nilai tersimpan), penutupan jadwal/event di transaksi yang sama, guard agar
   sync terlambat tidak menimpa nilai, serta finalisasi otomatis jika pengawas
   menutup ruangan lebih awal (cache klien baru dihapus setelah submit sukses).
   Uji konkurensi 100 submit lulus.
2. ~~**Verifikasi `sync_version`.**~~ **Selesai.** `SyncStudentAnswersBatch`
   menerima `expected_sync_version`, memakai `UPDATE ... AND sync_version = $5
   RETURNING sync_version`, dan mengembalikan HTTP 409 + snapshot terbaru
   (`saved_answers`, `remaining_seconds`) saat versi lawas datang. Klien
   me-rebase dengan jawaban lokal yang lebih baru lalu mengirim ulang snapshot.
   Sinyal lock/polling dengan `answers` kosong tidak menaikkan versi.

   **Toleransi WiFi.** Klien memberi grace 12 detik sebelum sesi ditandai
   `locked_disconnect`; jika koneksi pulih dalam grace, kunci dibatalkan. Saat
   laporan kunci gagal karena WiFi putus, pengiriman diulang setelah koneksi
   pulih. Pengawas bisa membuka semua kunci ruangan sekaligus lewat tombol
   **Buka Kunci Semua** (`POST /proctor/attempts/bulk-unlock`, maks. 200 attempt).
   Indikator sinkronisasi kini membedakan `Tersimpan`, `Sinkron...`, `Gagal Kirim`,
   dan `Lokal`, serta menampilkan sisa grace di banner offline.
3. **Role tidak konsisten.** Beberapa rute memakai `academic_admin`/`admin`,
   sementara seed hanya membuat `super_admin`, `teacher`, `student` → risiko 403.
   Putihkan satu daftar peran dan samakan di route + seeder.
4. **Kredensial & secret.** `APP_SECRET` sudah wajib, tetapi template CSV masih
   memuat `Siswa2026!`/`Guru2026!` dan seeder memakai `Admin123!`. Jadikan
   konfigurabel, paksa ganti saat first-login.
5. **CORS & logout.** `AllowedOrigins: ["*"]` dan logout bersifat stateless;
   token tetap valid sampai expired. Batasi origin dan simpan deny-list token
   atau Short lived token + refresh.

### P1 — kualitas & perawatan
6. **Dekomposisi workspace siswa.** `StudentExamWorkspaceView.vue` ±2.075 baris
   dengan ±7 interval. Pindahkan ke composables dengan cleanup `onUnmounted`.
7. **Cache KaTeX.** `mathRenderer.js` mem-parsing ulang rumus pada tiap pindah
   soal. Tambahkan LRU cache `Map` dengan batas ukuran.
8. **`resolveStudentID`.** Validasi `GetStudentProfileIDByUserID` diulang 4× di
   handler exam center; satukan helper.
9. **Hapus bypass teacher.** `middleware/auth.go` masih meloloskan
   `academic.view`/`cbt.view` untuk guru. Perbaiki data permission, lalu hapus bypass.
10. **Bug dashboard.** `dashboard_repository.go:80-81` mengisi
    `stats.TotalDepartments` dari `COUNT(question_banks)`.
11. **Kebijakan hapus pengguna.**Samakan hard delete vs `users.deleted_at`
    (lihat `docs/DATABASE_CBT.md` bagian 6).

### P2 — pengujian
12. Unit test untuk penghitungan skor PG, bobot esai, dan parsing OMML→LaTeX.
13. **Stress test 300 siswa** (goroutine) yang membuktikan tidak ada
    `database is locked` saat submit serentak dalam 1 detik. Stress 100 attempt
    sudah terpasang di `internal/repository/finish_exam_test.go` (0 `SQLITE_BUSY`,
    ~60 ms di mesin lokal); target 300 masih perlu dijalankan di VPS.
14. Regresi Otomatis: smoke test `backend/cmd/test_cbt_flow` **mengubah DB**,
    kini mensyaratkan flag `--allow-mutate` dan sebaiknya dijalankan pada salinan
    DB. Utilitas ini bisa dipindah ke `backend/cmd/smoke_test/` dan dijalankan di
    CI dengan DB sementara.

### P3 — kerapian akhir
15. Satukan narasi dokumentasi: arsip LMS di `docs/archive/`, 4 dokumen CBT aktif,
    dan koreksi masterplan (22 tabel, status fase).
16. Rename folder root `Lms` → `CBT` — **selesai** (tautan absolut di masterplan
    lebih dulu diganti ke tautan relatif, rename dilakukan paling terakhir).
17. Build ulang binary `.exe` setelah perubahan module `cbt-backend` (binary lama
    berpotensi stale).

## 4. Definition of done untuk Hari-H ujian

- [ ] Submit 300 attempt serentak: 0 `SQLITE_BUSY`, 0 duplikat skor.
- [x] Sinkronisasi jawaban menolak versi lawas (`sync_version`) dengan HTTP 409 + snapshot terbaru.
- [ ] Semua endpoint bisa diakses oleh 3 role yang benar-benar ada.
- [ ] `APP_SECRET`, password admin, dan password CSV tidak memakai nilai bawaan.
- [ ] 66 gambar soal dirujuk dan semua file hadir.
- [ ] Backup baseline + commit bersih sebelum deploy.
