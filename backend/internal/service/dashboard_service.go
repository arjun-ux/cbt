package service

import (
	"context"

	"cbt-backend/internal/models"
	"cbt-backend/internal/repository"
)

type DashboardService struct {
	dashboardRepo *repository.DashboardRepository
}

func NewDashboardService(dashboardRepo *repository.DashboardRepository) *DashboardService {
	return &DashboardService{dashboardRepo: dashboardRepo}
}

func (s *DashboardService) GetAdminStats(ctx context.Context) (*models.AdminDashboardStats, error) {
	return s.dashboardRepo.GetAdminStats(ctx)
}

func (s *DashboardService) GetTeacherStats(ctx context.Context, userID string) (*models.TeacherDashboardStats, error) {
	return s.dashboardRepo.GetTeacherStats(ctx, userID)
}

func (s *DashboardService) GetStudentStats(ctx context.Context, userID string) (*models.StudentDashboardStats, error) {
	return s.dashboardRepo.GetStudentStats(ctx, userID)
}
