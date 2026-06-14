package services

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strconv"
	"strings"

	"broadband-gis/internal/models"
	"broadband-gis/internal/repositories"
)

type CustomerService interface {
	GetAllCustomers(page, pageSize int, filter repositories.CustomerFilter) ([]models.Customer, int64, error)
	GetCustomerByID(id uint) (*models.Customer, error)
	CreateCustomer(req CreateCustomerRequest) (*models.Customer, error)
	UpdateCustomer(id uint, req UpdateCustomerRequest) (*models.Customer, error)
	DeleteCustomer(id uint) error
	ImportCSV(fileReader io.Reader) (ImportResult, error)
}

type CreateCustomerRequest struct {
	CustomerID  string  `json:"customer_id" binding:"required"`
	Name        string  `json:"name" binding:"required"`
	Address     string  `json:"address"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	OLTID       uint    `json:"olt_id" binding:"required"`
	PONID       uint    `json:"pon_id" binding:"required"`
	ONUID       string  `json:"onu_id" binding:"required"`
	ONUSN       string  `json:"onu_sn" binding:"required"`
}

type UpdateCustomerRequest struct {
	Name        *string  `json:"name"`
	Address     *string  `json:"address"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`
	OLTID       *uint    `json:"olt_id"`
	PONID       *uint    `json:"pon_id"`
	ONUID       *string  `json:"onu_id"`
	ONUSN       *string  `json:"onu_sn"`
}

type ImportResult struct {
	Success     bool `json:"success"`
	TotalRows   int  `json:"total_rows"`
	SuccessRows int  `json:"success_rows"`
	FailedRows  int  `json:"failed_rows"`
}

type customerService struct {
	custRepo repositories.CustomerRepository
	oltRepo  repositories.OLTRepository
	ponRepo  repositories.PONRepository
}

func NewCustomerService(c repositories.CustomerRepository, o repositories.OLTRepository, p repositories.PONRepository) CustomerService {
	return &customerService{c, o, p}
}

func (s *customerService) GetAllCustomers(page, pageSize int, filter repositories.CustomerFilter) ([]models.Customer, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 2000 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize
	return s.custRepo.FindAll(pageSize, offset, filter)
}

func (s *customerService) GetCustomerByID(id uint) (*models.Customer, error) {
	return s.custRepo.FindByID(id)
}

func (s *customerService) CreateCustomer(req CreateCustomerRequest) (*models.Customer, error) {
	cust := &models.Customer{
		CustomerID:      req.CustomerID,
		Name:            req.Name,
		Address:         req.Address,
		Latitude:        req.Latitude,
		Longitude:       req.Longitude,
		OLTID:           req.OLTID,
		PONID:           req.PONID,
		ONUID:           req.ONUID,
		ONUSerialNumber: req.ONUSN,
	}
	err := s.custRepo.Create(cust)
	return cust, err
}

func (s *customerService) UpdateCustomer(id uint, req UpdateCustomerRequest) (*models.Customer, error) {
	cust, err := s.custRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		cust.Name = *req.Name
	}
	if req.Address != nil {
		cust.Address = *req.Address
	}
	if req.Latitude != nil {
		cust.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		cust.Longitude = *req.Longitude
	}
	if req.OLTID != nil {
		cust.OLTID = *req.OLTID
	}
	if req.PONID != nil {
		cust.PONID = *req.PONID
	}
	if req.ONUID != nil {
		cust.ONUID = *req.ONUID
	}
	if req.ONUSN != nil {
		cust.ONUSerialNumber = *req.ONUSN
	}
	err = s.custRepo.Update(cust)
	return cust, err
}

func (s *customerService) DeleteCustomer(id uint) error {
	return s.custRepo.Delete(id)
}

func (s *customerService) ImportCSV(fileReader io.Reader) (ImportResult, error) {
	result := ImportResult{}
	content, err := io.ReadAll(fileReader)
	if err != nil {
		return result, errors.New("failed to read file content")
	}

	reader := csv.NewReader(bytes.NewReader(content))

	// Simple delimiter detection
	firstLine := ""
	if idx := bytes.IndexByte(content, '\n'); idx != -1 {
		firstLine = string(content[:idx])
	} else {
		firstLine = string(content)
	}
	if strings.Count(firstLine, ";") > strings.Count(firstLine, ",") {
		reader.Comma = ';'
	}

	// Read header
	headers, err := reader.Read()
	if err != nil {
		return result, errors.New("failed to read csv headers")
	}

	headerMap := make(map[string]int)
	for i, h := range headers {
		cleanH := strings.Trim(h, "\ufeff")
		headerMap[strings.ToLower(strings.TrimSpace(cleanH))] = i
	}

	// Required headers
	required := []string{"customer_id", "name", "address", "latitude", "longitude", "olt", "pon", "onu_id", "onu_sn"}
	for _, req := range required {
		if _, ok := headerMap[req]; !ok {
			return result, errors.New("missing required column: " + req)
		}
	}

	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.FailedRows++
			continue
		}
		result.TotalRows++

		customerID := strings.TrimSpace(row[headerMap["customer_id"]])
		name := strings.TrimSpace(row[headerMap["name"]])
		address := strings.TrimSpace(row[headerMap["address"]])
		latStr := strings.TrimSpace(row[headerMap["latitude"]])
		lngStr := strings.TrimSpace(row[headerMap["longitude"]])
		oltName := strings.TrimSpace(row[headerMap["olt"]])
		ponPortNum := strings.TrimSpace(row[headerMap["pon"]])
		onuID := strings.TrimSpace(row[headerMap["onu_id"]])
		onuSN := strings.TrimSpace(row[headerMap["onu_sn"]])

		if customerID == "" || name == "" || oltName == "" || ponPortNum == "" || onuID == "" || onuSN == "" {
			result.FailedRows++
			continue
		}

		lat, err := strconv.ParseFloat(latStr, 64)
		if err != nil {
			result.FailedRows++
			continue
		}
		lng, err := strconv.ParseFloat(lngStr, 64)
		if err != nil {
			result.FailedRows++
			continue
		}

		// Find OLT
		olt, err := s.oltRepo.FindByName(oltName)
		if err != nil {
			result.FailedRows++ // OLT not found
			continue
		}

		// Find or Create PONPort
		pon, err := s.ponRepo.FindOrCreate(olt.ID, ponPortNum)
		if err != nil {
			result.FailedRows++
			continue
		}

		// Check duplicates
		_, err = s.custRepo.FindByCustomerID(customerID)
		if err == nil {
			result.FailedRows++ // Duplicate Customer ID
			continue
		}
		_, err = s.custRepo.FindByONUSN(onuSN)
		if err == nil {
			result.FailedRows++ // Duplicate ONU SN
			continue
		}

		// Create
		cust := &models.Customer{
			CustomerID:      customerID,
			Name:            name,
			Address:         address,
			Latitude:        lat,
			Longitude:       lng,
			OLTID:           olt.ID,
			PONID:           pon.ID,
			ONUID:           onuID,
			ONUSerialNumber: onuSN,
		}
		if err := s.custRepo.Create(cust); err != nil {
			result.FailedRows++
		} else {
			result.SuccessRows++
		}
	}

	result.Success = true
	return result, nil
}
