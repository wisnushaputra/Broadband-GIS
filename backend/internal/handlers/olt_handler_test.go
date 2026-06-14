package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"broadband-gis/internal/handlers"
	"broadband-gis/internal/models"
	"broadband-gis/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type mockOLTService struct {
	olts []models.OLTDevice
}

func (m *mockOLTService) GetAllOLTs() ([]models.OLTDevice, error) {
	return m.olts, nil
}

func (m *mockOLTService) GetOLTByID(id uint) (*models.OLTDevice, error) {
	for _, o := range m.olts {
		if o.ID == id {
			return &o, nil
		}
	}
	return nil, nil
}

func (m *mockOLTService) CreateOLT(req services.CreateOLTRequest) (*models.OLTDevice, error) {
	o := &models.OLTDevice{
		Name:      req.Name,
		Vendor:    req.Vendor,
		IPAddress: req.IPAddress,
	}
	o.ID = 1
	m.olts = append(m.olts, *o)
	return o, nil
}

func (m *mockOLTService) UpdateOLT(id uint, req services.UpdateOLTRequest) (*models.OLTDevice, error) {
	return nil, nil
}

func (m *mockOLTService) DeleteOLT(id uint) error {
	return nil
}

func (m *mockOLTService) TestConnection(id uint) (bool, error) {
	return true, nil
}

func (m *mockOLTService) GetAllOLTStats() ([]models.OLTStats, error) {
	return nil, nil
}

func (m *mockOLTService) GetOLTStatsByID(id uint) (*models.OLTStats, error) {
	return nil, nil
}

func setupOLTRouter(mockSvc services.OLTService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	h := handlers.NewOLTHandler(mockSvc)
	r.GET("/olts", h.ListOLTs)
	r.POST("/olts", h.CreateOLT)
	return r
}

func TestListOLTs(t *testing.T) {
	mockSvc := &mockOLTService{
		olts: []models.OLTDevice{
			{Name: "OLT-A", Vendor: "ZTE", IPAddress: "192.168.1.1"},
		},
	}
	r := setupOLTRouter(mockSvc)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/olts", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
}

func TestCreateOLT(t *testing.T) {
	mockSvc := &mockOLTService{}
	r := setupOLTRouter(mockSvc)

	body := services.CreateOLTRequest{
		Name:      "OLT-B",
		Vendor:    "ZTE",
		IPAddress: "10.0.0.1",
		Username:  "admin",
		Password:  "admin",
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/olts", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	
	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.True(t, response["success"].(bool))
}
