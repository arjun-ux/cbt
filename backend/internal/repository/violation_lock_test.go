package repository

import (
	"context"
	"testing"
	"time"

	"cbt-backend/internal/models"
)

func TestReportStudentViolationLockPersistsCountAndRestoresInSheet(t *testing.T) {
	db, attemptIDs := newFinishExamFixture(t, 1, 0)
	ctx := context.Background()
	attemptID := attemptIDs[0]

	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, query, args...); err != nil {
			t.Fatalf("seed database: %v\n%s", err, query)
		}
	}

	// Set tanggal jadwal ke hari ini agar GetStudentExamSheet berada dalam jendela waktu aktif
	today := time.Now().Format("2006-01-02")
	mustExec(`UPDATE exam_schedules SET exam_date = ? WHERE id = 'sch1'`, today)
	mustExec(`INSERT INTO classes (id, semester_id, grade_level, name) VALUES (?, ?, ?, ?)`, "cls1", "sem1", 7, "7A")
	mustExec(`INSERT INTO class_students (class_id, student_id) VALUES (?, ?)`, "cls1", "sp-1")

	repo := NewExamCenterRepository(db)

	_, err := repo.ReportStudentViolationLock(ctx, attemptID, "sp-1", models.StudentViolationLockRequest{
		ViolationCount: 2,
		Reason:         "Terdeteksi membuka jendela Chrome lain di depan ujian.",
	})
	if err != nil {
		t.Fatalf("ReportStudentViolationLock gagal: %v", err)
	}

	sheet, err := repo.GetStudentExamSheet(ctx, attemptID, "sp-1")
	if err != nil {
		t.Fatalf("GetStudentExamSheet gagal: %v", err)
	}
	if sheet.AttemptStatus != "locked_disconnect" {
		t.Fatalf("attempt_status = %q, ingin locked_disconnect", sheet.AttemptStatus)
	}
	if sheet.ViolationCount != 2 {
		t.Fatalf("violation_count = %d, ingin 2", sheet.ViolationCount)
	}
}
