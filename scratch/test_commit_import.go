package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"lms-backend/internal/config"
	"lms-backend/internal/database"
	"lms-backend/internal/models"
	"lms-backend/internal/repository"
	"lms-backend/internal/service"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Config error: %v\n", err)
		return
	}
	db, err := database.NewPostgresPool(cfg)
	if err != nil {
		fmt.Printf("Database connection error: %v\n", err)
		return
	}
	defer db.Close()

	repo := repository.NewAssessmentRepository(db, filepath.Join("backend", "uploads"))
	banks, err := repo.GetQuestionBanks(context.Background(), "", "", "")
	if err != nil || len(banks) == 0 {
		fmt.Printf("GetQuestionBanks error: %v\n", err)
		return
	}
	bankID := banks[0].ID
	svc := service.NewAssessmentService(repo)

	docxBytes, err := os.ReadFile("Soal IPA IX.docx")
	if err != nil {
		fmt.Printf("ReadFile error: %v\n", err)
		return
	}

	valResp, err := svc.ValidateQuestionImport(context.Background(), bankID, docxBytes, "Soal IPA IX.docx")
	if err != nil {
		fmt.Printf("Validate error: %v\n", err)
		return
	}

	commitReq := models.CommitQuestionImportRequest{
		StagingDir:      valResp.StagingDir,
		Rows:            valResp.Rows,
		ReplaceExisting: true,
		SkipErrors:      false,
	}

	commitResp, err := svc.CommitQuestionImport(context.Background(), bankID, &commitReq)
	if err != nil {
		fmt.Printf("Commit error: %v\n", err)
		return
	}
	fmt.Printf("SUCCESS! Committed: %d questions, Skipped: %d\n", commitResp.ImportedCount, commitResp.SkippedCount)

	detail, err := repo.GetQuestionBankByID(context.Background(), bankID)
	if err != nil {
		fmt.Printf("GetQuestionBankByID error: %v\n", err)
		return
	}

	fmt.Printf("\n=== BUTIR SOAL SETELAH COMMIT IMPORT ULANG ===\n")
	for idx, q := range detail.Questions {
		promptSnippet := q.Prompt
		if len(promptSnippet) > 60 {
			promptSnippet = promptSnippet[:60] + "..."
		}
		promptSnippet = fmt.Sprintf("%-63s", promptSnippet)
		fmt.Printf("No %2d | Type: %-15s | CreatedAt: %s | Prompt: %s\n",
			idx+1, q.Type, q.CreatedAt.Format("15:04:05.000"), promptSnippet)
	}

	// Cek butir soal nomor 31 (soal esai nomor 1 dengan tabel)
	if len(detail.Questions) >= 31 {
		fmt.Printf("\n=== KONTEN LENGKAP SOAL NOMOR 31 (ESAI #1) ===\n")
		fmt.Println(detail.Questions[30].Prompt)
	}
}
