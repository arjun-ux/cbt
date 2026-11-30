package service

import (
	"context"
	"errors"
	"strings"

	"cbt-backend/internal/models"
	"cbt-backend/internal/repository"
)

type AssessmentService struct {
	repo *repository.AssessmentRepository
}

func NewAssessmentService(repo *repository.AssessmentRepository) *AssessmentService {
	return &AssessmentService{
		repo: repo,
	}
}

// ============================================================================
// 1. BANK SOAL (QUESTION BANKS)
// ============================================================================

func (s *AssessmentService) GetQuestionBanks(ctx context.Context, subjectID string, search string, status string, teacherID string) ([]models.QuestionBankListItem, error) {
	return s.repo.GetQuestionBanks(ctx, subjectID, search, status, teacherID)
}

func (s *AssessmentService) UpdateQuestionBankStatus(ctx context.Context, id string, status string) (*models.QuestionBankDetail, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id bank soal tidak valid")
	}
	return s.repo.UpdateQuestionBankStatus(ctx, id, status)
}

func (s *AssessmentService) GetQuestionBankByID(ctx context.Context, id string) (*models.QuestionBankDetail, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id bank soal tidak valid")
	}
	return s.repo.GetQuestionBankByID(ctx, id)
}

func (s *AssessmentService) CreateQuestionBank(ctx context.Context, req *models.CreateQuestionBankRequest, createdByUserID string) (*models.QuestionBankDetail, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul bank soal wajib diisi")
	}
	if strings.TrimSpace(req.SubjectID) == "" {
		return nil, errors.New("mata pelajaran wajib dipilih")
	}

	return s.repo.CreateQuestionBank(ctx, req, createdByUserID)
}

func (s *AssessmentService) UpdateQuestionBank(ctx context.Context, id string, req *models.UpdateQuestionBankRequest, keepTeacherID bool) (*models.QuestionBankDetail, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id bank soal tidak valid")
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul bank soal wajib diisi")
	}
	if strings.TrimSpace(req.SubjectID) == "" {
		return nil, errors.New("mata pelajaran wajib dipilih")
	}
	if req.Status != nil && *req.Status != "" {
		st := strings.ToLower(strings.TrimSpace(*req.Status))
		if st != "draft" && st != "rilis" {
			return nil, errors.New("status bank soal tidak valid, pilih 'draft' atau 'rilis'")
		}
		req.Status = &st
	}

	return s.repo.UpdateQuestionBank(ctx, id, req, keepTeacherID)
}

func (s *AssessmentService) CanTeacherAccessBank(ctx context.Context, bankID string, userID string) (bool, error) {
	if strings.TrimSpace(bankID) == "" || strings.TrimSpace(userID) == "" {
		return false, errors.New("id tidak valid")
	}
	return s.repo.CanTeacherAccessBank(ctx, bankID, userID)
}

func (s *AssessmentService) CanTeacherAccessQuestion(ctx context.Context, questionID string, userID string) (bool, error) {
	if strings.TrimSpace(questionID) == "" || strings.TrimSpace(userID) == "" {
		return false, errors.New("id tidak valid")
	}
	return s.repo.CanTeacherAccessQuestion(ctx, questionID, userID)
}

func (s *AssessmentService) DeleteQuestionBank(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id bank soal tidak valid")
	}
	return s.repo.DeleteQuestionBank(ctx, id)
}

// ============================================================================
// 2. BUTIR PERTANYAAN (QUESTIONS)
// ============================================================================

func (s *AssessmentService) GetQuestionByID(ctx context.Context, id string) (*models.QuestionDetail, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id butir soal tidak valid")
	}
	return s.repo.GetQuestionByID(ctx, id)
}

func (s *AssessmentService) CreateQuestion(ctx context.Context, bankID string, req *models.CreateQuestionRequest) (*models.QuestionDetail, error) {
	if strings.TrimSpace(bankID) == "" {
		return nil, errors.New("id bank soal wajib disertakan")
	}
	req.Prompt = strings.TrimSpace(req.Prompt)
	if req.Prompt == "" {
		return nil, errors.New("teks soal / pertanyaan wajib diisi")
	}

	if req.Type != "multiple_choice" && req.Type != "essay" {
		req.Type = "multiple_choice"
	}

	if req.Type == "multiple_choice" {
		var cleanOpts []models.QuestionOption
		letters := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}
		for _, opt := range req.Options {
			cText := strings.TrimSpace(opt.Text)
			cImg := strings.TrimSpace(opt.ImageURL)
			if cText != "" || cImg != "" {
				assignedKey := opt.Key
				if len(cleanOpts) < len(letters) {
					assignedKey = letters[len(cleanOpts)]
				}
				cleanOpts = append(cleanOpts, models.QuestionOption{
					Key:       assignedKey,
					Text:      cText,
					ImageURL:  opt.ImageURL,
					IsCorrect: opt.IsCorrect,
				})
			}
		}
		req.Options = cleanOpts

		if len(req.Options) < 2 {
			return nil, errors.New("soal pilihan ganda minimal harus memiliki 2 opsi jawaban")
		}
		hasCorrect := false
		for _, opt := range req.Options {
			if opt.IsCorrect {
				hasCorrect = true
				break
			}
		}
		if !hasCorrect {
			return nil, errors.New("pilihan ganda wajib menentukan setidaknya satu kunci jawaban yang benar")
		}
	}

	return s.repo.CreateQuestion(ctx, bankID, req)
}

func (s *AssessmentService) UpdateQuestion(ctx context.Context, id string, req *models.UpdateQuestionRequest) (*models.QuestionDetail, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id butir soal tidak valid")
	}
	req.Prompt = strings.TrimSpace(req.Prompt)
	if req.Prompt == "" {
		return nil, errors.New("teks soal / pertanyaan wajib diisi")
	}

	if req.Type != "multiple_choice" && req.Type != "essay" {
		req.Type = "multiple_choice"
	}

	if req.Type == "multiple_choice" {
		var cleanOpts []models.QuestionOption
		letters := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}
		for _, opt := range req.Options {
			cText := strings.TrimSpace(opt.Text)
			cImg := strings.TrimSpace(opt.ImageURL)
			if cText != "" || cImg != "" {
				assignedKey := opt.Key
				if len(cleanOpts) < len(letters) {
					assignedKey = letters[len(cleanOpts)]
				}
				cleanOpts = append(cleanOpts, models.QuestionOption{
					Key:       assignedKey,
					Text:      cText,
					ImageURL:  opt.ImageURL,
					IsCorrect: opt.IsCorrect,
				})
			}
		}
		req.Options = cleanOpts

		if len(req.Options) < 2 {
			return nil, errors.New("soal pilihan ganda minimal harus memiliki 2 opsi jawaban")
		}
		hasCorrect := false
		for _, opt := range req.Options {
			if opt.IsCorrect {
				hasCorrect = true
				break
			}
		}
		if !hasCorrect {
			return nil, errors.New("pilihan ganda wajib menentukan setidaknya satu kunci jawaban yang benar")
		}
	}

	return s.repo.UpdateQuestion(ctx, id, req)
}

func (s *AssessmentService) DeleteQuestion(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id butir soal tidak valid")
	}
	return s.repo.DeleteQuestion(ctx, id)
}
