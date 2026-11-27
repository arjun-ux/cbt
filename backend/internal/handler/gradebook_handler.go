package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"lms-backend/internal/middleware"
	"lms-backend/internal/models"
	"lms-backend/internal/service"
)

// GradebookHandler handles HTTP requests for Gradebook Engine
type GradebookHandler struct {
	service *service.GradebookService
}

// NewGradebookHandler creates a new instance of GradebookHandler
func NewGradebookHandler(service *service.GradebookService) *GradebookHandler {
	return &GradebookHandler{service: service}
}

func isSuperOrAcademicAdmin(roles []string) bool {
	for _, r := range roles {
		if r == "super_admin" || r == "academic_admin" {
			return true
		}
	}
	return false
}

// GetSelectorCourses returns courses accessible to the user for the filter bar
func (h *GradebookHandler) GetSelectorCourses(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Sesi autentikasi tidak valid", nil)
		return
	}

	role := "teacher"
	if isSuperOrAcademicAdmin(authUser.Roles) {
		role = "admin"
	}

	academicYearID := r.URL.Query().Get("academic_year_id")
	courses, err := h.service.GetGradebookSelectorCourses(r.Context(), authUser.UserID.String(), role, academicYearID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat daftar kursus buku nilai", err.Error())
		return
	}

	models.RespondSuccess(w, "Daftar kursus buku nilai berhasil dimuat", courses)
}

// GetOverview returns the full ledger for a course
func (h *GradebookHandler) GetOverview(w http.ResponseWriter, r *http.Request) {
	courseID := chi.URLParam(r, "courseId")
	overview, err := h.service.GetGradebookOverview(r.Context(), courseID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat rekap buku nilai", err.Error())
		return
	}

	models.RespondSuccess(w, "Rekap buku nilai berhasil dimuat", overview)
}

// UpdateSettings updates KKM, weight formula, and lock status
func (h *GradebookHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Sesi autentikasi tidak valid", nil)
		return
	}

	courseID := chi.URLParam(r, "courseId")
	var req models.UpdateGradeSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format payload tidak valid", err.Error())
		return
	}

	if err := h.service.UpdateGradeSettings(r.Context(), courseID, &req, authUser.UserID.String()); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal memperbarui pengaturan buku nilai", err.Error())
		return
	}

	models.RespondSuccess(w, "Pengaturan buku nilai berhasil disimpan", nil)
}

// CreateItem adds a new grading column
func (h *GradebookHandler) CreateItem(w http.ResponseWriter, r *http.Request) {
	var req models.CreateGradeItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format payload tidak valid", err.Error())
		return
	}

	item, err := h.service.CreateGradeItem(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menambahkan komponen nilai", err.Error())
		return
	}

	models.RespondSuccess(w, "Komponen nilai berhasil ditambahkan", item)
}

// UpdateItem modifies an existing grading item
func (h *GradebookHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	itemID := chi.URLParam(r, "itemId")
	var req models.UpdateGradeItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format payload tidak valid", err.Error())
		return
	}

	if err := h.service.UpdateGradeItem(r.Context(), itemID, &req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal memperbarui komponen nilai", err.Error())
		return
	}

	models.RespondSuccess(w, "Komponen nilai berhasil diperbarui", nil)
}

// DeleteItem removes a grading item
func (h *GradebookHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	itemID := chi.URLParam(r, "itemId")
	if err := h.service.DeleteGradeItem(r.Context(), itemID); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menghapus komponen nilai", err.Error())
		return
	}

	models.RespondSuccess(w, "Komponen nilai berhasil dihapus", nil)
}

// BatchSaveGrades saves inline cell edits for multiple students
func (h *GradebookHandler) BatchSaveGrades(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Sesi autentikasi tidak valid", nil)
		return
	}

	var req models.BatchSaveGradesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format payload tidak valid", err.Error())
		return
	}

	if err := h.service.BatchSaveGrades(r.Context(), &req, authUser.UserID.String()); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menyimpan nilai", err.Error())
		return
	}

	models.RespondSuccess(w, "Perubahan nilai berhasil disimpan", nil)
}

// GetAvailableCBTExams lists CBT exams eligible for syncing
func (h *GradebookHandler) GetAvailableCBTExams(w http.ResponseWriter, r *http.Request) {
	courseID := chi.URLParam(r, "courseId")
	items, err := h.service.GetAvailableCBTExams(r.Context(), courseID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat daftar ujian CBT", err.Error())
		return
	}

	models.RespondSuccess(w, "Daftar ujian CBT berhasil dimuat", items)
}

// SyncCBT pulls CBT exam scores into gradebook
func (h *GradebookHandler) SyncCBT(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Sesi autentikasi tidak valid", nil)
		return
	}

	courseID := chi.URLParam(r, "courseId")
	var req models.SyncCBTExamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format payload tidak valid", err.Error())
		return
	}

	item, err := h.service.SyncCBTExamToGradebook(r.Context(), courseID, &req, authUser.UserID.String())
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menarik nilai ujian CBT", err.Error())
		return
	}

	models.RespondSuccess(w, "Nilai ujian CBT berhasil ditarik ke buku nilai", item)
}

// GetAvailableAssignments lists assignments eligible for syncing
func (h *GradebookHandler) GetAvailableAssignments(w http.ResponseWriter, r *http.Request) {
	courseID := chi.URLParam(r, "courseId")
	items, err := h.service.GetAvailableAssignments(r.Context(), courseID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat daftar tugas kelas", err.Error())
		return
	}

	models.RespondSuccess(w, "Daftar tugas kelas berhasil dimuat", items)
}

// SyncAssignment pulls assignment scores into gradebook
func (h *GradebookHandler) SyncAssignment(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Sesi autentikasi tidak valid", nil)
		return
	}

	courseID := chi.URLParam(r, "courseId")
	var req models.SyncAssignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format payload tidak valid", err.Error())
		return
	}

	item, err := h.service.SyncAssignmentToGradebook(r.Context(), courseID, &req, authUser.UserID.String())
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menarik nilai tugas kelas", err.Error())
		return
	}

	models.RespondSuccess(w, "Nilai tugas berhasil ditarik ke buku nilai", item)
}

// CurveGrades performs Score Curve Normalization
func (h *GradebookHandler) CurveGrades(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Sesi autentikasi tidak valid", nil)
		return
	}

	var req models.CurveGradesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format payload tidak valid", err.Error())
		return
	}

	if err := h.service.CurveGrades(r.Context(), &req, authUser.UserID.String()); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal menormalisasi nilai", err.Error())
		return
	}

	models.RespondSuccess(w, "Normalisasi katrol nilai berhasil diterapkan", nil)
}
