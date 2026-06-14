package handlers

import (
	"net/http"

	"broadband-gis/internal/services"

	"github.com/gin-gonic/gin"
)

type MapHandler struct {
	service services.MapService
}

func NewMapHandler(service services.MapService) *MapHandler {
	return &MapHandler{service}
}

func (h *MapHandler) GetCustomers(c *gin.Context) {
	status := c.Query("status")
	oltID := c.Query("olt_id")
	ponID := c.Query("pon_id")

	customers, err := h.service.GetCustomers(status, oltID, ponID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch map customers"})
		return
	}

	c.JSON(http.StatusOK, customers) // Array as per API_SPEC.md
}

func (h *MapHandler) GetCustomerDetail(c *gin.Context) {
	customerID := c.Param("customer_id")
	if customerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Customer ID is required"})
		return
	}

	customer, err := h.service.GetCustomerDetail(customerID)
	if err != nil || customer == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Customer not found"})
		return
	}

	c.JSON(http.StatusOK, customer) // Object as per API_SPEC.md
}
