package service

import (
	"context"
	"errors"
	"strings"

	"lms-backend/internal/models"
	"lms-backend/internal/repository"
)

type AcademicService struct {
	repo *repository.AcademicRepository
}

func NewAcademicService(repo *repository.AcademicRepository) *AcademicService {
	return &AcademicService{repo: repo}
}

// ============================================================================
// 1. TAHUN AJARAN & SEMESTER
// ============================================================================

func (s *AcademicService) GetAcademicYears(ctx context.Context) ([]models.AcademicYear, error) {
	return s.repo.GetAcademicYears(ctx)
}

func (s *AcademicService) CreateAcademicYear(ctx context.Context, req *models.CreateAcademicYearRequest) (*models.AcademicYear, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, errors.New("nama tahun ajaran wajib diisi (contoh: 2026/2027)")
	}
	if req.StartDate == "" || req.EndDate == "" {
		return nil, errors.New("tanggal mulai dan selesai tahun ajaran wajib diisi")
	}
	if req.StartDate >= req.EndDate {
		return nil, errors.New("tanggal mulai harus lebih awal dari tanggal selesai")
	}

	return s.repo.CreateAcademicYear(ctx, req)
}

func (s *AcademicService) SetActiveAcademicYear(ctx context.Context, yearID string) error {
	if strings.TrimSpace(yearID) == "" {
		return errors.New("ID tahun ajaran tidak valid")
	}
	return s.repo.SetActiveAcademicYear(ctx, yearID)
}

func (s *AcademicService) SetActiveSemester(ctx context.Context, semesterID string) error {
	if strings.TrimSpace(semesterID) == "" {
		return errors.New("ID semester tidak valid")
	}
	return s.repo.SetActiveSemester(ctx, semesterID)
}

// ============================================================================
// 2. ROMBONGAN BELAJAR (CLASSES)
// ============================================================================

func (s *AcademicService) GetClasses(ctx context.Context, semesterID string, gradeLevel int) ([]models.Class, error) {
	return s.repo.GetClasses(ctx, semesterID, gradeLevel)
}

func (s *AcademicService) GetClassByID(ctx context.Context, id string) (*models.Class, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("ID rombel kelas wajib diisi")
	}
	return s.repo.GetClassByID(ctx, id)
}

func (s *AcademicService) CreateClass(ctx context.Context, req *models.CreateClassRequest) (*models.Class, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, errors.New("nama kelas rombel wajib diisi (contoh: 7A, 8B)")
	}
	if strings.TrimSpace(req.SemesterID) == "" {
		return nil, errors.New("semester wajib dipilih")
	}
	if req.GradeLevel < 1 || req.GradeLevel > 13 {
		return nil, errors.New("tingkat kelas harus berada dalam rentang 1 s/d 13")
	}

	return s.repo.CreateClass(ctx, req)
}

func (s *AcademicService) UpdateClass(ctx context.Context, id string, req *models.UpdateClassRequest) (*models.Class, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("ID rombel kelas wajib diisi")
	}
	if req.Name != nil {
		cleanName := strings.TrimSpace(*req.Name)
		if cleanName == "" {
			return nil, errors.New("nama kelas rombel tidak boleh kosong")
		}
		req.Name = &cleanName
	}
	return s.repo.UpdateClass(ctx, id, req)
}

func (s *AcademicService) DeleteClass(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("ID rombel kelas wajib diisi")
	}
	return s.repo.DeleteClass(ctx, id)
}

func (s *AcademicService) GetTeachers(ctx context.Context) ([]models.TeacherOption, error) {
	return s.repo.GetTeachers(ctx)
}

func (s *AcademicService) GetClassStudents(ctx context.Context, classID string) ([]models.ClassStudent, error) {
	if strings.TrimSpace(classID) == "" {
		return nil, errors.New("ID rombel kelas wajib diisi")
	}
	return s.repo.GetClassStudents(ctx, classID)
}

func (s *AcademicService) EnrollStudents(ctx context.Context, classID string, studentProfileIDs []string) (int, error) {
	if strings.TrimSpace(classID) == "" {
		return 0, errors.New("ID rombel kelas wajib diisi")
	}
	if len(studentProfileIDs) == 0 {
		return 0, errors.New("pilih minimal satu siswa untuk didaftarkan")
	}
	return s.repo.EnrollStudents(ctx, classID, studentProfileIDs)
}

func (s *AcademicService) RemoveStudentFromClass(ctx context.Context, classID, studentProfileID string) error {
	if strings.TrimSpace(classID) == "" || strings.TrimSpace(studentProfileID) == "" {
		return errors.New("ID rombel dan ID siswa wajib diisi")
	}
	return s.repo.RemoveStudentFromClass(ctx, classID, studentProfileID)
}

func (s *AcademicService) GetAvailableStudentsForClass(ctx context.Context, classID string) ([]models.ClassStudent, error) {
	if strings.TrimSpace(classID) == "" {
		return nil, errors.New("ID rombel kelas wajib diisi")
	}
	return s.repo.GetAvailableStudentsForClass(ctx, classID)
}

// ============================================================================
// 3. MATA PELAJARAN (SUBJECTS)
// ============================================================================

func (s *AcademicService) GetSubjects(ctx context.Context) ([]models.Subject, error) {
	return s.repo.GetSubjects(ctx)
}

func (s *AcademicService) CreateSubject(ctx context.Context, req *models.CreateSubjectRequest) (*models.Subject, error) {
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	req.Name = strings.TrimSpace(req.Name)

	if req.Code == "" {
		return nil, errors.New("kode mata pelajaran wajib diisi (contoh: MTK, BIN)")
	}
	if req.Name == "" {
		return nil, errors.New("nama mata pelajaran wajib diisi")
	}

	return s.repo.CreateSubject(ctx, req)
}

func (s *AcademicService) GetSubjectByID(ctx context.Context, id string) (*models.Subject, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("ID mata pelajaran wajib diisi")
	}
	return s.repo.GetSubjectByID(ctx, id)
}

func (s *AcademicService) UpdateSubject(ctx context.Context, id string, req *models.UpdateSubjectRequest) (*models.Subject, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("ID mata pelajaran wajib diisi")
	}
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	req.Name = strings.TrimSpace(req.Name)

	if req.Code == "" {
		return nil, errors.New("kode mata pelajaran wajib diisi")
	}
	if req.Name == "" {
		return nil, errors.New("nama mata pelajaran wajib diisi")
	}

	return s.repo.UpdateSubject(ctx, id, req)
}

func (s *AcademicService) DeleteSubject(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("ID mata pelajaran wajib diisi")
	}
	return s.repo.DeleteSubject(ctx, id)
}
