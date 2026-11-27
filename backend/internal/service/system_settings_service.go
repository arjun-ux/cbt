package service

import (
	"context"
	"errors"
	"strings"

	"lms-backend/internal/models"
	"lms-backend/internal/repository"
)

type SystemSettingsService struct {
	repo *repository.SystemSettingsRepository
}

func NewSystemSettingsService(repo *repository.SystemSettingsRepository) *SystemSettingsService {
	return &SystemSettingsService{repo: repo}
}

func (s *SystemSettingsService) GetSettings(ctx context.Context) (*models.SystemSettings, error) {
	return s.repo.GetSettings(ctx)
}

func (s *SystemSettingsService) UpdateSettings(ctx context.Context, req *models.UpdateSystemSettingsRequest) (*models.SystemSettings, error) {
	req.SchoolName = strings.TrimSpace(req.SchoolName)
	if req.SchoolName == "" {
		return nil, errors.New("nama sekolah / instansi wajib diisi")
	}

	req.ParentEntity = strings.TrimSpace(req.ParentEntity)
	req.NPSN = strings.TrimSpace(req.NPSN)
	req.Accreditation = strings.TrimSpace(req.Accreditation)
	req.Address = strings.TrimSpace(req.Address)
	req.Subdistrict = strings.TrimSpace(req.Subdistrict)
	req.City = strings.TrimSpace(req.City)
	req.Province = strings.TrimSpace(req.Province)
	req.PostalCode = strings.TrimSpace(req.PostalCode)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Email = strings.TrimSpace(req.Email)
	req.Website = strings.TrimSpace(req.Website)
	req.LogoURL = strings.TrimSpace(req.LogoURL)

	req.PrincipalName = strings.TrimSpace(req.PrincipalName)
	req.PrincipalNIP = strings.TrimSpace(req.PrincipalNIP)
	req.ExamCommitteeName = strings.TrimSpace(req.ExamCommitteeName)
	req.ExamCommitteeNIP = strings.TrimSpace(req.ExamCommitteeNIP)
	req.CitySign = strings.TrimSpace(req.CitySign)

	req.AppName = strings.TrimSpace(req.AppName)
	if req.AppName == "" {
		req.AppName = "EduPlatform LMS"
	}
	req.AppSlogan = strings.TrimSpace(req.AppSlogan)

	return s.repo.UpdateSettings(ctx, req)
}
