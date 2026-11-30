package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"cbt-backend/internal/database"
	"cbt-backend/internal/models"
)

const finishTestSchemaPath = "../../../database/schema_cbt_sqlite.sql"

func newFinishExamFixture(t *testing.T, studentCount, minDurationMinutes int) (*database.DB, []string) {
	t.Helper()

	db, err := database.NewSQLiteDB(filepath.Join(t.TempDir(), "finish_exam.db"))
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

	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, query, args...); err != nil {
			t.Fatalf("seed database: %v\n%s", err, query)
		}
	}

	mustExec(`INSERT INTO academic_years (id, name, start_date, end_date, is_active) VALUES (?, ?, ?, ?, 1)`,
		"ay1", "2026/2027", "2026-01-01", "2026-12-31")
	mustExec(`INSERT INTO semesters (id, academic_year_id, name, start_date, end_date, is_active) VALUES (?, ?, ?, ?, ?, 1)`,
		"sem1", "ay1", "Ganjil", "2026-01-01", "2026-06-30")
	mustExec(`INSERT INTO subjects (id, code, name) VALUES (?, ?, ?)`, "sub1", "MTK", "Matematika")
	mustExec(`INSERT INTO question_banks (id, subject_id, title, mc_weight, essay_weight, status) VALUES (?, ?, ?, ?, ?, ?)`,
		"qb1", "sub1", "Bank Uji", 100.0, 0.0, "rilis")

	optsA := `[{"key":"A","text":"Benar","is_correct":true},{"key":"B","text":"Salah","is_correct":false}]`
	optsB := `[{"key":"A","text":"Salah","is_correct":false},{"key":"B","text":"Benar","is_correct":true}]`
	mustExec(`INSERT INTO questions (id, bank_id, type, prompt, options) VALUES (?, ?, ?, ?, ?)`,
		"q1", "qb1", "multiple_choice", "Soal 1", optsA)
	mustExec(`INSERT INTO questions (id, bank_id, type, prompt, options) VALUES (?, ?, ?, ?, ?)`,
		"q2", "qb1", "multiple_choice", "Soal 2", optsB)

	mustExec(`INSERT INTO exam_rooms (id, name, room_code) VALUES (?, ?, ?)`, "room1", "Ruang 1", "R1")
	mustExec(`INSERT INTO exam_sessions (id, name, session_code, start_time, end_time) VALUES (?, ?, ?, ?, ?)`,
		"ses1", "Sesi 1", "S1", "07:00", "23:59")
	// end_date sengaja di masa lalu agar penutupan event ikut teruji.
	mustExec(`INSERT INTO exam_events (id, academic_year_id, semester_id, title, exam_type, start_date, end_date, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"evt1", "ay1", "sem1", "Ujian Uji", "pts", "2026-01-01", "2020-01-01", "ongoing")
	mustExec(`INSERT INTO exam_schedules (id, event_id, subject_id, bank_soal_id, exam_date, duration_minutes, min_duration_minutes, passing_grade, mc_weight, essay_weight, randomize_options, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"sch1", "evt1", "sub1", "qb1", "2026-11-30", 90, minDurationMinutes, 75.0, 100.0, 0.0, 0, "ongoing")
	mustExec(`INSERT INTO exam_schedule_rooms (schedule_id, room_id, session_id, room_token) VALUES (?, ?, ?, ?)`,
		"sch1", "room1", "ses1", "TOKEN-UJI")

	attemptIDs := make([]string, 0, studentCount)
	for i := 1; i <= studentCount; i++ {
		userID := fmt.Sprintf("user-%d", i)
		studentID := fmt.Sprintf("sp-%d", i)
		attemptID := fmt.Sprintf("attempt-%d", i)
		mustExec(`INSERT INTO users (id, username, password_hash, full_name) VALUES (?, ?, ?, ?)`,
			userID, userID, "hash", "Siswa "+fmt.Sprint(i))
		mustExec(`INSERT INTO student_profiles (id, user_id, student_number) VALUES (?, ?, ?)`,
			studentID, userID, fmt.Sprintf("NISN%03d", i))
		mustExec(`INSERT INTO student_exam_attempts (id, schedule_id, student_id, room_id, session_id, attempt_status, remaining_seconds, total_questions, started_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, datetime('now','-1 hour'))`,
			attemptID, "sch1", studentID, "room1", "ses1", "in_progress", 3600, 2)
		attemptIDs = append(attemptIDs, attemptID)
	}
	return db, attemptIDs
}

func correctFinishRequest() models.FinishStudentExamRequest {
	return models.FinishStudentExamRequest{
		Answers: []models.StudentAnswerEntry{
			{QuestionID: "q1", SelectedKey: "A"},
			{QuestionID: "q2", SelectedKey: "B"},
		},
	}
}

func TestFinishStudentExamConcurrentSameAttemptIsIdempotent(t *testing.T) {
	db, attemptIDs := newFinishExamFixture(t, 1, 0)
	repo := NewExamCenterRepository(db)
	attemptID := attemptIDs[0]

	start := make(chan struct{})
	type result struct {
		resp *models.FinishStudentExamResponse
		err  error
	}
	results := make(chan result, 2)
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			resp, err := repo.FinishStudentExam(context.Background(), attemptID, "", correctFinishRequest())
			results <- result{resp: resp, err: err}
		}()
	}
	close(start)

	var fresh, replay int
	for i := 0; i < 2; i++ {
		res := <-results
		if res.err != nil {
			t.Fatalf("submit gagal: %v", res.err)
		}
		if strings.HasPrefix(res.resp.Message, "Ujian sudah diserahkan") {
			replay++
		} else {
			fresh++
		}
	}
	if fresh != 1 || replay != 1 {
		t.Fatalf("harus tepat satu submit baru dan satu retry idempoten, dapat fresh=%d replay=%d", fresh, replay)
	}

	var status string
	var correct, syncVersion int
	var score float64
	if err := db.QueryRow(context.Background(), `
		SELECT attempt_status, mc_correct_count, mc_score, sync_version
		FROM student_exam_attempts WHERE id = ?`, attemptID).Scan(&status, &correct, &score, &syncVersion); err != nil {
		t.Fatalf("baca hasil submit: %v", err)
	}
	if status != "submitted" || correct != 2 || score != 100 || syncVersion != 2 {
		t.Fatalf("state tidak konsisten: status=%s correct=%d score=%.2f sync_version=%d", status, correct, score, syncVersion)
	}
}

func TestFinishStudentExamMassSubmit(t *testing.T) {
	const students = 100
	db, attemptIDs := newFinishExamFixture(t, students, 0)
	repo := NewExamCenterRepository(db)

	start := make(chan struct{})
	errCh := make(chan error, students)
	begin := time.Now()
	for _, id := range attemptIDs {
		go func(attemptID string) {
			<-start
			_, err := repo.FinishStudentExam(context.Background(), attemptID, "", correctFinishRequest())
			errCh <- err
		}(id)
	}
	close(start)

	busy := 0
	for range attemptIDs {
		err := <-errCh
		if err == nil {
			continue
		}
		if strings.Contains(strings.ToLower(err.Error()), "locked") || strings.Contains(err.Error(), "SQLITE_BUSY") {
			busy++
		}
		t.Errorf("submit massal gagal: %v", err)
	}
	elapsed := time.Since(begin)
	if busy > 0 {
		t.Errorf("terdapat %d kegagalan SQLITE_BUSY/locked", busy)
	}
	t.Logf("%d submit selesai dalam %s", students, elapsed)

	var submitted int
	if err := db.QueryRow(context.Background(), `
		SELECT COUNT(*) FROM student_exam_attempts WHERE attempt_status = 'submitted'`).Scan(&submitted); err != nil {
		t.Fatalf("hitung submit: %v", err)
	}
	if submitted != students {
		t.Fatalf("submit tersimpan %d, ingin %d", submitted, students)
	}

	var scheduleStatus, eventStatus string
	if err := db.QueryRow(context.Background(), `SELECT status FROM exam_schedules WHERE id = ?`, "sch1").Scan(&scheduleStatus); err != nil {
		t.Fatalf("baca status jadwal: %v", err)
	}
	if err := db.QueryRow(context.Background(), `SELECT status FROM exam_events WHERE id = ?`, "evt1").Scan(&eventStatus); err != nil {
		t.Fatalf("baca status event: %v", err)
	}
	if scheduleStatus != "completed" || eventStatus != "completed" {
		t.Fatalf("jadwal/event belum tutup: jadwal=%s event=%s", scheduleStatus, eventStatus)
	}
}

func TestFinishStudentExamRollsBackWhenMinDurationNotMet(t *testing.T) {
	db, attemptIDs := newFinishExamFixture(t, 1, 60)
	attemptID := attemptIDs[0]
	ctx := context.Background()
	if _, err := db.Exec(ctx, `UPDATE student_exam_attempts SET started_at = datetime('now') WHERE id = ?`, attemptID); err != nil {
		t.Fatalf("atur started_at: %v", err)
	}

	repo := NewExamCenterRepository(db)
	resp, err := repo.FinishStudentExam(ctx, attemptID, "", correctFinishRequest())
	if err == nil || resp != nil {
		t.Fatalf("submit seharusnya ditolak durasi minimal, dapat resp=%+v err=%v", resp, err)
	}

	var status string
	var submittedAt *string
	var score float64
	if err := db.QueryRow(ctx, `
		SELECT attempt_status, submitted_at, final_score FROM student_exam_attempts WHERE id = ?`, attemptID).Scan(&status, &submittedAt, &score); err != nil {
		t.Fatalf("baca attempt: %v", err)
	}
	if status != "in_progress" || submittedAt != nil || score != 0 {
		t.Fatalf("klaim submit tidak di-rollback: status=%s submitted_at=%v score=%.2f", status, submittedAt, score)
	}
}

func TestLateSyncCannotOverwriteSubmittedScore(t *testing.T) {
	db, attemptIDs := newFinishExamFixture(t, 1, 0)
	ctx := context.Background()
	repo := NewExamCenterRepository(db)
	attemptID := attemptIDs[0]

	if _, err := repo.FinishStudentExam(ctx, attemptID, "", correctFinishRequest()); err != nil {
		t.Fatalf("submit awal: %v", err)
	}

	wrong := models.SyncStudentAnswersRequest{
		Answers: []models.StudentAnswerEntry{
			{QuestionID: "q1", SelectedKey: "B"},
			{QuestionID: "q2", SelectedKey: "A"},
		},
		RemainingSeconds: 999,
	}
	resp, err := repo.SyncStudentAnswersBatch(ctx, attemptID, "", wrong)
	if err != nil {
		t.Fatalf("sync terlambat: %v", err)
	}
	if resp.ProctorAction != "submitted" {
		t.Fatalf("proctor_action = %s, ingin submitted", resp.ProctorAction)
	}

	var correct int
	var score float64
	var remaining int
	if err := db.QueryRow(ctx, `
		SELECT mc_correct_count, final_score, remaining_seconds FROM student_exam_attempts WHERE id = ?`, attemptID).Scan(&correct, &score, &remaining); err != nil {
		t.Fatalf("baca attempt: %v", err)
	}
	if correct != 2 || score != 100 || remaining != 0 {
		t.Fatalf("nilai ditimpa sync terlambat: correct=%d score=%.2f remaining=%d", correct, score, remaining)
	}
}

func TestSyncWhenRoomClosedEarlyFinalizesSubmission(t *testing.T) {
	// Durasi minimal sengaja belum terpenuhi untuk membuktikan force submit
	// hanya dipakai karena ruangan memang ditutup pengawas.
	db, attemptIDs := newFinishExamFixture(t, 1, 60)
	ctx := context.Background()
	attemptID := attemptIDs[0]
	if _, err := db.Exec(ctx, `UPDATE student_exam_attempts SET started_at = datetime('now') WHERE id = ?`, attemptID); err != nil {
		t.Fatalf("atur started_at: %v", err)
	}
	if _, err := db.Exec(ctx, `UPDATE exam_schedule_rooms SET room_status = 'completed' WHERE schedule_id = ?`, "sch1"); err != nil {
		t.Fatalf("tutup ruangan: %v", err)
	}

	repo := NewExamCenterRepository(db)
	resp, err := repo.SyncStudentAnswersBatch(ctx, attemptID, "", models.SyncStudentAnswersRequest{
		Answers:          correctFinishRequest().Answers,
		RemainingSeconds: 120,
	})
	if err != nil {
		t.Fatalf("sync saat ruangan tertutup: %v", err)
	}
	if resp.ProctorAction != "submitted" {
		t.Fatalf("proctor_action = %s, ingin submitted", resp.ProctorAction)
	}

	var status string
	var correct int
	var score float64
	if err := db.QueryRow(ctx, `
		SELECT attempt_status, mc_correct_count, final_score FROM student_exam_attempts WHERE id = ?`, attemptID).Scan(&status, &correct, &score); err != nil {
		t.Fatalf("baca attempt: %v", err)
	}
	if status != "submitted" || correct != 2 || score != 100 {
		t.Fatalf("jawaban tidak tersimpan saat ruangan ditutup: status=%s correct=%d score=%.2f", status, correct, score)
	}
}

func TestSyncVersionGuardRejectsStaleSnapshot(t *testing.T) {
	db, attemptIDs := newFinishExamFixture(t, 1, 0)
	ctx := context.Background()
	repo := NewExamCenterRepository(db)
	attemptID := attemptIDs[0]

	first, err := repo.SyncStudentAnswersBatch(ctx, attemptID, "", models.SyncStudentAnswersRequest{
		Answers:             []models.StudentAnswerEntry{{QuestionID: "q1", SelectedKey: "A"}},
		ExpectedSyncVersion: 1,
	})
	if err != nil {
		t.Fatalf("sync pertama: %v", err)
	}
	if first.SyncVersion != 2 {
		t.Fatalf("sync_version pertama = %d, ingin 2", first.SyncVersion)
	}

	stale, err := repo.SyncStudentAnswersBatch(ctx, attemptID, "", models.SyncStudentAnswersRequest{
		Answers:             []models.StudentAnswerEntry{{QuestionID: "q1", SelectedKey: "B"}},
		ExpectedSyncVersion: 1,
	})
	if err == nil || stale != nil {
		t.Fatalf("sync lawas seharusnya ditolak, dapat resp=%+v err=%v", stale, err)
	}
	var conflict *models.SyncConflict
	if !errors.As(err, &conflict) {
		t.Fatalf("error bukan *SyncConflict: %T %v", err, err)
	}
	if conflict.CurrentVersion != 2 {
		t.Fatalf("versi terbaru pada konflik = %d, ingin 2", conflict.CurrentVersion)
	}
	foundA := false
	for _, ans := range conflict.SavedAnswers {
		if ans.QuestionID == "q1" && ans.SelectedKey == "A" {
			foundA = true
		}
	}
	if !foundA {
		t.Fatalf("snapshot konflik tidak memuat jawaban terbaru: %+v", conflict.SavedAnswers)
	}

	rebased, err := repo.SyncStudentAnswersBatch(ctx, attemptID, "", models.SyncStudentAnswersRequest{
		Answers:             []models.StudentAnswerEntry{{QuestionID: "q1", SelectedKey: "B"}},
		ExpectedSyncVersion: conflict.CurrentVersion,
	})
	if err != nil {
		t.Fatalf("sync setelah rebase: %v", err)
	}
	if rebased.SyncVersion != 3 {
		t.Fatalf("sync_version setelah rebase = %d, ingin 3", rebased.SyncVersion)
	}

	var selected string
	var version int
	var raw []byte
	if err := db.QueryRow(ctx, `SELECT sync_version, student_answers FROM student_exam_attempts WHERE id = ?`, attemptID).Scan(&version, &raw); err != nil {
		t.Fatalf("baca attempt: %v", err)
	}
	var store struct {
		Answers []models.StudentAnswerEntry `json:"answers"`
	}
	if err := json.Unmarshal(raw, &store); err != nil {
		t.Fatalf("parse jawaban: %v", err)
	}
	for _, ans := range store.Answers {
		if ans.QuestionID == "q1" {
			selected = ans.SelectedKey
		}
	}
	if version != 3 || selected != "B" {
		t.Fatalf("state akhir: version=%d selected=%q", version, selected)
	}
}

func TestConcurrentSyncOnlyOneWriterWins(t *testing.T) {
	const writers = 20
	db, attemptIDs := newFinishExamFixture(t, 1, 0)
	ctx := context.Background()
	repo := NewExamCenterRepository(db)
	attemptID := attemptIDs[0]

	var wg sync.WaitGroup
	results := make(chan error, writers)
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := repo.SyncStudentAnswersBatch(ctx, attemptID, "", models.SyncStudentAnswersRequest{
				Answers: []models.StudentAnswerEntry{{
					QuestionID:  "q1",
					SelectedKey: string(rune('A' + idx%2)),
				}},
				ExpectedSyncVersion: 1,
			})
			results <- err
		}(i)
	}
	wg.Wait()
	close(results)

	successes, conflicts := 0, 0
	for err := range results {
		if err == nil {
			successes++
			continue
		}
		var conflict *models.SyncConflict
		if errors.As(err, &conflict) {
			conflicts++
		} else {
			t.Fatalf("error tak terduga: %v", err)
		}
	}
	if successes != 1 || conflicts != writers-1 {
		t.Fatalf("writers sukses=%d konflik=%d, ingin 1 dan %d", successes, conflicts, writers-1)
	}

	var version int
	if err := db.QueryRow(ctx, `SELECT sync_version FROM student_exam_attempts WHERE id = ?`, attemptID).Scan(&version); err != nil {
		t.Fatalf("baca versi akhir: %v", err)
	}
	if version != 2 {
		t.Fatalf("sync_version akhir = %d, ingin 2", version)
	}
}

func TestProctorUnlockReopensLockedAttempt(t *testing.T) {
	db, attemptIDs := newFinishExamFixture(t, 1, 0)
	ctx := context.Background()
	attemptID := attemptIDs[0]
	notes := "Buka kunci massal setelah WiFi pulih"

	if _, err := db.Exec(ctx, `
		UPDATE student_exam_attempts
		SET attempt_status = 'locked_disconnect', device_fingerprint = 'pc-01'
		WHERE id = ?`, attemptID); err != nil {
		t.Fatalf("kunci attempt uji: %v", err)
	}

	repo := NewExamCenterRepository(db)
	if err := repo.ProctorResetAction(ctx, attemptID, "unlock_exam", &notes); err != nil {
		t.Fatalf("buka kunci: %v", err)
	}

	var status, storedNotes string
	var fingerprint *string
	if err := db.QueryRow(ctx, `
		SELECT attempt_status, notes, device_fingerprint FROM student_exam_attempts WHERE id = ?`, attemptID,
	).Scan(&status, &storedNotes, &fingerprint); err != nil {
		t.Fatalf("baca attempt: %v", err)
	}
	if status != "in_progress" || fingerprint != nil || !strings.Contains(storedNotes, notes) {
		t.Fatalf("unlock tidak lengkap: status=%s fingerprint=%v notes=%q", status, fingerprint, storedNotes)
	}
}
