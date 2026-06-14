package handlers

import (
	"net/http"

	"broadband-gis/internal/services"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	service services.DashboardService
}

func NewDashboardHandler(service services.DashboardService) *DashboardHandler {
	return &DashboardHandler{service}
}

func (h *DashboardHandler) GetSummary(c *gin.Context) {
	summary, err := h.service.GetSummary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch dashboard summary"})
		return
	}

	c.JSON(http.StatusOK, summary) // Returning flat object as per API_SPEC.md
}

func (h *DashboardHandler) GetRecentEvents(c *gin.Context) {
	events, err := h.service.GetRecentEvents(10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch recent events"})
		return
	}

	c.JSON(http.StatusOK, events) // Returning array as per API_SPEC.md
}
