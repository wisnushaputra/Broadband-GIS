package models

import "time"

type MassOutageAlert struct {
	ID                 uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	OLTID              uint      `gorm:"index;not null" json:"olt_id"`
	PONID              uint      `gorm:"index;not null" json:"pon_id"`
	AlertLevel         string    `gorm:"type:varchar(50);not null" json:"alert_level"` // INFO, WARNING, CRITICAL
	AffectedCount      int       `gorm:"not null" json:"affected_count"`
	AffectedPercentage float64   `gorm:"not null" json:"affected_percentage"`
	Status             string    `gorm:"type:varchar(50);index;not null" json:"status"` // OPEN, RESOLVED
	Message            string    `gorm:"type:text" json:"message"`
	CreatedAt          time.Time `gorm:"index" json:"created_at"`
	ResolvedAt         time.Time `json:"resolved_at"`
}

type ImportHistory struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Filename     string    `gorm:"type:varchar(255);not null" json:"filename"`
	TotalRows    int       `gorm:"not null" json:"total_rows"`
	SuccessRows  int       `gorm:"not null" json:"success_rows"`
	FailedRows   int       `gorm:"not null" json:"failed_rows"`
	ImportedBy   string    `gorm:"type:varchar(255);not null" json:"imported_by"`
	CreatedAt    time.Time `gorm:"index" json:"created_at"`
}

type SystemSetting struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	SettingKey   string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"setting_key"`
	SettingValue string    `gorm:"type:text;not null" json:"setting_value"`
	UpdatedAt    time.Time `json:"updated_at"`
}
