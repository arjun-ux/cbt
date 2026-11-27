package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"lms-backend/internal/middleware"
	"lms-backend/internal/models"
	"lms-backend/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login godoc
// POST /api/v1/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format payload request JSON tidak valid", err.Error())
		return
	}

	res, err := h.authService.Login(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			models.RespondError(w, http.StatusUnauthorized, "Email/Username atau kata sandi Anda salah", nil)
			return
		}
		if errors.Is(err, service.ErrUserSuspended) {
			models.RespondError(w, http.StatusForbidden, "Akun Anda saat ini sedang dinonaktifkan oleh administrator", nil)
			return
		}
		models.RespondError(w, http.StatusInternalServerError, "Terjadi kesalahan internal saat proses masuk", err.Error())
		return
	}

	models.RespondSuccess(w, "Proses masuk berhasil", res)
}

// GetMe godoc
// GET /api/v1/auth/me
func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna belum diautentikasi", nil)
		return
	}

	profile, err := h.authService.GetProfile(r.Context(), authUser.UserID)
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal mengambil data profil pengguna", err.Error())
		return
	}

	models.RespondSuccess(w, "Data profil pengguna berhasil dimuat", profile)
}

// Logout godoc
// POST /api/v1/auth/logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Pada skema stateless JWT, client cukup menghapus token dari local storage / cookie.
	// Endpoint ini mengonfirmasi keberhasilan penutupan sesi di sisi klien.
	models.RespondSuccess(w, "Sesi Anda telah berhasil diakhiri", nil)
}

// ChangePassword godoc
// PUT /api/v1/auth/password
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna belum diautentikasi", nil)
		return
	}

	var req models.UpdatePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format payload tidak valid", err.Error())
		return
	}

	if len(req.NewPassword) < 6 {
		models.RespondError(w, http.StatusBadRequest, "Kata sandi baru minimal harus 6 karakter", nil)
		return
	}

	if err := h.authService.ChangePassword(r.Context(), authUser.UserID, req); err != nil {
		if errors.Is(err, service.ErrIncorrectPassword) {
			models.RespondError(w, http.StatusBadRequest, "Kata sandi lama yang Anda masukkan tidak sesuai", nil)
			return
		}
		models.RespondError(w, http.StatusInternalServerError, "Gagal memperbarui kata sandi", err.Error())
		return
	}

	models.RespondSuccess(w, "Kata sandi berhasil diperbarui", nil)
}
