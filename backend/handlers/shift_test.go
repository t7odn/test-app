package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"shift-app/models"
)

func setupTestRouter() (*gin.Engine, *models.Store) {
	gin.SetMode(gin.TestMode)
	store := models.NewStore()
	router := gin.Default()

	shiftHandler := NewShiftHandler(store)

	router.POST("/shifts", shiftHandler.CreateShift)
	router.GET("/shifts", shiftHandler.GetShifts)
	router.GET("/shifts/:id", shiftHandler.GetShift)
	router.PUT("/shifts/:id", shiftHandler.UpdateShift)
	router.DELETE("/shifts/:id", shiftHandler.DeleteShift)

	return router, store
}

func TestCreateShift(t *testing.T) {
	router, _ := setupTestRouter()

	payload := map[string]string{
		"employee_id": "emp-1",
		"date":        "2025-11-05",
		"start_time":  "09:00",
		"end_time":    "17:00",
		"position":    "レジ",
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "/shifts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var response models.Shift
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.EmployeeID != "emp-1" {
		t.Errorf("expected EmployeeID emp-1, got %s", response.EmployeeID)
	}
}

func TestGetShifts(t *testing.T) {
	router, store := setupTestRouter()

	// Add test data
	store.AddShift(&models.Shift{
		ID:         "test-1",
		EmployeeID: "emp-1",
		Date:       time.Now(),
		StartTime:  "09:00",
		EndTime:    "17:00",
		Position:   "レジ",
	})

	req, _ := http.NewRequest("GET", "/shifts", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response []models.Shift
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 1 {
		t.Errorf("expected 1 shift, got %d", len(response))
	}
}

func TestGetShift(t *testing.T) {
	router, store := setupTestRouter()

	store.AddShift(&models.Shift{
		ID:         "test-1",
		EmployeeID: "emp-1",
		Date:       time.Now(),
		StartTime:  "09:00",
		EndTime:    "17:00",
		Position:   "レジ",
	})

	req, _ := http.NewRequest("GET", "/shifts/test-1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestGetShiftNotFound(t *testing.T) {
	router, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/shifts/non-existent", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestDeleteShift(t *testing.T) {
	router, store := setupTestRouter()

	store.AddShift(&models.Shift{
		ID:         "test-1",
		EmployeeID: "emp-1",
		Date:       time.Now(),
		StartTime:  "09:00",
		EndTime:    "17:00",
		Position:   "レジ",
	})

	req, _ := http.NewRequest("DELETE", "/shifts/test-1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Verify deletion
	_, err := store.GetShift("test-1")
	if err != models.ErrShiftNotFound {
		t.Error("shift should have been deleted")
	}
}
