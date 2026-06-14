package handlers_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"broadband-gis/internal/handlers"
	"broadband-gis/internal/models"
	"broadband-gis/internal/repositories"
	"broadband-gis/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type mockCustomerService struct {
	customers []models.Customer
}

func (m *mockCustomerService) GetAllCustomers(page, pageSize int, filter repositories.CustomerFilter) ([]models.Customer, int64, error) {
	return m.customers, int64(len(m.customers)), nil
}

func (m *mockCustomerService) GetCustomerByID(id uint) (*models.Customer, error) {
	for _, c := range m.customers {
		if c.ID == id {
			return &c, nil
		}
	}
	return nil, errors.New("not found")
}

func (m *mockCustomerService) CreateCustomer(req services.CreateCustomerRequest) (*models.Customer, error) {
	c := &models.Customer{
		CustomerID: req.CustomerID,
		Name:       req.Name,
	}
	c.ID = 1
	m.customers = append(m.customers, *c)
	return c, nil
}

func (m *mockCustomerService) UpdateCustomer(id uint, req services.UpdateCustomerRequest) (*models.Customer, error) {
	return nil, nil
}

func (m *mockCustomerService) DeleteCustomer(id uint) error {
	return nil
}

func (m *mockCustomerService) ImportCSV(fileReader io.Reader) (services.ImportResult, error) {
	return services.ImportResult{Success: true}, nil
}

func setupCustomerRouter(mockSvc services.CustomerService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	h := handlers.NewCustomerHandler(mockSvc)
	r.GET("/customers", h.ListCustomers)
	r.GET("/customers/:id", h.GetCustomer)
	r.POST("/customers", h.CreateCustomer)
	return r
}

func TestListCustomers(t *testing.T) {
	mockSvc := &mockCustomerService{
		customers: []models.Customer{
			{CustomerID: "CUST001", Name: "John Doe"},
		},
	}
	r := setupCustomerRouter(mockSvc)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/customers", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
}

func TestCreateCustomer(t *testing.T) {
	mockSvc := &mockCustomerService{}
	r := setupCustomerRouter(mockSvc)

	body := services.CreateCustomerRequest{
		CustomerID: "CUST002",
		Name:       "Jane Doe",
		OLTID:      1,
		PONID:      1,
		ONUID:      "1",
		ONUSN:      "ZTEGC1234567",
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/customers", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	
	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.True(t, response["success"].(bool))
}
