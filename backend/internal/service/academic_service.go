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
// 2. PROGRAM SEKOLAH / DEPARTEMEN
// ============================================================================

func (s *AcademicService) GetDepartments(ctx context.Context) ([]models.Department, error) {
	return s.repo.GetDepartments(ctx)
}

func (s *AcademicService) CreateDepartment(ctx context.Context, req *models.CreateDepartmentRequest) (*models.Department, error) {
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	req.Name = strings.TrimSpace(req.Name)

	if req.Code == "" {
		return nil, errors.New("kode program wajib diisi (contoh: REG, BILING, TAHFIDZ)")
	}
	if req.Name == "" {
		return nil, errors.New("nama program wajib diisi")
	}

	return s.repo.CreateDepartment(ctx, req)
}

func (s *AcademicService) UpdateDepartment(ctx context.Context, id string, req *models.UpdateDepartmentRequest) (*models.Department, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("ID program sekolah wajib disertakan")
	}
	return s.repo.UpdateDepartment(ctx, id, req)
}

// ============================================================================
// 3. ROMBONGAN BELAJAR (CLASSES)
// ============================================================================

func (s *AcademicService) GetClasses(ctx context.Context, semesterID, departmentID string, gradeLevel int) ([]models.Class, error) {
	return s.repo.GetClasses(ctx, semesterID, departmentID, gradeLevel)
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
		return nil, errors.New("nama rombel kelas wajib diisi (contoh: VII-A, VIII-B)")
	}
	if req.SemesterID == "" {
		return nil, errors.New("periode semester wajib dipilih")
	}
	if req.DepartmentID == "" {
		return nil, errors.New("program sekolah wajib dipilih")
	}
	if req.GradeLevel < 7 || req.GradeLevel > 9 {
		return nil, errors.New("tingkat kelas SMP harus antara kelas 7, 8, atau 9")
	}

	return s.repo.CreateClass(ctx, req)
}

func (s *AcademicService) UpdateClass(ctx context.Context, id string, req *models.UpdateClassRequest) (*models.Class, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("ID rombel kelas tidak valid")
	}
	return s.repo.UpdateClass(ctx, id, req)
}

func (s *AcademicService) DeleteClass(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("ID rombel kelas tidak valid")
	}
	return s.repo.DeleteClass(ctx, id)
}

func (s *AcademicService) GetTeachers(ctx context.Context) ([]models.TeacherOption, error) {
	return s.repo.GetTeachers(ctx)
}

func (s *AcademicService) GetClassStudents(ctx context.Context, classID string) ([]models.ClassStudent, error) {
	if strings.TrimSpace(classID) == "" {
		return nil, errors.New("ID rombel kelas tidak valid")
	}
	return s.repo.GetClassStudents(ctx, classID)
}

func (s *AcademicService) EnrollStudents(ctx context.Context, classID string, studentProfileIDs []string) (int, error) {
	if strings.TrimSpace(classID) == "" {
		return 0, errors.New("ID rombel kelas tidak valid")
	}
	if len(studentProfileIDs) == 0 {
		return 0, errors.New("daftar siswa yang akan dimasukkan tidak boleh kosong")
	}
	return s.repo.EnrollStudents(ctx, classID, studentProfileIDs)
}

func (s *AcademicService) RemoveStudentFromClass(ctx context.Context, classID, studentProfileID string) error {
	if strings.TrimSpace(classID) == "" || strings.TrimSpace(studentProfileID) == "" {
		return errors.New("ID rombel atau ID profil siswa tidak valid")
	}
	return s.repo.RemoveStudentFromClass(ctx, classID, studentProfileID)
}

func (s *AcademicService) GetAvailableStudentsForClass(ctx context.Context, classID string) ([]models.ClassStudent, error) {
	if strings.TrimSpace(classID) == "" {
		return nil, errors.New("ID rombel kelas tidak valid")
	}
	return s.repo.GetAvailableStudentsForClass(ctx, classID)
}

// ============================================================================
// 4. MATA PELAJARAN (SUBJECTS)
// ============================================================================

func (s *AcademicService) GetSubjects(ctx context.Context) ([]models.Subject, error) {
	return s.repo.GetSubjects(ctx)
}

func (s *AcademicService) CreateSubject(ctx context.Context, req *models.CreateSubjectRequest) (*models.Subject, error) {
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	req.Name = strings.TrimSpace(req.Name)

	if req.Code == "" {
		return nil, errors.New("kode mata pelajaran wajib diisi (contoh: MTK-7)")
	}
	if req.Name == "" {
		return nil, errors.New("nama mata pelajaran wajib diisi")
	}

	return s.repo.CreateSubject(ctx, req)
}

func (s *AcademicService) UpdateSubject(ctx context.Context, id string, req *models.UpdateSubjectRequest) (*models.Subject, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("ID mata pelajaran wajib disertakan")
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
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("ID mata pelajaran wajib disertakan")
	}
	return s.repo.DeleteSubject(ctx, id)
}

// ============================================================================
// 5. MESIN KENAIKAN KELAS & KELULUSAN SMP (PROMOTION ENGINE)
// ============================================================================

func (s *AcademicService) GetPromotionCandidates(ctx context.Context, classID string) ([]models.PromotionCandidate, error) {
	if strings.TrimSpace(classID) == "" {
		return nil, errors.New("ID rombel kelas asal wajib diisi")
	}
	return s.repo.GetPromotionCandidates(ctx, classID)
}

func (s *AcademicService) ExecutePromotion(ctx context.Context, req *models.ExecutePromotionRequest, processedByUserID string) (*models.PromotionExecutionResult, error) {
	if strings.TrimSpace(req.AcademicYearID) == "" {
		return nil, errors.New("tahun ajaran akademik wajib dipilih")
	}
	if strings.TrimSpace(req.FromClassID) == "" {
		return nil, errors.New("rombel kelas asal wajib dipilih")
	}
	if len(req.StudentIDs) == 0 {
		return nil, errors.New("pilih minimal 1 siswa untuk dieksekusi proses promosinya")
	}

	action := strings.ToLower(strings.TrimSpace(req.ActionType))
	if action != "promote" && action != "retain" && action != "graduate" {
		return nil, errors.New("tipe aksi promosi tidak valid (pilihan: promote, retain, graduate)")
	}
	req.ActionType = action

	if action == "promote" && (req.ToClassID == nil || *req.ToClassID == "") {
		// Catatan: Jika naik kelas, sebaiknya kelas tujuan ditentukan.
		// Namun jika belum ada kelas tujuan, sistem tetap dapat menaikkan tingkat kelas siswa.
	}

	return s.repo.ExecutePromotion(ctx, req, processedByUserID)
}

func (s *AcademicService) GetPromotionHistory(ctx context.Context, academicYearID, fromClassID string, limit int) ([]models.StudentPromotion, error) {
	return s.repo.GetPromotionHistory(ctx, academicYearID, fromClassID, limit)
}
