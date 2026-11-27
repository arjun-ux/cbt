package service

import (
	"context"
	"errors"
	"strings"

	"lms-backend/internal/models"
	"lms-backend/internal/repository"
)

// GradebookService provides business logic for the Gradebook module
type GradebookService struct {
	gradebookRepo *repository.GradebookRepository
}

// NewGradebookService creates a new instance of GradebookService
func NewGradebookService(gradebookRepo *repository.GradebookRepository) *GradebookService {
	return &GradebookService{gradebookRepo: gradebookRepo}
}

// GetGradebookSelectorCourses retrieves accessible courses for dropdown filter
func (s *GradebookService) GetGradebookSelectorCourses(ctx context.Context, userID string, role string, academicYearID string) ([]models.GradebookCourseSelectorItem, error) {
	return s.gradebookRepo.GetGradebookSelectorCourses(ctx, userID, role, academicYearID)
}

// GetGradebookOverview returns the full ledger for a course
func (s *GradebookService) GetGradebookOverview(ctx context.Context, courseID string) (*models.GradebookOverviewResponse, error) {
	if strings.TrimSpace(courseID) == "" {
		return nil, errors.New("ID kursus wajib disertakan")
	}
	return s.gradebookRepo.GetGradebookOverview(ctx, courseID)
}

// UpdateGradeSettings updates KKM, weight formulas, and lock status
func (s *GradebookService) UpdateGradeSettings(ctx context.Context, courseID string, req *models.UpdateGradeSettingsRequest, userID string) error {
	if strings.TrimSpace(courseID) == "" {
		return errors.New("ID kursus wajib disertakan")
	}
	if req.KKM < 0 || req.KKM > 100 {
		return errors.New("KKM harus berada di antara 0 dan 100")
	}
	if req.FormativeWeight < 0 || req.SummativeWeight < 0 {
		return errors.New("Bobot formatif dan sumatif tidak boleh bernilai negatif")
	}
	return s.gradebookRepo.UpdateGradeSettings(ctx, courseID, req, userID)
}

// CreateGradeItem creates a new grading column
func (s *GradebookService) CreateGradeItem(ctx context.Context, req *models.CreateGradeItemRequest) (*models.GradeItem, error) {
	if strings.TrimSpace(req.CourseID) == "" {
		return nil, errors.New("ID kursus wajib disertakan")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("Nama komponen nilai wajib diisi")
	}
	if req.MaxScore <= 0 {
		req.MaxScore = 100.00
	}
	if req.Weight < 0 {
		req.Weight = 10.00
	}
	if req.Category != "formative" && req.Category != "summative" {
		req.Category = "formative"
	}
	if req.ItemType == "" {
		req.ItemType = "manual"
	}
	return s.gradebookRepo.CreateGradeItem(ctx, req)
}

// UpdateGradeItem updates item properties
func (s *GradebookService) UpdateGradeItem(ctx context.Context, itemID string, req *models.UpdateGradeItemRequest) error {
	if strings.TrimSpace(itemID) == "" {
		return errors.New("ID komponen nilai wajib disertakan")
	}
	if strings.TrimSpace(req.Name) == "" {
		return errors.New("Nama komponen nilai tidak boleh kosong")
	}
	if req.Category != "formative" && req.Category != "summative" {
		req.Category = "formative"
	}
	return s.gradebookRepo.UpdateGradeItem(ctx, itemID, req)
}

// DeleteGradeItem removes a grade item
func (s *GradebookService) DeleteGradeItem(ctx context.Context, itemID string) error {
	if strings.TrimSpace(itemID) == "" {
		return errors.New("ID komponen nilai wajib disertakan")
	}
	return s.gradebookRepo.DeleteGradeItem(ctx, itemID)
}

// BatchSaveGrades saves inline edits for student grades
func (s *GradebookService) BatchSaveGrades(ctx context.Context, req *models.BatchSaveGradesRequest, userID string) error {
	if len(req.Grades) == 0 {
		return nil
	}
	for i := range req.Grades {
		if req.Grades[i].Score < 0 {
			req.Grades[i].Score = 0
		} else if req.Grades[i].Score > 100 {
			req.Grades[i].Score = 100
		}
	}
	return s.gradebookRepo.BatchSaveGrades(ctx, req, userID)
}

// GetAvailableCBTExams lists CBT exams that can be synced
func (s *GradebookService) GetAvailableCBTExams(ctx context.Context, courseID string) ([]models.AvailableCBTExamItem, error) {
	if strings.TrimSpace(courseID) == "" {
		return nil, errors.New("ID kursus wajib disertakan")
	}
	return s.gradebookRepo.GetAvailableCBTExams(ctx, courseID)
}

// SyncCBTExamToGradebook pulls CBT exam scores into gradebook
func (s *GradebookService) SyncCBTExamToGradebook(ctx context.Context, courseID string, req *models.SyncCBTExamRequest, userID string) (*models.GradeItem, error) {
	if strings.TrimSpace(courseID) == "" {
		return nil, errors.New("ID kursus wajib disertakan")
	}
	if strings.TrimSpace(req.ScheduleID) == "" {
		return nil, errors.New("ID jadwal ujian CBT wajib disertakan")
	}
	return s.gradebookRepo.SyncCBTExamToGradebook(ctx, courseID, req, userID)
}

// GetAvailableAssignments lists course assignments that can be synced
func (s *GradebookService) GetAvailableAssignments(ctx context.Context, courseID string) ([]models.AvailableAssignmentItem, error) {
	if strings.TrimSpace(courseID) == "" {
		return nil, errors.New("ID kursus wajib disertakan")
	}
	return s.gradebookRepo.GetAvailableAssignments(ctx, courseID)
}

// SyncAssignmentToGradebook pulls assignments into gradebook
func (s *GradebookService) SyncAssignmentToGradebook(ctx context.Context, courseID string, req *models.SyncAssignmentRequest, userID string) (*models.GradeItem, error) {
	if strings.TrimSpace(courseID) == "" {
		return nil, errors.New("ID kursus wajib disertakan")
	}
	if strings.TrimSpace(req.AssignmentID) == "" {
		return nil, errors.New("ID tugas wajib disertakan")
	}
	return s.gradebookRepo.SyncAssignmentToGradebook(ctx, courseID, req, userID)
}

// CurveGrades applies score normalization
func (s *GradebookService) CurveGrades(ctx context.Context, req *models.CurveGradesRequest, userID string) error {
	if strings.TrimSpace(req.GradeItemID) == "" {
		return errors.New("ID komponen nilai wajib disertakan")
	}
	if req.Method == "" {
		return errors.New("Metode katrol nilai wajib dipilih")
	}
	return s.gradebookRepo.CurveGrades(ctx, req, userID)
}
