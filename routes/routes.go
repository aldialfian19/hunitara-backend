package routes

import (
	"hunitara-backend/controllers"
	"hunitara-backend/middleware"
	"hunitara-backend/repositories"
	"hunitara-backend/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	// Apply global middleware
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.ErrorHandler())
	router.Use(middleware.Logger())

	// Initialize repository, service, and controllers
	unitRepo := repositories.NewUnitRepository(db)
	unitService := services.NewUnitService(unitRepo)
	unitController := controllers.NewUnitController(unitService)
	healthController := controllers.NewHealthController()

	// Health check endpoint
	router.GET("/health", healthController.HealthCheck)

	// API routes group
	api := router.Group("/api")
	{
		// Unit routes
		units := api.Group("/units")
		{
			units.GET("", unitController.GetAllUnits)
			units.GET("/:id", unitController.GetUnitByID)
			units.PUT("/:id/status", unitController.UpdateUnitStatus)
			units.PUT("/:id/residents/:slot", unitController.SaveResident)
			units.DELETE("/:id/residents/:slot", unitController.DeleteResident)
		}
	}
}