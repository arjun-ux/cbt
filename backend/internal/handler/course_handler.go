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

type CourseHandler struct {
	courseService *service.CourseService
}

func NewCourseHandler(courseService *service.CourseService) *CourseHandler {
	return &CourseHandler{courseService: courseService}
}

// ListCourses mengambil daftar kursus dengan filter, pencarian, dan pagination
func (h *CourseHandler) ListCourses(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))

	teacherID := q.Get("teacher_id")
	authUser := middleware.GetAuthUser(r)
	if authUser != nil && !isSuperOrAcademicAdmin(authUser.Roles) {
		teacherID = authUser.UserID.String()
	}

	filter := models.CourseFilterQuery{
		DepartmentID:   q.Get("department_id"),
		DepartmentCode: q.Get("department_code"),
		ClassID:        q.Get("class_id"),
		TeacherID:      teacherID,
		Status:         q.Get("status"),
		Search:         q.Get("search"),
		Page:           page,
		Limit:          limit,
	}

	result, err := h.courseService.ListCourses(r.Context(), filter)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal mengambil daftar kursus", err.Error())
		return
	}

	models.RespondSuccess(w, "Daftar kursus berhasil dimuat", result)
}

// GetCourse mengambil detail lengkap suatu kursus beserta silabusnya
func (h *CourseHandler) GetCourse(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	detail, err := h.courseService.GetCourseByID(r.Context(), id)
	if err != nil {
		models.RespondError(w, http.StatusNotFound, "Kursus tidak ditemukan", err.Error())
		return
	}
	models.RespondSuccess(w, "Detail kursus berhasil dimuat", detail)
}

// CreateCourse membuat kursus baru dan auto-enroll siswa kelas
func (h *CourseHandler) CreateCourse(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCourseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data kursus tidak valid", err.Error())
		return
	}

	course, err := h.courseService.CreateCourse(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	models.RespondCreated(w, "Kursus baru berhasil dibuat dan peserta otomatis didaftarkan", course)
}

// UpdateCourse memperbarui informasi kursus
func (h *CourseHandler) UpdateCourse(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req models.UpdateCourseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data pembaruan tidak valid", err.Error())
		return
	}

	course, err := h.courseService.UpdateCourse(r.Context(), id, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	models.RespondSuccess(w, "Data kursus berhasil diperbarui", course)
}

// DeleteCourse menghapus kursus
func (h *CourseHandler) DeleteCourse(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.courseService.DeleteCourse(r.Context(), id); err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Kursus berhasil dihapus", nil)
}

// SyncEnrollments menyinkronkan peserta kursus dengan rombel kelas
func (h *CourseHandler) SyncEnrollments(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	enrolledCount, err := h.courseService.SyncEnrollments(r.Context(), id)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Peserta rombel berhasil disinkronkan ke kursus", map[string]interface{}{
		"new_enrolled": enrolledCount,
	})
}

// ============================================================================
// SILABUS: SECTIONS & LESSONS HANDLERS
// ============================================================================

// CreateSection menambahkan bab / modul baru
func (h *CourseHandler) CreateSection(w http.ResponseWriter, r *http.Request) {
	courseID := chi.URLParam(r, "id")
	var req models.CreateSectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data bab tidak valid", err.Error())
		return
	}

	sec, err := h.courseService.CreateSection(r.Context(), courseID, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondCreated(w, "Bab silabus berhasil ditambahkan", sec)
}

// UpdateSection memperbarui judul bab silabus
func (h *CourseHandler) UpdateSection(w http.ResponseWriter, r *http.Request) {
	sectionID := chi.URLParam(r, "sectionId")
	var req models.UpdateSectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format pembaruan bab tidak valid", err.Error())
		return
	}

	sec, err := h.courseService.UpdateSection(r.Context(), sectionID, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Bab silabus berhasil diperbarui", sec)
}

// DeleteSection menghapus bab silabus
func (h *CourseHandler) DeleteSection(w http.ResponseWriter, r *http.Request) {
	sectionID := chi.URLParam(r, "sectionId")
	if err := h.courseService.DeleteSection(r.Context(), sectionID); err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Bab silabus berhasil dihapus", nil)
}

// CreateLesson menambahkan materi baru ke dalam bab
func (h *CourseHandler) CreateLesson(w http.ResponseWriter, r *http.Request) {
	sectionID := chi.URLParam(r, "sectionId")
	var req models.CreateLessonRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format materi tidak valid", err.Error())
		return
	}

	les, err := h.courseService.CreateLesson(r.Context(), sectionID, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondCreated(w, "Materi pembelajaran berhasil ditambahkan", les)
}

// UpdateLesson memperbarui materi pembelajaran
func (h *CourseHandler) UpdateLesson(w http.ResponseWriter, r *http.Request) {
	lessonID := chi.URLParam(r, "lessonId")
	var req models.UpdateLessonRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format pembaruan materi tidak valid", err.Error())
		return
	}

	les, err := h.courseService.UpdateLesson(r.Context(), lessonID, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Materi pembelajaran berhasil diperbarui", les)
}

// DeleteLesson menghapus materi pembelajaran
func (h *CourseHandler) DeleteLesson(w http.ResponseWriter, r *http.Request) {
	lessonID := chi.URLParam(r, "lessonId")
	if err := h.courseService.DeleteLesson(r.Context(), lessonID); err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Materi pembelajaran berhasil dihapus", nil)
}

// GetLesson mengambil detail materi pembelajaran untuk editor
func (h *CourseHandler) GetLesson(w http.ResponseWriter, r *http.Request) {
	lessonID := chi.URLParam(r, "lessonId")
	les, err := h.courseService.GetLessonByID(r.Context(), lessonID)
	if err != nil {
		models.RespondError(w, http.StatusNotFound, "Materi pembelajaran tidak ditemukan", err.Error())
		return
	}
	models.RespondSuccess(w, "Detail materi pembelajaran berhasil dimuat", les)
}
