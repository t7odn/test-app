package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"shift-app/models"
)

// EmployeeHandler handles employee-related HTTP requests
type EmployeeHandler struct {
	store *models.Store
}

// NewEmployeeHandler creates a new EmployeeHandler
func NewEmployeeHandler(store *models.Store) *EmployeeHandler {
	return &EmployeeHandler{store: store}
}

// CreateEmployee handles POST /employees
func (h *EmployeeHandler) CreateEmployee(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	employee := &models.Employee{
		ID:   uuid.New().String(),
		Name: req.Name,
	}

	h.store.AddEmployee(employee)
	c.JSON(http.StatusCreated, employee)
}

// GetEmployees handles GET /employees
func (h *EmployeeHandler) GetEmployees(c *gin.Context) {
	employees := h.store.GetAllEmployees()
	c.JSON(http.StatusOK, employees)
}

// GetEmployee handles GET /employees/:id
func (h *EmployeeHandler) GetEmployee(c *gin.Context) {
	id := c.Param("id")
	employee, err := h.store.GetEmployee(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, employee)
}
