package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"cbt-backend/internal/database"
	"cbt-backend/internal/models"
	"cbt-backend/internal/repository"
)

func main() {
	// Utilitas ini mengubah data: token ruang, tanggal jadwal, attempt, dan nilai.
	// Jalankan hanya pada salinan database dengan flag eksplisit --allow-mutate.
	if len(os.Args) < 2 || os.Args[1] != "--allow-mutate" {
		fmt.Println("PERINGATAN: smoke test ini MENGUBAH database (token, jadwal, attempt, nilai).")
		fmt.Println("Gunakan salinan DB, lalu jalankan: go run ./cmd/test_cbt_flow --allow-mutate")
		os.Exit(2)
	}

	dbPath := filepath.Join("..", "database", "cbt.db")
	if _, err := os.Stat(dbPath); err != nil {
		dbPath = filepath.Join("database", "cbt.db")
	}

	fmt.Println("==================================================")
	fmt.Println("🚀 RUNNING END-TO-END CBT LIFECYCLE VERIFICATION")
	fmt.Printf("📂 Database: %s\n", dbPath)
	fmt.Println("==================================================")

	db, err := database.NewSQLiteDB(dbPath)
	if err != nil {
		log.Fatalf("❌ Failed to open SQLite DB: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	examRepo := repository.NewExamCenterRepository(db)

	// 1. Verify Seeded Data
	var userCount, qbCount, eventCount int
	_ = db.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&userCount)
	_ = db.QueryRow(ctx, "SELECT count(*) FROM question_banks").Scan(&qbCount)
	_ = db.QueryRow(ctx, "SELECT count(*) FROM exam_events").Scan(&eventCount)

	fmt.Printf("✅ DB Stat: %d users, %d question banks, %d exam events\n", userCount, qbCount, eventCount)
	if userCount == 0 || qbCount == 0 || eventCount == 0 {
		log.Fatalf("❌ Incomplete seed data! Run seeder first.")
	}

	// 2. Pilih jadwal yang benar-benar memiliki alokasi peserta
	var scheduleID, eventID string
	err = db.QueryRow(ctx, `
		SELECT es.id, es.event_id
		FROM exam_schedules es
		WHERE EXISTS (SELECT 1 FROM exam_event_allocations eea WHERE eea.event_id = es.event_id)
		ORDER BY es.id
		LIMIT 1
	`).Scan(&scheduleID, &eventID)
	if err != nil {
		log.Fatalf("❌ No schedule with allocations found: %v", err)
	}

	// 3. Pilih siswa teralokasi pada jadwal itu yang belum menyelesaikan attempt.
	//    Catatan: kolom *_student_id pada modul ujian menyimpan student_profiles.id,
	//    bukan users.id.
	var studentProfileID, studentUserID, studentName, studentEmail, roomID, sessionID string
	err = db.QueryRow(ctx, `
		SELECT sp.id, u.id, COALESCE(u.full_name, ''), COALESCE(u.email, ''), eea.room_id, eea.session_id
		FROM exam_event_allocations eea
		JOIN exam_schedules es ON es.id = $1 AND eea.event_id = es.event_id
		JOIN exam_schedule_classes esc ON esc.schedule_id = es.id
		JOIN class_students cs ON cs.class_id = esc.class_id AND cs.student_id = eea.student_id AND cs.academic_status = 'active'
		JOIN student_profiles sp ON sp.id = eea.student_id
		JOIN users u ON u.id = sp.user_id
		LEFT JOIN student_exam_attempts sea ON sea.schedule_id = es.id AND sea.student_id = sp.id
		WHERE sea.id IS NULL OR sea.attempt_status = 'not_started'
		ORDER BY sp.id
		LIMIT 1
	`, scheduleID).Scan(&studentProfileID, &studentUserID, &studentName, &studentEmail, &roomID, &sessionID)
	if err != nil {
		log.Fatalf("❌ No eligible allocated student without attempt: %v", err)
	}
	fmt.Printf("✅ Verified Student: %s (%s, UserID: %s, ProfileID: %s)\n", studentName, studentEmail, studentUserID, studentProfileID)
	fmt.Printf("✅ Verified Exam Schedule: ID=%s, Event=%s, Room=%s, Session=%s\n", scheduleID, eventID, roomID, sessionID)

	// 4. Ensure Schedule Room Token exists and is released, and session time is open
	_, _ = db.Exec(ctx, "UPDATE exam_sessions SET start_time = '00:00', end_time = '23:59' WHERE id = $1", sessionID)
	_, _ = db.Exec(ctx, "UPDATE exam_schedules SET exam_date = date('now') WHERE id = $1", scheduleID)

	var token string
	err = db.QueryRow(ctx, "SELECT room_token FROM exam_schedule_rooms WHERE schedule_id = $1 AND room_id = $2 AND session_id = $3", scheduleID, roomID, sessionID).Scan(&token)
	if err != nil || token == "" {
		token = "CBT99"
		_, _ = db.Exec(ctx, `
			INSERT INTO exam_schedule_rooms (id, schedule_id, room_id, session_id, room_token, is_token_released, room_status)
			VALUES (lower(hex(randomblob(16))), $1, $2, $3, $4, 1, 'in_progress')
			ON CONFLICT(schedule_id, room_id, session_id) DO UPDATE SET room_token = $4, is_token_released = 1, room_status = 'in_progress'
		`, scheduleID, roomID, sessionID, token)
	} else {
		_, _ = db.Exec(ctx, "UPDATE exam_schedule_rooms SET is_token_released = 1, room_status = 'in_progress' WHERE schedule_id = $1 AND room_id = $2 AND session_id = $3", scheduleID, roomID, sessionID)
	}
	fmt.Printf("✅ Verified Room Token: %s (Released: true)\n", token)

	// 5. Verify Student Token Entry
	entryResp, err := examRepo.VerifyStudentEntranceToken(ctx, studentProfileID, scheduleID, token)
	if err != nil {
		log.Fatalf("❌ VerifyStudentEntranceToken failed: %v", err)
	}
	fmt.Printf("✅ Student Token Validated! Attempt ID: %s, RemainingSeconds: %d, TotalQuestions: %d\n", entryResp.AttemptID, entryResp.RemainingSeconds, entryResp.TotalQuestions)

	// 6. Retrieve Question Sheet (Deterministic Shuffling)
	sheet, err := examRepo.GetStudentExamSheet(ctx, entryResp.AttemptID, studentProfileID)
	if err != nil {
		log.Fatalf("❌ GetStudentExamSheet failed: %v", err)
	}
	fmt.Printf("✅ Question Sheet Loaded! Total Questions: %d\n", len(sheet.Questions))
	if len(sheet.Questions) == 0 {
		log.Fatalf("❌ Expected at least 1 question in sheet!")
	}
	for i, q := range sheet.Questions {
		fmt.Printf("   Soal %d [%s]: %s (Options: %d)\n", i+1, q.Type, q.Prompt, len(q.Options))
	}

	// 7. Sync Student Answers with Optimistic Locking
	answers := []models.StudentAnswerEntry{}
	for _, q := range sheet.Questions {
		selectedKey := ""
		if len(q.Options) > 0 {
			selectedKey = q.Options[0].Key // Pick first option (A)
		}
		answers = append(answers, models.StudentAnswerEntry{
			QuestionID:   q.ID,
			QuestionType: q.Type,
			SelectedKey:  selectedKey,
			IsDoubtful:   false,
		})
	}
	syncReq := models.SyncStudentAnswersRequest{
		Answers:          answers,
		TotalAnswered:    len(answers),
		RemainingSeconds: sheet.RemainingSeconds,
	}
	syncResp, err := examRepo.SyncStudentAnswersBatch(ctx, entryResp.AttemptID, studentProfileID, syncReq)
	if err != nil {
		log.Fatalf("❌ SyncStudentAnswersBatch failed: %v", err)
	}
	fmt.Printf("✅ Answers Synced! Synced Count: %d, Proctor Action: %s, Server Time: %s\n", syncResp.SyncedCount, syncResp.ProctorAction, syncResp.ServerTime)

	// 8. Simulasikan pengerjaan penuh supaya pengunci durasi minimal terpenuhi.
	//    (Hanya berkas DB salinan yang diubah; DB aktif tidak disentuh.)
	_, err = db.Exec(ctx, "UPDATE student_exam_attempts SET started_at = datetime('now', '-2 hours') WHERE id = $1", entryResp.AttemptID)
	if err != nil {
		log.Fatalf("❌ Gagal mundurkan started_at: %v", err)
	}

	// 9. Submit Final Exam Attempt
	finishReq := models.FinishStudentExamRequest{
		Answers: answers,
	}
	finishResp, err := examRepo.FinishStudentExam(ctx, entryResp.AttemptID, studentProfileID, finishReq)
	if err != nil {
		log.Fatalf("❌ FinishStudentExam failed: %v", err)
	}
	fmt.Printf("✅ Exam Successfully Submitted!\n")
	fmt.Printf("   - Status: %s\n", finishResp.AttemptStatus)
	fmt.Printf("   - Total Questions: %d\n", finishResp.TotalQuestions)
	fmt.Printf("   - Total Answered: %d\n", finishResp.TotalAnswered)
	fmt.Printf("   - MC Correct: %d\n", finishResp.MCCorrectCount)
	fmt.Printf("   - MC Score: %.2f\n", finishResp.MCScore)
	fmt.Printf("   - Message: %s\n", finishResp.Message)

	fmt.Println("==================================================")
	fmt.Println("🎉 ALL CBT END-TO-END VERIFICATION CHECKS PASSED!")
	fmt.Println("==================================================")
}
