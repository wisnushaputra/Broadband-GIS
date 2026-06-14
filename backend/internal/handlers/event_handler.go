package handlers

import (
	"net/http"
	"strconv"

	"broadband-gis/internal/repositories"
	"broadband-gis/internal/services"

	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	service services.EventLogService
}

func NewEventHandler(service services.EventLogService) *EventHandler {
	return &EventHandler{service}
}

func (h *EventHandler) ListEvents(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	status := c.Query("status")
	customerID := c.Query("customer_id")
	dateFrom := c.Query("date_from")
	dateTo := c.Query("date_to")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	filter := repositories.EventFilter{
		Limit:      limit,
		Offset:     offset,
		Status:     status,
		CustomerID: customerID,
		DateFrom:   dateFrom,
		DateTo:     dateTo,
	}

	events, total, err := h.service.GetEvents(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch events"})
		return
	}

	if events == nil {
		events = []repositories.EventLogResponse{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  events,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *EventHandler) GetEventDetail(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid event ID"})
		return
	}

	event, err := h.service.GetEventByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Event not found"})
		return
	}

	c.JSON(http.StatusOK, event)
}
