package models

import (
	"time"
)

// AcademicYear merepresentasikan periode tahun ajaran akademik (contoh: 2026/2027)
type AcademicYear struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	StartDate string     `json:"start_date"`
	EndDate   string     `json:"end_date"`
	IsActive  bool       `json:"is_active"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Semesters []Semester `json:"semesters,omitempty"`
}

type CreateAcademicYearRequest struct {
	Name      string `json:"name"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	IsActive  bool   `json:"is_active"`
}

// Semester merepresentasikan semester dalam tahun ajaran (Ganjil / Genap)
type Semester struct {
	ID             string    `json:"id"`
	AcademicYearID string    `json:"academic_year_id"`
	Name           string    `json:"name"`
	StartDate      string    `json:"start_date"`
	EndDate        string    `json:"end_date"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateSemesterRequest struct {
	AcademicYearID string `json:"academic_year_id"`
	Name           string `json:"name"`
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
	IsActive       bool   `json:"is_active"`
}

// Department merepresentasikan program jalur sekolah SMP (Reguler, Bilingual, Tahfidz)
type Department struct {
	ID                 string    `json:"id"`
	Code               string    `json:"code"`
	Name               string    `json:"name"`
	HeadTeacherID      *string   `json:"head_teacher_id,omitempty"`
	HeadTeacherName    string    `json:"head_teacher_name,omitempty"`
	HeadTeacherNIP     string    `json:"head_teacher_nip,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	ActiveClassesCount int       `json:"active_classes_count"`
	TotalStudentsCount int       `json:"total_students_count"`
}

type CreateDepartmentRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type UpdateDepartmentRequest struct {
	Name          string  `json:"name"`
	HeadTeacherID *string `json:"head_teacher_id"`
}

// Class merepresentasikan rombongan belajar (Rombel) kelas SMP (VII-A, VIII-B, dll)
type Class struct {
	ID                  string     `json:"id"`
	SemesterID          string     `json:"semester_id"`
	DepartmentID        string     `json:"department_id"`
	HomeroomTeacherID   *string    `json:"homeroom_teacher_id,omitempty"`
	GradeLevel          int        `json:"grade_level"`
	Name                string     `json:"name"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
	DeletedAt           *time.Time `json:"deleted_at,omitempty"`
	DepartmentCode      string     `json:"department_code,omitempty"`
	DepartmentName      string     `json:"department_name,omitempty"`
	SemesterName        string     `json:"semester_name,omitempty"`
	AcademicYearName    string     `json:"academic_year_name,omitempty"`
	HomeroomTeacherName string     `json:"homeroom_teacher_name,omitempty"`
	HomeroomTeacherNIP  string     `json:"homeroom_teacher_nip,omitempty"`
	StudentCount        int        `json:"student_count"`
}

type CreateClassRequest struct {
	SemesterID        string  `json:"semester_id"`
	DepartmentID      string  `json:"department_id"`
	HomeroomTeacherID *string `json:"homeroom_teacher_id,omitempty"`
	GradeLevel        int     `json:"grade_level"`
	Name              string  `json:"name"`
}

type UpdateClassRequest struct {
	HomeroomTeacherID *string `json:"homeroom_teacher_id,omitempty"`
	Name              *string `json:"name,omitempty"`
}

// TeacherOption merepresentasikan profil guru untuk pilihan wali kelas
type TeacherOption struct {
	ID             string `json:"id"`
	UserID         string `json:"user_id"`
	FullName       string `json:"full_name"`
	EmployeeNumber string `json:"employee_number"`
	Specialization string `json:"specialization"`
}

// ClassStudent merepresentasikan penempatan siswa di rombel
type ClassStudent struct {
	ID             string     `json:"id"`
	ClassID        string     `json:"class_id"`
	StudentID      string     `json:"student_id"`
	AcademicStatus string     `json:"academic_status"` // active, promoted, retained, graduated, transferred
	EnrolledAt     time.Time  `json:"enrolled_at"`
	PromotedAt     *time.Time `json:"promoted_at,omitempty"`
	Notes          string     `json:"notes,omitempty"`
	StudentName    string     `json:"student_name,omitempty"`
	StudentNISN    string     `json:"student_nisn,omitempty"`
	Gender         string     `json:"gender,omitempty"`
	GradeLevel     int        `json:"grade_level,omitempty"`
}

type EnrollStudentsRequest struct {
	StudentIDs []string `json:"student_ids"`
}

// Subject merepresentasikan kurikulum mata pelajaran SMP
type Subject struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateSubjectRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type UpdateSubjectRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// PromotionCandidate adalah siswa dalam satu rombel yang dapat dievaluasi kenaikan kelasnya
type PromotionCandidate struct {
	StudentID         string     `json:"student_id"`
	UserID            string     `json:"user_id"`
	FullName          string     `json:"full_name"`
	StudentNumber     string     `json:"student_number"`
	Gender            string     `json:"gender"`
	CurrentGradeLevel int        `json:"current_grade_level"`
	AcademicStatus    string     `json:"academic_status"`
	EnrolledAt        time.Time  `json:"enrolled_at"`
	PromotedAt        *time.Time `json:"promoted_at,omitempty"`
}

// ExecutePromotionRequest payload untuk mesin kenaikan kelas & kelulusan SMP
type ExecutePromotionRequest struct {
	AcademicYearID string   `json:"academic_year_id"`
	ActionType     string   `json:"action_type"` // promote, retain, graduate
	FromClassID    string   `json:"from_class_id"`
	ToClassID      *string  `json:"to_class_id,omitempty"`
	StudentIDs     []string `json:"student_ids"`
	DecisionDate   string   `json:"decision_date,omitempty"` // YYYY-MM-DD
	Notes          string   `json:"notes,omitempty"`
}

// StudentPromotion catatan audit riwayat promosi kenaikan/kelulusan
type StudentPromotion struct {
	ID               string    `json:"id"`
	StudentID        string    `json:"student_id"`
	AcademicYearID   string    `json:"academic_year_id"`
	FromClassID      string    `json:"from_class_id"`
	ToClassID        *string   `json:"to_class_id,omitempty"`
	ActionType       string    `json:"action_type"`
	DecisionDate     string    `json:"decision_date"`
	ProcessedBy      *string   `json:"processed_by,omitempty"`
	Notes            string    `json:"notes,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	StudentName      string    `json:"student_name,omitempty"`
	StudentNISN      string    `json:"student_nisn,omitempty"`
	AcademicYearName string    `json:"academic_year_name,omitempty"`
	FromClassName    string    `json:"from_class_name,omitempty"`
	ToClassName      string    `json:"to_class_name,omitempty"`
	ProcessedByName  string    `json:"processed_by_name,omitempty"`
}

type PromotionExecutionResult struct {
	TotalProcessed int      `json:"total_processed"`
	ActionType     string   `json:"action_type"`
	FromClassName  string   `json:"from_class_name"`
	ToClassName    string   `json:"to_class_name,omitempty"`
	SuccessCount   int      `json:"success_count"`
	FailedCount    int      `json:"failed_count"`
	Errors         []string `json:"errors,omitempty"`
}
