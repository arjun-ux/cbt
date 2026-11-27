package service

import (
	"context"
	"errors"
	"strings"

	"lms-backend/internal/models"
	"lms-backend/internal/repository"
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
// 1. BANK SOAL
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

func (s *AssessmentService) UpdateQuestionBank(ctx context.Context, id string, req *models.UpdateQuestionBankRequest) (*models.QuestionBankDetail, error) {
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

	return s.repo.UpdateQuestionBank(ctx, id, req)
}

func (s *AssessmentService) DeleteQuestionBank(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id bank soal tidak valid")
	}
	return s.repo.DeleteQuestionBank(ctx, id)
}

// ============================================================================
// 2. BUTIR PERTANYAAN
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

// ============================================================================
// 3. TUGAS (ASSIGNMENTS) & PENGUMPULAN
// ============================================================================

func (s *AssessmentService) GetAssignmentsByCourse(ctx context.Context, courseID string) ([]models.AssignmentListItem, error) {
	if strings.TrimSpace(courseID) == "" {
		return nil, errors.New("id kursus wajib disertakan")
	}
	return s.repo.GetAssignmentsByCourse(ctx, courseID)
}

func (s *AssessmentService) GetAssignmentByID(ctx context.Context, id string) (*models.AssignmentListItem, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id tugas tidak valid")
	}
	return s.repo.GetAssignmentByID(ctx, id)
}

func (s *AssessmentService) CreateAssignment(ctx context.Context, req *models.CreateAssignmentRequest) (*models.AssignmentListItem, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul tugas wajib diisi")
	}
	if strings.TrimSpace(req.CourseID) == "" {
		return nil, errors.New("id kursus wajib disertakan")
	}
	if req.DueDate.IsZero() {
		return nil, errors.New("batas waktu pengumpulan (due date) wajib diatur")
	}
	if req.MaxScore <= 0 {
		req.MaxScore = 100.00
	}

	return s.repo.CreateAssignment(ctx, req)
}

func (s *AssessmentService) UpdateAssignment(ctx context.Context, id string, req *models.UpdateAssignmentRequest) (*models.AssignmentListItem, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id tugas tidak valid")
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul tugas wajib diisi")
	}
	if req.DueDate.IsZero() {
		return nil, errors.New("batas waktu pengumpulan (due date) wajib diatur")
	}
	if req.MaxScore <= 0 {
		req.MaxScore = 100.00
	}

	return s.repo.UpdateAssignment(ctx, id, req)
}

func (s *AssessmentService) DeleteAssignment(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id tugas tidak valid")
	}
	return s.repo.DeleteAssignment(ctx, id)
}

func (s *AssessmentService) GetSubmissions(ctx context.Context, assignmentID string) ([]models.AssignmentSubmissionListItem, error) {
	if strings.TrimSpace(assignmentID) == "" {
		return nil, errors.New("id tugas tidak valid")
	}
	return s.repo.GetSubmissions(ctx, assignmentID)
}

func (s *AssessmentService) GradeSubmission(ctx context.Context, submissionID string, req *models.GradeSubmissionRequest) error {
	if strings.TrimSpace(submissionID) == "" {
		return errors.New("id pengumpulan tugas tidak valid")
	}
	if req.Score < 0 || req.Score > 100 {
		return errors.New("nilai tugas harus berada dalam rentang 0 s/d 100")
	}
	return s.repo.GradeSubmission(ctx, submissionID, req)
}

// ============================================================================
// 4. KUIS (QUIZZES) & BUTIR KUIS
// ============================================================================

func (s *AssessmentService) GetQuizzesByCourse(ctx context.Context, courseID string) ([]models.QuizListItem, error) {
	if strings.TrimSpace(courseID) == "" {
		return nil, errors.New("id kursus wajib disertakan")
	}
	return s.repo.GetQuizzesByCourse(ctx, courseID)
}

func (s *AssessmentService) GetQuizByID(ctx context.Context, id string) (*models.QuizDetail, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id kuis tidak valid")
	}
	return s.repo.GetQuizByID(ctx, id)
}

func (s *AssessmentService) CreateQuiz(ctx context.Context, req *models.CreateQuizRequest) (*models.QuizListItem, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul kuis wajib diisi")
	}
	if strings.TrimSpace(req.CourseID) == "" {
		return nil, errors.New("id kursus wajib disertakan")
	}
	if req.DurationMinutes <= 0 {
		req.DurationMinutes = 60
	}
	if !req.StartTime.IsZero() && !req.EndTime.IsZero() && req.EndTime.Before(req.StartTime) {
		return nil, errors.New("waktu selesai kuis tidak boleh lebih awal dari waktu mulai")
	}

	return s.repo.CreateQuiz(ctx, req)
}

func (s *AssessmentService) UpdateQuiz(ctx context.Context, id string, req *models.UpdateQuizRequest) (*models.QuizListItem, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id kuis tidak valid")
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul kuis wajib diisi")
	}
	if req.DurationMinutes <= 0 {
		req.DurationMinutes = 60
	}
	if !req.StartTime.IsZero() && !req.EndTime.IsZero() && req.EndTime.Before(req.StartTime) {
		return nil, errors.New("waktu selesai kuis tidak boleh lebih awal dari waktu mulai")
	}

	return s.repo.UpdateQuiz(ctx, id, req)
}

func (s *AssessmentService) DeleteQuiz(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id kuis tidak valid")
	}
	return s.repo.DeleteQuiz(ctx, id)
}

func (s *AssessmentService) AddQuestionToQuiz(ctx context.Context, quizID string, req *models.AddQuizQuestionRequest) error {
	if strings.TrimSpace(quizID) == "" {
		return errors.New("id kuis tidak valid")
	}
	if strings.TrimSpace(req.QuestionID) == "" {
		return errors.New("butir pertanyaan wajib dipilih")
	}
	if req.Points <= 0 {
		req.Points = 10.00
	}
	return s.repo.AddQuestionToQuiz(ctx, quizID, req)
}

func (s *AssessmentService) RemoveQuestionFromQuiz(ctx context.Context, quizID string, questionID string) error {
	if strings.TrimSpace(quizID) == "" || strings.TrimSpace(questionID) == "" {
		return errors.New("parameter quizID dan questionID wajib disertakan")
	}
	return s.repo.RemoveQuestionFromQuiz(ctx, quizID, questionID)
}
