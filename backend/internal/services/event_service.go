package services

import (
	"broadband-gis/internal/repositories"
)

type EventLogService interface {
	GetEvents(filter repositories.EventFilter) ([]repositories.EventLogResponse, int64, error)
	GetEventByID(id uint) (*repositories.EventLogResponse, error)
}

type eventLogService struct {
	repo repositories.EventLogRepository
}

func NewEventLogService(repo repositories.EventLogRepository) EventLogService {
	return &eventLogService{
		repo: repo,
	}
}

func (s *eventLogService) GetEvents(filter repositories.EventFilter) ([]repositories.EventLogResponse, int64, error) {
	return s.repo.FindAll(filter)
}

func (s *eventLogService) GetEventByID(id uint) (*repositories.EventLogResponse, error) {
	return s.repo.GetByID(id)
}
