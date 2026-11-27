package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"lms-backend/internal/middleware"
	"lms-backend/internal/models"
	"lms-backend/internal/service"
)

type AcademicHandler struct {
	academicService *service.AcademicService
}

func NewAcademicHandler(academicService *service.AcademicService) *AcademicHandler {
	return &AcademicHandler{academicService: academicService}
}

// ============================================================================
// 1. TAHUN AJARAN & SEMESTER
// ============================================================================

func (h *AcademicHandler) GetAcademicYears(w http.ResponseWriter, r *http.Request) {
	years, err := h.academicService.GetAcademicYears(r.Context())
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat tahun ajaran", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar tahun ajaran berhasil dimuat", years)
}

func (h *AcademicHandler) CreateAcademicYear(w http.ResponseWriter, r *http.Request) {
	var req models.CreateAcademicYearRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data tidak valid", err.Error())
		return
	}

	year, err := h.academicService.CreateAcademicYear(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondCreated(w, "Tahun ajaran berhasil dibuat", year)
}

func (h *AcademicHandler) SetActiveAcademicYear(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.academicService.SetActiveAcademicYear(r.Context(), id); err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Tahun ajaran aktif berhasil diperbarui", nil)
}

func (h *AcademicHandler) SetActiveSemester(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.academicService.SetActiveSemester(r.Context(), id); err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Semester aktif berhasil diperbarui", nil)
}

// ============================================================================
// 2. PROGRAM SEKOLAH / DEPARTEMEN
// ============================================================================

func (h *AcademicHandler) GetDepartments(w http.ResponseWriter, r *http.Request) {
	deps, err := h.academicService.GetDepartments(r.Context())
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat program sekolah", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar program sekolah berhasil dimuat", deps)
}

func (h *AcademicHandler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	var req models.CreateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data tidak valid", err.Error())
		return
	}

	dep, err := h.academicService.CreateDepartment(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondCreated(w, "Program sekolah berhasil dibuat", dep)
}

func (h *AcademicHandler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req models.UpdateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data tidak valid", err.Error())
		return
	}

	dep, err := h.academicService.UpdateDepartment(r.Context(), id, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Program sekolah berhasil diperbarui", dep)
}

// ============================================================================
// 3. ROMBONGAN BELAJAR (CLASSES)
// ============================================================================

func (h *AcademicHandler) GetClasses(w http.ResponseWriter, r *http.Request) {
	semesterID := r.URL.Query().Get("semester_id")
	departmentID := r.URL.Query().Get("department_id")
	gradeLevel, _ := strconv.Atoi(r.URL.Query().Get("grade_level"))

	classes, err := h.academicService.GetClasses(r.Context(), semesterID, departmentID, gradeLevel)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat rombel kelas", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar rombel kelas berhasil dimuat", classes)
}

func (h *AcademicHandler) GetClass(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	class, err := h.academicService.GetClassByID(r.Context(), id)
	if err != nil {
		models.RespondError(w, http.StatusNotFound, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Data rombel kelas berhasil dimuat", class)
}

func (h *AcademicHandler) CreateClass(w http.ResponseWriter, r *http.Request) {
	var req models.CreateClassRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data tidak valid", err.Error())
		return
	}

	class, err := h.academicService.CreateClass(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondCreated(w, "Rombel kelas berhasil dibuat", class)
}

func (h *AcademicHandler) UpdateClass(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req models.UpdateClassRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data tidak valid", err.Error())
		return
	}

	class, err := h.academicService.UpdateClass(r.Context(), id, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Rombel kelas berhasil diperbarui", class)
}

func (h *AcademicHandler) DeleteClass(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.academicService.DeleteClass(r.Context(), id); err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Rombel kelas berhasil dihapus", nil)
}

func (h *AcademicHandler) GetTeachers(w http.ResponseWriter, r *http.Request) {
	teachers, err := h.academicService.GetTeachers(r.Context())
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat daftar guru", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar guru berhasil dimuat", teachers)
}

func (h *AcademicHandler) GetClassStudents(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	students, err := h.academicService.GetClassStudents(r.Context(), id)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat siswa rombel", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar siswa rombel berhasil dimuat", students)
}

func (h *AcademicHandler) GetAvailableStudents(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	students, err := h.academicService.GetAvailableStudentsForClass(r.Context(), id)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat siswa yang tersedia", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar siswa yang tersedia berhasil dimuat", students)
}

func (h *AcademicHandler) EnrollStudents(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req models.EnrollStudentsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data tidak valid", err.Error())
		return
	}

	count, err := h.academicService.EnrollStudents(r.Context(), id, req.StudentIDs)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Siswa berhasil didaftarkan ke dalam rombel", map[string]interface{}{
		"enrolled_count": count,
	})
}

func (h *AcademicHandler) RemoveStudentFromClass(w http.ResponseWriter, r *http.Request) {
	classID := chi.URLParam(r, "id")
	studentID := chi.URLParam(r, "student_id")

	if err := h.academicService.RemoveStudentFromClass(r.Context(), classID, studentID); err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Siswa berhasil dikeluarkan dari rombel", nil)
}

// ============================================================================
// 4. MATA PELAJARAN (SUBJECTS)
// ============================================================================

func (h *AcademicHandler) GetSubjects(w http.ResponseWriter, r *http.Request) {
	subjects, err := h.academicService.GetSubjects(r.Context())
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat mata pelajaran", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar mata pelajaran berhasil dimuat", subjects)
}

func (h *AcademicHandler) CreateSubject(w http.ResponseWriter, r *http.Request) {
	var req models.CreateSubjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data tidak valid", err.Error())
		return
	}

	subject, err := h.academicService.CreateSubject(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondCreated(w, "Mata pelajaran berhasil ditambahkan", subject)
}

func (h *AcademicHandler) UpdateSubject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req models.UpdateSubjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data tidak valid", err.Error())
		return
	}

	subject, err := h.academicService.UpdateSubject(r.Context(), id, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Mata pelajaran berhasil diperbarui", subject)
}

func (h *AcademicHandler) DeleteSubject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.academicService.DeleteSubject(r.Context(), id); err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Mata pelajaran berhasil dihapus", nil)
}

// ============================================================================
// 5. MESIN KENAIKAN KELAS & KELULUSAN SMP (PROMOTION ENGINE)
// ============================================================================

func (h *AcademicHandler) GetPromotionCandidates(w http.ResponseWriter, r *http.Request) {
	classID := r.URL.Query().Get("class_id")
	candidates, err := h.academicService.GetPromotionCandidates(r.Context(), classID)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Daftar kandidat promosi berhasil dimuat", candidates)
}

func (h *AcademicHandler) ExecutePromotion(w http.ResponseWriter, r *http.Request) {
	var req models.ExecutePromotionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data tidak valid", err.Error())
		return
	}

	var authUserID string
	if authUser := middleware.GetAuthUser(r); authUser != nil {
		authUserID = authUser.UserID.String()
	}

	result, err := h.academicService.ExecutePromotion(r.Context(), &req, authUserID)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Eksekusi kenaikan kelas / kelulusan berhasil diproses", result)
}

func (h *AcademicHandler) GetPromotionHistory(w http.ResponseWriter, r *http.Request) {
	academicYearID := r.URL.Query().Get("academic_year_id")
	fromClassID := r.URL.Query().Get("from_class_id")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	history, err := h.academicService.GetPromotionHistory(r.Context(), academicYearID, fromClassID, limit)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat riwayat kenaikan kelas", err.Error())
		return
	}
	models.RespondSuccess(w, "Riwayat kenaikan kelas berhasil dimuat", history)
}
