package repositories

import (
	"broadband-gis/internal/models"
	"time"
)

type ONURealtimeRepository interface {
	FindByCustomerID(customerID string) (*models.ONURealtime, error)
	Upsert(onu *models.ONURealtime) error
	SetAllToOLTDisconnected(oltID uint) error
}

type onuRealtimeRepository struct{}

func NewONURealtimeRepository() ONURealtimeRepository {
	return &onuRealtimeRepository{}
}

func (r *onuRealtimeRepository) FindByCustomerID(customerID string) (*models.ONURealtime, error) {
	var onu models.ONURealtime
	err := DB.Where("customer_id = ?", customerID).First(&onu).Error
	return &onu, err
}

func (r *onuRealtimeRepository) Upsert(onu *models.ONURealtime) error {
	// Try to find existing record
	var existing models.ONURealtime
	err := DB.Where("customer_id = ?", onu.CustomerID).First(&existing).Error

	if err != nil {
		// Not found — create new
		return DB.Create(onu).Error
	}

	// Found — update
	existing.Status = onu.Status
	existing.SignalRx = onu.SignalRx
	existing.SignalTx = onu.SignalTx
	existing.LastSeenAt = onu.LastSeenAt
	existing.UpdatedAt = time.Now()
	return DB.Save(&existing).Error
}

func (r *onuRealtimeRepository) SetAllToOLTDisconnected(oltID uint) error {
	query := `
		UPDATE onu_realtimes
		SET status = 'OLT_DISCONNECT', updated_at = CURRENT_TIMESTAMP
		WHERE customer_id IN (
			SELECT customers.customer_id
			FROM customers
			WHERE customers.olt_id = ?
		) AND (status IS NULL OR status != 'OLT_DISCONNECT')
	`
	return DB.Exec(query, oltID).Error
}
