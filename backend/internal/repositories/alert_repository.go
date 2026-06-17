package repositories

import (
	"broadband-gis/internal/models"
)

type AlertResponse struct {
	ID                 uint    `json:"id"`
	AlertLevel         string  `json:"alert_level"`
	OLTName            string  `json:"olt"`
	PONName            string  `json:"pon"`
	AffectedCount      int     `json:"affected_count"`
	AffectedPercentage float64 `json:"affected_percentage"`
	Status             string  `json:"status"`
	Message            string  `json:"message"`
	CreatedAt          string  `json:"created_at"`
}

type AlertRepository interface {
	FindOpenAlert(oltID, ponID uint) (*models.MassOutageAlert, error)
	Create(alert *models.MassOutageAlert) error
	Update(alert *models.MassOutageAlert) error
	GetActiveAlerts() ([]AlertResponse, error)
	GetAllAlerts(status string) ([]AlertResponse, error)
	GetAlertByID(id uint) (*AlertResponse, error)
}

type alertRepository struct{}

func NewAlertRepository() AlertRepository {
	return &alertRepository{}
}

func (r *alertRepository) FindOpenAlert(oltID, ponID uint) (*models.MassOutageAlert, error) {
	var alert models.MassOutageAlert
	err := DB.Where("olt_id = ? AND pon_id = ? AND status = ?", oltID, ponID, "OPEN").First(&alert).Error
	return &alert, err
}

func (r *alertRepository) Create(alert *models.MassOutageAlert) error {
	return DB.Create(alert).Error
}

func (r *alertRepository) Update(alert *models.MassOutageAlert) error {
	return DB.Save(alert).Error
}

func (r *alertRepository) GetActiveAlerts() ([]AlertResponse, error) {
	var alerts []AlertResponse
	query := `
		SELECT 
			a.id, a.alert_level, o.name as olt_name, p.pon_name,
			a.affected_count, a.affected_percentage, a.status, a.message, a.created_at
		FROM mass_outage_alerts a
		JOIN olt_devices o ON o.id = a.olt_id
		JOIN pon_ports p ON p.id = a.pon_id
		WHERE a.status = 'OPEN'
		ORDER BY a.affected_percentage DESC
	`
	err := DB.Raw(query).Scan(&alerts).Error
	return alerts, err
}

func (r *alertRepository) GetAllAlerts(status string) ([]AlertResponse, error) {
	var alerts []AlertResponse
	query := DB.Table("mass_outage_alerts a").
		Select("a.id, a.alert_level, o.name as olt_name, p.pon_name, a.affected_count, a.affected_percentage, a.status, a.message, a.created_at").
		Joins("JOIN olt_devices o ON o.id = a.olt_id").
		Joins("JOIN pon_ports p ON p.id = a.pon_id")

	if status != "" && status != "ALL" {
		query = query.Where("a.status = ?", status)
	}

	err := query.Order("a.created_at DESC").Find(&alerts).Error
	return alerts, err
}

func (r *alertRepository) GetAlertByID(id uint) (*AlertResponse, error) {
	var alert AlertResponse
	query := `
		SELECT 
			a.id, a.alert_level, o.name as olt_name, p.pon_name,
			a.affected_count, a.affected_percentage, a.status, a.message, a.created_at
		FROM mass_outage_alerts a
		JOIN olt_devices o ON o.id = a.olt_id
		JOIN pon_ports p ON p.id = a.pon_id
		WHERE a.id = ?
	`
	err := DB.Raw(query, id).Scan(&alert).Error
	if err != nil {
		return nil, err
	}
	return &alert, nil
}
