package models

import "time"

// CourseListItem represents course row in table/card list
type CourseListItem struct {
	ID             string    `json:"id"`
	SubjectID      string    `json:"subject_id"`
	SubjectName    string    `json:"subject_name"`
	SubjectCode    string    `json:"subject_code"`
	ClassID        string    `json:"class_id"`
	ClassName      string    `json:"class_name"`
	GradeLevel     int       `json:"grade_level"`
	DepartmentID   string    `json:"department_id"`
	DepartmentName string    `json:"department_name"`
	DepartmentCode string    `json:"department_code"`
	TeacherID      *string   `json:"teacher_id"`
	TeacherName    *string   `json:"teacher_name"`
	TeacherNIP     *string   `json:"teacher_nip"`
	Title          string    `json:"title"`
	Description    *string   `json:"description"`
	ThumbnailURL   *string   `json:"thumbnail_url"`
	Status         string    `json:"status"` // draft, published, archived
	StudentsCount  int       `json:"students_count"`
	SectionsCount  int       `json:"sections_count"`
	LessonsCount   int       `json:"lessons_count"`
	Progress       int       `json:"progress"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// CourseDetailResponse includes full syllabus (sections and lessons)
type CourseDetailResponse struct {
	CourseListItem
	Sections []CourseSectionDetail `json:"sections"`
}

// CourseSectionDetail represents a section / chapter in a course
type CourseSectionDetail struct {
	ID          string               `json:"id"`
	CourseID    string               `json:"course_id"`
	Title       string               `json:"title"`
	OrderIndex  int                  `json:"order_index"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
	Lessons     []LessonDetail       `json:"lessons"`
	Assignments []AssignmentListItem `json:"assignments"`
	Quizzes     []QuizListItem       `json:"quizzes"`
}

// LessonDetail represents a lesson / material within a section
type LessonDetail struct {
	ID          string               `json:"id"`
	SectionID   string               `json:"section_id"`
	Title       string               `json:"title"`
	Type        string               `json:"type"` // text, video, document, embed
	Content     *string              `json:"content"`
	OrderIndex  int                  `json:"order_index"`
	IsMandatory bool                 `json:"is_mandatory"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
	Attachments []AttachmentResponse `json:"attachments"`
}

// AttachmentResponse represents downloadable/attached media for a lesson
type AttachmentResponse struct {
	ID        string    `json:"id"`
	LessonID  *string   `json:"lesson_id"`
	FileName  string    `json:"file_name"`
	FilePath  string    `json:"file_path"`
	FileSize  int64     `json:"file_size"`
	MimeType  string    `json:"mime_type"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateCourseRequest represents payload to create a new course
type CreateCourseRequest struct {
	SubjectID    string  `json:"subject_id" validate:"required,uuid"`
	ClassID      string  `json:"class_id" validate:"required,uuid"`
	TeacherID    *string `json:"teacher_id" validate:"omitempty,uuid"`
	Title        string  `json:"title" validate:"required,min=3,max=150"`
	Description  *string `json:"description"`
	ThumbnailURL *string `json:"thumbnail_url"`
	Status       string  `json:"status" validate:"omitempty,oneof=draft published archived"`
}

// UpdateCourseRequest represents payload to update an existing course
type UpdateCourseRequest struct {
	SubjectID    string  `json:"subject_id" validate:"required,uuid"`
	ClassID      string  `json:"class_id" validate:"required,uuid"`
	TeacherID    *string `json:"teacher_id" validate:"omitempty,uuid"`
	Title        string  `json:"title" validate:"required,min=3,max=150"`
	Description  *string `json:"description"`
	ThumbnailURL *string `json:"thumbnail_url"`
	Status       string  `json:"status" validate:"required,oneof=draft published archived"`
}

// CourseFilterQuery holds search and filter parameters
type CourseFilterQuery struct {
	DepartmentID   string `json:"department_id"`
	DepartmentCode string `json:"department_code"`
	ClassID        string `json:"class_id"`
	TeacherID      string `json:"teacher_id"`
	Status         string `json:"status"`
	Search         string `json:"search"`
	Page           int    `json:"page"`
	Limit          int    `json:"limit"`
}

// CreateSectionRequest holds payload for new section
type CreateSectionRequest struct {
	Title      string `json:"title" validate:"required,min=2,max=150"`
	OrderIndex int    `json:"order_index"`
}

// UpdateSectionRequest holds payload for editing section
type UpdateSectionRequest struct {
	Title      string `json:"title" validate:"required,min=2,max=150"`
	OrderIndex int    `json:"order_index"`
}

// CreateLessonRequest holds payload for new lesson
type CreateLessonRequest struct {
	Title       string  `json:"title" validate:"required,min=2,max=150"`
	Type        string  `json:"type" validate:"required,oneof=text video document embed"`
	Content     *string `json:"content"`
	OrderIndex  int     `json:"order_index"`
	IsMandatory *bool   `json:"is_mandatory"`
}

// UpdateLessonRequest holds payload for editing lesson
type UpdateLessonRequest struct {
	Title       string  `json:"title" validate:"required,min=2,max=150"`
	Type        string  `json:"type" validate:"required,oneof=text video document embed"`
	Content     *string `json:"content"`
	OrderIndex  int     `json:"order_index"`
	IsMandatory *bool   `json:"is_mandatory"`
}
