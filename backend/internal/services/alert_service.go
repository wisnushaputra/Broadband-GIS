package services

import (
	"broadband-gis/internal/repositories"
)

type AlertService interface {
	GetActiveAlerts() ([]repositories.AlertResponse, error)
	GetAllAlerts(status string) ([]repositories.AlertResponse, error)
	GetAlertByID(id uint) (*repositories.AlertResponse, error)
}

type alertService struct {
	alertRepo repositories.AlertRepository
}

func NewAlertService(repo repositories.AlertRepository) AlertService {
	return &alertService{
		alertRepo: repo,
	}
}

func (s *alertService) GetActiveAlerts() ([]repositories.AlertResponse, error) {
	return s.alertRepo.GetActiveAlerts()
}

func (s *alertService) GetAllAlerts(status string) ([]repositories.AlertResponse, error) {
	return s.alertRepo.GetAllAlerts(status)
}

func (s *alertService) GetAlertByID(id uint) (*repositories.AlertResponse, error) {
	return s.alertRepo.GetAlertByID(id)
}
