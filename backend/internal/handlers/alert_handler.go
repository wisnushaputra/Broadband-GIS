package handlers

import (
	"net/http"
	"strconv"

	"broadband-gis/internal/repositories"
	"broadband-gis/internal/services"

	"github.com/gin-gonic/gin"
)

type AlertHandler struct {
	alertService services.AlertService
}

func NewAlertHandler(service services.AlertService) *AlertHandler {
	return &AlertHandler{
		alertService: service,
	}
}

func (h *AlertHandler) GetActiveAlerts(c *gin.Context) {
	alerts, err := h.alertService.GetActiveAlerts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to retrieve active alerts", "error": err.Error()})
		return
	}

	if alerts == nil {
		alerts = []repositories.AlertResponse{} // ensures it returns [] instead of null
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": alerts})
}

func (h *AlertHandler) GetAllAlerts(c *gin.Context) {
	status := c.Query("status")
	alerts, err := h.alertService.GetAllAlerts(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to retrieve alerts", "error": err.Error()})
		return
	}

	if alerts == nil {
		alerts = []repositories.AlertResponse{} // ensures it returns [] instead of null
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": alerts})
}

func (h *AlertHandler) GetAlertByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid alert ID"})
		return
	}

	alert, err := h.alertService.GetAlertByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Alert not found", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, alert)
}
