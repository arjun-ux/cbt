package repository

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cbt-backend/internal/database"
	"cbt-backend/internal/models"
)

func setupMultiSessionFixture(t *testing.T) (*database.DB, *ExamCenterRepository) {
	t.Helper()

	db, err := database.NewSQLiteDB(filepath.Join(t.TempDir(), "multi_session.db"))
	if err != nil {
		t.Fatalf("buka database uji: %v", err)
	}
	t.Cleanup(db.Close)

	ctx := context.Background()
	schema, err := os.ReadFile(finishTestSchemaPath)
	if err != nil {
		t.Fatalf("baca schema: %v", err)
	}
	for _, stmt := range strings.Split(string(schema), ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(ctx, stmt); err != nil {
			t.Fatalf("jalankan schema: %v\n%s", err, stmt)
		}
	}

	return db, NewExamCenterRepository(db)
}

func TestMultiSessionSameRoomRemainsOpenForSession2AndSyncsReallocation(t *testing.T) {
	ctx := context.Background()
	db, repo := setupMultiSessionFixture(t)

	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, query, args...); err != nil {
			t.Fatalf("seed database: %v\n%s", err, query)
		}
	}

	now := time.Now()
	today := now.Format("2006-01-02")
	// Sesi 1 sudah lewat 10 menit; Sesi 2 sedang aktif hingga +90 menit (batas hari agar aman di ujung hari)
	s1Start := now.Add(-70 * time.Minute).Format("15:04")
	s1End := now.Add(-10 * time.Minute).Format("15:04")
	s2Start := now.Add(-5 * time.Minute).Format("15:04")
	s2EndTime := now.Add(90 * time.Minute)
	if s2EndTime.Format("2006-01-02") != today {
		s2EndTime = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 0, 0, time.Local)
	}
	s2End := s2EndTime.Format("15:04")
	if now.Hour() == 0 && now.Minute() < 70 {
		// Jika test dijalankan tepat setelah tengah malam, pakai jam statis aman untuk memisahkan sesi selesai vs aktif
		s1Start = "00:00"
		s1End = "00:01"
		s2Start = "00:02"
		s2End = "23:59"
	}

	mustExec(`INSERT INTO academic_years (id, name, start_date, end_date, is_active) VALUES (?, ?, ?, ?, 1)`,
		"ay1", "2026/2027", "2026-01-01", "2026-12-31")
	mustExec(`INSERT INTO semesters (id, academic_year_id, name, start_date, end_date, is_active) VALUES (?, ?, ?, ?, ?, 1)`,
		"sem1", "ay1", "Ganjil", "2026-01-01", "2026-06-30")
	mustExec(`INSERT INTO classes (id, semester_id, name, grade_level) VALUES (?, ?, ?, ?)`,
		"cls8", "sem1", "8A", 8)
	mustExec(`INSERT INTO subjects (id, code, name) VALUES (?, ?, ?)`, "sub1", "MTK", "Matematika")
	mustExec(`INSERT INTO question_banks (id, subject_id, title, mc_weight, essay_weight, status) VALUES (?, ?, ?, ?, ?, ?)`,
		"qb1", "sub1", "Bank MTK 8", 100.0, 0.0, "rilis")
	mustExec(`INSERT INTO questions (id, bank_id, type, prompt, options) VALUES (?, ?, ?, ?, ?)`,
		"q1", "qb1", "multiple_choice", "2+2=?", `[{"key":"A","text":"4","is_correct":true}]`)

	mustExec(`INSERT INTO exam_rooms (id, name, room_code, capacity) VALUES (?, ?, ?, ?)`,
		"room1", "Lab Komputer 1", "LAB1", 40)
	mustExec(`INSERT INTO exam_sessions (id, name, session_code, start_time, end_time) VALUES (?, ?, ?, ?, ?)`,
		"ses1", "Sesi 1", "S1", s1Start, s1End)
	mustExec(`INSERT INTO exam_sessions (id, name, session_code, start_time, end_time) VALUES (?, ?, ?, ?, ?)`,
		"ses2", "Sesi 2", "S2", s2Start, s2End)

	mustExec(`INSERT INTO exam_events (id, academic_year_id, semester_id, title, exam_type, start_date, end_date, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"evt1", "ay1", "sem1", "PAS Matematika", "pas", today, today, "ongoing")

	// Dua siswa kelas 8A: siswi (Sesi 1) & siswa (awalnya sempat di Sesi 1 lalu dipindah ke Sesi 2)
	for _, st := range []struct {
		uid, sid, name string
	}{
		{"u-f", "sp-f", "Siswi Sesi 1"},
		{"u-m", "sp-m", "Siswa Sesi 2"},
	} {
		mustExec(`INSERT INTO users (id, username, password_hash, full_name) VALUES (?, ?, ?, ?)`, st.uid, st.uid, "hash", st.name)
		mustExec(`INSERT INTO student_profiles (id, user_id, student_number) VALUES (?, ?, ?)`, st.sid, st.uid, st.uid)
		mustExec(`INSERT INTO class_students (student_id, class_id, academic_status) VALUES (?, ?, 'active')`, st.sid, "cls8")
	}

	mustExec(`INSERT INTO exam_event_allocations (id, event_id, student_id, room_id, session_id, seat_number) VALUES (?, ?, ?, ?, ?, ?)`,
		"alloc-f", "evt1", "sp-f", "room1", "ses1", 1)
	mustExec(`INSERT INTO exam_event_allocations (id, event_id, student_id, room_id, session_id, seat_number) VALUES (?, ?, ?, ?, ?, ?)`,
		"alloc-m", "evt1", "sp-m", "room1", "ses2", 1)

	mustExec(`INSERT INTO exam_schedules (id, event_id, subject_id, bank_soal_id, exam_date, duration_minutes, min_duration_minutes, passing_grade, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"sch1", "evt1", "sub1", "qb1", today, 90, 30, 75.0, "ongoing")
	mustExec(`INSERT INTO exam_schedule_classes (schedule_id, class_id) VALUES (?, ?)`, "sch1", "cls8")

	mustExec(`INSERT INTO exam_schedule_rooms (id, schedule_id, room_id, session_id, room_token, is_token_released, room_status) VALUES (?, ?, ?, ?, ?, 1, 'in_progress')`,
		"esr1", "sch1", "room1", "ses1", "TOK111")
	mustExec(`INSERT INTO exam_schedule_rooms (id, schedule_id, room_id, session_id, room_token, is_token_released, room_status) VALUES (?, ?, ?, ?, ?, 0, 'standby')`,
		"esr2", "sch1", "room1", "ses2", "TOK222")

	// Simulasikan kondisi attempt Siswa Sesi 2 sempat tersimpan dengan ses1 (not_started) sebelum pindah sesi
	mustExec(`INSERT INTO student_exam_attempts (id, schedule_id, student_id, room_id, session_id, attempt_status, remaining_seconds, total_questions) VALUES (?, ?, ?, ?, ?, 'not_started', 5400, 1)`,
		"att-f", "sch1", "sp-f", "room1", "ses1")
	mustExec(`INSERT INTO student_exam_attempts (id, schedule_id, student_id, room_id, session_id, attempt_status, remaining_seconds, total_questions) VALUES (?, ?, ?, ?, ?, 'not_started', 5400, 1)`,
		"att-m", "sch1", "sp-m", "room1", "ses1")

	// 1. Tutup otomatis ruangan yang sudah lewat (hanya Sesi 1 yang boleh completed; Sesi 2 & jadwal tetap berlangsung)
	if err := repo.AutoCloseExpiredSchedulesAndRooms(ctx); err != nil {
		t.Fatalf("AutoCloseExpiredSchedulesAndRooms gagal: %v", err)
	}

	var esr1Status, esr2Status, schedStatus string
	if err := db.QueryRow(ctx, `SELECT room_status FROM exam_schedule_rooms WHERE id = 'esr1'`).Scan(&esr1Status); err != nil {
		t.Fatalf("query esr1: %v", err)
	}
	if err := db.QueryRow(ctx, `SELECT room_status FROM exam_schedule_rooms WHERE id = 'esr2'`).Scan(&esr2Status); err != nil {
		t.Fatalf("query esr2: %v", err)
	}
	if err := db.QueryRow(ctx, `SELECT status FROM exam_schedules WHERE id = 'sch1'`).Scan(&schedStatus); err != nil {
		t.Fatalf("query sch1: %v", err)
	}
	if esr1Status != "completed" {
		t.Fatalf("esr1 seharusnya completed, dapat %s", esr1Status)
	}
	if esr2Status == "completed" {
		t.Fatalf("esr2 seharusnya masih terbuka (standby), malah completed")
	}
	if schedStatus != "ongoing" {
		t.Fatalf("jadwal seharusnya masih ongoing, dapat %s", schedStatus)
	}

	// 2. Rilis token khusus untuk Sesi 2 (esr2)
	token2, err := repo.ReleaseRoomToken(ctx, "esr2")
	if err != nil {
		t.Fatalf("ReleaseRoomToken untuk Sesi 2 gagal: %v", err)
	}

	// 3. Siswa Sesi 2 memeriksa kartu aktif -> harus terbuka & eligible
	cards, err := repo.GetStudentActiveExams(ctx, "sp-m")
	if err != nil {
		t.Fatalf("GetStudentActiveExams gagal: %v", err)
	}
	if len(cards) != 1 {
		t.Fatalf("expected 1 card for Sesi 2 student, got %d", len(cards))
	}
	if cards[0].RoomStatus == "completed" || !cards[0].IsEligibleNow {
		t.Fatalf("kartu siswa Sesi 2 seharusnya aktif/eligible, dapat room_status=%q eligible=%v reason=%q",
			cards[0].RoomStatus, cards[0].IsEligibleNow, cards[0].EligibilityReason)
	}

	// 4. Siswa Sesi 2 masuk dengan token Sesi 2 walau attempt sebelumnya sempat tercatat ses1 -> harus tersinkron dan berhasil masuk
	startResp, err := repo.VerifyStudentEntranceToken(ctx, "sp-m", "sch1", token2)
	if err != nil {
		t.Fatalf("VerifyStudentEntranceToken Sesi 2 gagal padahal Sesi 2 masih terbuka: %v", err)
	}
	if startResp.AttemptID != "att-m" {
		t.Fatalf("expected attempt att-m, got %s", startResp.AttemptID)
	}

	var syncedSession string
	if err := db.QueryRow(ctx, `SELECT session_id FROM student_exam_attempts WHERE id = 'att-m'`).Scan(&syncedSession); err != nil {
		t.Fatalf("cek session_id attempt: %v", err)
	}
	if syncedSession != "ses2" {
		t.Fatalf("session_id attempt Sesi 2 tidak tersinkron: dapat %s, ingin ses2", syncedSession)
	}

	// 5. Pastikan UpdateSchedule juga menyinkronkan room_id/session_id untuk peserta not_started
	mustExec(`UPDATE student_exam_attempts SET session_id = 'ses1', attempt_status = 'not_started' WHERE id = 'att-m'`)
	bankID := "qb1"
	_, err = repo.UpdateSchedule(ctx, "sch1", &models.UpdateExamScheduleRequest{
		SubjectID:          "sub1",
		ClassIDs:           []string{"cls8"},
		BankSoalID:         &bankID,
		ExamDate:           today,
		OrderIndex:         1,
		DurationMinutes:    90,
		MinDurationMinutes: 30,
		PassingGrade:       75,
		MCWeight:           100,
		EssayWeight:        0,
		Status:             "ongoing",
	})
	if err != nil {
		t.Fatalf("UpdateSchedule gagal: %v", err)
	}
	if err := db.QueryRow(ctx, `SELECT session_id FROM student_exam_attempts WHERE id = 'att-m'`).Scan(&syncedSession); err != nil {
		t.Fatalf("cek session_id setelah UpdateSchedule: %v", err)
	}
	if syncedSession != "ses2" {
		t.Fatalf("UpdateSchedule tidak menyinkronkan session_id not_started: dapat %s, ingin ses2", syncedSession)
	}
}

func TestNormalizeSessionClockHHMM(t *testing.T) {
	cases := map[string]string{
		"8:00":     "08:00",
		"08:00":    "08:00",
		"08:00:00": "08:00",
		" 9:30:00": "09:30",
		"":         "",
	}
	for input, want := range cases {
		if got := normalizeSessionClockHHMM(input); got != want {
			t.Fatalf("normalizeSessionClockHHMM(%q) = %q, ingin %q", input, got, want)
		}
	}
}
