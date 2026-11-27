package handler

import (
	"net/http"

	"lms-backend/internal/middleware"
	"lms-backend/internal/models"
	"lms-backend/internal/service"
)

type DashboardHandler struct {
	dashboardService *service.DashboardService
}

func NewDashboardHandler(dashboardService *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

func (h *DashboardHandler) GetAdminStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.dashboardService.GetAdminStats(r.Context())
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat data dasbor", err.Error())
		return
	}
	models.RespondSuccess(w, "Statistik dasbor admin berhasil dimuat", stats)
}

func (h *DashboardHandler) GetTeacherStats(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna belum diautentikasi", nil)
		return
	}

	stats, err := h.dashboardService.GetTeacherStats(r.Context(), authUser.UserID.String())
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat data dasbor guru", err.Error())
		return
	}
	models.RespondSuccess(w, "Statistik dasbor guru berhasil dimuat", stats)
}

func (h *DashboardHandler) GetStudentStats(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r)
	if authUser == nil {
		models.RespondError(w, http.StatusUnauthorized, "Pengguna belum diautentikasi", nil)
		return
	}

	stats, err := h.dashboardService.GetStudentStats(r.Context(), authUser.UserID.String())
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat data dasbor siswa", err.Error())
		return
	}
	models.RespondSuccess(w, "Statistik dasbor siswa berhasil dimuat", stats)
}
