package models

import "time"

// ============================================================================
// 1. MASTER RUANG UJIAN (EXAM ROOMS)
// ============================================================================

type ExamRoom struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	RoomCode    string    `json:"room_code"`
	Capacity    int       `json:"capacity"`
	Location    *string   `json:"location"`
	Description *string   `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateExamRoomRequest struct {
	Name        string  `json:"name"`
	RoomCode    string  `json:"room_code"`
	Capacity    int     `json:"capacity"`
	Location    *string `json:"location"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
}

type UpdateExamRoomRequest struct {
	Name        string  `json:"name"`
	RoomCode    string  `json:"room_code"`
	Capacity    int     `json:"capacity"`
	Location    *string `json:"location"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
}

// ============================================================================
// 2. MASTER SESI WAKTU (EXAM SESSIONS)
// ============================================================================

type ExamSession struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	SessionCode string    `json:"session_code"`
	StartTime   string    `json:"start_time"`
	EndTime     string    `json:"end_time"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateExamSessionRequest struct {
	Name        string  `json:"name"`
	SessionCode string  `json:"session_code"`
	StartTime   string  `json:"start_time"`
	EndTime     string  `json:"end_time"`
	Description *string `json:"description"`
}

type UpdateExamSessionRequest struct {
	Name        string  `json:"name"`
	SessionCode string  `json:"session_code"`
	StartTime   string  `json:"start_time"`
	EndTime     string  `json:"end_time"`
	Description *string `json:"description"`
}

// ============================================================================
// 3. INDUK EVENT UJIAN SEKOLAH (EXAM EVENTS)
// ============================================================================

type ExamEventListItem struct {
	ID               string    `json:"id"`
	AcademicYearID   string    `json:"academic_year_id"`
	AcademicYearName string    `json:"academic_year_name"`
	SemesterID       string    `json:"semester_id"`
	SemesterName     string    `json:"semester_name"`
	Title            string    `json:"title"`
	ExamType         string    `json:"exam_type"`
	StartDate        string    `json:"start_date"` // YYYY-MM-DD
	EndDate          string    `json:"end_date"`   // YYYY-MM-DD
	Status           string    `json:"status"`
	Description      *string   `json:"description"`
	ClassesCount     int       `json:"classes_count"`
	AllocationsCount int       `json:"allocations_count"`
	SchedulesCount   int       `json:"schedules_count"`
	TargetClassNames []string  `json:"target_class_names"`
	TargetClassIDs   []string  `json:"target_class_ids"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type EventTargetClass struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	GradeLevel   int    `json:"grade_level"`
	StudentCount int    `json:"student_count"`
}

type ExamEventDetail struct {
	ID               string             `json:"id"`
	AcademicYearID   string             `json:"academic_year_id"`
	AcademicYearName string             `json:"academic_year_name"`
	SemesterID       string             `json:"semester_id"`
	SemesterName     string             `json:"semester_name"`
	Title            string             `json:"title"`
	ExamType         string             `json:"exam_type"`
	StartDate        string             `json:"start_date"`
	EndDate          string             `json:"end_date"`
	Status           string             `json:"status"`
	Description      *string            `json:"description"`
	TargetClasses    []EventTargetClass `json:"target_classes"`
	TotalAllocated   int                `json:"total_allocated"`
	TotalSchedules   int                `json:"total_schedules"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

type CreateExamEventRequest struct {
	AcademicYearID string   `json:"academic_year_id"`
	SemesterID     string   `json:"semester_id"`
	Title          string   `json:"title"`
	ExamType       string   `json:"exam_type"`
	StartDate      string   `json:"start_date"`
	EndDate        string   `json:"end_date"`
	Status         string   `json:"status,omitempty"`
	Description    *string  `json:"description"`
	ClassIDs       []string `json:"class_ids"`
}

type UpdateExamEventRequest struct {
	Title       string   `json:"title"`
	ExamType    string   `json:"exam_type"`
	StartDate   string   `json:"start_date"`
	EndDate     string   `json:"end_date"`
	Status      string   `json:"status"`
	Description *string  `json:"description"`
	ClassIDs    []string `json:"class_ids"`
}

// ============================================================================
// 4. ALOKASI & PLOTTING KURSI PESERTA EVENT (EXAM EVENT ALLOCATIONS)
// ============================================================================

type ExamEventAllocationItem struct {
	ID              string    `json:"id"`
	EventID         string    `json:"event_id"`
	StudentID       string    `json:"student_id"`
	StudentName     string    `json:"student_name"`
	StudentNISN     *string   `json:"student_nisn"`
	StudentClass    string    `json:"student_class"`
	StudentClassID  string    `json:"student_class_id"`
	StudentUsername string    `json:"student_username"`
	RoomID          string    `json:"room_id"`
	RoomName        string    `json:"room_name"`
	RoomCode        string    `json:"room_code"`
	SessionID       string    `json:"session_id"`
	SessionName     string    `json:"session_name"`
	SessionCode     string    `json:"session_code"`
	StartTime       string    `json:"start_time"`
	EndTime         string    `json:"end_time"`
	SeatNumber      int       `json:"seat_number"`
	Notes           *string   `json:"notes"`
	CreatedAt       time.Time `json:"created_at"`
}

type UnallocatedStudentItem struct {
	StudentID       string  `json:"student_id"`
	StudentName     string  `json:"student_name"`
	StudentNISN     *string `json:"student_nisn"`
	ClassID         string  `json:"class_id"`
	ClassName       string  `json:"class_name"`
	GradeLevel      int     `json:"grade_level"`
	StudentUsername string  `json:"student_username"`
}

type ManualStudentSeatPair struct {
	StudentID  string `json:"student_id"`
	SeatNumber int    `json:"seat_number,omitempty"`
}

type ManualAllocateEventRequest struct {
	RoomID     string                  `json:"room_id"`
	SessionID  string                  `json:"session_id"`
	StudentIDs []string                `json:"student_ids,omitempty"`
	Students   []ManualStudentSeatPair `json:"students,omitempty"`
	StartSeat  int                     `json:"start_seat,omitempty"`
}

type UpdateStudentAllocationRequest struct {
	RoomID     string `json:"room_id"`
	SessionID  string `json:"session_id"`
	SeatNumber int    `json:"seat_number"`
}

// ============================================================================
// 5. JADWAL MATA PELAJARAN (EXAM SCHEDULES)
// ============================================================================

type SessionRoomTokenInfo struct {
	ScheduleRoomID  string  `json:"schedule_room_id"`
	RoomID          string  `json:"room_id"`
	RoomName        string  `json:"room_name"`
	RoomCode        string  `json:"room_code"`
	RoomToken       string  `json:"room_token"`
	IsTokenReleased bool    `json:"is_token_released"`
	TeacherID       *string `json:"teacher_id,omitempty"`
	TeacherName     *string `json:"teacher_name,omitempty"`
	RoomStatus      string  `json:"room_status,omitempty"`
	AllocatedCount  int     `json:"allocated_count"`
	InProgressCount int     `json:"in_progress_count"`
	SubmittedCount  int     `json:"submitted_count"`
	NotStartedCount int     `json:"not_started_count"`
}

type ScheduleSessionSummary struct {
	SessionID       string                 `json:"session_id"`
	SessionName     string                 `json:"session_name"`
	SessionCode     string                 `json:"session_code"`
	StartTime       string                 `json:"start_time"`
	EndTime         string                 `json:"end_time"`
	RoomNames       []string               `json:"room_names"`
	AllocatedCount  int                    `json:"allocated_count"`
	InProgressCount int                    `json:"in_progress_count"`
	SubmittedCount  int                    `json:"submitted_count"`
	NotStartedCount int                    `json:"not_started_count"`
	SessionStatus   string                 `json:"session_status"` // ready, in_progress, completed
	RoomTokens      []string               `json:"room_tokens"`
	IsTokenReleased bool                   `json:"is_token_released"`
	Rooms           []SessionRoomTokenInfo `json:"rooms,omitempty"`
}

type ExamScheduleItem struct {
	ID                      string                   `json:"id"`
	EventID                 string                   `json:"event_id"`
	EventTitle              string                   `json:"event_title"`
	SubjectID               string                   `json:"subject_id"`
	SubjectName             string                   `json:"subject_name"`
	SubjectCode             string                   `json:"subject_code"`
	BankSoalID              *string                  `json:"bank_soal_id"`
	BankSoalTitle           *string                  `json:"bank_soal_title"`
	BankSoalTeacherID       *string                  `json:"bank_soal_teacher_id,omitempty"`
	BankSoalTeacherName     *string                  `json:"bank_soal_teacher_name,omitempty"`
	BankSoalTeacherUserID   *string                  `json:"bank_soal_teacher_user_id,omitempty"`
	BankSoalCreatedByUserID *string                  `json:"bank_soal_created_by_user_id,omitempty"`
	BankSoalTotalQuestions  int                      `json:"bank_soal_total_questions"`
	BankSoalEssayQuestions  int                      `json:"bank_soal_essay_questions"`
	ExamDate                string                   `json:"exam_date"` // YYYY-MM-DD
	OrderIndex              int                      `json:"order_index"`
	DurationMinutes         int                      `json:"duration_minutes"`
	MinDurationMinutes      int                      `json:"min_duration_minutes"`
	PassingGrade            float64                  `json:"passing_grade"`
	MCWeight                float64                  `json:"mc_weight"`
	EssayWeight             float64                  `json:"essay_weight"`
	RandomizeQuestions      bool                     `json:"randomize_questions"`
	RandomizeOptions        bool                     `json:"randomize_options"`
	AllowStudentReview      bool                     `json:"allow_student_review"`
	Status                  string                   `json:"status"` // draft, scheduled, ready, ongoing, completed
	Instructions            *string                  `json:"instructions"`
	RoomsAssignedCount      int                      `json:"rooms_assigned_count"`
	StartedStudentsCount    int                      `json:"started_students_count"`
	TargetClassNames        []string                 `json:"target_class_names"`
	TargetClassIDs          []string                 `json:"target_class_ids"`
	TargetClasses           []EventTargetClass       `json:"target_classes,omitempty"`
	Sessions                []ScheduleSessionSummary `json:"sessions,omitempty"`
	IsGradesRecapitulated   bool                     `json:"is_grades_recapitulated"`
	GradesRecapitulatedAt   *time.Time               `json:"grades_recapitulated_at"`
	RecapitulatedByUserName *string                  `json:"recapitulated_by_user_name,omitempty"`
	CreatedAt               time.Time                `json:"created_at"`
	UpdatedAt               time.Time                `json:"updated_at"`
}

type CreateExamScheduleRequest struct {
	EventID            string   `json:"event_id"`
	SubjectID          string   `json:"subject_id"`
	ClassIDs           []string `json:"class_ids"`
	BankSoalID         *string  `json:"bank_soal_id"`
	ExamDate           string   `json:"exam_date"`
	OrderIndex         int      `json:"order_index"`
	DurationMinutes    int      `json:"duration_minutes"`
	MinDurationMinutes int      `json:"min_duration_minutes"`
	PassingGrade       float64  `json:"passing_grade"`
	MCWeight           float64  `json:"mc_weight"`
	EssayWeight        float64  `json:"essay_weight"`
	RandomizeQuestions bool     `json:"randomize_questions"`
	RandomizeOptions   bool     `json:"randomize_options"`
	AllowStudentReview bool     `json:"allow_student_review"`
	Instructions       *string  `json:"instructions"`
}

type UpdateExamScheduleRequest struct {
	SubjectID          string   `json:"subject_id"`
	ClassIDs           []string `json:"class_ids"`
	BankSoalID         *string  `json:"bank_soal_id"`
	ExamDate           string   `json:"exam_date"`
	OrderIndex         int      `json:"order_index"`
	DurationMinutes    int      `json:"duration_minutes"`
	MinDurationMinutes int      `json:"min_duration_minutes"`
	PassingGrade       float64  `json:"passing_grade"`
	MCWeight           float64  `json:"mc_weight"`
	EssayWeight        float64  `json:"essay_weight"`
	RandomizeQuestions bool     `json:"randomize_questions"`
	RandomizeOptions   bool     `json:"randomize_options"`
	AllowStudentReview bool     `json:"allow_student_review"`
	Status             string   `json:"status"`
	Instructions       *string  `json:"instructions"`
}

// ============================================================================
// 6. KONTROL RUANGAN, PENGAWAS & TOKEN (EXAM SCHEDULE ROOMS)
// ============================================================================

type ExamScheduleRoomItem struct {
	ID               string     `json:"id"`
	ScheduleRoomID   string     `json:"schedule_room_id"`
	ScheduleID       string     `json:"schedule_id"`
	EventTitle       string     `json:"event_title"`
	ScheduleDate     string     `json:"schedule_date"`
	ExamDate         string     `json:"exam_date"`
	OrderIndex       int        `json:"order_index"`
	SubjectName      string     `json:"subject_name"`
	SubjectCode      string     `json:"subject_code"`
	TargetClasses    string     `json:"target_classes"`
	RoomID           string     `json:"room_id"`
	RoomName         string     `json:"room_name"`
	RoomCode         string     `json:"room_code"`
	SessionID        string     `json:"session_id"`
	SessionName      string     `json:"session_name"`
	SessionCode      string     `json:"session_code"`
	StartTime        string     `json:"start_time"`
	EndTime          string     `json:"end_time"`
	ProctorTeacherID *string    `json:"proctor_teacher_id"`
	ProctorName      *string    `json:"proctor_name"`
	ProctorNIP       *string    `json:"proctor_nip"`
	RoomToken        string     `json:"room_token"`
	IsTokenReleased  bool       `json:"is_token_released"`
	TokenReleasedAt  *time.Time `json:"token_released_at"`
	RoomStatus       string     `json:"room_status"`               // waiting, in_progress, completed
	ScheduleStatus   string     `json:"schedule_status,omitempty"` // scheduled, ready, ongoing, completed
	BAPNotes         *string    `json:"bap_notes"`
	BAPSignedAt      *time.Time `json:"bap_signed_at"`
	TotalAllocated   int        `json:"total_allocated"`
	PresentCount     int        `json:"present_count"`
	AbsentCount      int        `json:"absent_count"`
	InProgressCount  int        `json:"in_progress_count"`
	SubmittedCount   int        `json:"submitted_count"`
}

type AssignScheduleProctorRequest struct {
	RoomID    string `json:"room_id"`
	SessionID string `json:"session_id"`
	TeacherID string `json:"teacher_id"`
}

// ============================================================================
// 7. MONITORING RUANG PENGAWAS & RESET (PROCTOR CONSOLE & STUDENT ATTEMPTS)
// ============================================================================

type StudentProctorMonitorItem struct {
	AttemptID        string     `json:"attempt_id"`
	StudentID        string     `json:"student_id"`
	StudentName      string     `json:"student_name"`
	StudentNISN      *string    `json:"student_nisn"`
	StudentClass     string     `json:"student_class"`
	StudentUsername  string     `json:"student_username"`
	RoomID           *string    `json:"room_id,omitempty"`
	RoomName         string     `json:"room_name,omitempty"`
	RoomCode         string     `json:"room_code,omitempty"`
	SessionID        *string    `json:"session_id,omitempty"`
	SessionName      string     `json:"session_name,omitempty"`
	SessionCode      string     `json:"session_code,omitempty"`
	SeatNumber       int        `json:"seat_number"`
	AttendanceStatus string     `json:"attendance_status"` // pending, present, absent, sick, permit
	AttemptStatus    string     `json:"attempt_status"`    // not_started, in_progress, locked_disconnect, submitted, disqualified
	StartedAt        *time.Time `json:"started_at"`
	FinishedAt       *time.Time `json:"finished_at"`
	RemainingSeconds int        `json:"remaining_seconds"`
	TotalAnswered    int        `json:"total_answered"`
	TotalQuestions   int        `json:"total_questions"`
	MCCorrectCount   int        `json:"mc_correct_count"`
	MCScore          float64    `json:"mc_score"`
	EssayScore       float64    `json:"essay_score"`
	RawScore         float64    `json:"raw_score"`
	FinalScore       float64    `json:"final_score"`
	IsPassed         bool       `json:"is_passed"`
	IPAddress        *string    `json:"ip_address"`
	Notes            *string    `json:"notes"`
	ViolationCount   int        `json:"violation_count"`
}

type ProctorConsoleData struct {
	RoomDetail ExamScheduleRoomItem        `json:"room_detail"`
	Students   []StudentProctorMonitorItem `json:"students"`
}

type ProctorResetActionRequest struct {
	Action string  `json:"action"` // "reset_login" | "unlock_exam" | "lock_exam" | "reset_exam" | "disqualify" | "force_submit"
	Notes  *string `json:"notes"`
}

// BulkProctorUnlockRequest dipakai pengawas untuk membuka banyak sesi sekaligus
// setelah WiFi ruangan pulih (misalnya grace locked_disconnect berakhir massal).
type BulkProctorUnlockRequest struct {
	AttemptIDs []string `json:"attempt_ids"`
	Notes      *string  `json:"notes,omitempty"`
}

type BulkProctorUnlockFailure struct {
	AttemptID string `json:"attempt_id"`
	Reason    string `json:"reason"`
}

type BulkProctorUnlockResponse struct {
	RequestedCount int                        `json:"requested_count"`
	SuccessCount   int                        `json:"success_count"`
	Failed         []BulkProctorUnlockFailure `json:"failed,omitempty"`
}

type StudentAttendanceUpdateRequest struct {
	AttendanceStatus string  `json:"attendance_status"` // pending, present, absent, sick, permit
	Notes            *string `json:"notes"`
}

type SubmitBAPRequest struct {
	BAPNotes string `json:"bap_notes"`
}

// ============================================================================
// 8. DASHBOARD SISWA & VALIDASI MASUK (STUDENT EXAM ENTRANCE)
// ============================================================================

type StudentActiveExamCard struct {
	AttemptID         *string  `json:"attempt_id"`
	ScheduleID        string   `json:"schedule_id"`
	EventID           string   `json:"event_id"`
	EventTitle        string   `json:"event_title"`
	SubjectName       string   `json:"subject_name"`
	ExamDate          string   `json:"exam_date"`
	StartTime         string   `json:"start_time"`
	EndTime           string   `json:"end_time"`
	DurationMinutes   int      `json:"duration_minutes"`
	RoomName          string   `json:"room_name"`
	RoomCode          string   `json:"room_code"`
	SessionName       string   `json:"session_name"`
	SeatNumber        int      `json:"seat_number"`
	IsEligibleNow     bool     `json:"is_eligible_now"`
	EligibilityReason string   `json:"eligibility_reason"`
	AttemptStatus     string   `json:"attempt_status"`
	TotalQuestions    int      `json:"total_questions"`
	ScheduleStatus    string   `json:"schedule_status"`
	RoomStatus        string   `json:"room_status"`
	Score             *float64 `json:"score,omitempty"`
	SubmittedAt       *string  `json:"submitted_at,omitempty"`
}

type StudentVerifyTokenRequest struct {
	RoomToken string `json:"room_token"`
}

type StudentStartExamResponse struct {
	AttemptID        string `json:"attempt_id"`
	ScheduleID       string `json:"schedule_id"`
	RemainingSeconds int    `json:"remaining_seconds"`
	TotalQuestions   int    `json:"total_questions"`
}

// 8b. LEMBAR PENGERJAAN UJIAN SISWA (STUDENT CBT EXAM WORKSPACE)

type StudentExamOptionItem struct {
	Key      string `json:"key"`
	Text     string `json:"text"`
	ImageURL string `json:"image_url"`
}

type StudentExamQuestionItem struct {
	ID        string                  `json:"id"`
	Number    int                     `json:"number"`
	Type      string                  `json:"type"` // multiple_choice, essay
	Prompt    string                  `json:"prompt"`
	MediaType string                  `json:"media_type"` // none, image, audio
	MediaURL  *string                 `json:"media_url"`
	Options   []StudentExamOptionItem `json:"options,omitempty"`
}

type StudentAnswerEntry struct {
	QuestionID       string `json:"question_id"`
	QuestionType     string `json:"question_type"`
	SelectedKey      string `json:"selected_key"`
	SelectedOptionID string `json:"selected_option_id"`
	StudentAnswer    string `json:"student_answer"`
	IsDoubtful       bool   `json:"is_doubtful"`
	AnsweredAt       string `json:"answered_at"`
}

type StudentExamSheetResponse struct {
	AttemptID          string                    `json:"attempt_id"`
	ScheduleID         string                    `json:"schedule_id"`
	EventTitle         string                    `json:"event_title"`
	SubjectName        string                    `json:"subject_name"`
	ClassName          string                    `json:"class_name"`
	StudentName        string                    `json:"student_name"`
	StudentNISN        string                    `json:"student_nisn"`
	SeatNumber         int                       `json:"seat_number"`
	RoomName           string                    `json:"room_name"`
	SessionName        string                    `json:"session_name"`
	DurationMinutes    int                       `json:"duration_minutes"`
	MinDurationMinutes int                       `json:"min_duration_minutes"`
	StartedAt          *string                   `json:"started_at"`
	DeadlineAt         string                    `json:"deadline_at"`
	RemainingSeconds   int                       `json:"remaining_seconds"`
	AttemptStatus      string                    `json:"attempt_status"`
	ViolationCount     int                       `json:"violation_count"`
	SyncVersion        int                       `json:"sync_version"`
	Instructions       *string                   `json:"instructions"`
	Questions          []StudentExamQuestionItem `json:"questions"`
	SavedAnswers       []StudentAnswerEntry      `json:"saved_answers"`
}

type SyncStudentAnswersRequest struct {
	Answers              []StudentAnswerEntry `json:"answers"`
	TotalAnswered        int                  `json:"total_answered"`
	CurrentQuestionIndex int                  `json:"current_question_index"`
	ViolationCount       int                  `json:"violation_count"`
	RemainingSeconds     int                  `json:"remaining_seconds"`
	ExpectedSyncVersion  int                  `json:"expected_sync_version,omitempty"`
	TriggerLock          bool                 `json:"trigger_lock,omitempty"`
	ViolationReason      string               `json:"violation_reason,omitempty"`
}

type StudentViolationLockRequest struct {
	ViolationCount   int    `json:"violation_count"`
	Reason           string `json:"reason"`
	RemainingSeconds int    `json:"remaining_seconds"`
}

type SyncStudentAnswersResponse struct {
	Success       bool   `json:"success"`
	SyncedCount   int    `json:"synced_count"`
	ServerTime    string `json:"server_time"`
	SyncVersion   int    `json:"sync_version"`
	ProctorAction string `json:"proctor_action"` // "active", "reset_required", "disqualified", "submitted"
}

// SyncConflict dikirim sebagai HTTP 409 ketika versi jawaban klien tertinggal.
// Klien wajib me-rebase memakai saved_answers sebelum mengirim ulang snapshot.
type SyncConflict struct {
	CurrentVersion   int                  `json:"sync_version"`
	SavedAnswers     []StudentAnswerEntry `json:"saved_answers"`
	RemainingSeconds int                  `json:"remaining_seconds"`
}

func (e *SyncConflict) Error() string {
	return "Versi jawaban kedaluwarsa; muat ulang snapshot terbaru sebelum menyinkronkan"
}

type FinishStudentExamRequest struct {
	Answers        []StudentAnswerEntry `json:"answers,omitempty"`
	ViolationCount int                  `json:"violation_count"`
	// ForceSubmit hanya dipatuhi server jika jadwal/ruangan memang sudah ditutup
	// pengawas. Dipakai agar siswa yang masih mengerjakan tidak kehilangan jawaban.
	ForceSubmit bool `json:"force_submit,omitempty"`
}

type FinishStudentExamResponse struct {
	AttemptID      string  `json:"attempt_id"`
	ScheduleID     string  `json:"schedule_id"`
	AttemptStatus  string  `json:"attempt_status"`
	TotalQuestions int     `json:"total_questions"`
	TotalAnswered  int     `json:"total_answered"`
	MCCorrectCount int     `json:"mc_correct_count"`
	MCScore        float64 `json:"mc_score"`
	SubmittedAt    string  `json:"submitted_at"`
	Message        string  `json:"message"`
}

// ============================================================================
// 9. DOKUMEN CETAK RESMI (PRINT STUDIO)
// ============================================================================

type PrintCardScheduleEntry struct {
	SubjectName string `json:"subject_name"`
	ExamDate    string `json:"exam_date"`
	SessionTime string `json:"session_time"`
}

type ExamCardPrintItem struct {
	StudentID       string                   `json:"student_id"`
	StudentName     string                   `json:"student_name"`
	StudentNISN     *string                  `json:"student_nisn"`
	StudentUsername string                   `json:"student_username"`
	ClassName       string                   `json:"class_name"`
	EventTitle      string                   `json:"event_title"`
	AcademicYear    string                   `json:"academic_year"`
	Semester        string                   `json:"semester"`
	RoomName        string                   `json:"room_name"`
	RoomCode        string                   `json:"room_code"`
	SessionName     string                   `json:"session_name"`
	SeatNumber      int                      `json:"seat_number"`
	Schedules       []PrintCardScheduleEntry `json:"schedules"`
}

type ExamLabelPrintItem struct {
	SeatNumber      int     `json:"seat_number"`
	StudentName     string  `json:"student_name"`
	StudentNISN     *string `json:"student_nisn"`
	StudentUsername string  `json:"student_username"`
	ClassName       string  `json:"class_name"`
	RoomName        string  `json:"room_name"`
	RoomCode        string  `json:"room_code"`
	SessionName     string  `json:"session_name"`
	SessionCode     string  `json:"session_code"`
}

type ExamAttendanceStudentEntry struct {
	SeatNumber           int     `json:"seat_number"`
	StudentName          string  `json:"student_name"`
	StudentNISN          *string `json:"student_nisn"`
	ClassName            string  `json:"class_name"`
	AttendanceStatus     string  `json:"attendance_status"`
	SignaturePlaceholder string  `json:"signature_placeholder"`
}

type ExamAttendancePrintItem struct {
	EventTitle       string                       `json:"event_title"`
	SubjectName      string                       `json:"subject_name"`
	ExamDate         string                       `json:"exam_date"`
	AcademicYearName string                       `json:"academic_year_name"`
	SemesterName     string                       `json:"semester_name"`
	RoomName         string                       `json:"room_name"`
	RoomCode         string                       `json:"room_code"`
	SessionName      string                       `json:"session_name"`
	SessionTime      string                       `json:"session_time"`
	ProctorName      string                       `json:"proctor_name"`
	ProctorNIP       string                       `json:"proctor_nip"`
	BAPNotes         *string                      `json:"bap_notes,omitempty"`
	BAPSignedAt      *string                      `json:"bap_signed_at,omitempty"`
	Students         []ExamAttendanceStudentEntry `json:"students"`
}

type ExamBAPPrintItem struct {
	EventTitle       string   `json:"event_title"`
	SubjectName      string   `json:"subject_name"`
	ExamDate         string   `json:"exam_date"`
	AcademicYearName string   `json:"academic_year_name"`
	SemesterName     string   `json:"semester_name"`
	RoomName         string   `json:"room_name"`
	RoomCode         string   `json:"room_code"`
	SessionName      string   `json:"session_name"`
	SessionTime      string   `json:"session_time"`
	TotalRegistered  int      `json:"total_registered"`
	TotalPresent     int      `json:"total_present"`
	TotalAbsent      int      `json:"total_absent"`
	AbsentNames      []string `json:"absent_names"`
	ProctorName      string   `json:"proctor_name"`
	ProctorNIP       string   `json:"proctor_nip"`
	BAPNotes         string   `json:"bap_notes"`
	BAPSignedAt      *string  `json:"bap_signed_at"`
}

// ============================================================================
// 10. PENILAIAN & KOREKSI UJIAN (EXAM GRADING & ESSAY CORRECTION)
// ============================================================================

type ExamScheduleGradingStudentItem struct {
	AttemptID        string     `json:"attempt_id"`
	StudentID        string     `json:"student_id"`
	StudentName      string     `json:"student_name"`
	StudentNISN      *string    `json:"student_nisn"`
	StudentUsername  string     `json:"student_username"`
	ClassID          string     `json:"class_id"`
	ClassName        string     `json:"class_name"`
	SeatNumber       int        `json:"seat_number"`
	AttendanceStatus string     `json:"attendance_status"`
	AttemptStatus    string     `json:"attempt_status"`
	StartedAt        *time.Time `json:"started_at"`
	FinishedAt       *time.Time `json:"finished_at"`
	TotalQuestions   int        `json:"total_questions"`
	TotalAnswered    int        `json:"total_answered"`
	MCCorrectCount   int        `json:"mc_correct_count"`
	MCScore          float64    `json:"mc_score"`
	EssayStatus      string     `json:"essay_status"` // "no_essay", "needs_grading", "graded", "not_submitted"
	EssayScore       float64    `json:"essay_score"`
	FinalScore       float64    `json:"final_score"`
	IsPassed         bool       `json:"is_passed"`
	Notes            *string    `json:"notes"`
}

type ExamGradingSummary struct {
	TotalStudents     int     `json:"total_students"`
	SubmittedCount    int     `json:"submitted_count"`
	InProgressCount   int     `json:"in_progress_count"`
	NotStartedCount   int     `json:"not_started_count"`
	NeedsGradingCount int     `json:"needs_grading_count"`
	GradedCount       int     `json:"graded_count"`
	PassedCount       int     `json:"passed_count"`
	FailedCount       int     `json:"failed_count"`
	AverageScore      float64 `json:"average_score"`
	HighestScore      float64 `json:"highest_score"`
	LowestScore       float64 `json:"lowest_score"`
}

type ExamScheduleGradingResponse struct {
	Schedule ExamScheduleItem                 `json:"schedule"`
	Summary  ExamGradingSummary               `json:"summary"`
	Students []ExamScheduleGradingStudentItem `json:"students"`
}

type StudentEssayQuestionItem struct {
	QuestionID    string  `json:"question_id"`
	Prompt        string  `json:"prompt"`
	MediaType     string  `json:"media_type"`
	MediaURL      *string `json:"media_url"`
	Explanation   *string `json:"explanation"`
	StudentAnswer string  `json:"student_answer"`
	Score         float64 `json:"score"`
	MaxScore      float64 `json:"max_score"`
	Feedback      string  `json:"feedback"`
}

// Butir PG pada lembar jawaban guru. Diurutkan sesuai urutan soal di bank soal.
type StudentMCQuestionItem struct {
	Number      int    `json:"number"`
	QuestionID  string `json:"question_id"`
	Prompt      string `json:"prompt"`
	SelectedKey string `json:"selected_key"`
	CorrectKey  string `json:"correct_key"`
	IsCorrect   bool   `json:"is_correct"`
	AnsweredAt  string `json:"answered_at"`
}

type StudentEssayDetailResponse struct {
	AttemptID             string                     `json:"attempt_id"`
	StudentID             string                     `json:"student_id"`
	StudentName           string                     `json:"student_name"`
	StudentNISN           *string                    `json:"student_nisn"`
	ClassName             string                     `json:"class_name"`
	ScheduleID            string                     `json:"schedule_id"`
	SubjectName           string                     `json:"subject_name"`
	BankSoalTitle         *string                    `json:"bank_soal_title"`
	PassingGrade          float64                    `json:"passing_grade"`
	MCWeight              float64                    `json:"mc_weight"`
	EssayWeight           float64                    `json:"essay_weight"`
	MCScore               float64                    `json:"mc_score"`
	EssayScore            float64                    `json:"essay_score"`
	FinalScore            float64                    `json:"final_score"`
	IsPassed              bool                       `json:"is_passed"`
	AttemptStatus         string                     `json:"attempt_status"`
	EssayStatus           string                     `json:"essay_status"`
	Questions             []StudentEssayQuestionItem `json:"questions"`
	MCQuestions           []StudentMCQuestionItem    `json:"mc_questions"`
	Notes                 *string                    `json:"notes"`
	IsGradesRecapitulated bool                       `json:"is_grades_recapitulated"`
	EssayGradedAt         *time.Time                 `json:"essay_graded_at"`
	EssayGradedBy         *string                    `json:"essay_graded_by"`
}

type StudentEssayScoreInput struct {
	QuestionID string  `json:"question_id"`
	Score      float64 `json:"score"`
	Feedback   string  `json:"feedback"`
}

type SaveStudentEssayGradeRequest struct {
	Scores           []StudentEssayScoreInput `json:"scores"`
	ManualEssayScore *float64                 `json:"manual_essay_score,omitempty"`
	Notes            *string                  `json:"notes,omitempty"`
}

// ============================================================================
// 11. MONITORING UJIAN ADMIN (EXAM MONITORING COMMAND CENTER)
// ============================================================================

type ExamMonitoringSummary struct {
	TotalRooms      int `json:"total_rooms"`
	TotalAllocated  int `json:"total_allocated"`
	PresentCount    int `json:"present_count"`
	AbsentCount     int `json:"absent_count"`
	InProgressCount int `json:"in_progress_count"`
	SubmittedCount  int `json:"submitted_count"`
	DisconnectCount int `json:"disconnect_count"`
	NotStartedCount int `json:"not_started_count"`
}

type ExamScheduleMonitoringResponse struct {
	Schedule ExamScheduleItem            `json:"schedule"`
	Rooms    []ExamScheduleRoomItem      `json:"rooms"`
	Summary  ExamMonitoringSummary       `json:"summary"`
	Students []StudentProctorMonitorItem `json:"students"`
}
