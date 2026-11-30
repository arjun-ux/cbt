# Arsip Dokumentasi Generasi Pertama (LMS/PostgreSQL)

Direktori ini berisi dokumentasi **generasi pertama** proyek, ketika produk masih berupa
LMS monolitik berbasis PostgreSQL (Course, Lesson, Assignment, Quiz, Gradebook,
Attendance, Promotion Engine, peran Parent).

## Status

**Arsip historis — bukan dokumentasi produk aktif.** Seluruh konten di sini
tidak menggambarkan basis data, rute, atau antarmuka yang berjalan saat ini.

| Berkas | Asal | Keterangan |
|---|---|---|
| `LMS-PRD-DB-ARCHITECTURE.md` | root proyek | PRD + arsitektur DB LMS/PostgreSQL, termasuk Exam Center sebagai sub-sistem |
| `ROADMAP.md` | `docs/ROADMAP.md` | Roadmap pengembangan LMS (termasuk rencana kursus/materi/kuis) |
| `DATABASE.md` | `docs/DATABASE.md` | Skema LMS lama; konflik dengan kebijakan `users.deleted_at` di skema CBT |
| `SYSTEM_FLOW.md` | `docs/SYSTEM_FLOW.md` | Alur LMS lama; sebagian alur intake ujian sudah diadopsi CBT |

## Dokumentasi aktif

- `docs/PRD_CBT.md` — ruang lingkup produk CBT
- `docs/DATABASE_CBT.md` — skema SQLite 22 tabel
- `docs/ROADMAP_CBT.md` — status dan utang teknis
- `docs/SYSTEM_FLOW_CBT.md` — alur operasional ujian
- `CBT_OVERHAUL_MASTERPLAN.md` — catatan perombakan generasi kedua (dengan koreksi status)
