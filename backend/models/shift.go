package models

import "time"

// Employee represents an employee who can be assigned shifts
type Employee struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Shift represents a work shift
type Shift struct {
	ID         string    `json:"id"`
	EmployeeID string    `json:"employee_id"`
	Date       time.Time `json:"date"`
	StartTime  string    `json:"start_time"`
	EndTime    string    `json:"end_time"`
	Position   string    `json:"position"`
}

// ShiftRequest represents a request to create a new shift
type ShiftRequest struct {
	EmployeeID string `json:"employee_id" binding:"required"`
	Date       string `json:"date" binding:"required"`
	StartTime  string `json:"start_time" binding:"required"`
	EndTime    string `json:"end_time" binding:"required"`
	Position   string `json:"position" binding:"required"`
}
