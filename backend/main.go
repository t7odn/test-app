package main

import (
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"shift-app/handlers"
	"shift-app/models"
)

func main() {
	// Initialize store
	store := models.NewStore()

	// Add sample employees
	store.AddEmployee(&models.Employee{ID: "1", Name: "田中太郎"})
	store.AddEmployee(&models.Employee{ID: "2", Name: "佐藤花子"})
	store.AddEmployee(&models.Employee{ID: "3", Name: "鈴木一郎"})

	// Add sample shifts
	now := time.Now()
	store.AddShift(&models.Shift{
		ID:         "shift-1",
		EmployeeID: "1",
		Date:       now,
		StartTime:  "09:00",
		EndTime:    "17:00",
		Position:   "レジ",
	})

	// Initialize handlers
	shiftHandler := handlers.NewShiftHandler(store)
	employeeHandler := handlers.NewEmployeeHandler(store)

	// Setup router
	router := gin.Default()

	// CORS configuration
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Routes
	api := router.Group("/api")
	{
		// Shift routes
		api.POST("/shifts", shiftHandler.CreateShift)
		api.GET("/shifts", shiftHandler.GetShifts)
		api.GET("/shifts/:id", shiftHandler.GetShift)
		api.PUT("/shifts/:id", shiftHandler.UpdateShift)
		api.DELETE("/shifts/:id", shiftHandler.DeleteShift)

		// Employee routes
		api.POST("/employees", employeeHandler.CreateEmployee)
		api.GET("/employees", employeeHandler.GetEmployees)
		api.GET("/employees/:id", employeeHandler.GetEmployee)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Println("Starting server on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
