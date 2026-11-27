package service

import (
	"context"
	"errors"
	"math"
	"strings"

	"lms-backend/internal/models"
	"lms-backend/internal/repository"
)

type CourseService struct {
	courseRepo *repository.CourseRepository
}

func NewCourseService(courseRepo *repository.CourseRepository) *CourseService {
	return &CourseService{courseRepo: courseRepo}
}

// ListCourses mengambil daftar kursus dengan pagination meta
func (s *CourseService) ListCourses(ctx context.Context, filter models.CourseFilterQuery) (*models.PaginatedData, error) {
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}

	items, totalItems, err := s.courseRepo.ListCourses(ctx, filter)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(filter.Limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	return &models.PaginatedData{
		Items: items,
		Meta: models.PaginationMeta{
			CurrentPage: filter.Page,
			PerPage:     filter.Limit,
			TotalItems:  totalItems,
			TotalPages:  totalPages,
		},
	}, nil
}

// GetCourseByID mengambil detail kursus beserta silabus dan lampirannya
func (s *CourseService) GetCourseByID(ctx context.Context, id string) (*models.CourseDetailResponse, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("ID kursus wajib disertakan")
	}
	return s.courseRepo.GetCourseByID(ctx, id)
}

// CreateCourse memvalidasi dan membuat kursus baru
func (s *CourseService) CreateCourse(ctx context.Context, req *models.CreateCourseRequest) (*models.CourseListItem, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul kursus tidak boleh kosong")
	}
	if req.SubjectID == "" {
		return nil, errors.New("mata pelajaran wajib dipilih")
	}
	if req.ClassID == "" {
		return nil, errors.New("rombel kelas wajib dipilih")
	}
	if req.TeacherID != nil && strings.TrimSpace(*req.TeacherID) == "" {
		req.TeacherID = nil
	}

	if req.Status == "" {
		req.Status = "published"
	}
	if req.Status != "draft" && req.Status != "published" && req.Status != "archived" {
		return nil, errors.New("status kursus tidak valid (draft, published, atau archived)")
	}

	return s.courseRepo.CreateCourse(ctx, req)
}

// UpdateCourse memvalidasi dan memperbarui kursus
func (s *CourseService) UpdateCourse(ctx context.Context, id string, req *models.UpdateCourseRequest) (*models.CourseListItem, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("ID kursus wajib disertakan")
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul kursus tidak boleh kosong")
	}
	if req.SubjectID == "" {
		return nil, errors.New("mata pelajaran wajib dipilih")
	}
	if req.ClassID == "" {
		return nil, errors.New("rombel kelas wajib dipilih")
	}
	if req.TeacherID != nil && strings.TrimSpace(*req.TeacherID) == "" {
		req.TeacherID = nil
	}
	if req.Status != "draft" && req.Status != "published" && req.Status != "archived" {
		return nil, errors.New("status kursus tidak valid (draft, published, atau archived)")
	}

	return s.courseRepo.UpdateCourse(ctx, id, req)
}

// DeleteCourse menghapus kursus
func (s *CourseService) DeleteCourse(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("ID kursus wajib disertakan")
	}
	return s.courseRepo.DeleteCourse(ctx, id)
}

// SyncEnrollments menyinkronkan siswa aktif kelas ke kursus
func (s *CourseService) SyncEnrollments(ctx context.Context, courseID string) (int64, error) {
	if strings.TrimSpace(courseID) == "" {
		return 0, errors.New("ID kursus wajib disertakan")
	}
	return s.courseRepo.SyncEnrollments(ctx, courseID)
}

// ============================================================================
// SILABUS: SECTIONS & LESSONS
// ============================================================================

func (s *CourseService) CreateSection(ctx context.Context, courseID string, req *models.CreateSectionRequest) (*models.CourseSectionDetail, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul bab / modul tidak boleh kosong")
	}
	return s.courseRepo.CreateSection(ctx, courseID, req)
}

func (s *CourseService) UpdateSection(ctx context.Context, sectionID string, req *models.UpdateSectionRequest) (*models.CourseSectionDetail, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul bab / modul tidak boleh kosong")
	}
	return s.courseRepo.UpdateSection(ctx, sectionID, req)
}

func (s *CourseService) DeleteSection(ctx context.Context, sectionID string) error {
	if strings.TrimSpace(sectionID) == "" {
		return errors.New("ID bab silabus wajib disertakan")
	}
	return s.courseRepo.DeleteSection(ctx, sectionID)
}

func (s *CourseService) CreateLesson(ctx context.Context, sectionID string, req *models.CreateLessonRequest) (*models.LessonDetail, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul materi tidak boleh kosong")
	}
	if req.Type == "" {
		req.Type = "text"
	}
	validTypes := map[string]bool{"text": true, "video": true, "document": true, "embed": true}
	if !validTypes[req.Type] {
		return nil, errors.New("tipe materi tidak valid (text, video, document, embed)")
	}
	return s.courseRepo.CreateLesson(ctx, sectionID, req)
}

func (s *CourseService) UpdateLesson(ctx context.Context, lessonID string, req *models.UpdateLessonRequest) (*models.LessonDetail, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, errors.New("judul materi tidak boleh kosong")
	}
	validTypes := map[string]bool{"text": true, "video": true, "document": true, "embed": true}
	if !validTypes[req.Type] {
		return nil, errors.New("tipe materi tidak valid (text, video, document, embed)")
	}
	return s.courseRepo.UpdateLesson(ctx, lessonID, req)
}

func (s *CourseService) DeleteLesson(ctx context.Context, lessonID string) error {
	if strings.TrimSpace(lessonID) == "" {
		return errors.New("ID materi pembelajaran wajib disertakan")
	}
	return s.courseRepo.DeleteLesson(ctx, lessonID)
}

func (s *CourseService) GetLessonByID(ctx context.Context, lessonID string) (*models.LessonDetail, error) {
	if strings.TrimSpace(lessonID) == "" {
		return nil, errors.New("ID materi pembelajaran wajib disertakan")
	}
	return s.courseRepo.GetLessonByID(ctx, lessonID)
}
