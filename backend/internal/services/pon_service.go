package services

import (
	"broadband-gis/internal/models"
	"broadband-gis/internal/repositories"
)

type PONService interface {
	GetAllPONStats() ([]models.PONStats, error)
	GetPONStatsByID(id uint) (*models.PONStats, error)
}

type ponService struct {
	ponRepo repositories.PONRepository
}

func NewPONService(ponRepo repositories.PONRepository) PONService {
	return &ponService{ponRepo}
}

func (s *ponService) GetAllPONStats() ([]models.PONStats, error) {
	return s.ponRepo.GetAllStats()
}

func (s *ponService) GetPONStatsByID(id uint) (*models.PONStats, error) {
	return s.ponRepo.GetStatsByID(id)
}
