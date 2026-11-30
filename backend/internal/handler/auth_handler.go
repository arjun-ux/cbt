package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"cbt-backend/internal/middleware"
	"cbt-backend/internal/models"
	"cbt-backend/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
	limiter     *middleware.LoginLimiter
}

func NewAuthHandler(authService *service.AuthService, limiter *middleware.LoginLimiter) *AuthHandler {
	return &AuthHandler{authService: authService, limiter: limiter}
}

// Login godoc
// POST /api/v1/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format payload request JSON tidak valid", err.Error())
		return
	}

	clientIP := middleware.ClientIP(r)
	if h.limiter != nil {
		if retryAfter, allowed := h.limiter.Allow(clientIP, req.Identifier); !allowed {
			seconds := int(math.Ceil(retryAfter.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			models.RespondError(w, http.StatusTooManyRequests,
				fmt.Sprintf("Terlalu banyak percobaan masuk yang gagal. Silakan coba lagi dalam %d detik.", seconds), nil)
			return
		}
	}

	res, err := h.authService.Login(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			if h.limiter != nil {
				h.limiter.RecordFailure(clientIP, req.Identifier)
			}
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
