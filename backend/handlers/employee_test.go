package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"shift-app/models"
)

func setupEmployeeTestRouter() (*gin.Engine, *models.Store) {
	gin.SetMode(gin.TestMode)
	store := models.NewStore()
	router := gin.Default()

	employeeHandler := NewEmployeeHandler(store)

	router.POST("/employees", employeeHandler.CreateEmployee)
	router.GET("/employees", employeeHandler.GetEmployees)
	router.GET("/employees/:id", employeeHandler.GetEmployee)

	return router, store
}

func TestCreateEmployee(t *testing.T) {
	router, _ := setupEmployeeTestRouter()

	payload := map[string]string{
		"name": "田中太郎",
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "/employees", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var response models.Employee
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Name != "田中太郎" {
		t.Errorf("expected Name 田中太郎, got %s", response.Name)
	}
}

func TestGetEmployees(t *testing.T) {
	router, store := setupEmployeeTestRouter()

	store.AddEmployee(&models.Employee{ID: "1", Name: "田中太郎"})
	store.AddEmployee(&models.Employee{ID: "2", Name: "佐藤花子"})

	req, _ := http.NewRequest("GET", "/employees", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response []models.Employee
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 2 {
		t.Errorf("expected 2 employees, got %d", len(response))
	}
}

func TestGetEmployee(t *testing.T) {
	router, store := setupEmployeeTestRouter()

	store.AddEmployee(&models.Employee{ID: "test-1", Name: "田中太郎"})

	req, _ := http.NewRequest("GET", "/employees/test-1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response models.Employee
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Name != "田中太郎" {
		t.Errorf("expected Name 田中太郎, got %s", response.Name)
	}
}

func TestGetEmployeeNotFound(t *testing.T) {
	router, _ := setupEmployeeTestRouter()

	req, _ := http.NewRequest("GET", "/employees/non-existent", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}
