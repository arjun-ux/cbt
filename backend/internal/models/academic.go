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

// Class merepresentasikan rombongan belajar (Rombel) kelas peserta ujian
type Class struct {
	ID                  string    `json:"id"`
	SemesterID          string    `json:"semester_id"`
	HomeroomTeacherID   *string   `json:"homeroom_teacher_id,omitempty"`
	GradeLevel          int       `json:"grade_level"`
	Name                string    `json:"name"`
	CreatedAt           time.Time `json:"created_at"`
	SemesterName        string    `json:"semester_name,omitempty"`
	AcademicYearName    string    `json:"academic_year_name,omitempty"`
	HomeroomTeacherName string    `json:"homeroom_teacher_name,omitempty"`
	HomeroomTeacherNIP  string    `json:"homeroom_teacher_nip,omitempty"`
	StudentCount        int       `json:"student_count"`
}

type CreateClassRequest struct {
	SemesterID        string  `json:"semester_id"`
	HomeroomTeacherID *string `json:"homeroom_teacher_id,omitempty"`
	GradeLevel        int     `json:"grade_level"`
	Name              string  `json:"name"`
}

type UpdateClassRequest struct {
	HomeroomTeacherID *string `json:"homeroom_teacher_id,omitempty"`
	Name              *string `json:"name,omitempty"`
}

// TeacherOption merepresentasikan profil guru untuk pilihan wali kelas / pengawas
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
	AcademicStatus string     `json:"academic_status"` // active, graduated, transferred
	EnrolledAt     time.Time  `json:"enrolled_at"`
	Notes          string     `json:"notes,omitempty"`
	StudentName    string     `json:"student_name,omitempty"`
	StudentNISN    string     `json:"student_nisn,omitempty"`
	Gender         string     `json:"gender,omitempty"`
	GradeLevel     int        `json:"grade_level,omitempty"`
}

type EnrollStudentsRequest struct {
	StudentIDs []string `json:"student_ids"`
}

// Subject merepresentasikan mata pelajaran ujian CBT
type Subject struct {
	ID         string    `json:"id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	GradeLevel *int      `json:"grade_level,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateSubjectRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type UpdateSubjectRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
