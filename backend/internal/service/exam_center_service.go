package service

import (
	"context"
	"errors"
	"strings"

	"lms-backend/internal/models"
	"lms-backend/internal/repository"
)

type ExamCenterService struct {
	repo *repository.ExamCenterRepository
}

func NewExamCenterService(repo *repository.ExamCenterRepository) *ExamCenterService {
	return &ExamCenterService{repo: repo}
}

// ============================================================================
// 1. MASTER RUANG UJIAN (EXAM ROOMS)
// ============================================================================

func (s *ExamCenterService) ListRooms(ctx context.Context) ([]models.ExamRoom, error) {
	return s.repo.ListRooms(ctx)
}

func (s *ExamCenterService) CreateRoom(ctx context.Context, req *models.CreateExamRoomRequest) (*models.ExamRoom, error) {
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("nama ruang ujian wajib diisi")
	}
	if strings.TrimSpace(req.RoomCode) == "" {
		return nil, errors.New("kode ruang ujian wajib diisi")
	}
	if req.Capacity <= 0 {
		return nil, errors.New("kapasitas ruang ujian minimal 1 siswa")
	}
	return s.repo.CreateRoom(ctx, req)
}

func (s *ExamCenterService) UpdateRoom(ctx context.Context, id string, req *models.UpdateExamRoomRequest) (*models.ExamRoom, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id ruang tidak valid")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("nama ruang ujian wajib diisi")
	}
	if strings.TrimSpace(req.RoomCode) == "" {
		return nil, errors.New("kode ruang ujian wajib diisi")
	}
	if req.Capacity <= 0 {
		return nil, errors.New("kapasitas ruang ujian minimal 1 siswa")
	}
	return s.repo.UpdateRoom(ctx, id, req)
}

func (s *ExamCenterService) DeleteRoom(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id ruang tidak valid")
	}
	return s.repo.DeleteRoom(ctx, id)
}

// ============================================================================
// 2. MASTER SESI WAKTU (EXAM SESSIONS)
// ============================================================================

func (s *ExamCenterService) ListSessions(ctx context.Context) ([]models.ExamSession, error) {
	return s.repo.ListSessions(ctx)
}

func (s *ExamCenterService) CreateSession(ctx context.Context, req *models.CreateExamSessionRequest) (*models.ExamSession, error) {
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("nama sesi ujian wajib diisi")
	}
	if strings.TrimSpace(req.SessionCode) == "" {
		return nil, errors.New("kode sesi ujian wajib diisi")
	}
	if strings.TrimSpace(req.StartTime) == "" || strings.TrimSpace(req.EndTime) == "" {
		return nil, errors.New("jam mulai dan jam selesai sesi wajib diisi")
	}
	return s.repo.CreateSession(ctx, req)
}

func (s *ExamCenterService) UpdateSession(ctx context.Context, id string, req *models.UpdateExamSessionRequest) (*models.ExamSession, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id sesi tidak valid")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("nama sesi ujian wajib diisi")
	}
	if strings.TrimSpace(req.SessionCode) == "" {
		return nil, errors.New("kode sesi ujian wajib diisi")
	}
	return s.repo.UpdateSession(ctx, id, req)
}

func (s *ExamCenterService) DeleteSession(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id sesi tidak valid")
	}
	return s.repo.DeleteSession(ctx, id)
}

// ============================================================================
// 3. INDUK EVENT UJIAN (EXAM EVENTS)
// ============================================================================

func (s *ExamCenterService) ListEvents(ctx context.Context, academicYearID, semesterID, status string) ([]models.ExamEventListItem, error) {
	return s.repo.ListEvents(ctx, academicYearID, semesterID, status)
}

func (s *ExamCenterService) GetEventDetail(ctx context.Context, id string) (*models.ExamEventDetail, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id event ujian tidak valid")
	}
	return s.repo.GetEventDetail(ctx, id)
}

func (s *ExamCenterService) CreateEvent(ctx context.Context, req *models.CreateExamEventRequest) (*models.ExamEventDetail, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, errors.New("judul kegiatan ujian wajib diisi")
	}
	if strings.TrimSpace(req.AcademicYearID) == "" || strings.TrimSpace(req.SemesterID) == "" {
		return nil, errors.New("tahun ajaran dan semester wajib dipilih")
	}
	if strings.TrimSpace(req.StartDate) == "" || strings.TrimSpace(req.EndDate) == "" {
		return nil, errors.New("tanggal mulai dan tanggal selesai wajib diisi")
	}
	if req.StartDate > req.EndDate {
		return nil, errors.New("tanggal mulai tidak boleh melebihi tanggal selesai")
	}
	return s.repo.CreateEvent(ctx, req)
}

func (s *ExamCenterService) UpdateEvent(ctx context.Context, id string, req *models.UpdateExamEventRequest) (*models.ExamEventDetail, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id event tidak valid")
	}
	if strings.TrimSpace(req.Title) == "" {
		return nil, errors.New("judul kegiatan ujian wajib diisi")
	}
	if req.StartDate > req.EndDate {
		return nil, errors.New("tanggal mulai tidak boleh melebihi tanggal selesai")
	}
	return s.repo.UpdateEvent(ctx, id, req)
}

func (s *ExamCenterService) DeleteEvent(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id event tidak valid")
	}
	return s.repo.DeleteEvent(ctx, id)
}

// ============================================================================
// 4. ALOKASI PESERTA & SILANG ROMBEL (EXAM EVENT ALLOCATIONS)
// ============================================================================

func (s *ExamCenterService) ListEventAllocations(ctx context.Context, eventID, roomID, sessionID, classID string) ([]models.ExamEventAllocationItem, error) {
	if strings.TrimSpace(eventID) == "" {
		return nil, errors.New("id event ujian wajib disertakan")
	}
	return s.repo.ListEventAllocations(ctx, eventID, roomID, sessionID, classID)
}

func (s *ExamCenterService) ClearEventAllocations(ctx context.Context, eventID string) error {
	if strings.TrimSpace(eventID) == "" {
		return errors.New("id event ujian tidak valid")
	}
	return s.repo.ClearEventAllocations(ctx, eventID)
}

func (s *ExamCenterService) GetUnallocatedStudents(ctx context.Context, eventID, classID string) ([]models.UnallocatedStudentItem, error) {
	if strings.TrimSpace(eventID) == "" {
		return nil, errors.New("id event ujian wajib disertakan")
	}
	return s.repo.GetUnallocatedStudents(ctx, eventID, classID)
}

func (s *ExamCenterService) ManualAllocateStudents(ctx context.Context, eventID string, req *models.ManualAllocateEventRequest) error {
	if strings.TrimSpace(eventID) == "" {
		return errors.New("id event ujian tidak valid")
	}
	if strings.TrimSpace(req.RoomID) == "" {
		return errors.New("ruangan ujian wajib dipilih")
	}
	if strings.TrimSpace(req.SessionID) == "" {
		return errors.New("sesi waktu ujian wajib dipilih")
	}
	if len(req.Students) == 0 && len(req.StudentIDs) == 0 {
		return errors.New("minimal pilih satu siswa untuk dialokasikan")
	}
	return s.repo.ManualAllocateStudents(ctx, eventID, req)
}

func (s *ExamCenterService) UpdateStudentAllocation(ctx context.Context, eventID, allocationID string, req *models.UpdateStudentAllocationRequest) error {
	if strings.TrimSpace(eventID) == "" || strings.TrimSpace(allocationID) == "" {
		return errors.New("id event dan id alokasi wajib disertakan")
	}
	if strings.TrimSpace(req.RoomID) == "" {
		return errors.New("ruangan ujian wajib dipilih")
	}
	if strings.TrimSpace(req.SessionID) == "" {
		return errors.New("sesi waktu ujian wajib dipilih")
	}
	if req.SeatNumber <= 0 {
		return errors.New("nomor meja tidak valid")
	}
	return s.repo.UpdateStudentAllocation(ctx, eventID, allocationID, req)
}

func (s *ExamCenterService) DeleteStudentAllocation(ctx context.Context, eventID, allocationID string) error {
	if strings.TrimSpace(eventID) == "" || strings.TrimSpace(allocationID) == "" {
		return errors.New("id event dan id alokasi wajib disertakan")
	}
	return s.repo.DeleteStudentAllocation(ctx, eventID, allocationID)
}

// ============================================================================
// 5. JADWAL MATA PELAJARAN (EXAM SCHEDULES)
// ============================================================================

func (s *ExamCenterService) ListSchedules(ctx context.Context, eventID string) ([]models.ExamScheduleItem, error) {
	if strings.TrimSpace(eventID) == "" {
		return nil, errors.New("id event ujian wajib disertakan")
	}
	return s.repo.ListSchedules(ctx, eventID)
}

func (s *ExamCenterService) CreateSchedule(ctx context.Context, eventID string, req *models.CreateExamScheduleRequest) (*models.ExamScheduleItem, error) {
	if strings.TrimSpace(eventID) == "" {
		return nil, errors.New("id event ujian tidak valid")
	}
	if strings.TrimSpace(req.SubjectID) == "" {
		return nil, errors.New("mata pelajaran wajib dipilih")
	}
	if strings.TrimSpace(req.ExamDate) == "" {
		return nil, errors.New("tanggal pelaksanaan ujian wajib diisi")
	}
	if strings.TrimSpace(req.StartTime) == "" {
		req.StartTime = "07:30"
	}
	if strings.TrimSpace(req.EndTime) == "" {
		req.EndTime = "12:00"
	}
	if req.DurationMinutes <= 0 {
		req.DurationMinutes = 90
	}
	if req.PassingGrade <= 0 {
		req.PassingGrade = 75.0
	}
	if req.MCWeight == 0 && req.EssayWeight == 0 {
		req.MCWeight = 100.0
		req.EssayWeight = 0.0
	} else if req.MCWeight+req.EssayWeight != 100.0 {
		return nil, errors.New("total bobot Pilihan Ganda dan Esai harus tepat 100%")
	}
	return s.repo.CreateSchedule(ctx, eventID, req)
}

func (s *ExamCenterService) UpdateSchedule(ctx context.Context, scheduleID string, req *models.UpdateExamScheduleRequest) (*models.ExamScheduleItem, error) {
	if strings.TrimSpace(scheduleID) == "" {
		return nil, errors.New("id jadwal tidak valid")
	}
	if strings.TrimSpace(req.SubjectID) == "" {
		return nil, errors.New("mata pelajaran wajib dipilih")
	}
	if strings.TrimSpace(req.Status) == "" {
		req.Status = "draft"
	}
	if req.DurationMinutes <= 0 {
		req.DurationMinutes = 90
	}
	if req.PassingGrade <= 0 {
		req.PassingGrade = 75.0
	}
	if req.MCWeight == 0 && req.EssayWeight == 0 {
		req.MCWeight = 100.0
		req.EssayWeight = 0.0
	} else if req.MCWeight+req.EssayWeight != 100.0 {
		return nil, errors.New("total bobot Pilihan Ganda dan Esai harus tepat 100%")
	}
	return s.repo.UpdateSchedule(ctx, scheduleID, req)
}

func (s *ExamCenterService) DeleteSchedule(ctx context.Context, scheduleID string) error {
	if strings.TrimSpace(scheduleID) == "" {
		return errors.New("id jadwal tidak valid")
	}
	return s.repo.DeleteSchedule(ctx, scheduleID)
}

func (s *ExamCenterService) CompleteSchedule(ctx context.Context, scheduleID string) (*models.ExamScheduleItem, error) {
	if strings.TrimSpace(scheduleID) == "" {
		return nil, errors.New("id jadwal tidak valid")
	}
	return s.repo.CompleteSchedule(ctx, scheduleID)
}

func (s *ExamCenterService) RecapScheduleGrades(ctx context.Context, scheduleID, userID string) (*models.ExamScheduleItem, error) {
	if strings.TrimSpace(scheduleID) == "" {
		return nil, errors.New("id jadwal tidak valid")
	}
	return s.repo.RecapScheduleGrades(ctx, scheduleID, userID)
}

// ============================================================================
// 6. KONTROL RUANGAN, PENGAWAS & TOKEN (EXAM SCHEDULE ROOMS)
// ============================================================================

func (s *ExamCenterService) ListScheduleRooms(ctx context.Context, scheduleID string) ([]models.ExamScheduleRoomItem, error) {
	if strings.TrimSpace(scheduleID) == "" {
		return nil, errors.New("id jadwal wajib disertakan")
	}
	return s.repo.ListScheduleRooms(ctx, scheduleID)
}

func (s *ExamCenterService) ListEventScheduleRooms(ctx context.Context, eventID string) ([]models.ExamScheduleRoomItem, error) {
	if strings.TrimSpace(eventID) == "" {
		return nil, errors.New("id event wajib disertakan")
	}
	return s.repo.ListEventScheduleRooms(ctx, eventID)
}

func (s *ExamCenterService) AssignProctor(ctx context.Context, scheduleID string, req *models.AssignScheduleProctorRequest) error {
	if strings.TrimSpace(scheduleID) == "" || strings.TrimSpace(req.RoomID) == "" || strings.TrimSpace(req.SessionID) == "" {
		return errors.New("jadwal, ruangan, dan sesi wajib diisi")
	}
	return s.repo.AssignProctor(ctx, scheduleID, req)
}

func (s *ExamCenterService) UpdateScheduleRoomProctor(ctx context.Context, scheduleRoomID string, teacherID *string) error {
	if strings.TrimSpace(scheduleRoomID) == "" {
		return errors.New("id ruang jadwal tidak valid")
	}
	return s.repo.UpdateScheduleRoomProctor(ctx, scheduleRoomID, teacherID)
}

func (s *ExamCenterService) BatchAssignProctors(ctx context.Context, scheduleRoomIDs []string, teacherID *string) error {
	if len(scheduleRoomIDs) == 0 {
		return errors.New("pilih minimal satu ruangan untuk ditugaskan")
	}
	return s.repo.BatchAssignProctors(ctx, scheduleRoomIDs, teacherID)
}

func (s *ExamCenterService) ReleaseRoomToken(ctx context.Context, scheduleRoomID string) (string, error) {
	if strings.TrimSpace(scheduleRoomID) == "" {
		return "", errors.New("id ruang jadwal tidak valid")
	}
	return s.repo.ReleaseRoomToken(ctx, scheduleRoomID)
}

// ============================================================================
// 7. MONITORING RUANG PENGAWAS & RESET (PROCTOR CONSOLE)
// ============================================================================

func (s *ExamCenterService) ListTeacherProctorAssignments(ctx context.Context, teacherID string, dateFilter string) ([]models.ExamScheduleRoomItem, error) {
	if strings.TrimSpace(teacherID) == "" {
		return nil, errors.New("id guru tidak valid")
	}
	return s.repo.ListTeacherProctorAssignments(ctx, teacherID, strings.TrimSpace(dateFilter))
}

func (s *ExamCenterService) IsTeacherAssignedProctor(ctx context.Context, scheduleRoomID string, teacherProfileID string) (bool, error) {
	return s.repo.IsTeacherAssignedProctor(ctx, scheduleRoomID, teacherProfileID)
}

func (s *ExamCenterService) IsTeacherAssignedProctorForAttempt(ctx context.Context, attemptID string, teacherProfileID string) (bool, error) {
	return s.repo.IsTeacherAssignedProctorForAttempt(ctx, attemptID, teacherProfileID)
}

func (s *ExamCenterService) IsTeacherScheduleOwner(ctx context.Context, scheduleID string, teacherProfileID string, userID string) (bool, error) {
	return s.repo.IsTeacherScheduleOwner(ctx, scheduleID, teacherProfileID, userID)
}

func (s *ExamCenterService) IsTeacherAttemptScheduleOwner(ctx context.Context, attemptID string, teacherProfileID string, userID string) (bool, error) {
	return s.repo.IsTeacherAttemptScheduleOwner(ctx, attemptID, teacherProfileID, userID)
}

func (s *ExamCenterService) GetProctorConsoleData(ctx context.Context, scheduleRoomID string) (*models.ProctorConsoleData, error) {
	if strings.TrimSpace(scheduleRoomID) == "" {
		return nil, errors.New("id ruang jadwal tidak valid")
	}
	return s.repo.GetProctorConsoleData(ctx, scheduleRoomID)
}

func (s *ExamCenterService) UpdateStudentAttendance(ctx context.Context, attemptID string, status string, notes *string) error {
	if strings.TrimSpace(attemptID) == "" {
		return errors.New("id pengerjaan siswa tidak valid")
	}
	status = strings.ToLower(strings.TrimSpace(status))
	validStatuses := map[string]bool{
		"pending": true,
		"present": true,
		"absent":  true,
		"sick":    true,
		"permit":  true,
	}
	if !validStatuses[status] {
		return errors.New("status kehadiran tidak valid (pilihan: pending, present, absent, sick, permit)")
	}
	return s.repo.UpdateStudentAttendance(ctx, attemptID, status, notes)
}

func (s *ExamCenterService) ProctorResetAction(ctx context.Context, attemptID, action string, notes *string) error {
	if strings.TrimSpace(attemptID) == "" {
		return errors.New("id pengerjaan siswa tidak valid")
	}
	action = strings.ToLower(strings.TrimSpace(action))
	validActions := map[string]bool{
		"unlock_exam":  true,
		"lock_exam":    true,
		"reset_login":  true,
		"reset_exam":   true,
		"disqualify":   true,
		"force_submit": true,
	}
	if !validActions[action] {
		return errors.New("tindakan reset tidak valid (pilihan: unlock_exam, lock_exam, reset_login, reset_exam, disqualify, force_submit)")
	}
	if notes != nil && strings.TrimSpace(*notes) == "" {
		notes = nil
	}
	return s.repo.ProctorResetAction(ctx, attemptID, action, notes)
}

func (s *ExamCenterService) SubmitBAP(ctx context.Context, scheduleRoomID string, req *models.SubmitBAPRequest) error {
	if strings.TrimSpace(scheduleRoomID) == "" {
		return errors.New("id ruang jadwal tidak valid")
	}
	return s.repo.SubmitBAP(ctx, scheduleRoomID, req.BAPNotes)
}

// ============================================================================
// 8. DASHBOARD SISWA & VALIDASI MASUK (STUDENT EXAM ENTRANCE)
// ============================================================================

func (s *ExamCenterService) GetStudentActiveExams(ctx context.Context, studentID string) ([]models.StudentActiveExamCard, error) {
	if strings.TrimSpace(studentID) == "" {
		return nil, errors.New("id siswa tidak valid")
	}
	return s.repo.GetStudentActiveExams(ctx, studentID)
}

func (s *ExamCenterService) VerifyStudentEntranceToken(ctx context.Context, studentID, scheduleID, roomToken string) (*models.StudentStartExamResponse, error) {
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(scheduleID) == "" {
		return nil, errors.New("id siswa dan id jadwal ujian wajib disertakan")
	}
	if strings.TrimSpace(roomToken) == "" {
		return nil, errors.New("token ruangan wajib diisi")
	}
	return s.repo.VerifyStudentEntranceToken(ctx, studentID, scheduleID, roomToken)
}

// ============================================================================
// 9. DOKUMEN CETAK RESMI (PRINT STUDIO)
// ============================================================================

func (s *ExamCenterService) GetPrintCards(ctx context.Context, eventID string) ([]models.ExamCardPrintItem, error) {
	if strings.TrimSpace(eventID) == "" {
		return nil, errors.New("id event ujian wajib disertakan")
	}
	return s.repo.GetPrintCards(ctx, eventID)
}

func (s *ExamCenterService) GetPrintLabels(ctx context.Context, eventID, roomID, sessionID string) ([]models.ExamLabelPrintItem, error) {
	if strings.TrimSpace(eventID) == "" {
		return nil, errors.New("id event ujian wajib disertakan")
	}
	return s.repo.GetPrintLabels(ctx, eventID, roomID, sessionID)
}

func (s *ExamCenterService) GetPrintAttendance(ctx context.Context, scheduleID, roomID, sessionID string) ([]models.ExamAttendancePrintItem, error) {
	if strings.TrimSpace(scheduleID) == "" {
		return nil, errors.New("id jadwal ujian wajib disertakan")
	}
	return s.repo.GetPrintAttendance(ctx, scheduleID, roomID, sessionID)
}

func (s *ExamCenterService) GetPrintBAP(ctx context.Context, scheduleID, roomID, sessionID string) ([]models.ExamBAPPrintItem, error) {
	if strings.TrimSpace(scheduleID) == "" {
		return nil, errors.New("id jadwal ujian wajib disertakan")
	}
	return s.repo.GetPrintBAP(ctx, scheduleID, roomID, sessionID)
}

func (s *ExamCenterService) GetTeacherProfileIDByUserID(ctx context.Context, userID string) (string, error) {
	return s.repo.GetTeacherProfileIDByUserID(ctx, userID)
}

func (s *ExamCenterService) GetStudentProfileIDByUserID(ctx context.Context, userID string) (string, error) {
	return s.repo.GetStudentProfileIDByUserID(ctx, userID)
}

// ============================================================================
// 10. PENILAIAN & KOREKSI UJIAN (EXAM GRADING & ESSAY CORRECTION)
// ============================================================================

func (s *ExamCenterService) GetGradingStudents(ctx context.Context, scheduleID string, classID *string) (*models.ExamScheduleGradingResponse, error) {
	if strings.TrimSpace(scheduleID) == "" {
		return nil, errors.New("id jadwal ujian wajib disertakan")
	}
	return s.repo.GetGradingStudents(ctx, scheduleID, classID)
}

func (s *ExamCenterService) GetStudentEssayDetail(ctx context.Context, attemptID string) (*models.StudentEssayDetailResponse, error) {
	if strings.TrimSpace(attemptID) == "" {
		return nil, errors.New("id pengerjaan ujian siswa wajib disertakan")
	}
	return s.repo.GetStudentEssayDetail(ctx, attemptID)
}

func (s *ExamCenterService) SaveStudentEssayGrade(ctx context.Context, attemptID string, req models.SaveStudentEssayGradeRequest, graderName string) (*models.StudentEssayDetailResponse, error) {
	if strings.TrimSpace(attemptID) == "" {
		return nil, errors.New("id pengerjaan ujian siswa wajib disertakan")
	}
	return s.repo.SaveStudentEssayGrade(ctx, attemptID, req, graderName)
}

// ============================================================================
// 11. MONITORING UJIAN ADMIN (COMMAND CENTER)
// ============================================================================

func (s *ExamCenterService) GetScheduleMonitoring(ctx context.Context, scheduleID, roomID, sessionID, status, search string) (*models.ExamScheduleMonitoringResponse, error) {
	if strings.TrimSpace(scheduleID) == "" {
		return nil, errors.New("id jadwal ujian wajib disertakan")
	}
	return s.repo.GetScheduleMonitoring(ctx, scheduleID, roomID, sessionID, status, search)
}

func (s *ExamCenterService) ReleaseAllScheduleTokens(ctx context.Context, scheduleID string) ([]models.ExamScheduleRoomItem, error) {
	if strings.TrimSpace(scheduleID) == "" {
		return nil, errors.New("id jadwal ujian wajib disertakan")
	}
	return s.repo.ReleaseAllScheduleTokens(ctx, scheduleID)
}

func (s *ExamCenterService) GetEventMonitoring(ctx context.Context, eventID, roomID, sessionID, status, search string) (*models.ExamScheduleMonitoringResponse, error) {
	if strings.TrimSpace(eventID) == "" {
		return nil, errors.New("id kegiatan ujian wajib disertakan")
	}
	return s.repo.GetEventMonitoring(ctx, eventID, roomID, sessionID, status, search)
}

func (s *ExamCenterService) ReleaseAllEventTokens(ctx context.Context, eventID string) ([]models.ExamScheduleRoomItem, error) {
	if strings.TrimSpace(eventID) == "" {
		return nil, errors.New("id kegiatan ujian wajib disertakan")
	}
	return s.repo.ReleaseAllEventTokens(ctx, eventID)
}

// ============================================================================
// 12. LEMBAR PENGERJAAN UJIAN SISWA (STUDENT CBT EXAM WORKSPACE)
// ============================================================================

func (s *ExamCenterService) GetStudentExamSheet(ctx context.Context, attemptID, studentID string) (*models.StudentExamSheetResponse, error) {
	if strings.TrimSpace(attemptID) == "" {
		return nil, errors.New("id sesi pengerjaan ujian wajib disertakan")
	}
	return s.repo.GetStudentExamSheet(ctx, attemptID, studentID)
}

func (s *ExamCenterService) SyncStudentAnswersBatch(ctx context.Context, attemptID, studentID string, req models.SyncStudentAnswersRequest) (*models.SyncStudentAnswersResponse, error) {
	if strings.TrimSpace(attemptID) == "" {
		return nil, errors.New("id sesi pengerjaan ujian wajib disertakan")
	}
	return s.repo.SyncStudentAnswersBatch(ctx, attemptID, studentID, req)
}

func (s *ExamCenterService) FinishStudentExam(ctx context.Context, attemptID, studentID string, req models.FinishStudentExamRequest) (*models.FinishStudentExamResponse, error) {
	if strings.TrimSpace(attemptID) == "" {
		return nil, errors.New("id sesi pengerjaan ujian wajib disertakan")
	}
	return s.repo.FinishStudentExam(ctx, attemptID, studentID, req)
}

func (s *ExamCenterService) ReportStudentViolationLock(ctx context.Context, attemptID, studentID string, req models.StudentViolationLockRequest) (*models.SyncStudentAnswersResponse, error) {
	if strings.TrimSpace(attemptID) == "" {
		return nil, errors.New("id sesi pengerjaan ujian wajib disertakan")
	}
	return s.repo.ReportStudentViolationLock(ctx, attemptID, studentID, req)
}




