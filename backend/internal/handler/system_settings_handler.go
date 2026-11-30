package handler

import (
	"encoding/json"
	"net/http"

	"cbt-backend/internal/models"
	"cbt-backend/internal/service"
)

type SystemSettingsHandler struct {
	settingsService *service.SystemSettingsService
}

func NewSystemSettingsHandler(settingsService *service.SystemSettingsService) *SystemSettingsHandler {
	return &SystemSettingsHandler{settingsService: settingsService}
}

func (h *SystemSettingsHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settingsService.GetSettings(r.Context())
	if err != nil {
		models.RespondError(w, http.StatusInternalServerError, "Gagal memuat pengaturan sistem", err.Error())
		return
	}
	models.RespondSuccess(w, "Pengaturan sistem berhasil dimuat", settings)
}

func (h *SystemSettingsHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req models.UpdateSystemSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.RespondError(w, http.StatusBadRequest, "Format data tidak valid", err.Error())
		return
	}

	updated, err := h.settingsService.UpdateSettings(r.Context(), &req)
	if err != nil {
		models.RespondError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	models.RespondSuccess(w, "Pengaturan sistem berhasil disimpan", updated)
}
