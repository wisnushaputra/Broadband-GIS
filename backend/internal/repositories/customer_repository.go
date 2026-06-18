package repositories

import (
	"fmt"
	"time"

	"broadband-gis/internal/models"
)

type CustomerFilter struct {
	Search string
	Status string
	OLTID  string
	PONID  string
}

type CustomerRepository interface {
	FindAll(limit, offset int, filter CustomerFilter) ([]models.Customer, int64, error)
	FindByID(id uint) (*models.Customer, error)
	FindByCustomerID(customerID string) (*models.Customer, error)
	FindOrCreateAutoDiscovered(oltID, ponID uint, ponName, onuID string) (*models.Customer, error)
	FindByONUSN(onuSN string) (*models.Customer, error)
	Create(customer *models.Customer) error
	Update(customer *models.Customer) error
	Delete(id uint) error
	GetCustomersNeedingSync(oltID uint) ([]models.Customer, error)
}

type customerRepository struct{}

const connectedOLTWhere = "olt_devices.is_active = ? AND olt_devices.last_connected_at > ?"

func NewCustomerRepository() CustomerRepository {
	return &customerRepository{}
}

func (r *customerRepository) FindAll(limit, offset int, filter CustomerFilter) ([]models.Customer, int64, error) {
	var customers []models.Customer
	var total int64

	// Base query with connected OLT filter
	query := DB.Model(&models.Customer{}).
		Select("customers.*, onu_realtimes.status as status, onu_realtimes.updated_at as last_seen_at, onu_realtimes.signal_rx as signal_rx, onu_realtimes.signal_tx as signal_tx").
		Joins("INNER JOIN olt_devices ON olt_devices.id = customers.olt_id").
		Joins("LEFT JOIN pon_ports ON pon_ports.id = customers.pon_id").
		Joins("LEFT JOIN onu_realtimes ON onu_realtimes.customer_id = customers.customer_id").
		Where("1 = 1").
		Preload("PONPort").
		Preload("PONPort.OLTDevice")

	// Apply connected OLT filter with explicit values
	query = query.Where("olt_devices.is_active = ?", true).
		Where("olt_devices.last_connected_at > ?", time.Time{})

	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where(
			"customers.name LIKE ? OR customers.customer_id LIKE ? OR customers.on_uid LIKE ? OR customers.onu_serial_number LIKE ? OR olt_devices.name LIKE ? OR pon_ports.pon_name LIKE ?",
			searchTerm, searchTerm, searchTerm, searchTerm, searchTerm, searchTerm,
		)
	}

	if filter.Status != "" {
		if filter.Status == "OFFLINE" {
			query = query.Where("(onu_realtimes.status IS NULL OR onu_realtimes.status = ?)", filter.Status)
		} else if filter.Status == "OLT_DISCONNECT" {
			query = query.Where("1 = 0")
		} else {
			query = query.Where("onu_realtimes.status = ?", filter.Status)
		}
	} else {
		query = query.Where("(onu_realtimes.status IS NULL OR onu_realtimes.status != ?)", "OLT_DISCONNECT")
	}

	if filter.OLTID != "" {
		query = query.Where("customers.olt_id = ?", filter.OLTID)
	}

	if filter.PONID != "" {
		query = query.Where("customers.pon_id = ?", filter.PONID)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Limit(limit).Offset(offset).Find(&customers).Error
	return customers, total, err
}

func (r *customerRepository) FindByID(id uint) (*models.Customer, error) {
	var customer models.Customer
	err := DB.Model(&models.Customer{}).
		Select("customers.*, onu_realtimes.status as status, onu_realtimes.updated_at as last_seen_at, onu_realtimes.signal_rx as signal_rx, onu_realtimes.signal_tx as signal_tx").
		Joins("LEFT JOIN olt_devices ON olt_devices.id = customers.olt_id").
		Joins("LEFT JOIN onu_realtimes ON onu_realtimes.customer_id = customers.customer_id").
		Where("customers.id = ?", id).
		Where(connectedOLTWhere, true, time.Time{}).
		Where("(onu_realtimes.status IS NULL OR onu_realtimes.status != ?)", "OLT_DISCONNECT").
		Preload("PONPort").Preload("PONPort.OLTDevice").
		First(&customer).Error
	return &customer, err
}

func (r *customerRepository) FindByCustomerID(customerID string) (*models.Customer, error) {
	var customer models.Customer
	err := DB.Preload("PONPort").Preload("PONPort.OLTDevice").Where("customer_id = ?", customerID).First(&customer).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

func (r *customerRepository) FindOrCreateAutoDiscovered(oltID, ponID uint, ponName, onuID string) (*models.Customer, error) {
	var customer models.Customer
	err := DB.Where("olt_id = ? AND pon_id = ? AND on_uid = ?", oltID, ponID, onuID).First(&customer).Error
	if err == nil {
		return &customer, nil
	}

	customerID := fmt.Sprintf("%d:%s:%s", oltID, ponName, onuID)
	// Create if not found
	customer = models.Customer{
		CustomerID: customerID,
		Name:       "Auto-Discovered ONU " + onuID,
		OLTID:      oltID,
		PONID:      ponID,
		ONUID:      onuID,
	}
	err = DB.Create(&customer).Error
	return &customer, err
}

func (r *customerRepository) FindByONUSN(onuSN string) (*models.Customer, error) {
	var customer models.Customer
	err := DB.Where("onu_serial_number = ?", onuSN).First(&customer).Error
	return &customer, err
}

func (r *customerRepository) Create(customer *models.Customer) error {
	return DB.Create(customer).Error
}

func (r *customerRepository) Update(customer *models.Customer) error {
	return DB.Save(customer).Error
}

func (r *customerRepository) GetCustomersNeedingSync(oltID uint) ([]models.Customer, error) {
	var customers []models.Customer
	err := DB.Preload("PONPort").Where("olt_id = ? AND (name LIKE 'Auto-Discovered ONU%' OR onu_serial_number = '' OR onu_serial_number IS NULL)", oltID).Find(&customers).Error
	return customers, err
}

func (r *customerRepository) Delete(id uint) error {
	return DB.Delete(&models.Customer{}, id).Error
}
