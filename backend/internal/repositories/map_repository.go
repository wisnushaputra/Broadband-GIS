package repositories

type MapCustomerResponse struct {
	CustomerID string  `json:"customer_id"`
	Name       string  `json:"name"`
	Address    string  `json:"address,omitempty"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Status     string  `json:"status"`
	OLT        string  `json:"olt"`
	PON        string  `json:"pon"`
	ONUID      string  `json:"onu_id"`
	LastUpdate string  `json:"last_update,omitempty"`
}

type MapRepository interface {
	GetCustomers(status, oltID, ponID string) ([]MapCustomerResponse, error)
	GetCustomerDetail(customerID string) (*MapCustomerResponse, error)
}

type mapRepository struct{}

func NewMapRepository() MapRepository {
	return &mapRepository{}
}

func (r *mapRepository) GetCustomers(status, oltID, ponID string) ([]MapCustomerResponse, error) {
	var customers []MapCustomerResponse

	query := `
		SELECT 
			c.customer_id,
			c.name,
			c.latitude,
			c.longitude,
			COALESCE(rt.status, 'OFFLINE') as status,
			o.name as olt,
			p.pon_name as pon,
			c.on_uid as onu_id
		FROM customers c
		JOIN olt_devices o ON c.olt_id = o.id
		JOIN pon_ports p ON c.pon_id = p.id
		LEFT JOIN onu_realtimes rt ON rt.customer_id = (p.pon_name || ':' || c.on_uid)
		WHERE 1=1
	`
	args := []interface{}{}

	if status != "" {
		if status == "OFFLINE" {
			query += " AND (rt.status IS NULL OR rt.status = ?)"
		} else {
			query += " AND rt.status = ?"
		}
		args = append(args, status)
	}

	if oltID != "" {
		query += " AND o.id = ?"
		args = append(args, oltID)
	}

	if ponID != "" {
		query += " AND p.id = ?"
		args = append(args, ponID)
	}

	err := DB.Raw(query, args...).Scan(&customers).Error
	return customers, err
}

func (r *mapRepository) GetCustomerDetail(customerID string) (*MapCustomerResponse, error) {
	var customer MapCustomerResponse

	query := `
		SELECT 
			c.customer_id,
			c.name,
			c.address,
			c.latitude,
			c.longitude,
			COALESCE(rt.status, 'OFFLINE') as status,
			o.name as olt,
			p.pon_name as pon,
			c.on_uid as onu_id,
			rt.last_seen_at as last_update
		FROM customers c
		JOIN olt_devices o ON c.olt_id = o.id
		JOIN pon_ports p ON c.pon_id = p.id
		LEFT JOIN onu_realtimes rt ON rt.customer_id = (p.pon_name || ':' || c.on_uid)
		WHERE c.customer_id = ?
	`

	err := DB.Raw(query, customerID).Scan(&customer).Error
	if err != nil || customer.CustomerID == "" {
		return nil, err
	}

	return &customer, nil
}
