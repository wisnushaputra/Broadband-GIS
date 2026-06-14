package repositories

import "broadband-gis/internal/models"

type SettingsRepository interface {
	GetAllSettings() (map[string]string, error)
	UpdateSetting(key, value string) error
}

type settingsRepository struct{}

func NewSettingsRepository() SettingsRepository {
	return &settingsRepository{}
}

func (r *settingsRepository) GetAllSettings() (map[string]string, error) {
	var settings []models.SystemSetting
	if err := DB.Find(&settings).Error; err != nil {
		return nil, err
	}

	settingsMap := make(map[string]string)
	for _, s := range settings {
		settingsMap[s.SettingKey] = s.SettingValue
	}

	return settingsMap, nil
}

func (r *settingsRepository) UpdateSetting(key, value string) error {
	var setting models.SystemSetting
	
	// Check if exists
	err := DB.Where("setting_key = ?", key).First(&setting).Error
	if err != nil {
		// Not found, create it
		setting = models.SystemSetting{
			SettingKey:   key,
			SettingValue: value,
		}
		return DB.Create(&setting).Error
	}

	// Update it
	setting.SettingValue = value
	return DB.Save(&setting).Error
}
