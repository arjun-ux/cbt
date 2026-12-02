package repository

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cbt-backend/internal/database"
	"cbt-backend/internal/models"
)

func newMediaCleanupFixture(t *testing.T) (*AssessmentRepository, string, string) {
	t.Helper()

	tempDir := t.TempDir()
	db, err := database.NewSQLiteDB(filepath.Join(tempDir, "media_cleanup.db"))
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

	if _, err := db.Exec(ctx, `INSERT INTO subjects (id, code, name) VALUES (?, ?, ?)`, "sub1", "IPA", "Ilmu Pengetahuan Alam"); err != nil {
		t.Fatalf("seed subject: %v", err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO question_banks (id, subject_id, title, status) VALUES (?, ?, ?, ?)`, "qb1", "sub1", "Bank Uji Media", "draft"); err != nil {
		t.Fatalf("seed bank: %v", err)
	}

	uploadsDir := filepath.Join(tempDir, "uploads")
	questionsDir := filepath.Join(uploadsDir, "questions")
	if err := os.MkdirAll(questionsDir, 0755); err != nil {
		t.Fatalf("buat dir uploads: %v", err)
	}

	return NewAssessmentRepository(db, uploadsDir), "qb1", questionsDir
}

func createDummyUploadFile(t *testing.T, dir, filename string) string {
	t.Helper()
	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, []byte("fake-webp-data"), 0644); err != nil {
		t.Fatalf("tulis file dummy %s: %v", filename, err)
	}
	return "/uploads/questions/" + filename
}

func assertFileExists(t *testing.T, path string, shouldExist bool) {
	t.Helper()
	_, err := os.Stat(path)
	exists := err == nil
	if exists != shouldExist {
		t.Fatalf("status file %s: ingin exists=%v, dapat exists=%v (err=%v)", path, shouldExist, exists, err)
	}
}

func TestDeleteAndDuplicateQuestionMediaCleanup(t *testing.T) {
	repo, bankID, qDir := newMediaCleanupFixture(t)
	ctx := context.Background()

	urlPrompt1 := createDummyUploadFile(t, qDir, "img-prompt-1.webp")
	urlPrompt2 := createDummyUploadFile(t, qDir, "img-prompt-2.webp")
	urlStimulus := createDummyUploadFile(t, qDir, "img-stimulus.webp")
	urlOptA1 := createDummyUploadFile(t, qDir, "img-opt-a1.webp")
	urlOptA2 := createDummyUploadFile(t, qDir, "img-opt-a2.webp")

	req := &models.CreateQuestionRequest{
		Type:      "multiple_choice",
		Prompt:    "Perhatikan ![](" + urlPrompt1 + ") dan ![](" + urlPrompt2 + ") berikut.",
		MediaType: "image",
		MediaURL:  &urlStimulus,
		Options: []models.QuestionOption{
			{Key: "A", Text: "Opsi A\n\n![](" + urlOptA2 + ")", ImageURL: urlOptA1, IsCorrect: true},
			{Key: "B", Text: "Opsi B", IsCorrect: false},
		},
	}

	q1, err := repo.CreateQuestion(ctx, bankID, req)
	if err != nil {
		t.Fatalf("create q1: %v", err)
	}
	// Simulasi duplikat soal yang merujuk gambar yang sama
	q2, err := repo.CreateQuestion(ctx, bankID, req)
	if err != nil {
		t.Fatalf("create duplicate q2: %v", err)
	}

	// Hapus q1 -> gambar tidak boleh terhapus karena masih dipakai oleh q2
	if err := repo.DeleteQuestion(ctx, q1.ID); err != nil {
		t.Fatalf("delete q1: %v", err)
	}
	for _, fn := range []string{"img-prompt-1.webp", "img-prompt-2.webp", "img-stimulus.webp", "img-opt-a1.webp", "img-opt-a2.webp"} {
		assertFileExists(t, filepath.Join(qDir, fn), true)
	}

	// Hapus q2 (soal terakhir yang merujuk gambar tersebut) -> semua file harus otomatis terhapus
	if err := repo.DeleteQuestion(ctx, q2.ID); err != nil {
		t.Fatalf("delete q2: %v", err)
	}
	for _, fn := range []string{"img-prompt-1.webp", "img-prompt-2.webp", "img-stimulus.webp", "img-opt-a1.webp", "img-opt-a2.webp"} {
		assertFileExists(t, filepath.Join(qDir, fn), false)
	}
}

func TestUpdateQuestionMediaCleanup(t *testing.T) {
	repo, bankID, qDir := newMediaCleanupFixture(t)
	ctx := context.Background()

	urlKeep := createDummyUploadFile(t, qDir, "img-keep.webp")
	urlDrop := createDummyUploadFile(t, qDir, "img-drop.webp")
	urlOptDrop := createDummyUploadFile(t, qDir, "img-opt-drop.webp")

	created, err := repo.CreateQuestion(ctx, bankID, &models.CreateQuestionRequest{
		Type:      "multiple_choice",
		Prompt:    "Soal ![](" + urlKeep + ") dan ![](" + urlDrop + ")",
		MediaType: "none",
		Options: []models.QuestionOption{
			{Key: "A", Text: "A\n\n![](" + urlOptDrop + ")", IsCorrect: true},
			{Key: "B", Text: "B", IsCorrect: false},
		},
	})
	if err != nil {
		t.Fatalf("create question: %v", err)
	}

	// Edit soal: hapus urlDrop dan urlOptDrop, pertahankan urlKeep
	_, err = repo.UpdateQuestion(ctx, created.ID, &models.UpdateQuestionRequest{
		Type:      "multiple_choice",
		Prompt:    "Soal ![](" + urlKeep + ") saja",
		MediaType: "none",
		Options: []models.QuestionOption{
			{Key: "A", Text: "A", IsCorrect: true},
			{Key: "B", Text: "B", IsCorrect: false},
		},
	})
	if err != nil {
		t.Fatalf("update question: %v", err)
	}

	assertFileExists(t, filepath.Join(qDir, "img-keep.webp"), true)
	assertFileExists(t, filepath.Join(qDir, "img-drop.webp"), false)
	assertFileExists(t, filepath.Join(qDir, "img-opt-drop.webp"), false)
}
