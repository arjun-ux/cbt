package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"cbt-backend/internal/middleware"
	"cbt-backend/internal/models"
	"cbt-backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type ExamCenterHandler struct {
	service *service.ExamCenterService
}

func NewExamCenterHandler(service *service.ExamCenterService) *ExamCenterHandler {
	return &ExamCenterHandler{
		service: service,
	}
}

// ============================================================================
// 1. MASTER RUANG UJIAN (EXAM ROOMS)
// ============================================================================

func (h *ExamCenterHandler) ListRooms(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListRooms(r.Context())
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat daftar ruang ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar ruang ujian berhasil dimuat", list)
}

func (h *ExamCenterHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req models.CreateExamRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	room, err := h.service.CreateRoom(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menambahkan ruang ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Ruang ujian berhasil ditambahkan", room)
}

func (h *ExamCenterHandler) UpdateRoom(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req models.UpdateExamRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	room, err := h.service.UpdateRoom(r.Context(), id, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal memperbarui ruang ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Ruang ujian berhasil diperbarui", room)
}

func (h *ExamCenterHandler) DeleteRoom(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.service.DeleteRoom(r.Context(), id); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menghapus ruang ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Ruang ujian berhasil dihapus", nil)
}

// ============================================================================
// 2. MASTER SESI WAKTU (EXAM SESSIONS)
// ============================================================================

func (h *ExamCenterHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListSessions(r.Context())
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat daftar sesi waktu", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar sesi ujian berhasil dimuat", list)
}

func (h *ExamCenterHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	var req models.CreateExamSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	session, err := h.service.CreateSession(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menambahkan sesi waktu", err.Error())
		return
	}
	models.RespondSuccess(w, "Sesi ujian berhasil ditambahkan", session)
}

func (h *ExamCenterHandler) UpdateSession(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req models.UpdateExamSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	session, err := h.service.UpdateSession(r.Context(), id, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal memperbarui sesi ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Sesi ujian berhasil diperbarui", session)
}

func (h *ExamCenterHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.service.DeleteSession(r.Context(), id); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menghapus sesi ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Sesi ujian berhasil dihapus", nil)
}

// ============================================================================
// 3. INDUK EVENT UJIAN (EXAM EVENTS)
// ============================================================================

func (h *ExamCenterHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	academicYearID := r.URL.Query().Get("academic_year_id")
	semesterID := r.URL.Query().Get("semester_id")
	status := r.URL.Query().Get("status")

	list, err := h.service.ListEvents(r.Context(), academicYearID, semesterID, status)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat daftar kegiatan ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar kegiatan ujian berhasil dimuat", list)
}

func (h *ExamCenterHandler) GetEventDetail(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	event, err := h.service.GetEventDetail(r.Context(), id)
	if err != nil {
		models.RespondError(w, http.StatusNotFound, "Kegiatan ujian tidak ditemukan", err.Error())
		return
	}
	models.RespondSuccess(w, "Detail kegiatan ujian berhasil dimuat", event)
}

func (h *ExamCenterHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var req models.CreateExamEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	event, err := h.service.CreateEvent(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal membuat kegiatan ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Kegiatan ujian berhasil dibuat", event)
}

func (h *ExamCenterHandler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req models.UpdateExamEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	event, err := h.service.UpdateEvent(r.Context(), id, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal memperbarui kegiatan ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Kegiatan ujian berhasil diperbarui", event)
}

func (h *ExamCenterHandler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.service.DeleteEvent(r.Context(), id); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menghapus kegiatan ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Kegiatan ujian berhasil dihapus", nil)
}

// ============================================================================
// 4. ALOKASI & SILANG ROMBEL (EXAM EVENT ALLOCATIONS)
// ============================================================================

func (h *ExamCenterHandler) ListEventAllocations(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	roomID := r.URL.Query().Get("room_id")
	sessionID := r.URL.Query().Get("session_id")
	classID := r.URL.Query().Get("class_id")

	list, err := h.service.ListEventAllocations(r.Context(), eventID, roomID, sessionID, classID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat alokasi peserta ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar alokasi peserta ujian berhasil dimuat", list)
}

func (h *ExamCenterHandler) ClearEventAllocations(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	if err := h.service.ClearEventAllocations(r.Context(), eventID); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal mengosongkan alokasi peserta", err.Error())
		return
	}
	models.RespondSuccess(w, "Alokasi peserta ujian berhasil dikosongkan", nil)
}

func (h *ExamCenterHandler) GetUnallocatedStudents(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	classID := r.URL.Query().Get("class_id")

	list, err := h.service.GetUnallocatedStudents(r.Context(), eventID, classID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat antrean siswa belum terplot", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar siswa belum terplot berhasil dimuat", list)
}

func (h *ExamCenterHandler) ManualAllocateStudents(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	var req models.ManualAllocateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	if err := h.service.ManualAllocateStudents(r.Context(), eventID, &req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal melakukan plotting manual siswa", err.Error())
		return
	}
	models.RespondSuccess(w, "Alokasi manual meja peserta berhasil disimpan", nil)
}

func (h *ExamCenterHandler) UpdateStudentAllocation(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	allocationID := chi.URLParam(r, "allocationId")
	var req models.UpdateStudentAllocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	if err := h.service.UpdateStudentAllocation(r.Context(), eventID, allocationID, &req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal memperbarui alokasi meja siswa", err.Error())
		return
	}
	models.RespondSuccess(w, "Alokasi meja siswa berhasil diperbarui", nil)
}

func (h *ExamCenterHandler) DeleteStudentAllocation(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	allocationID := chi.URLParam(r, "allocationId")

	if err := h.service.DeleteStudentAllocation(r.Context(), eventID, allocationID); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal melepas alokasi meja siswa", err.Error())
		return
	}
	models.RespondSuccess(w, "Alokasi meja siswa berhasil dilepas", nil)
}

// ============================================================================
// 5. JADWAL MATA PELAJARAN (EXAM SCHEDULES)
// ============================================================================

func (h *ExamCenterHandler) ListAllSchedules(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")
	list, err := h.service.ListSchedules(r.Context(), eventID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat jadwal mata pelajaran", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar jadwal mata pelajaran berhasil dimuat", list)
}

func (h *ExamCenterHandler) ListSchedules(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	list, err := h.service.ListSchedules(r.Context(), eventID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat jadwal mata pelajaran", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar jadwal mata pelajaran berhasil dimuat", list)
}

func (h *ExamCenterHandler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	var req models.CreateExamScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}
	if strings.TrimSpace(eventID) == "" {
		eventID = strings.TrimSpace(req.EventID)
	}

	sched, err := h.service.CreateSchedule(r.Context(), eventID, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal membuat jadwal ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Jadwal mata pelajaran berhasil dibuat", sched)
}

func (h *ExamCenterHandler) UpdateSchedule(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleId")
	var req models.UpdateExamScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	sched, err := h.service.UpdateSchedule(r.Context(), scheduleID, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal memperbarui jadwal ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Jadwal mata pelajaran berhasil diperbarui", sched)
}

func (h *ExamCenterHandler) DeleteSchedule(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleId")
	if err := h.service.DeleteSchedule(r.Context(), scheduleID); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menghapus jadwal ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Jadwal mata pelajaran berhasil dihapus", nil)
}

func (h *ExamCenterHandler) CompleteSchedule(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleId")
	sched, err := h.service.CompleteSchedule(r.Context(), scheduleID)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menyelesaikan jadwal ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Jadwal mata pelajaran berhasil diselesaikan", sched)
}

func (h *ExamCenterHandler) RecapScheduleGrades(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleId")
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	if !isSuperOrAcademicAdmin(authUser.Roles) {
		tpID, err := h.service.GetTeacherProfileIDByUserID(r.Context(), authUser.UserID.String())
		if err != nil {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: profil guru tidak ditemukan", err.Error())
			return
		}
		isOwner, err := h.service.IsTeacherScheduleOwner(r.Context(), scheduleID, tpID, authUser.UserID.String())
		if err != nil || !isOwner {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: Anda hanya dapat merekap dan mengoreksi nilai untuk mata pelajaran/bank soal milik Anda sendiri", nil)
			return
		}
	}

	sched, err := h.service.RecapScheduleGrades(r.Context(), scheduleID, authUser.UserID.String())
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal mengesahkan rekapitulasi nilai ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Rekapitulasi nilai mata pelajaran berhasil disahkan", sched)
}

// ============================================================================
// 6. KONTROL RUANGAN, PENGAWAS & TOKEN (EXAM SCHEDULE ROOMS)
// ============================================================================

func (h *ExamCenterHandler) ListScheduleRooms(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleId")
	list, err := h.service.ListScheduleRooms(r.Context(), scheduleID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat status ruangan ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Status ruangan ujian berhasil dimuat", list)
}

func (h *ExamCenterHandler) ListEventScheduleRooms(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	list, err := h.service.ListEventScheduleRooms(r.Context(), eventID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat daftar ruang pengawas event", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar ruang pengawas event berhasil dimuat", list)
}

func (h *ExamCenterHandler) UpdateScheduleRoomProctor(w http.ResponseWriter, r *http.Request) {
	scheduleRoomID := chi.URLParam(r, "scheduleRoomId")
	var req struct {
		TeacherID *string `json:"teacher_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	var tid *string
	if req.TeacherID != nil && strings.TrimSpace(*req.TeacherID) != "" {
		trimmed := strings.TrimSpace(*req.TeacherID)
		tid = &trimmed
	}

	if err := h.service.UpdateScheduleRoomProctor(r.Context(), scheduleRoomID, tid); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal memperbarui guru pengawas", err.Error())
		return
	}
	models.RespondSuccess(w, "Guru pengawas berhasil diperbarui", nil)
}

func (h *ExamCenterHandler) BatchAssignProctors(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ScheduleRoomIDs []string `json:"schedule_room_ids"`
		TeacherID       *string  `json:"teacher_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	var tid *string
	if req.TeacherID != nil && strings.TrimSpace(*req.TeacherID) != "" {
		trimmed := strings.TrimSpace(*req.TeacherID)
		tid = &trimmed
	}

	if err := h.service.BatchAssignProctors(r.Context(), req.ScheduleRoomIDs, tid); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menugaskan guru pengawas massal", err.Error())
		return
	}
	models.RespondSuccess(w, "Penugasan guru pengawas berhasil disimpan", nil)
}

func (h *ExamCenterHandler) AssignProctor(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleId")
	var req models.AssignScheduleProctorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	if err := h.service.AssignProctor(r.Context(), scheduleID, &req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menugaskan guru pengawas", err.Error())
		return
	}
	models.RespondSuccess(w, "Guru pengawas berhasil ditugaskan ke ruangan", nil)
}

func (h *ExamCenterHandler) ReleaseRoomToken(w http.ResponseWriter, r *http.Request) {
	scheduleRoomID := chi.URLParam(r, "scheduleRoomId")
	authUser := middleware.GetAuthUser(r)
	if authUser != nil && !isSuperOrAcademicAdmin(authUser.Roles) {
		tpID, err := h.service.GetTeacherProfileIDByUserID(r.Context(), authUser.UserID.String())
		if err != nil {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: profil guru tidak ditemukan", err.Error())
			return
		}
		isAssigned, err := h.service.IsTeacherAssignedProctor(r.Context(), scheduleRoomID, tpID)
		if err != nil || !isAssigned {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: Anda bukan pengawas yang ditugaskan untuk ruangan ini", nil)
			return
		}
	}

	token, err := h.service.ReleaseRoomToken(r.Context(), scheduleRoomID)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal merilis token ruangan", err.Error())
		return
	}
	models.RespondSuccess(w, "Token ruangan berhasil dirilis", map[string]string{
		"room_token": token,
	})
}

// ============================================================================
// 7. MONITORING RUANG PENGAWAS & RESET (PROCTOR CONSOLE)
// ============================================================================

func (h *ExamCenterHandler) ListTeacherProctorAssignments(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	teacherID, err := h.service.GetTeacherProfileIDByUserID(r.Context(), authUser.UserID.String())
	if err != nil {
		models.RespondError(w, http.StatusForbidden, "Profil guru tidak ditemukan", err.Error())
		return
	}

	dateFilter := strings.TrimSpace(r.URL.Query().Get("date"))
	list, err := h.service.ListTeacherProctorAssignments(r.Context(), teacherID, dateFilter)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat penugasan pengawas", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar penugasan pengawas berhasil dimuat", list)
}

func (h *ExamCenterHandler) GetProctorConsoleData(w http.ResponseWriter, r *http.Request) {
	scheduleRoomID := chi.URLParam(r, "scheduleRoomId")
	authUser := middleware.GetAuthUser(r)
	if authUser != nil && !isSuperOrAcademicAdmin(authUser.Roles) {
		tpID, err := h.service.GetTeacherProfileIDByUserID(r.Context(), authUser.UserID.String())
		if err != nil {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: profil guru tidak ditemukan", err.Error())
			return
		}
		isAssigned, err := h.service.IsTeacherAssignedProctor(r.Context(), scheduleRoomID, tpID)
		if err != nil || !isAssigned {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: Anda bukan pengawas yang ditugaskan untuk ruangan ini", nil)
			return
		}
	}

	data, err := h.service.GetProctorConsoleData(r.Context(), scheduleRoomID)
	if err != nil {
		models.RespondError(w, http.StatusNotFound, "Ruang pengawasan tidak ditemukan", err.Error())
		return
	}
	models.RespondSuccess(w, "Data konsol pengawas berhasil dimuat", data)
}

func (h *ExamCenterHandler) UpdateStudentAttendance(w http.ResponseWriter, r *http.Request) {
	attemptID := chi.URLParam(r, "attemptId")
	authUser := middleware.GetAuthUser(r)
	if authUser != nil && !isSuperOrAcademicAdmin(authUser.Roles) {
		tpID, err := h.service.GetTeacherProfileIDByUserID(r.Context(), authUser.UserID.String())
		if err != nil {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: profil guru tidak ditemukan", err.Error())
			return
		}
		isAssigned, err := h.service.IsTeacherAssignedProctorForAttempt(r.Context(), attemptID, tpID)
		if err != nil || !isAssigned {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: Anda bukan pengawas yang ditugaskan untuk ruangan peserta ini", nil)
			return
		}
	}

	var req models.StudentAttendanceUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	if err := h.service.UpdateStudentAttendance(r.Context(), attemptID, req.AttendanceStatus, req.Notes); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal memperbarui presensi siswa", err.Error())
		return
	}
	models.RespondSuccess(w, "Presensi siswa berhasil diperbarui", nil)
}

func (h *ExamCenterHandler) ProctorResetAction(w http.ResponseWriter, r *http.Request) {
	attemptID := chi.URLParam(r, "attemptId")
	authUser := middleware.GetAuthUser(r)
	if authUser != nil && !isSuperOrAcademicAdmin(authUser.Roles) {
		tpID, err := h.service.GetTeacherProfileIDByUserID(r.Context(), authUser.UserID.String())
		if err != nil {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: profil guru tidak ditemukan", err.Error())
			return
		}
		isAssigned, err := h.service.IsTeacherAssignedProctorForAttempt(r.Context(), attemptID, tpID)
		if err != nil || !isAssigned {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: Anda bukan pengawas yang ditugaskan untuk ruangan peserta ini", nil)
			return
		}
	}

	var req models.ProctorResetActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	if err := h.service.ProctorResetAction(r.Context(), attemptID, req.Action, req.Notes); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal mengeksekusi aksi reset", err.Error())
		return
	}
	models.RespondSuccess(w, "Aksi reset pengawas berhasil diterapkan", nil)
}

// BulkProctorUnlock membuka kunci banyak attempt sekaligus. Dipakai setelah
// WiFi ruangan pulih sehingga pengawas tidak perlu membuka satu per satu.
func (h *ExamCenterHandler) BulkProctorUnlock(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	var teacherProfileID string
	if authUser != nil && !isSuperOrAcademicAdmin(authUser.Roles) {
		tpID, err := h.service.GetTeacherProfileIDByUserID(r.Context(), authUser.UserID.String())
		if err != nil {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: profil guru tidak ditemukan", err.Error())
			return
		}
		teacherProfileID = tpID
	}

	var req models.BulkProctorUnlockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}
	if len(req.AttemptIDs) == 0 {
		models.RespondError(w, http.StatusBadRequest, "Daftar attempt wajib diisi", nil)
		return
	}
	if len(req.AttemptIDs) > 200 {
		models.RespondError(w, http.StatusBadRequest, "Maksimal 200 attempt per aksi massal", nil)
		return
	}
	if req.Notes != nil && strings.TrimSpace(*req.Notes) == "" {
		req.Notes = nil
	}

	resp := models.BulkProctorUnlockResponse{RequestedCount: len(req.AttemptIDs)}
	seen := make(map[string]bool, len(req.AttemptIDs))
	for _, attemptID := range req.AttemptIDs {
		attemptID = strings.TrimSpace(attemptID)
		if attemptID == "" || seen[attemptID] {
			continue
		}
		seen[attemptID] = true

		if teacherProfileID != "" {
			isAssigned, err := h.service.IsTeacherAssignedProctorForAttempt(r.Context(), attemptID, teacherProfileID)
			if err != nil || !isAssigned {
				resp.Failed = append(resp.Failed, models.BulkProctorUnlockFailure{
					AttemptID: attemptID,
					Reason:    "Anda bukan pengawas yang ditugaskan untuk ruangan peserta ini",
				})
				continue
			}
		}

		if err := h.service.ProctorResetAction(r.Context(), attemptID, "unlock_exam", req.Notes); err != nil {
			resp.Failed = append(resp.Failed, models.BulkProctorUnlockFailure{
				AttemptID: attemptID,
				Reason:    err.Error(),
			})
			continue
		}
		resp.SuccessCount++
	}

	resp.RequestedCount = len(seen)
	models.RespondSuccess(w, "Aksi buka kunci massal selesai", resp)
}

func (h *ExamCenterHandler) SubmitBAP(w http.ResponseWriter, r *http.Request) {
	scheduleRoomID := chi.URLParam(r, "scheduleRoomId")
	authUser := middleware.GetAuthUser(r)
	if authUser != nil && !isSuperOrAcademicAdmin(authUser.Roles) {
		tpID, err := h.service.GetTeacherProfileIDByUserID(r.Context(), authUser.UserID.String())
		if err != nil {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: profil guru tidak ditemukan", err.Error())
			return
		}
		isAssigned, err := h.service.IsTeacherAssignedProctor(r.Context(), scheduleRoomID, tpID)
		if err != nil || !isAssigned {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: Anda bukan pengawas yang ditugaskan untuk ruangan ini", nil)
			return
		}
	}

	var req models.SubmitBAPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	if err := h.service.SubmitBAP(r.Context(), scheduleRoomID, &req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal mengesahkan Berita Acara Ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Berita Acara Ujian (BAP) berhasil disahkan dan sesi ditutup", nil)
}

// ============================================================================
// 8. DASHBOARD SISWA & VALIDASI MASUK (STUDENT EXAM ENTRANCE)
// ============================================================================

func (h *ExamCenterHandler) GetStudentActiveExams(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	studentID, err := h.service.GetStudentProfileIDByUserID(r.Context(), authUser.UserID.String())
	if err != nil {
		models.RespondError(w, http.StatusForbidden, "Profil siswa tidak ditemukan", err.Error())
		return
	}

	cards, err := h.service.GetStudentActiveExams(r.Context(), studentID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat jadwal ujian aktif", err.Error())
		return
	}
	models.RespondSuccess(w, "Jadwal ujian aktif siswa berhasil dimuat", cards)
}

func (h *ExamCenterHandler) VerifyStudentEntranceToken(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	studentID, err := h.service.GetStudentProfileIDByUserID(r.Context(), authUser.UserID.String())
	if err != nil {
		models.RespondError(w, http.StatusForbidden, "Profil siswa tidak ditemukan", err.Error())
		return
	}

	scheduleID := chi.URLParam(r, "scheduleId")
	var req models.StudentVerifyTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	resp, err := h.service.VerifyStudentEntranceToken(r.Context(), studentID, scheduleID, req.RoomToken)
	if err != nil {
		models.RespondError(w, http.StatusForbidden, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Token valid, selamat mengerjakan ujian", resp)
}

// ============================================================================
// 9. DOKUMEN CETAK RESMI (PRINT STUDIO)
// ============================================================================

func (h *ExamCenterHandler) GetPrintCards(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	cards, err := h.service.GetPrintCards(r.Context(), eventID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat data kartu ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Data kartu ujian berhasil dimuat", cards)
}

func (h *ExamCenterHandler) GetPrintLabels(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	roomID := r.URL.Query().Get("room_id")
	sessionID := r.URL.Query().Get("session_id")

	labels, err := h.service.GetPrintLabels(r.Context(), eventID, roomID, sessionID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat label meja", err.Error())
		return
	}
	models.RespondSuccess(w, "Data label meja berhasil dimuat", labels)
}

func (h *ExamCenterHandler) GetPrintAttendance(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleId")
	roomID := r.URL.Query().Get("room_id")
	sessionID := r.URL.Query().Get("session_id")

	sheets, err := h.service.GetPrintAttendance(r.Context(), scheduleID, roomID, sessionID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat daftar hadir", err.Error())
		return
	}
	models.RespondSuccess(w, "Data daftar hadir fisik berhasil dimuat", sheets)
}

func (h *ExamCenterHandler) GetPrintBAP(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleId")
	roomID := r.URL.Query().Get("room_id")
	sessionID := r.URL.Query().Get("session_id")

	bapList, err := h.service.GetPrintBAP(r.Context(), scheduleID, roomID, sessionID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat dokumen BAP", err.Error())
		return
	}
	models.RespondSuccess(w, "Data dokumen BAP berhasil dimuat", bapList)
}

// ============================================================================
// 10. PENILAIAN & KOREKSI UJIAN (EXAM GRADING & ESSAY CORRECTION)
// ============================================================================

func (h *ExamCenterHandler) GetGradingStudents(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleId")
	authUser := middleware.GetAuthUser(r)
	if authUser != nil && !isSuperOrAcademicAdmin(authUser.Roles) {
		tpID, err := h.service.GetTeacherProfileIDByUserID(r.Context(), authUser.UserID.String())
		if err != nil {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: profil guru tidak ditemukan", err.Error())
			return
		}
		isOwner, err := h.service.IsTeacherScheduleOwner(r.Context(), scheduleID, tpID, authUser.UserID.String())
		if err != nil || !isOwner {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: Anda hanya dapat merekap dan mengoreksi nilai untuk mata pelajaran/bank soal milik Anda sendiri", nil)
			return
		}
	}

	classIDParam := r.URL.Query().Get("class_id")
	var classID *string
	if classIDParam != "" && classIDParam != "all" {
		classID = &classIDParam
	}

	res, err := h.service.GetGradingStudents(r.Context(), scheduleID, classID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat rekapitulasi penilaian ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Data rekapitulasi penilaian berhasil dimuat", res)
}

func (h *ExamCenterHandler) GetStudentEssayDetail(w http.ResponseWriter, r *http.Request) {
	attemptID := chi.URLParam(r, "attemptId")
	authUser := middleware.GetAuthUser(r)
	if authUser != nil && !isSuperOrAcademicAdmin(authUser.Roles) {
		tpID, err := h.service.GetTeacherProfileIDByUserID(r.Context(), authUser.UserID.String())
		if err != nil {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: profil guru tidak ditemukan", err.Error())
			return
		}
		isOwner, err := h.service.IsTeacherAttemptScheduleOwner(r.Context(), attemptID, tpID, authUser.UserID.String())
		if err != nil || !isOwner {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: Anda hanya dapat merekap dan mengoreksi nilai untuk mata pelajaran/bank soal milik Anda sendiri", nil)
			return
		}
	}

	res, err := h.service.GetStudentEssayDetail(r.Context(), attemptID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat lembar jawaban esai siswa", err.Error())
		return
	}
	models.RespondSuccess(w, "Lembar jawaban esai siswa berhasil dimuat", res)
}

func (h *ExamCenterHandler) SaveStudentEssayGrade(w http.ResponseWriter, r *http.Request) {
	attemptID := chi.URLParam(r, "attemptId")
	authUser := middleware.GetAuthUser(r)
	if authUser != nil && !isSuperOrAcademicAdmin(authUser.Roles) {
		tpID, err := h.service.GetTeacherProfileIDByUserID(r.Context(), authUser.UserID.String())
		if err != nil {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: profil guru tidak ditemukan", err.Error())
			return
		}
		isOwner, err := h.service.IsTeacherAttemptScheduleOwner(r.Context(), attemptID, tpID, authUser.UserID.String())
		if err != nil || !isOwner {
			models.RespondError(w, http.StatusForbidden, "Akses ditolak: Anda hanya dapat merekap dan mengoreksi nilai untuk mata pelajaran/bank soal milik Anda sendiri", nil)
			return
		}
	}

	graderName := "Admin Ujian"
	if authUser != nil && authUser.Email != "" {
		graderName = authUser.Email
	}

	var req models.SaveStudentEssayGradeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	res, err := h.service.SaveStudentEssayGrade(r.Context(), attemptID, req, graderName)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal menyimpan nilai koreksi esai", err.Error())
		return
	}
	models.RespondSuccess(w, "Nilai koreksi esai berhasil disimpan", res)
}

// ============================================================================
// 11. MONITORING UJIAN ADMIN (COMMAND CENTER)
// ============================================================================

func (h *ExamCenterHandler) GetScheduleMonitoring(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleId")
	roomID := r.URL.Query().Get("room_id")
	sessionID := r.URL.Query().Get("session_id")
	status := r.URL.Query().Get("status")
	search := r.URL.Query().Get("search")

	res, err := h.service.GetScheduleMonitoring(r.Context(), scheduleID, roomID, sessionID, status, search)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat data monitoring ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Data monitoring ujian berhasil dimuat", res)
}

func (h *ExamCenterHandler) ReleaseAllScheduleTokens(w http.ResponseWriter, r *http.Request) {
	scheduleID := chi.URLParam(r, "scheduleId")
	rooms, err := h.service.ReleaseAllScheduleTokens(r.Context(), scheduleID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal merilis semua token ruangan", err.Error())
		return
	}
	models.RespondSuccess(w, "Semua token ruangan berhasil dirilis", rooms)
}

func (h *ExamCenterHandler) GetEventMonitoring(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "eventId")
	roomID := r.URL.Query().Get("room_id")
	sessionID := r.URL.Query().Get("session_id")
	status := r.URL.Query().Get("status")
	search := r.URL.Query().Get("search")

	res, err := h.service.GetEventMonitoring(r.Context(), eventID, roomID, sessionID, status, search)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat data monitoring event ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Data monitoring event ujian berhasil dimuat", res)
}

func (h *ExamCenterHandler) ReleaseAllEventTokens(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "eventId")
	rooms, err := h.service.ReleaseAllEventTokens(r.Context(), eventID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal merilis semua token kegiatan ujian", err.Error())
		return
	}
	models.RespondSuccess(w, "Semua token ruangan kegiatan ujian berhasil dirilis", rooms)
}

// ============================================================================
// 12. LEMBAR PENGERJAAN UJIAN SISWA (STUDENT CBT EXAM WORKSPACE)
// ============================================================================

func (h *ExamCenterHandler) GetStudentExamSheet(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	var studentID string
	profID, err := h.service.GetStudentProfileIDByUserID(r.Context(), authUser.UserID.String())
	if err == nil {
		studentID = profID
	} else {
		isSuperAdmin := false
		for _, role := range authUser.Roles {
			if role == "super_admin" {
				isSuperAdmin = true
				break
			}
		}
		if !isSuperAdmin {
			models.RespondError(w, http.StatusForbidden, "Profil siswa tidak ditemukan", err.Error())
			return
		}
	}

	attemptID := chi.URLParam(r, "attemptId")
	resp, err := h.service.GetStudentExamSheet(r.Context(), attemptID, studentID)
	if err != nil {
		models.RespondError(w, http.StatusForbidden, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Lembar ujian siswa berhasil dimuat", resp)
}

func (h *ExamCenterHandler) SyncStudentAnswersBatch(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	var studentID string
	profID, err := h.service.GetStudentProfileIDByUserID(r.Context(), authUser.UserID.String())
	if err == nil {
		studentID = profID
	} else {
		isSuperAdmin := false
		for _, role := range authUser.Roles {
			if role == "super_admin" {
				isSuperAdmin = true
				break
			}
		}
		if !isSuperAdmin {
			models.RespondError(w, http.StatusForbidden, "Profil siswa tidak ditemukan", err.Error())
			return
		}
	}

	attemptID := chi.URLParam(r, "attemptId")
	var req models.SyncStudentAnswersRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format JSON tidak valid", err.Error())
		return
	}

	resp, err := h.service.SyncStudentAnswersBatch(r.Context(), attemptID, studentID, req)
	if err != nil {
		var conflict *models.SyncConflict
		if errors.As(err, &conflict) {
			models.RespondJSON(w, http.StatusConflict, models.APIResponse{
				Success: false,
				Message: conflict.Error(),
				Data: map[string]interface{}{
					"sync_version":      conflict.CurrentVersion,
					"saved_answers":     conflict.SavedAnswers,
					"remaining_seconds": conflict.RemainingSeconds,
				},
			})
			return
		}
		models.RespondError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Jawaban berhasil disinkronisasikan", resp)
}

func (h *ExamCenterHandler) FinishStudentExam(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	var studentID string
	profID, err := h.service.GetStudentProfileIDByUserID(r.Context(), authUser.UserID.String())
	if err == nil {
		studentID = profID
	} else {
		isSuperAdmin := false
		for _, role := range authUser.Roles {
			if role == "super_admin" {
				isSuperAdmin = true
				break
			}
		}
		if !isSuperAdmin {
			models.RespondError(w, http.StatusForbidden, "Profil siswa tidak ditemukan", err.Error())
			return
		}
	}

	attemptID := chi.URLParam(r, "attemptId")
	var req models.FinishStudentExamRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	resp, err := h.service.FinishStudentExam(r.Context(), attemptID, studentID, req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Ujian berhasil diselesaikan dan dikirimkan", resp)
}

func (h *ExamCenterHandler) ReportStudentViolationLock(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	var studentID string
	profID, err := h.service.GetStudentProfileIDByUserID(r.Context(), authUser.UserID.String())
	if err == nil {
		studentID = profID
	} else {
		isSuperAdmin := false
		for _, role := range authUser.Roles {
			if role == "super_admin" {
				isSuperAdmin = true
				break
			}
		}
		if !isSuperAdmin {
			models.RespondError(w, http.StatusForbidden, "Profil siswa tidak ditemukan", err.Error())
			return
		}
	}

	attemptID := chi.URLParam(r, "attemptId")
	var req models.StudentViolationLockRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	resp, err := h.service.ReportStudentViolationLock(r.Context(), attemptID, studentID, req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Sesi ujian berhasil dikunci karena pelanggaran integritas", resp)
}
