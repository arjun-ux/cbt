package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"lms-backend/internal/middleware"
	"lms-backend/internal/models"
	"lms-backend/internal/service"
)

type AssessmentHandler struct {
	service *service.AssessmentService
}

func NewAssessmentHandler(service *service.AssessmentService) *AssessmentHandler {
	return &AssessmentHandler{
		service: service,
	}
}

// helper untuk mengambil user_id dari JWT claims
func getUserIDFromContext(r *http.Request) string {
	if val := r.Context().Value(middleware.UserContextKey); val != nil {
		if claims, ok := val.(*models.JWTClaims); ok {
			return claims.UserID.String()
		}
	}
	return ""
}

func isSuperOrAcademicAdmin(roles []string) bool {
	for _, r := range roles {
		if r == "super_admin" || r == "academic_admin" {
			return true
		}
	}
	return false
}

// checkBankAccess memverifikasi apakah pengguna (terutama guru) berwenang mengakses bank soal tertentu
func (h *AssessmentHandler) checkBankAccess(r *http.Request, bankID string) error {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		return errors.New("pengguna belum diautentikasi")
	}
	if isSuperOrAcademicAdmin(authUser.Roles) {
		return nil
	}
	allowed, err := h.service.CanTeacherAccessBank(r.Context(), bankID, authUser.UserID.String())
	if err != nil {
		return err
	}
	if !allowed {
		return errors.New("Akses ditolak: Bank soal ini tidak ditugaskan kepada Anda")
	}
	return nil
}

// checkQuestionAccess memverifikasi apakah butir soal berada pada bank soal yang ditugaskan kepada guru
func (h *AssessmentHandler) checkQuestionAccess(r *http.Request, questionID string) error {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		return errors.New("pengguna belum diautentikasi")
	}
	if isSuperOrAcademicAdmin(authUser.Roles) {
		return nil
	}
	allowed, err := h.service.CanTeacherAccessQuestion(r.Context(), questionID, authUser.UserID.String())
	if err != nil {
		return err
	}
	if !allowed {
		return errors.New("Akses ditolak: Butir soal ini tidak termasuk dalam bank soal yang ditugaskan kepada Anda")
	}
	return nil
}

// ============================================================================
// 1. BANK SOAL (QUESTION BANKS)
// ============================================================================

func (h *AssessmentHandler) ListQuestionBanks(w http.ResponseWriter, r *http.Request) {
	subjectID := r.URL.Query().Get("subject_id")
	search := r.URL.Query().Get("search")
	status := r.URL.Query().Get("status")

	teacherID := r.URL.Query().Get("teacher_id")
	authUser := middleware.GetAuthUser(r)
	if authUser != nil && !isSuperOrAcademicAdmin(authUser.Roles) {
		teacherID = authUser.UserID.String()
	}

	list, err := h.service.GetQuestionBanks(r.Context(), subjectID, search, status, teacherID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat daftar bank soal", err.Error())
		return
	}
	models.RespondSuccess(w, "Daftar bank soal berhasil dimuat", list)
}

func (h *AssessmentHandler) UpdateQuestionBankStatus(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil || !isSuperOrAcademicAdmin(authUser.Roles) {
		models.RespondError(w, http.StatusForbidden, "Akses ditolak: Guru tidak diizinkan mengubah status bank soal. Status bank soal dikelola oleh Admin.", nil)
		return
	}

	id := chi.URLParam(r, "id")
	var req models.UpdateQuestionBankStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Payload request tidak valid", err.Error())
		return
	}

	detail, err := h.service.UpdateQuestionBankStatus(r.Context(), id, req.Status)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal memperbarui status bank soal", err.Error())
		return
	}
	models.RespondSuccess(w, "Status bank soal berhasil diperbarui", detail)
}

func (h *AssessmentHandler) GetQuestionBank(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.checkBankAccess(r, id); err != nil {
		models.RespondError(w, http.StatusForbidden, err.Error(), nil)
		return
	}

	detail, err := h.service.GetQuestionBankByID(r.Context(), id)
	if err != nil {
		models.RespondError(w, http.StatusNotFound, "Bank soal tidak ditemukan", err.Error())
		return
	}
	models.RespondSuccess(w, "Detail bank soal berhasil dimuat", detail)
}

func (h *AssessmentHandler) CreateQuestionBank(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil || !isSuperOrAcademicAdmin(authUser.Roles) {
		models.RespondError(w, http.StatusForbidden, "Akses ditolak: Guru tidak diizinkan membuat bank soal baru. Bank soal disiapkan dan ditugaskan oleh Admin.", nil)
		return
	}

	var req models.CreateQuestionBankRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Payload request tidak valid", err.Error())
		return
	}

	userID := getUserIDFromContext(r)
	created, err := h.service.CreateQuestionBank(r.Context(), &req, userID)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondCreated(w, "Bank soal berhasil dibuat", created)
}

func (h *AssessmentHandler) UpdateQuestionBank(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil || !isSuperOrAcademicAdmin(authUser.Roles) {
		models.RespondError(w, http.StatusForbidden, "Akses ditolak: Guru tidak diizinkan mengubah pengaturan bank soal. Pengaturan bank soal dikelola oleh Admin.", nil)
		return
	}

	id := chi.URLParam(r, "id")
	var req models.UpdateQuestionBankRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Payload request tidak valid", err.Error())
		return
	}

	updated, err := h.service.UpdateQuestionBank(r.Context(), id, &req, false)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Bank soal berhasil diperbarui", updated)
}

func (h *AssessmentHandler) DeleteQuestionBank(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil || !isSuperOrAcademicAdmin(authUser.Roles) {
		models.RespondError(w, http.StatusForbidden, "Akses ditolak: Hanya Admin yang berwenang menghapus bank soal", nil)
		return
	}

	id := chi.URLParam(r, "id")
	if err := h.service.DeleteQuestionBank(r.Context(), id); err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Bank soal berhasil dihapus permanen", nil)
}

// DownloadQuestionImportTemplate mengunduh berkas template Word .docx resmi untuk persiapan impor butir soal
func (h *AssessmentHandler) DownloadQuestionImportTemplate(w http.ResponseWriter, r *http.Request) {
	docxBytes, filename, err := h.service.GenerateQuestionTemplateDOCX()
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal membuat berkas template impor soal", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(docxBytes)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(docxBytes)
}

// ValidateQuestionImport memvalidasi berkas naskah soal .docx sebelum dieksekusi simpan
func (h *AssessmentHandler) ValidateQuestionImport(w http.ResponseWriter, r *http.Request) {
	bankID := chi.URLParam(r, "id")
	if err := h.checkBankAccess(r, bankID); err != nil {
		models.RespondError(w, http.StatusForbidden, err.Error(), nil)
		return
	}

	if err := r.ParseMultipartForm(50 << 20); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Ukuran form unggahan terlalu besar atau tidak valid", err.Error())
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Berkas unggahan tidak ditemukan pada parameter 'file'", nil)
		return
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Gagal membaca isi berkas unggahan", err.Error())
		return
	}

	resp, err := h.service.ValidateQuestionImport(r.Context(), bankID, fileBytes, header.Filename)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	models.RespondSuccess(w, "Validasi lembar soal berhasil diselesaikan", resp)
}

// ExecuteQuestionImport mengeksekusi komitmen butir soal hasil validasi ke database
func (h *AssessmentHandler) ExecuteQuestionImport(w http.ResponseWriter, r *http.Request) {
	bankID := chi.URLParam(r, "id")
	if err := h.checkBankAccess(r, bankID); err != nil {
		models.RespondError(w, http.StatusForbidden, err.Error(), nil)
		return
	}

	var req models.ExecuteQuestionImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Payload request tidak valid", err.Error())
		return
	}

	resp, err := h.service.ExecuteQuestionImport(r.Context(), bankID, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	models.RespondSuccess(w, "Impor butir soal berhasil dieksekusi", resp)
}

// ExportQuestionBank mengunduh seluruh butir soal dalam format dokumen Word .docx
func (h *AssessmentHandler) ExportQuestionBank(w http.ResponseWriter, r *http.Request) {
	bankID := chi.URLParam(r, "id")
	if err := h.checkBankAccess(r, bankID); err != nil {
		models.RespondError(w, http.StatusForbidden, err.Error(), nil)
		return
	}

	docxBytes, filename, err := h.service.ExportQuestionBankToDOCX(r.Context(), bankID)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(docxBytes)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(docxBytes)
}

// ============================================================================
// 2. BUTIR PERTANYAAN (QUESTIONS)
// ============================================================================

func (h *AssessmentHandler) GetQuestion(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.checkQuestionAccess(r, id); err != nil {
		models.RespondError(w, http.StatusForbidden, err.Error(), nil)
		return
	}

	detail, err := h.service.GetQuestionByID(r.Context(), id)
	if err != nil {
		models.RespondError(w, http.StatusNotFound, "Butir soal tidak ditemukan", err.Error())
		return
	}
	models.RespondSuccess(w, "Detail butir soal berhasil dimuat", detail)
}

func (h *AssessmentHandler) CreateQuestion(w http.ResponseWriter, r *http.Request) {
	bankID := chi.URLParam(r, "bankId")
	if err := h.checkBankAccess(r, bankID); err != nil {
		models.RespondError(w, http.StatusForbidden, err.Error(), nil)
		return
	}

	var req models.CreateQuestionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Payload request tidak valid", err.Error())
		return
	}

	created, err := h.service.CreateQuestion(r.Context(), bankID, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondCreated(w, "Butir soal berhasil ditambahkan", created)
}

func (h *AssessmentHandler) UpdateQuestion(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.checkQuestionAccess(r, id); err != nil {
		models.RespondError(w, http.StatusForbidden, err.Error(), nil)
		return
	}

	var req models.UpdateQuestionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Payload request tidak valid", err.Error())
		return
	}

	updated, err := h.service.UpdateQuestion(r.Context(), id, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Butir soal berhasil diperbarui", updated)
}

func (h *AssessmentHandler) DeleteQuestion(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.checkQuestionAccess(r, id); err != nil {
		models.RespondError(w, http.StatusForbidden, err.Error(), nil)
		return
	}

	if err := h.service.DeleteQuestion(r.Context(), id); err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Butir soal berhasil dihapus permanen", nil)
}
