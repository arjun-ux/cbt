package models

import (
	"encoding/json"
	"time"
)

// CourseGradeSettings represents configuration for gradebook in a course
type CourseGradeSettings struct {
	ID              string     `json:"id"`
	CourseID        string     `json:"course_id"`
	KKM             float64    `json:"kkm"`
	FormativeWeight float64    `json:"formative_weight"`
	SummativeWeight float64    `json:"summative_weight"`
	CalculationMode string     `json:"calculation_mode"` // 'weighted', 'simple_average'
	IsLocked        bool       `json:"is_locked"`
	LockedAt        *time.Time `json:"locked_at,omitempty"`
	LockedBy        *string    `json:"locked_by,omitempty"`
	LockedByName    *string    `json:"locked_by_name,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// GradeItem represents a grading component (Tugas, STS CBT, SAS CBT, Harian, etc.)
type GradeItem struct {
	ID         string          `json:"id"`
	CourseID   string          `json:"course_id"`
	Name       string          `json:"name"`
	Weight     float64         `json:"weight"`
	MaxScore   float64         `json:"max_score"`
	ItemType   string          `json:"item_type"` // 'manual', 'assignment', 'cbt_exam'
	SourceID   *string         `json:"source_id,omitempty"`
	Category   string          `json:"category"` // 'formative', 'summative'
	KKM        float64         `json:"kkm"`
	OrderIndex int             `json:"order_index"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

// GradeCell represents a specific grade value for a student in one grade item
type GradeCell struct {
	GradeItemID string  `json:"grade_item_id"`
	Score       float64 `json:"score"`
	RawScore    float64 `json:"raw_score"`
	IsCurved    bool    `json:"is_curved"`
	Notes       *string `json:"notes,omitempty"`
}

// GradebookLedgerRow represents a student's row in the grade ledger
type GradebookLedgerRow struct {
	StudentID     string               `json:"student_id"`
	StudentNumber string               `json:"student_number"`
	FullName      string               `json:"full_name"`
	Gender        string               `json:"gender"`
	Grades        map[string]GradeCell `json:"grades"` // map of grade_item_id -> GradeCell
	FormativeAvg  float64              `json:"formative_avg"`
	SummativeAvg  float64              `json:"summative_avg"`
	FinalScore    float64              `json:"final_score"`
	Predicate     string               `json:"predicate"` // 'A', 'B', 'C', 'D'
	IsPassed      bool                 `json:"is_passed"`
}

// GradebookStats aggregates statistics of the gradebook
type GradebookStats struct {
	TotalStudents   int     `json:"total_students"`
	PassedCount     int     `json:"passed_count"`
	RemedialCount   int     `json:"remedial_count"`
	AverageScore    float64 `json:"average_score"`
	HighestScore    float64 `json:"highest_score"`
	LowestScore     float64 `json:"lowest_score"`
	PassingRate     float64 `json:"passing_rate"` // percentage (0-100)
}

// GradebookOverviewResponse is the complete response for a course gradebook
type GradebookOverviewResponse struct {
	CourseID         string              `json:"course_id"`
	SubjectID        string              `json:"subject_id"`
	SubjectName      string              `json:"subject_name"`
	SubjectCode      string              `json:"subject_code"`
	ClassID          string              `json:"class_id"`
	ClassName        string              `json:"class_name"`
	GradeLevel       int                 `json:"grade_level"`
	AcademicYearID   string              `json:"academic_year_id"`
	AcademicYearName string              `json:"academic_year_name"`
	SemesterName     string              `json:"semester_name"`
	TeacherID        *string             `json:"teacher_id,omitempty"`
	TeacherName      *string             `json:"teacher_name,omitempty"`
	Settings         CourseGradeSettings `json:"settings"`
	Items            []GradeItem         `json:"items"`
	Students         []GradebookLedgerRow `json:"students"`
	Stats            GradebookStats      `json:"stats"`
}

// GradebookCourseSelectorItem represents a course option in the filter bar
type GradebookCourseSelectorItem struct {
	CourseID         string  `json:"course_id"`
	SubjectID        string  `json:"subject_id"`
	SubjectName      string  `json:"subject_name"`
	SubjectCode      string  `json:"subject_code"`
	ClassID          string  `json:"class_id"`
	ClassName        string  `json:"class_name"`
	GradeLevel       int     `json:"grade_level"`
	AcademicYearID   string  `json:"academic_year_id"`
	AcademicYearName string  `json:"academic_year_name"`
	SemesterName     string  `json:"semester_name"`
	TeacherID        *string `json:"teacher_id,omitempty"`
	TeacherName      *string `json:"teacher_name,omitempty"`
	ItemCount        int     `json:"item_count"`
	StudentCount     int     `json:"student_count"`
	IsLocked         bool    `json:"is_locked"`
}

// AvailableCBTExamItem represents a finished/recapitulated exam that can be pulled into gradebook
type AvailableCBTExamItem struct {
	ScheduleID     string    `json:"schedule_id"`
	EventID        string    `json:"event_id"`
	EventTitle     string    `json:"event_title"`
	EventType      string    `json:"event_type"` // 'sts', 'sas', 'daily', etc.
	SubjectID      string    `json:"subject_id"`
	SubjectName    string    `json:"subject_name"`
	ExamDate       string    `json:"exam_date"`
	PassingGrade   float64   `json:"passing_grade"`
	ParticipantQty int       `json:"participant_qty"`
	AverageScore          float64   `json:"average_score"`
	IsAlreadySynced       bool      `json:"is_already_synced"`
	IsGradesRecapitulated bool      `json:"is_grades_recapitulated"`
}

// AvailableAssignmentItem represents a course assignment that can be pulled into gradebook
type AvailableAssignmentItem struct {
	AssignmentID    string    `json:"assignment_id"`
	Title           string    `json:"title"`
	MaxScore        float64   `json:"max_score"`
	DueDate         time.Time `json:"due_date"`
	SubmissionCount int       `json:"submission_count"`
	IsAlreadySynced bool      `json:"is_already_synced"`
}

// Request structs

// UpdateGradeSettingsRequest for updating KKM and weights
type UpdateGradeSettingsRequest struct {
	KKM             float64 `json:"kkm"`
	FormativeWeight float64 `json:"formative_weight"`
	SummativeWeight float64 `json:"summative_weight"`
	CalculationMode string  `json:"calculation_mode"`
	IsLocked        bool    `json:"is_locked"`
}

// CreateGradeItemRequest for adding a new column to gradebook
type CreateGradeItemRequest struct {
	CourseID   string   `json:"course_id"`
	Name       string   `json:"name"`
	ItemType   string   `json:"item_type"` // 'manual', 'assignment', 'cbt_exam'
	SourceID   *string  `json:"source_id,omitempty"`
	Category   string   `json:"category"` // 'formative', 'summative'
	Weight     float64  `json:"weight"`
	MaxScore   float64  `json:"max_score"`
	KKM        float64  `json:"kkm"`
	OrderIndex int      `json:"order_index"`
}

// UpdateGradeItemRequest for editing item details
type UpdateGradeItemRequest struct {
	Name       string  `json:"name"`
	Category   string  `json:"category"`
	Weight     float64 `json:"weight"`
	MaxScore   float64 `json:"max_score"`
	KKM        float64 `json:"kkm"`
	OrderIndex int     `json:"order_index"`
}

// SaveGradeEntry represents a single cell edit in batch saving
type SaveGradeEntry struct {
	GradeItemID string   `json:"grade_item_id"`
	StudentID   string   `json:"student_id"`
	Score       float64  `json:"score"`
	RawScore    *float64 `json:"raw_score,omitempty"`
	Notes       *string  `json:"notes,omitempty"`
}

// BatchSaveGradesRequest represents multiple grade entries sent from frontend
type BatchSaveGradesRequest struct {
	Grades []SaveGradeEntry `json:"grades"`
}

// CurveGradesRequest for normalising score curve
type CurveGradesRequest struct {
	GradeItemID   string   `json:"grade_item_id"`
	Method        string   `json:"method"` // 'linear_kkm', 'flat_addition', 'remedial_cap', 'reset_raw'
	TargetKKM     *float64 `json:"target_kkm,omitempty"`
	BonusPoints   *float64 `json:"bonus_points,omitempty"`
	RemedialCap   *float64 `json:"remedial_cap,omitempty"`
}

// SyncCBTExamRequest for pulling CBT scores
type SyncCBTExamRequest struct {
	ScheduleID string   `json:"schedule_id"`
	Category   string   `json:"category"` // default 'summative'
	Weight     float64  `json:"weight"`
	ItemName   *string  `json:"item_name,omitempty"`
}

// SyncAssignmentRequest for pulling assignment scores
type SyncAssignmentRequest struct {
	AssignmentID string  `json:"assignment_id"`
	Category     string  `json:"category"` // default 'formative'
	Weight       float64 `json:"weight"`
	ItemName     *string `json:"item_name,omitempty"`
}
