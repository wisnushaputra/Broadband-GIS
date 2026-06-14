package services

import (
	"strconv"

	"broadband-gis/internal/repositories"
)

type SettingsData struct {
	PollingInterval       int `json:"polling_interval"`
	MassOutageThreshold   int `json:"mass_outage_threshold"`
	EventRetentionDays    int `json:"event_retention_days"`
}

type SettingsService interface {
	GetSettings() (*SettingsData, error)
	UpdateSettings(req *SettingsData) error
}

type settingsService struct {
	repo repositories.SettingsRepository
}

func NewSettingsService(repo repositories.SettingsRepository) SettingsService {
	return &settingsService{repo: repo}
}

func (s *settingsService) GetSettings() (*SettingsData, error) {
	settingsMap, err := s.repo.GetAllSettings()
	if err != nil {
		return nil, err
	}

	data := &SettingsData{
		PollingInterval:       60, // Default 60s
		MassOutageThreshold:   30, // Default 30%
		EventRetentionDays:    30, // Default 30 days
	}

	if val, ok := settingsMap["polling_interval"]; ok {
		if i, err := strconv.Atoi(val); err == nil {
			data.PollingInterval = i
		}
	}
	if val, ok := settingsMap["mass_outage_threshold"]; ok {
		if i, err := strconv.Atoi(val); err == nil {
			data.MassOutageThreshold = i
		}
	}
	if val, ok := settingsMap["event_retention_days"]; ok {
		if i, err := strconv.Atoi(val); err == nil {
			data.EventRetentionDays = i
		}
	}

	return data, nil
}

func (s *settingsService) UpdateSettings(req *SettingsData) error {
	if err := s.repo.UpdateSetting("polling_interval", strconv.Itoa(req.PollingInterval)); err != nil {
		return err
	}
	if err := s.repo.UpdateSetting("mass_outage_threshold", strconv.Itoa(req.MassOutageThreshold)); err != nil {
		return err
	}
	if err := s.repo.UpdateSetting("event_retention_days", strconv.Itoa(req.EventRetentionDays)); err != nil {
		return err
	}
	return nil
}
