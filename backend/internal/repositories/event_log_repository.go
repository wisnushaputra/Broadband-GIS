package repositories

import (
	"broadband-gis/internal/models"
)

type EventLogResponse struct {
	ID           uint   `json:"id"`
	CustomerID   string `json:"customer_id"`
	CustomerName string `json:"customer_name"`
	OldStatus    string `json:"old_status"`
	NewStatus    string `json:"new_status"`
	Message      string `json:"message"`
	CreatedAt    string `json:"created_at"`
}

type EventFilter struct {
	Limit      int
	Offset     int
	Status     string
	CustomerID string
	DateFrom   string
	DateTo     string
}

type EventLogRepository interface {
	FindAll(filter EventFilter) ([]EventLogResponse, int64, error)
	GetByID(id uint) (*EventLogResponse, error)
	Create(event *models.EventLog) error
	LogMassOLTDisconnect(oltID uint) error
}

type eventLogRepository struct{}

func NewEventLogRepository() EventLogRepository {
	return &eventLogRepository{}
}

func (r *eventLogRepository) FindAll(filter EventFilter) ([]EventLogResponse, int64, error) {
	var events []EventLogResponse
	var total int64

	query := DB.Table("event_logs e").
		Select("e.id, e.customer_id, COALESCE(c.name, 'Unknown') as customer_name, e.old_status, e.new_status, e.message, e.created_at").
		Joins("LEFT JOIN customers c ON c.customer_id = e.customer_id")

	if filter.Status != "" {
		query = query.Where("e.new_status = ?", filter.Status)
	}

	if filter.CustomerID != "" {
		query = query.Where("e.customer_id LIKE ? OR c.name LIKE ?", "%"+filter.CustomerID+"%", "%"+filter.CustomerID+"%")
	}

	if filter.DateFrom != "" {
		query = query.Where("e.created_at >= ?", filter.DateFrom)
	}

	if filter.DateTo != "" {
		query = query.Where("e.created_at <= ?", filter.DateTo)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("e.created_at DESC").Limit(filter.Limit).Offset(filter.Offset).Find(&events).Error
	return events, total, err
}

func (r *eventLogRepository) GetByID(id uint) (*EventLogResponse, error) {
	var event EventLogResponse
	query := DB.Table("event_logs e").
		Select("e.id, e.customer_id, COALESCE(c.name, 'Unknown') as customer_name, e.old_status, e.new_status, e.message, e.created_at").
		Joins("LEFT JOIN customers c ON c.customer_id = e.customer_id").
		Where("e.id = ?", id)
	
	err := query.First(&event).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *eventLogRepository) Create(event *models.EventLog) error {
	return DB.Create(event).Error
}

func (r *eventLogRepository) LogMassOLTDisconnect(oltID uint) error {
	query := `
		INSERT INTO event_logs (customer_id, old_status, new_status, event_type, message, created_at)
		SELECT 
			r.customer_id,
			r.status,
			'OLT_DISCONNECT',
			'STATUS_CHANGE',
			'OLT Connection Lost',
			CURRENT_TIMESTAMP
		FROM onu_realtimes r
		JOIN customers c ON c.olt_id = ?
		JOIN pon_ports p ON p.id = c.pon_id AND (p.pon_name || ':' || c.on_uid) = r.customer_id
		WHERE r.status != 'OLT_DISCONNECT'
	`
	return DB.Exec(query, oltID).Error
}
