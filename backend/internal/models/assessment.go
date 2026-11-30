package models

import (
	"encoding/json"
	"time"
)

// QuestionOption represents a single option in a multiple choice question
type QuestionOption struct {
	Key       string `json:"key"`                 // "A", "B", "C", "D", "E"
	Text      string `json:"text"`                // Text description
	ImageURL  string `json:"image_url,omitempty"` // Optional option image
	IsCorrect bool   `json:"is_correct"`          // Correct answer flag
}

// QuestionBankListItem represents a row in question banks catalog
type QuestionBankListItem struct {
	ID                   string    `json:"id"`
	SubjectID            string    `json:"subject_id"`
	SubjectName          string    `json:"subject_name"`
	SubjectCode          string    `json:"subject_code"`
	ClassID              *string   `json:"class_id"`
	ClassName            *string   `json:"class_name"`
	GradeLevel           *int      `json:"grade_level"`
	TeacherID            *string   `json:"teacher_id"`
	TeacherName          *string   `json:"teacher_name"`
	CreatedByUserID      *string   `json:"created_by_user_id"`
	CreatedByName        *string   `json:"created_by_name"`
	Title                string    `json:"title"`
	Description          *string   `json:"description"`
	MCWeight             float64   `json:"mc_weight"`
	EssayWeight          float64   `json:"essay_weight"`
	QuestionCount        int       `json:"question_count"`
	MCCount              int       `json:"mc_count"`
	EssayCount           int       `json:"essay_count"`
	TotalQuestions       int       `json:"total_questions"`
	Status               string    `json:"status"` // draft, rilis
	IsLocked             bool      `json:"is_locked"`
	LinkedSchedulesCount int       `json:"linked_schedules_count"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// QuestionBankDetail includes full information and its questions
type QuestionBankDetail struct {
	QuestionBankListItem
	Questions []QuestionDetail `json:"questions"`
}

// QuestionDetail represents a question with full options and media
type QuestionDetail struct {
	ID            string           `json:"id"`
	BankID        string           `json:"bank_id"`
	Type          string           `json:"type"` // "multiple_choice", "essay"
	Prompt        string           `json:"prompt"`
	MediaType     string           `json:"media_type"` // "none", "image", "audio"
	MediaURL      *string          `json:"media_url"`
	MediaSettings json.RawMessage  `json:"media_settings"`
	Options       []QuestionOption `json:"options"`
	Explanation   *string          `json:"explanation"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

// CreateQuestionBankRequest DTO
type CreateQuestionBankRequest struct {
	SubjectID   string   `json:"subject_id"`
	GradeLevel  *int     `json:"grade_level"`
	ClassID     *string  `json:"class_id"`
	TeacherID   *string  `json:"teacher_id"`
	Title       string   `json:"title"`
	Description *string  `json:"description"`
	MCWeight    *float64 `json:"mc_weight"`
	EssayWeight *float64 `json:"essay_weight"`
}

// UpdateQuestionBankRequest DTO
type UpdateQuestionBankRequest struct {
	SubjectID   string   `json:"subject_id"`
	GradeLevel  *int     `json:"grade_level"`
	ClassID     *string  `json:"class_id"`
	TeacherID   *string  `json:"teacher_id"`
	Title       string   `json:"title"`
	Description *string  `json:"description"`
	MCWeight    *float64 `json:"mc_weight"`
	EssayWeight *float64 `json:"essay_weight"`
	Status      *string  `json:"status"`
}

// UpdateQuestionBankStatusRequest DTO
type UpdateQuestionBankStatusRequest struct {
	Status string `json:"status"` // "draft" | "rilis"
}

// CreateQuestionRequest DTO
type CreateQuestionRequest struct {
	Type          string           `json:"type"` // "multiple_choice", "essay"
	Prompt        string           `json:"prompt"`
	MediaType     string           `json:"media_type"` // "none", "image", "audio"
	MediaURL      *string          `json:"media_url"`
	MediaSettings json.RawMessage  `json:"media_settings"`
	Options       []QuestionOption `json:"options"`
	Explanation   *string          `json:"explanation"`
}

// UpdateQuestionRequest DTO
type UpdateQuestionRequest struct {
	Type          string           `json:"type"`
	Prompt        string           `json:"prompt"`
	MediaType     string           `json:"media_type"`
	MediaURL      *string          `json:"media_url"`
	MediaSettings json.RawMessage  `json:"media_settings"`
	Options       []QuestionOption `json:"options"`
	Explanation   *string          `json:"explanation"`
}

// AssignmentListItem represents an assignment in a course syllabus or list
type AssignmentListItem struct {
	ID               string    `json:"id"`
	CourseID         string    `json:"course_id"`
	SectionID        *string   `json:"section_id"`
	Title            string    `json:"title"`
	Instructions     *string   `json:"instructions"`
	MaxScore         float64   `json:"max_score"`
	DueDate          time.Time `json:"due_date"`
	SubmissionsCount int       `json:"submissions_count"`
	TotalStudents    int       `json:"total_students"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// CreateAssignmentRequest DTO
type CreateAssignmentRequest struct {
	CourseID     string    `json:"course_id"`
	SectionID    *string   `json:"section_id"`
	Title        string    `json:"title"`
	Instructions *string   `json:"instructions"`
	MaxScore     float64   `json:"max_score"`
	DueDate      time.Time `json:"due_date"`
}

// UpdateAssignmentRequest DTO
type UpdateAssignmentRequest struct {
	SectionID    *string   `json:"section_id"`
	Title        string    `json:"title"`
	Instructions *string   `json:"instructions"`
	MaxScore     float64   `json:"max_score"`
	DueDate      time.Time `json:"due_date"`
}

// AssignmentSubmissionListItem represents student submission row
type AssignmentSubmissionListItem struct {
	ID             string     `json:"id"`
	AssignmentID   string     `json:"assignment_id"`
	StudentID      string     `json:"student_id"`
	StudentName    string     `json:"student_name"`
	StudentNISN    string     `json:"student_nisn"`
	SubmissionText *string    `json:"submission_text"`
	FileURL        *string    `json:"file_url"`
	SubmittedAt    *time.Time `json:"submitted_at"`
	Score          *float64   `json:"score"`
	Feedback       *string    `json:"feedback"`
	GradedAt       *time.Time `json:"graded_at"`
	Status         string     `json:"status"` // "not_submitted", "submitted", "graded"
}

// GradeSubmissionRequest DTO
type GradeSubmissionRequest struct {
	Score    float64 `json:"score"`
	Feedback *string `json:"feedback"`
}

// QuizListItem represents a quiz in a course syllabus or list
type QuizListItem struct {
	ID               string    `json:"id"`
	CourseID         string    `json:"course_id"`
	SectionID        *string   `json:"section_id"`
	Title            string    `json:"title"`
	Description      *string   `json:"description"`
	DurationMinutes  int       `json:"duration_minutes"`
	StartTime        time.Time `json:"start_time"`
	EndTime          time.Time `json:"end_time"`
	ShuffleQuestions bool      `json:"shuffle_questions"`
	QuestionCount    int       `json:"question_count"`
	TotalPoints      float64   `json:"total_points"`
	AttemptsCount    int       `json:"attempts_count"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// QuizDetail represents a quiz with attached questions
type QuizDetail struct {
	QuizListItem
	Questions []QuizQuestionDetail `json:"questions"`
}

// QuizQuestionDetail represents a question linked to a quiz
type QuizQuestionDetail struct {
	QuizID     string         `json:"quiz_id"`
	QuestionID string         `json:"question_id"`
	Points     float64        `json:"points"`
	OrderIndex int            `json:"order_index"`
	Question   QuestionDetail `json:"question"`
}

// CreateQuizRequest DTO
type CreateQuizRequest struct {
	CourseID         string    `json:"course_id"`
	SectionID        *string   `json:"section_id"`
	Title            string    `json:"title"`
	Description      *string   `json:"description"`
	DurationMinutes  int       `json:"duration_minutes"`
	StartTime        time.Time `json:"start_time"`
	EndTime          time.Time `json:"end_time"`
	ShuffleQuestions bool      `json:"shuffle_questions"`
}

// UpdateQuizRequest DTO
type UpdateQuizRequest struct {
	SectionID        *string   `json:"section_id"`
	Title            string    `json:"title"`
	Description      *string   `json:"description"`
	DurationMinutes  int       `json:"duration_minutes"`
	StartTime        time.Time `json:"start_time"`
	EndTime          time.Time `json:"end_time"`
	ShuffleQuestions bool      `json:"shuffle_questions"`
}

// AddQuizQuestionRequest DTO
type AddQuizQuestionRequest struct {
	QuestionID string  `json:"question_id"`
	Points     float64 `json:"points"`
	OrderIndex int     `json:"order_index"`
}

// QuestionImportRow represents a single question row parsed from Excel during import
// QuestionImportRow represents a single question row parsed from DOCX/Excel during import
type QuestionImportRow struct {
	RowNumber    int      `json:"row_number"`
	Type         string   `json:"type"` // "multiple_choice" or "essay"
	Prompt       string   `json:"prompt"`
	ImageFile    string   `json:"image_file"` // filename in folder gambar/ or URL
	OptionA      string   `json:"option_a"`
	OptionAImage string   `json:"option_a_image"`
	OptionB      string   `json:"option_b"`
	OptionBImage string   `json:"option_b_image"`
	OptionC      string   `json:"option_c"`
	OptionCImage string   `json:"option_c_image"`
	OptionD      string   `json:"option_d"`
	OptionDImage string   `json:"option_d_image"`
	OptionE      string   `json:"option_e"`
	OptionEImage string   `json:"option_e_image"`
	CorrectKey   string   `json:"correct_key"` // "A", "B", "C", "D", "E"
	Explanation  string   `json:"explanation"`
	IsValid      bool     `json:"is_valid"`
	Errors       []string `json:"errors"`
}

// ValidateQuestionImportResponse represents the dry-run inspection response
type ValidateQuestionImportResponse struct {
	SessionID   string              `json:"session_id,omitempty"`
	TotalRows   int                 `json:"total_rows"`
	ValidRows   int                 `json:"valid_rows"`
	InvalidRows int                 `json:"invalid_rows"`
	HasImages   bool                `json:"has_images"`
	Rows        []QuestionImportRow `json:"rows"`
}

// ExecuteQuestionImportRequest represents the execution payload to commit imported rows
type ExecuteQuestionImportRequest struct {
	SessionID  string              `json:"session_id,omitempty"`
	SkipErrors bool                `json:"skip_errors"`
	Mode       string              `json:"mode,omitempty"` // "append" or "replace"
	Rows       []QuestionImportRow `json:"rows"`
}

// ExecuteQuestionImportResponse represents execution summary
type ExecuteQuestionImportResponse struct {
	ImportedCount int `json:"imported_count"`
	SkippedCount  int `json:"skipped_count"`
}
