package repositories

import (
	"broadband-gis/internal/models"
)

type OLTRepository interface {
	FindAll() ([]models.OLTDevice, error)
	FindAllActive() ([]models.OLTDevice, error)
	FindByID(id uint) (*models.OLTDevice, error)
	FindByName(name string) (*models.OLTDevice, error)
	Create(olt *models.OLTDevice) error
	Update(olt *models.OLTDevice) error
	Delete(id uint) error
	
	// Monitoring
	GetAllStats() ([]models.OLTStats, error)
	GetStatsByID(id uint) (*models.OLTStats, error)
}

type oltRepository struct{}

func NewOLTRepository() OLTRepository {
	return &oltRepository{}
}

func (r *oltRepository) FindAll() ([]models.OLTDevice, error) {
	var olts []models.OLTDevice
	err := DB.Find(&olts).Error
	return olts, err
}

func (r *oltRepository) FindAllActive() ([]models.OLTDevice, error) {
	var olts []models.OLTDevice
	err := DB.Where("is_active = ?", true).Preload("PONPorts").Find(&olts).Error
	return olts, err
}

func (r *oltRepository) FindByID(id uint) (*models.OLTDevice, error) {
	var olt models.OLTDevice
	err := DB.Preload("PONPorts").First(&olt, id).Error
	if err != nil {
		return nil, err
	}
	return &olt, nil
}

func (r *oltRepository) FindByName(name string) (*models.OLTDevice, error) {
	var olt models.OLTDevice
	err := DB.Where("name = ?", name).First(&olt).Error
	if err != nil {
		return nil, err
	}
	return &olt, nil
}

func (r *oltRepository) Create(olt *models.OLTDevice) error {
	return DB.Create(olt).Error
}

func (r *oltRepository) Update(olt *models.OLTDevice) error {
	return DB.Save(olt).Error
}

func (r *oltRepository) Delete(id uint) error {
	return DB.Delete(&models.OLTDevice{}, id).Error
}

func (r *oltRepository) GetAllStats() ([]models.OLTStats, error) {
	var stats []models.OLTStats
	
	query := `
		SELECT 
			o.id, o.name, o.vendor, o.ip_address, 
			CASE 
				WHEN o.is_active AND o.last_connected_at != '0000-00-00 00:00:00' AND o.last_connected_at != '' THEN 'CONNECTED'
				WHEN NOT o.is_active AND o.last_connected_at != '0000-00-00 00:00:00' AND o.last_connected_at != '' THEN 'DISCONNECTED'
				ELSE 'UNKNOWN'
			END as status,
			o.last_connected_at,
			COUNT(c.id) as total_onu,
			SUM(CASE WHEN r.status = 'ONLINE' THEN 1 ELSE 0 END) as online,
			SUM(CASE WHEN r.status = 'OFFLINE' OR r.status IS NULL THEN 1 ELSE 0 END) as offline,
			SUM(CASE WHEN r.status = 'LOS' THEN 1 ELSE 0 END) as los,
			SUM(CASE WHEN r.status = 'DYING_GASP' THEN 1 ELSE 0 END) as dying_gasp,
			SUM(CASE WHEN r.status = 'OLT_DISCONNECT' THEN 1 ELSE 0 END) as olt_disconnected
		FROM olt_devices o
		LEFT JOIN customers c ON c.olt_id = o.id
		LEFT JOIN onu_realtimes r ON r.customer_id = c.customer_id
		GROUP BY o.id
	`
	err := DB.Raw(query).Scan(&stats).Error
	return stats, err
}

func (r *oltRepository) GetStatsByID(id uint) (*models.OLTStats, error) {
	var stats models.OLTStats
	
	query := `
		SELECT 
			o.id, o.name, o.vendor, o.ip_address, 
			CASE 
				WHEN o.is_active AND o.last_connected_at != '0000-00-00 00:00:00' AND o.last_connected_at != '' THEN 'CONNECTED'
				WHEN NOT o.is_active AND o.last_connected_at != '0000-00-00 00:00:00' AND o.last_connected_at != '' THEN 'DISCONNECTED'
				ELSE 'UNKNOWN'
			END as status,
			o.last_connected_at,
			COUNT(c.id) as total_onu,
			SUM(CASE WHEN r.status = 'ONLINE' THEN 1 ELSE 0 END) as online,
			SUM(CASE WHEN r.status = 'OFFLINE' OR r.status IS NULL THEN 1 ELSE 0 END) as offline,
			SUM(CASE WHEN r.status = 'LOS' THEN 1 ELSE 0 END) as los,
			SUM(CASE WHEN r.status = 'DYING_GASP' THEN 1 ELSE 0 END) as dying_gasp,
			SUM(CASE WHEN r.status = 'OLT_DISCONNECT' THEN 1 ELSE 0 END) as olt_disconnected
		FROM olt_devices o
		LEFT JOIN customers c ON c.olt_id = o.id
		LEFT JOIN onu_realtimes r ON r.customer_id = c.customer_id
		WHERE o.id = ?
		GROUP BY o.id
	`
	err := DB.Raw(query, id).Scan(&stats).Error
	if err != nil {
		return nil, err
	}
	return &stats, nil
}
