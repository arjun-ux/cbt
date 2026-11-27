package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type User struct {
	ID              uuid.UUID  `json:"id"`
	Username        string     `json:"username"`
	Email           *string    `json:"email,omitempty"`
	PasswordHash    string     `json:"-"`
	FullName        string     `json:"full_name"`
	Phone           *string    `json:"phone,omitempty"`
	AvatarURL       *string    `json:"avatar_url,omitempty"`
	Status          string     `json:"status"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	LastLoginAt     *time.Time `json:"last_login_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`
}

type Role struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name"`
	Description string    `json:"description,omitempty"`
}

type TeacherProfile struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	EmployeeNumber *string   `json:"employee_number,omitempty"`
	Specialization *string   `json:"specialization,omitempty"`
	Bio            *string   `json:"bio,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type StudentProfile struct {
	ID                uuid.UUID  `json:"id"`
	UserID            uuid.UUID  `json:"user_id"`
	StudentNumber     *string    `json:"student_number,omitempty"`
	Gender            *string    `json:"gender,omitempty"`
	BirthDate         *string    `json:"birth_date,omitempty"`
	Address           *string    `json:"address,omitempty"`
	CurrentGradeLevel int        `json:"current_grade_level"`
	EnrollmentStatus  string     `json:"enrollment_status"`
	GraduationDate    *time.Time `json:"graduation_date,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type UserDetail struct {
	User
	Roles          []string        `json:"roles"`
	TeacherProfile *TeacherProfile `json:"teacher_profile,omitempty"`
	StudentProfile *StudentProfile `json:"student_profile,omitempty"`
}

type UserListItem struct {
	ID                uuid.UUID  `json:"id"`
	Username          string     `json:"username"`
	Email             *string    `json:"email,omitempty"`
	FullName          string     `json:"full_name"`
	Phone             *string    `json:"phone,omitempty"`
	Status            string     `json:"status"`
	Roles             []string   `json:"roles"`
	IdentifierNumber  *string    `json:"identifier_number,omitempty"` // NIP atau NISN
	Specialization    *string    `json:"specialization,omitempty"`    // Untuk guru
	CurrentGradeLevel *int       `json:"current_grade_level,omitempty"` // Untuk siswa
	EnrollmentStatus  *string    `json:"enrollment_status,omitempty"`   // Khusus siswa: active, graduated, transferred
	LastLoginAt       *time.Time `json:"last_login_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

type CreateUserRequest struct {
	Username          string  `json:"username"`
	Email             *string `json:"email,omitempty"`
	Password          string  `json:"password"`
	FullName          string  `json:"full_name"`
	Phone             *string `json:"phone,omitempty"`
	Role              string  `json:"role"` // 'super_admin', 'admin', 'teacher', 'student'
	
	// Khusus Guru
	EmployeeNumber    *string `json:"employee_number,omitempty"` // NIP
	Specialization    *string `json:"specialization,omitempty"`
	Bio               *string `json:"bio,omitempty"`

	// Khusus Siswa
	StudentNumber     *string `json:"student_number,omitempty"` // NISN
	Gender            *string `json:"gender,omitempty"`
	BirthDate         *string `json:"birth_date,omitempty"` // Format: YYYY-MM-DD
	Address           *string `json:"address,omitempty"`
	CurrentGradeLevel int     `json:"current_grade_level,omitempty"` // 7, 8, 9
	ClassName         *string `json:"class_name,omitempty"`          // Rombel (contoh: VII-A, VIII-B)
}

type UpdateUserRequest struct {
	FullName          string  `json:"full_name"`
	Username          *string `json:"username,omitempty"`
	Email             *string `json:"email,omitempty"`
	Phone             *string `json:"phone,omitempty"`
	Status            string  `json:"status"` // 'active', 'inactive', 'suspended'
	Password          *string `json:"password,omitempty"` // Optional new password

	// Khusus Guru
	EmployeeNumber    *string `json:"employee_number,omitempty"`
	Specialization    *string `json:"specialization,omitempty"`
	Bio               *string `json:"bio,omitempty"`

	// Khusus Siswa
	StudentNumber     *string `json:"student_number,omitempty"`
	Gender            *string `json:"gender,omitempty"`
	BirthDate         *string `json:"birth_date,omitempty"`
	Address           *string `json:"address,omitempty"`
	CurrentGradeLevel *int    `json:"current_grade_level,omitempty"`
	EnrollmentStatus  *string `json:"enrollment_status,omitempty"`
}

type BatchDeleteUsersRequest struct {
	UserIDs []uuid.UUID `json:"user_ids"`
}

type BatchUpdateUserStatusRequest struct {
	UserIDs []uuid.UUID `json:"user_ids"`
	Status  string      `json:"status"` // 'active', 'inactive', 'suspended'
}

type ImportUserRow struct {
	RowNumber         int      `json:"row_number"`
	FullName          string   `json:"full_name"`
	Username          string   `json:"username"`
	Email             *string  `json:"email,omitempty"`
	Password          string   `json:"password,omitempty"`
	Phone             *string  `json:"phone,omitempty"`
	Role              string   `json:"role"` // 'student' or 'teacher'
	EmployeeNumber    *string  `json:"employee_number,omitempty"` // NIP
	Specialization    *string  `json:"specialization,omitempty"`
	StudentNumber     *string  `json:"student_number,omitempty"` // NISN
	Gender            *string  `json:"gender,omitempty"`
	BirthDate         *string  `json:"birth_date,omitempty"` // YYYY-MM-DD
	CurrentGradeLevel int      `json:"current_grade_level,omitempty"`
	ClassName         *string  `json:"class_name,omitempty"` // Rombel (contoh: VII-A, VIII-B)
	Address           *string  `json:"address,omitempty"`
	IsValid           bool     `json:"is_valid"`
	ValidationErrors  []string `json:"validation_errors"`
}

type ValidateImportResponse struct {
	TotalRows   int             `json:"total_rows"`
	ValidRows   int             `json:"valid_rows"`
	InvalidRows int             `json:"invalid_rows"`
	Role        string          `json:"role"`
	Rows        []ImportUserRow `json:"rows"`
}

type ExecuteImportRequest struct {
	Role       string          `json:"role"`
	SkipErrors bool            `json:"skip_errors"`
	Rows       []ImportUserRow `json:"rows"`
}

type ExecuteImportResponse struct {
	ImportedCount int      `json:"imported_count"`
	SkippedCount  int      `json:"skipped_count"`
	FailedCount   int      `json:"failed_count"`
	Errors        []string `json:"errors,omitempty"`
}

type UserListQuery struct {
	Page             int
	Limit            int
	Search           string
	Role             string
	Status           string
	EnrollmentStatus string // Khusus siswa: 'active', 'graduated', dll
}

type LoginRequest struct {
	Identifier string `json:"identifier"` // Email, Username, NIP, atau NISN
	Password   string `json:"password"`
}

type LoginResponse struct {
	Token     string               `json:"token"`
	TokenType string               `json:"token_type"`
	ExpiresIn int64                `json:"expires_in"` // Durasi dalam detik
	User      *UserProfileResponse `json:"user"`
}

type UserProfileResponse struct {
	ID          uuid.UUID  `json:"id"`
	Username    string     `json:"username"`
	Email       *string    `json:"email,omitempty"`
	FullName    string     `json:"full_name"`
	Phone       *string    `json:"phone,omitempty"`
	AvatarURL   *string    `json:"avatar_url,omitempty"`
	Status      string     `json:"status"`
	Roles       []string   `json:"roles"`
	Permissions []string   `json:"permissions"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

type JWTClaims struct {
	UserID      uuid.UUID `json:"user_id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	FullName    string    `json:"full_name"`
	Roles       []string  `json:"roles"`
	Permissions []string  `json:"permissions"`
	jwt.RegisteredClaims
}
