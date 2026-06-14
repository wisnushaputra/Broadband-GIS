package handlers

import (
	"net/http"
	"strconv"

	"broadband-gis/internal/services"

	"github.com/gin-gonic/gin"
)

type PONHandler struct {
	ponService services.PONService
}

func NewPONHandler(ponService services.PONService) *PONHandler {
	return &PONHandler{ponService}
}

func (h *PONHandler) GetAllStats(c *gin.Context) {
	stats, err := h.ponService.GetAllPONStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch PON stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

func (h *PONHandler) GetStats(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ID"})
		return
	}

	stats, err := h.ponService.GetPONStatsByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "PON stats not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}
