package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"shift-app/models"
)

// ShiftHandler handles shift-related HTTP requests
type ShiftHandler struct {
	store *models.Store
}

// NewShiftHandler creates a new ShiftHandler
func NewShiftHandler(store *models.Store) *ShiftHandler {
	return &ShiftHandler{store: store}
}

// CreateShift handles POST /shifts
func (h *ShiftHandler) CreateShift(c *gin.Context) {
	var req models.ShiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse date
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}

	shift := &models.Shift{
		ID:         uuid.New().String(),
		EmployeeID: req.EmployeeID,
		Date:       date,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Position:   req.Position,
	}

	h.store.AddShift(shift)
	c.JSON(http.StatusCreated, shift)
}

// GetShifts handles GET /shifts
func (h *ShiftHandler) GetShifts(c *gin.Context) {
	shifts := h.store.GetAllShifts()
	c.JSON(http.StatusOK, shifts)
}

// GetShift handles GET /shifts/:id
func (h *ShiftHandler) GetShift(c *gin.Context) {
	id := c.Param("id")
	shift, err := h.store.GetShift(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, shift)
}

// UpdateShift handles PUT /shifts/:id
func (h *ShiftHandler) UpdateShift(c *gin.Context) {
	id := c.Param("id")

	var req models.ShiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse date
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}

	shift := &models.Shift{
		ID:         id,
		EmployeeID: req.EmployeeID,
		Date:       date,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Position:   req.Position,
	}

	if err := h.store.UpdateShift(shift); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, shift)
}

// DeleteShift handles DELETE /shifts/:id
func (h *ShiftHandler) DeleteShift(c *gin.Context) {
	id := c.Param("id")
	if err := h.store.DeleteShift(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "shift deleted"})
}
