package repository

import (
	"context"
	"testing"
)

func TestGetUnallocatedStudentsIncludesScheduledOnlyClass(t *testing.T) {
	db, _ := newFinishExamFixture(t, 0, 0)
	ctx := context.Background()

	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, query, args...); err != nil {
			t.Fatalf("seed database: %v\n%s", err, query)
		}
	}

	mustExec(`INSERT INTO classes (id, semester_id, grade_level, name) VALUES (?, ?, ?, ?)`, "cls-7a", "sem1", 7, "7A")
	mustExec(`INSERT INTO classes (id, semester_id, grade_level, name) VALUES (?, ?, ?, ?)`, "cls-7b", "sem1", 7, "7B")
	mustExec(`INSERT INTO users (id, username, password_hash, full_name) VALUES (?, ?, ?, ?)`, "user-7a", "siswa7a", "hash", "Siswa 7A")
	mustExec(`INSERT INTO users (id, username, password_hash, full_name) VALUES (?, ?, ?, ?)`, "user-7b", "siswa7b", "hash", "Siswa 7B")
	mustExec(`INSERT INTO student_profiles (id, user_id, student_number) VALUES (?, ?, ?)`, "sp-7a", "user-7a", "NISN-7A")
	mustExec(`INSERT INTO student_profiles (id, user_id, student_number) VALUES (?, ?, ?)`, "sp-7b", "user-7b", "NISN-7B")
	mustExec(`INSERT INTO class_students (class_id, student_id) VALUES (?, ?)`, "cls-7a", "sp-7a")
	mustExec(`INSERT INTO class_students (class_id, student_id) VALUES (?, ?)`, "cls-7b", "sp-7b")

	// 7A adalah target event lama; 7B hanya masuk lewat jadwal mapel.
	mustExec(`INSERT INTO exam_event_classes (event_id, class_id) VALUES (?, ?)`, "evt1", "cls-7a")
	mustExec(`INSERT INTO exam_schedule_classes (schedule_id, class_id) VALUES (?, ?)`, "sch1", "cls-7b")

	repo := NewExamCenterRepository(db)
	all, err := repo.GetUnallocatedStudents(ctx, "evt1", "all")
	if err != nil {
		t.Fatalf("ambil siswa belum terplot: %v", err)
	}

	found := make(map[string]bool, len(all))
	for _, item := range all {
		found[item.StudentID] = true
	}
	if !found["sp-7a"] || !found["sp-7b"] {
		t.Fatalf("siswa belum terplot = %v, ingin sp-7a dan sp-7b", found)
	}

	byClass, err := repo.GetUnallocatedStudents(ctx, "evt1", "cls-7b")
	if err != nil {
		t.Fatalf("ambil siswa belum terplot per kelas: %v", err)
	}
	if len(byClass) != 1 || byClass[0].StudentID != "sp-7b" {
		t.Fatalf("filter kelas 7B = %+v, ingin hanya sp-7b", byClass)
	}
}
