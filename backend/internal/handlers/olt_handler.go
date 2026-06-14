package handlers

import (
	"net/http"
	"strconv"

	"broadband-gis/internal/services"

	"github.com/gin-gonic/gin"
)

type OLTHandler struct {
	oltService services.OLTService
}

func NewOLTHandler(oltService services.OLTService) *OLTHandler {
	return &OLTHandler{oltService}
}

func (h *OLTHandler) ListOLTs(c *gin.Context) {
	olts, err := h.oltService.GetAllOLTs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch OLTs"})
		return
	}

	// Clean out password before sending to frontend
	for i := range olts {
		olts[i].PasswordEncrypted = ""
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    olts,
	})
}

func (h *OLTHandler) CreateOLT(c *gin.Context) {
	var req services.CreateOLTRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Validation failed", "errors": err.Error()})
		return
	}

	olt, err := h.oltService.CreateOLT(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	olt.PasswordEncrypted = "" // remove password from response

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "OLT created successfully",
		"data":    olt,
	})
}

func (h *OLTHandler) UpdateOLT(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ID"})
		return
	}

	var req services.UpdateOLTRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Validation failed", "errors": err.Error()})
		return
	}

	olt, err := h.oltService.UpdateOLT(uint(id), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	olt.PasswordEncrypted = "" // remove password from response

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "OLT updated successfully",
		"data":    olt,
	})
}

func (h *OLTHandler) DeleteOLT(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ID"})
		return
	}

	err = h.oltService.DeleteOLT(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to delete OLT"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "OLT deleted successfully",
	})
}

func (h *OLTHandler) TestConnection(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ID"})
		return
	}

	success, err := h.oltService.TestConnection(uint(id))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"status":  "OFFLINE",
			"message": err.Error(),
		})
		return
	}

	if success {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"status":  "CONNECTED",
		})
	}
}

func (h *OLTHandler) GetAllStats(c *gin.Context) {
	stats, err := h.oltService.GetAllOLTStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch OLT stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

func (h *OLTHandler) GetStats(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ID"})
		return
	}

	stats, err := h.oltService.GetOLTStatsByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "OLT stats not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}
