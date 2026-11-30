# System Flow — CBT School Exam Center

Alur operasional yang benar-benar terpasang di kode saat ini. Semua endpoint
berada di bawah prefix `/api/v1`.

## 1. Alur persiapan ujian (admin/panitia)

```mermaid
flowchart LR
    A[Tahun ajaran & semester aktif] --> B[Rombel + siswa + guru]
    B --> C[Mata pelajaran & bank soal]
    C --> D[Event ujian]
    D --> E[Ruang & sesi]
    E --> F[Plotting kursi silang rombel]
    F --> G[Jadwal mapel + bank soal + durasi minimal]
    G --> H[Penugasan pengawas]
    H --> I[Cetak kartu, label, presensi]
```

Titik penting:
- Plotting menghasilkan baris di `exam_event_allocations` (satu kursi per siswa per event).
- Jadwal menyimpan `min_duration_minutes` sebagai pengunci submit (default skema 35; jadwal aktif 5 menit).
- Pengawas dan token ruang disimpan di `exam_schedule_rooms`.

## 2. Alur hari-H (proktor)

```mermaid
sequenceDiagram
    participant P as Proktor
    participant B as Backend
    participant S as Siswa
    P->>B: Buka konsol proktor (jadwal + ruang)
    P->>B: Rilis token ruang
    B->>B: is_token_released = 1, token_released_at = NOW
    S->>B: GET /exam-center/student/active-exams
    S->>B: POST /exam-center/student/schedules/{id}/enter (token + perangkat)
    B->>S: attemptId + token sesi perangkat
```

## 3. Alur pengerjaan siswa

```mermaid
flowchart TD
    A[Masuk ujian dengan token] --> B[GET /student/attempts/{id}/sheet]
    B --> C[Naskah diacak deterministik per attempt]
    C --> D[Timer zero-write di klien]
    D --> E[Jawab soal → localStorage cbt_exam_answers_${attemptId}]
    E --> F[Debounce 4 dtk → POST sync-batch]
    F --> G[Sync periodik jitter 35–45 dtk]
    G --> H{Koneksi putus / fullscreen keluar?}
    H -- ya --> I[attempt_status = locked_disconnect + heartbeat]
    I --> J[Perangkat dibuka kembali oleh proktor]
    J --> D
    H -- tidak --> K{Submit}
    K --> L[POST /student/attempts/{id}/finish (single-flight)]
    L --> M[Skor PG otomatis; esai menunggu koreksi]
```

Karakteristik yang sudah terpasang:
- Pengacakan butir dan opsi memakai hash CRC32 deterministik → sibling attempt
  tetap konsisten walaupun halaman di-refresh.
- Penyimpanan jawaban lokal dipakai untuk bertahan dari putusnya jaringan;
  cache dihapus hanya setelah server merespons 200.
- Anti-cheat: fullscreen, blur/visibility change, device fingerprint,
  `device_session_token`, dan status `locked_disconnect`.

## 4. Alur penilaian & penerbitan

```mermaid
flowchart LR
    A[Attempt submitted] --> B[Skor PG otomatis]
    B --> C[Guru koreksi esai]
    C --> D[raw_score → final_score → is_passed]
    D --> E[Rekap nilai per jadwal]
    E --> F[BAP digital + cetak administrasi]
    F --> G[Event ditutup / diarsipkan]
```

- `passing_grade`, `mc_weight`, dan `essay_weight` berasal dari `exam_schedules`.
- Rekap ditandai dengan `is_grades_recapitulated` + `grades_recapitulated_at`.
- Ticker backend setiap **30 detik** memanggil auto-close untuk jadwal/ruang yang
  sudah melewati batas waktu.

## 5. Endpoint utama (ringkasan)

| Grup | Contoh path | Peran |
|---|---|---|
| Auth | `POST /auth/login`, `GET /auth/me`, `POST /auth/logout` | semua |
| Users | `GET/POST/PUT/DELETE /users`, `POST /users/import` | admin |
| Academic | `/academic/years`, `/semesters`, `/classes`, `/subjects`, `/departments` | admin/guru |
| Question bank | `/question-banks`, `/questions`, `/question-banks/{id}/import/*`, `/export` | admin/guru |
| Upload | `/uploads/images`, `/uploads/audio`, `/uploads/file` | admin/guru |
| Exam center | `/exam-center/rooms`, `/sessions`, `/events`, `/schedules`, `/allocations`, `/proctor`, `/monitoring`, `/print`, `/grading`, `/recap` | admin/proktor |
| Portal siswa | `/exam-center/student/active-exams`, `/student/schedules/{id}/enter`, `/student/attempts/{id}/{sheet,sync-batch,finish,lock-violation}` | siswa |
| Settings | `GET/PUT /settings` | admin |
| Sistem | `GET /health`, `GET /` | publik |

±109 endpoint terdaftar di `backend/cmd/server/main.go`.

## 6. Status transisi yang perlu diwaspadai

- Submit sudah transaksional/idempoten dan `sync_version` sudah diverifikasi
  dengan HTTP 409 + snapshot terbaru (lihat `docs/ROADMAP_CBT.md` P0). Uji 100
  submit serentak lulus, tetapi alur di atas **belum dinyatakan aman untuk 300
  siswa** sampai stress test VPS dijalankan.
- Route masih menyebut role `academic_admin`/`admin` di beberapa tempat, padahal
  seed hanya membuat 3 role.
- Token JWT memakai issuer `cbt-platform` dan `APP_SECRET` dari `.env`; perubahan
  secret akan menginvalidasi semua token aktif.
