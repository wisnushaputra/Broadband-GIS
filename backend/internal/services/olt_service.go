package services

import (
	"errors"
	"fmt"
	"net"
	"time"

	"broadband-gis/internal/models"
	"broadband-gis/internal/repositories"
	"broadband-gis/internal/utils"
)

type OLTService interface {
	GetAllOLTs() ([]models.OLTDevice, error)
	GetOLTByID(id uint) (*models.OLTDevice, error)
	CreateOLT(req CreateOLTRequest) (*models.OLTDevice, error)
	UpdateOLT(id uint, req UpdateOLTRequest) (*models.OLTDevice, error)
	DeleteOLT(id uint) error
	TestConnection(id uint) (bool, error)
	
	// Monitoring
	GetAllOLTStats() ([]models.OLTStats, error)
	GetOLTStatsByID(id uint) (*models.OLTStats, error)
}

type CreateOLTRequest struct {
	Name      string `json:"name" binding:"required"`
	Vendor    string `json:"vendor" binding:"required"`
	IPAddress string `json:"ip_address" binding:"required"`
	Port      int    `json:"port"`
	Username  string `json:"username" binding:"required"`
	Password  string `json:"password" binding:"required"`
}

type UpdateOLTRequest struct {
	Name      *string `json:"name"`
	Vendor    *string `json:"vendor"`
	IPAddress *string `json:"ip_address"`
	Port      *int    `json:"port"`
	Username  *string `json:"username"`
	Password  *string `json:"password"`
}

type oltService struct {
	oltRepo repositories.OLTRepository
}

func NewOLTService(oltRepo repositories.OLTRepository) OLTService {
	return &oltService{oltRepo}
}

func (s *oltService) GetAllOLTs() ([]models.OLTDevice, error) {
	return s.oltRepo.FindAll()
}

func (s *oltService) GetOLTByID(id uint) (*models.OLTDevice, error) {
	return s.oltRepo.FindByID(id)
}

func (s *oltService) CreateOLT(req CreateOLTRequest) (*models.OLTDevice, error) {
	if net.ParseIP(req.IPAddress) == nil {
		return nil, errors.New("invalid IP address format")
	}

	if len(req.Password) < 3 {
		return nil, errors.New("credential password too short")
	}

	encryptedPassword, err := utils.Encrypt(req.Password)
	if err != nil {
		return nil, errors.New("failed to encrypt password")
	}

	port := req.Port
	if port <= 0 {
		port = 22 // Default SSH port
	}

	olt := &models.OLTDevice{
		Name:              req.Name,
		Vendor:            req.Vendor,
		IPAddress:         req.IPAddress,
		Port:              port,
		Username:          req.Username,
		PasswordEncrypted: encryptedPassword,
		IsActive:          true, // Active by default so scheduler will poll
	}

	err = s.oltRepo.Create(olt)
	if err != nil {
		return nil, err
	}

	return olt, nil
}

func (s *oltService) UpdateOLT(id uint, req UpdateOLTRequest) (*models.OLTDevice, error) {
	olt, err := s.oltRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("OLT not found")
	}

	if req.Name != nil {
		olt.Name = *req.Name
	}
	if req.Vendor != nil {
		olt.Vendor = *req.Vendor
	}
	if req.IPAddress != nil {
		if net.ParseIP(*req.IPAddress) == nil {
			return nil, errors.New("invalid IP address format")
		}
		olt.IPAddress = *req.IPAddress
	}
	if req.Port != nil && *req.Port > 0 {
		olt.Port = *req.Port
	}
	if req.Username != nil {
		olt.Username = *req.Username
	}
	if req.Password != nil && *req.Password != "" {
		if len(*req.Password) < 3 {
			return nil, errors.New("credential password too short")
		}
		encryptedPassword, err := utils.Encrypt(*req.Password)
		if err != nil {
			return nil, errors.New("failed to encrypt password")
		}
		olt.PasswordEncrypted = encryptedPassword
	}

	err = s.oltRepo.Update(olt)
	if err != nil {
		return nil, err
	}

	return olt, nil
}

func (s *oltService) DeleteOLT(id uint) error {
	return s.oltRepo.Delete(id)
}

func (s *oltService) TestConnection(id uint) (bool, error) {
	olt, err := s.oltRepo.FindByID(id)
	if err != nil {
		return false, errors.New("OLT not found")
	}

	// MVP: Test connection via simple TCP dial to port 22
	address := fmt.Sprintf("%s:%d", olt.IPAddress, olt.Port)
	conn, err := net.DialTimeout("tcp", address, 3*time.Second)
	if err != nil {
		olt.IsActive = false
		s.oltRepo.Update(olt)
		return false, fmt.Errorf("failed to reach OLT on port %d: %v", olt.Port, err)
	}
	conn.Close()

	// Update status to connected
	olt.IsActive = true
	olt.LastConnectedAt = time.Now()
	s.oltRepo.Update(olt)

	return true, nil
}

func (s *oltService) GetAllOLTStats() ([]models.OLTStats, error) {
	return s.oltRepo.GetAllStats()
}

func (s *oltService) GetOLTStatsByID(id uint) (*models.OLTStats, error) {
	return s.oltRepo.GetStatsByID(id)
}
