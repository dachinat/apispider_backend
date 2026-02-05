package main

import (
	"apispider-backend/config"
	"apispider-backend/controllers"
	"apispider-backend/middleware"
	"apispider-backend/models"
	"apispider-backend/routes"
	"apispider-backend/services"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load config
	config.LoadConfig()

	// Connect to database
	config.ConnectDatabase()
	if err := config.DB.Exec("ALTER TABLE IF EXISTS workspace_members DROP COLUMN IF EXISTS is_default").Error; err != nil {
		log.Printf("Failed to drop legacy column workspace_members.is_default: %v", err)
	}
	if err := config.DB.Exec("ALTER TABLE IF EXISTS workspaces DROP COLUMN IF EXISTS is_default").Error; err != nil {
		log.Printf("Failed to drop legacy column workspaces.is_default: %v", err)
	}

	// Auto migrate database
	if err := config.DB.AutoMigrate(
		&models.User{},
		&models.Workspace{},
		&models.WorkspaceMember{},
		&models.WorkspaceInvitation{},
		&models.Collection{},
		&models.Request{},
		&models.History{},
		&models.Environment{},
		&models.GlobalVariable{},
		&models.MockServer{},
		&models.MockEndpoint{},
		&models.APIDoc{},
	); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	log.Println("Database migrated successfully")

	// Initialize email service
	if err := services.InitEmailService(); err != nil {
		log.Printf("Warning: Failed to initialize email service: %v", err)
		log.Println("Emails will be logged to console instead of being sent")
	}

	// Set Gin mode
	gin.SetMode(config.AppConfig.GinMode)

	// Create Gin router with custom logging
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.LoggerMiddleware())

	// Setup routes
	routes.SetupRoutes(r)

	// Start cleanup job for old history entries (runs daily at 2 AM)
	go startHistoryCleanupJob()

	// Start server
	log.Printf("Server starting on :%s", config.AppConfig.Port)
	if err := r.Run(":" + config.AppConfig.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// startHistoryCleanupJob runs a daily job to clean up old history entries
func startHistoryCleanupJob() {
	// Calculate time until next 2 AM
	now := time.Now()
	next2AM := time.Date(now.Year(), now.Month(), now.Day(), 2, 0, 0, 0, now.Location())
	if now.After(next2AM) {
		// If it's already past 2 AM today, schedule for tomorrow
		next2AM = next2AM.Add(24 * time.Hour)
	}

	// Wait until first execution
	time.Sleep(time.Until(next2AM))

	// Run cleanup immediately
	log.Println("Running history cleanup job...")
	controllers.CleanupOldHistory()
	log.Println("History cleanup completed")

	// Then run every 24 hours
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		log.Println("Running history cleanup job...")
		controllers.CleanupOldHistory()
		log.Println("History cleanup completed")
	}
}
