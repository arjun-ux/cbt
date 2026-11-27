package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"lms-backend/internal/middleware"
	"lms-backend/internal/models"
	"lms-backend/internal/service"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 {
		limit = 10
	}

	query := models.UserListQuery{
		Page:             page,
		Limit:            limit,
		Search:           r.URL.Query().Get("search"),
		Role:             r.URL.Query().Get("role"),
		Status:           r.URL.Query().Get("status"),
		EnrollmentStatus: r.URL.Query().Get("enrollment_status"),
	}

	result, err := h.userService.ListUsers(r.Context(), query)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat daftar pengguna", err.Error())
		return
	}

	models.RespondSuccess(w, "Daftar pengguna berhasil dimuat", result)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "ID pengguna tidak valid", nil)
		return
	}

	user, err := h.userService.GetUserByID(r.Context(), id)
	if err != nil {
		models.RespondError(w, http.StatusNotFound, err.Error(), nil)
		return
	}

	models.RespondSuccess(w, "Data pengguna berhasil dimuat", user)
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format permintaan tidak valid", err.Error())
		return
	}

	newUser, err := h.userService.CreateUser(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	models.RespondCreated(w, "Pengguna baru berhasil didaftarkan", newUser)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "ID pengguna tidak valid", nil)
		return
	}

	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format permintaan tidak valid", err.Error())
		return
	}

	updatedUser, err := h.userService.UpdateUser(r.Context(), id, &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	models.RespondSuccess(w, "Data pengguna berhasil diperbarui", updatedUser)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	targetID, err := uuid.Parse(idStr)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "ID pengguna tidak valid", nil)
		return
	}

	authUser := middleware.GetAuthUser(r)
	if authUser != nil && authUser.UserID == targetID {
		models.RespondError(w, http.StatusBadRequest, "Anda tidak dapat menghapus atau menonaktifkan akun Anda sendiri yang sedang aktif", nil)
		return
	}

	if err := h.userService.DeleteUser(r.Context(), targetID); err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	models.RespondSuccess(w, "Pengguna berhasil dinonaktifkan", nil)
}

func (h *UserHandler) BatchDeleteUsers(w http.ResponseWriter, r *http.Request) {
	var req models.BatchDeleteUsersRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format permintaan tidak valid", err.Error())
		return
	}

	if len(req.UserIDs) == 0 {
		models.RespondError(w, http.StatusBadRequest, "Tidak ada pengguna yang dipilih", nil)
		return
	}

	var authUserID uuid.UUID
	if authUser := middleware.GetAuthUser(r); authUser != nil {
		authUserID = authUser.UserID
	}

	affected, err := h.userService.BatchDeleteUsers(r.Context(), req.UserIDs, authUserID)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	models.RespondSuccess(w, "Pengguna terpilih berhasil dinonaktifkan", map[string]interface{}{
		"affected": affected,
	})
}

func (h *UserHandler) BatchUpdateUserStatus(w http.ResponseWriter, r *http.Request) {
	var req models.BatchUpdateUserStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format permintaan tidak valid", err.Error())
		return
	}

	if len(req.UserIDs) == 0 {
		models.RespondError(w, http.StatusBadRequest, "Tidak ada pengguna yang dipilih", nil)
		return
	}

	var authUserID uuid.UUID
	if authUser := middleware.GetAuthUser(r); authUser != nil {
		authUserID = authUser.UserID
	}

	affected, err := h.userService.BatchUpdateUserStatus(r.Context(), req.UserIDs, req.Status, authUserID)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	models.RespondSuccess(w, "Status pengguna terpilih berhasil diperbarui", map[string]interface{}{
		"affected": affected,
		"status":   req.Status,
	})
}

func (h *UserHandler) ValidateImport(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB max
		models.RespondError(w, http.StatusBadRequest, "Ukuran berkas melebihi batas maksimum 10MB", err.Error())
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, "Berkas CSV tidak ditemukan dalam permintaan", err.Error())
		return
	}
	defer file.Close()

	role := r.FormValue("role")
	if role == "" {
		role = "student"
	}

	res, err := h.userService.ParseAndValidateImportCSV(r.Context(), file, role)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	models.RespondSuccess(w, "Validasi berkas CSV berhasil diproses", res)
}

func (h *UserHandler) ExecuteImport(w http.ResponseWriter, r *http.Request) {
	var req models.ExecuteImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format permintaan tidak valid", err.Error())
		return
	}

	if len(req.Rows) == 0 {
		models.RespondError(w, http.StatusBadRequest, "Tidak ada data baris yang dikirim untuk diimpor", nil)
		return
	}

	res, err := h.userService.ExecuteImport(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	models.RespondSuccess(w, "Proses impor pengguna selesai", res)
}

func (h *UserHandler) DownloadTemplate(w http.ResponseWriter, r *http.Request) {
	role := r.URL.Query().Get("role")
	if role == "" {
		role = "student"
	}

	data, filename := h.userService.GenerateCSVTemplate(role)

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
