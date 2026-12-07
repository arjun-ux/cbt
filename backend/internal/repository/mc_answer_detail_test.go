package repository

import (
	"context"
	"encoding/json"
	"testing"

	"cbt-backend/internal/models"
)

func TestStudentMCAnswerDetailMatchesAutoGrading(t *testing.T) {
	db, attemptIDs := newFinishExamFixture(t, 1, 0)
	ctx := context.Background()
	attemptID := attemptIDs[0]

	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, query, args...); err != nil {
			t.Fatalf("seed database: %v\n%s", err, query)
		}
	}

	mustExec(`INSERT INTO classes (id, semester_id, grade_level, name) VALUES (?, ?, ?, ?)`, "cls1", "sem1", 7, "7A")
	mustExec(`INSERT INTO class_students (class_id, student_id) VALUES (?, ?)`, "cls1", "sp-1")
	mustExec(`UPDATE exam_schedules SET randomize_questions = 1, randomize_options = 1 WHERE id = ?`, "sch1")

	// Kunci benar dan salah dalam ruang kunci siswa setelah pengacakan opsi.
	optsQ1 := `[{"key":"A","text":"Benar","is_correct":true},{"key":"B","text":"Salah","is_correct":false}]`
	optsQ2 := `[{"key":"A","text":"Salah","is_correct":false},{"key":"B","text":"Benar","is_correct":true}]`
	var q1Opts, q2Opts []models.QuestionOption
	if err := json.Unmarshal([]byte(optsQ1), &q1Opts); err != nil {
		t.Fatalf("parse opsi soal 1: %v", err)
	}
	if err := json.Unmarshal([]byte(optsQ2), &q2Opts); err != nil {
		t.Fatalf("parse opsi soal 2: %v", err)
	}
	_, correctQ1 := shuffleOptionsDeterministically(attemptID, "q1", q1Opts)
	_, correctQ2 := shuffleOptionsDeterministically(attemptID, "q2", q2Opts)
	wrongQ2 := "A"
	if correctQ2 == "A" {
		wrongQ2 = "B"
	}

	repo := NewExamCenterRepository(db)
	finish, err := repo.FinishStudentExam(ctx, attemptID, "sp-1", models.FinishStudentExamRequest{
		Answers: []models.StudentAnswerEntry{
			{QuestionID: "q1", QuestionType: "multiple_choice", SelectedKey: correctQ1},
			{QuestionID: "q2", QuestionType: "multiple_choice", SelectedKey: wrongQ2},
		},
	})
	if err != nil {
		t.Fatalf("selesaikan ujian: %v", err)
	}

	detail, err := repo.GetStudentEssayDetail(ctx, attemptID)
	if err != nil {
		t.Fatalf("ambil detail penilaian: %v", err)
	}
	if len(detail.MCQuestions) != 2 {
		t.Fatalf("jumlah butir PG = %d, ingin 2", len(detail.MCQuestions))
	}

	if detail.MCQuestions[0].QuestionID != "q1" || detail.MCQuestions[0].Number != 1 || detail.MCQuestions[0].Prompt != "Soal 1" {
		t.Fatalf("urutan butir 1 tidak sesuai bank soal: %+v", detail.MCQuestions[0])
	}
	if detail.MCQuestions[1].QuestionID != "q2" || detail.MCQuestions[1].Number != 2 || detail.MCQuestions[1].Prompt != "Soal 2" {
		t.Fatalf("urutan butir 2 tidak sesuai bank soal: %+v", detail.MCQuestions[1])
	}

	correctInDetail := 0
	for _, q := range detail.MCQuestions {
		if q.IsCorrect {
			correctInDetail++
		}
		if q.Number < 1 || q.Number > 2 {
			t.Fatalf("nomor butir tidak mengikuti lembar siswa: %+v", q)
		}
	}
	if correctInDetail != finish.MCCorrectCount {
		t.Fatalf("benar pada lembar guru = %d, koreksi otomatis = %d", correctInDetail, finish.MCCorrectCount)
	}
	// Huruf jawaban siswa & kunci benar di lembar guru dipetakan ke huruf asli bank soal.
	if !detail.MCQuestions[0].IsCorrect || detail.MCQuestions[0].SelectedKey != "A" || detail.MCQuestions[0].CorrectKey != "A" {
		t.Fatalf("butir 1 seharusnya memakai huruf bank soal A/A dan benar: %+v", detail.MCQuestions[0])
	}
	if detail.MCQuestions[1].IsCorrect || detail.MCQuestions[1].SelectedKey != "A" || detail.MCQuestions[1].CorrectKey != "B" {
		t.Fatalf("butir 2 seharusnya memakai huruf bank soal A (salah) dan kunci B: %+v", detail.MCQuestions[1])
	}
}
