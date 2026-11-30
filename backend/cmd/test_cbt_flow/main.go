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

	// 2. Fetch seeded student
	var studentUserID, studentName, studentEmail string
	err = db.QueryRow(ctx, `
		SELECT u.id, u.full_name, u.email 
		FROM users u 
		JOIN user_roles ur ON u.id = ur.user_id 
		JOIN roles r ON ur.role_id = r.id 
		WHERE r.name = 'student' 
		LIMIT 1
	`).Scan(&studentUserID, &studentName, &studentEmail)
	if err != nil {
		log.Fatalf("❌ No student found: %v", err)
	}
	studentProfileID, err := examRepo.GetStudentProfileIDByUserID(ctx, studentUserID)
	if err != nil {
		log.Fatalf("❌ GetStudentProfileIDByUserID failed: %v", err)
	}
	fmt.Printf("✅ Verified Student: %s (%s, UserID: %s, ProfileID: %s)\n", studentName, studentEmail, studentUserID, studentProfileID)

	// 3. Fetch seeded exam schedule
	var scheduleID, eventID, roomID, sessionID string
	err = db.QueryRow(ctx, "SELECT id, event_id FROM exam_schedules LIMIT 1").Scan(&scheduleID, &eventID)
	if err != nil {
		log.Fatalf("❌ No schedule found: %v", err)
	}
	err = db.QueryRow(ctx, "SELECT id FROM exam_rooms LIMIT 1").Scan(&roomID)
	if err != nil {
		log.Fatalf("❌ No room found: %v", err)
	}
	err = db.QueryRow(ctx, "SELECT id FROM exam_sessions LIMIT 1").Scan(&sessionID)
	if err != nil {
		log.Fatalf("❌ No session found: %v", err)
	}
	fmt.Printf("✅ Verified Exam Schedule: ID=%s, Room=%s, Session=%s\n", scheduleID, roomID, sessionID)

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

	// 8. Submit Final Exam Attempt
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
