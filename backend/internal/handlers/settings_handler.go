package handlers

import (
	"net/http"

	"broadband-gis/internal/services"

	"github.com/gin-gonic/gin"
)

type SettingsHandler struct {
	service services.SettingsService
}

func NewSettingsHandler(service services.SettingsService) *SettingsHandler {
	return &SettingsHandler{service}
}

func (h *SettingsHandler) GetSettings(c *gin.Context) {
	settings, err := h.service.GetSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to retrieve settings"})
		return
	}

	c.JSON(http.StatusOK, settings)
}

func (h *SettingsHandler) UpdateSettings(c *gin.Context) {
	var req services.SettingsData
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid request body"})
		return
	}

	// Basic validation
	if req.PollingInterval < 5 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Polling interval must be at least 5 seconds"})
		return
	}
	if req.MassOutageThreshold < 1 || req.MassOutageThreshold > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Outage threshold must be between 1 and 100"})
		return
	}
	if req.EventRetentionDays < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Retention days must be at least 1"})
		return
	}

	if err := h.service.UpdateSettings(&req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to update settings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Settings updated successfully"})
}
