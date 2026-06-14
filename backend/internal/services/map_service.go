package services

import "broadband-gis/internal/repositories"

type MapService interface {
	GetCustomers(status, oltID, ponID string) ([]repositories.MapCustomerResponse, error)
	GetCustomerDetail(customerID string) (*repositories.MapCustomerResponse, error)
}

type mapService struct {
	repo repositories.MapRepository
}

func NewMapService(repo repositories.MapRepository) MapService {
	return &mapService{repo}
}

func (s *mapService) GetCustomers(status, oltID, ponID string) ([]repositories.MapCustomerResponse, error) {
	return s.repo.GetCustomers(status, oltID, ponID)
}

func (s *mapService) GetCustomerDetail(customerID string) (*repositories.MapCustomerResponse, error) {
	return s.repo.GetCustomerDetail(customerID)
}
