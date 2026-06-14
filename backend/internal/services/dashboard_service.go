package services

import "broadband-gis/internal/repositories"

type DashboardService interface {
	GetSummary() (repositories.DashboardSummary, error)
	GetRecentEvents(limit int) ([]repositories.DashboardRecentEvent, error)
}

type dashboardService struct {
	repo repositories.DashboardRepository
}

func NewDashboardService(repo repositories.DashboardRepository) DashboardService {
	return &dashboardService{repo}
}

func (s *dashboardService) GetSummary() (repositories.DashboardSummary, error) {
	return s.repo.GetSummary()
}

func (s *dashboardService) GetRecentEvents(limit int) ([]repositories.DashboardRecentEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	return s.repo.GetRecentEvents(limit)
}
