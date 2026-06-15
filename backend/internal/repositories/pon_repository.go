package repositories

import (
	"broadband-gis/internal/models"
)

type PONRepository interface {
	FindOrCreate(oltID uint, ponName string) (*models.PONPort, error)
	FindByID(id uint) (*models.PONPort, error)
	
	// Monitoring
	GetAllStats() ([]models.PONStats, error)
	GetStatsByID(id uint) (*models.PONStats, error)
}

type ponRepository struct{}

func NewPONRepository() PONRepository {
	return &ponRepository{}
}

func (r *ponRepository) FindOrCreate(oltID uint, ponName string) (*models.PONPort, error) {
	var pon models.PONPort
	err := DB.Where("olt_id = ? AND pon_name = ?", oltID, ponName).First(&pon).Error
	if err == nil {
		return &pon, nil
	}

	// Create if not found
	pon = models.PONPort{
		OLTID:       oltID,
		PONName:     ponName,
		Description: "Auto-generated from CSV import",
	}
	err = DB.Create(&pon).Error
	if err != nil {
		return nil, err
	}
	return &pon, nil
}

func (r *ponRepository) FindByID(id uint) (*models.PONPort, error) {
	var pon models.PONPort
	err := DB.First(&pon, id).Error
	return &pon, err
}

func (r *ponRepository) GetAllStats() ([]models.PONStats, error) {
	var stats []models.PONStats
	query := `
		SELECT 
			p.id, p.olt_id, o.name as olt_name, p.pon_name,
			COUNT(c.id) as total_onu,
			SUM(CASE WHEN r.status = 'ONLINE' THEN 1 ELSE 0 END) as online,
			SUM(CASE WHEN r.status = 'OFFLINE' OR r.status IS NULL THEN 1 ELSE 0 END) as offline,
			SUM(CASE WHEN r.status = 'LOS' THEN 1 ELSE 0 END) as los,
			SUM(CASE WHEN r.status = 'DYING_GASP' THEN 1 ELSE 0 END) as dying_gasp,
			SUM(CASE WHEN r.status = 'OLT_DISCONNECT' THEN 1 ELSE 0 END) as olt_disconnected
		FROM pon_ports p
		JOIN olt_devices o ON o.id = p.olt_id
		LEFT JOIN customers c ON c.pon_id = p.id
		LEFT JOIN onu_realtimes r ON r.customer_id = c.customer_id
		GROUP BY p.id
		ORDER BY o.name ASC, p.pon_name ASC
	`
	err := DB.Raw(query).Scan(&stats).Error
	return stats, err
}

func (r *ponRepository) GetStatsByID(id uint) (*models.PONStats, error) {
	var stats models.PONStats
	query := `
		SELECT 
			p.id, p.olt_id, o.name as olt_name, p.pon_name,
			COUNT(c.id) as total_onu,
			SUM(CASE WHEN r.status = 'ONLINE' THEN 1 ELSE 0 END) as online,
			SUM(CASE WHEN r.status = 'OFFLINE' OR r.status IS NULL THEN 1 ELSE 0 END) as offline,
			SUM(CASE WHEN r.status = 'LOS' THEN 1 ELSE 0 END) as los,
			SUM(CASE WHEN r.status = 'DYING_GASP' THEN 1 ELSE 0 END) as dying_gasp,
			SUM(CASE WHEN r.status = 'OLT_DISCONNECT' THEN 1 ELSE 0 END) as olt_disconnected
		FROM pon_ports p
		JOIN olt_devices o ON o.id = p.olt_id
		LEFT JOIN customers c ON c.pon_id = p.id
		LEFT JOIN onu_realtimes r ON r.customer_id = c.customer_id
		WHERE p.id = ?
		GROUP BY p.id
	`
	err := DB.Raw(query, id).Scan(&stats).Error
	if err != nil {
		return nil, err
	}
	return &stats, nil
}
