package controllers

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"apispider-backend/config"
	"apispider-backend/models"
)

// GetEnvironments retrieves all environments for the authenticated user
// Optionally filtered by workspace_id query parameter
func GetEnvironments(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Filter by workspace_id if provided
	workspaceID_str := c.Query("workspace_id")
	log.Printf("GetEnvironments: userID=%v, workspace_id param=%s", userID, workspaceID_str)
	if workspaceID_str != "" {
		workspaceID, err := strconv.ParseUint(workspaceID_str, 10, 64)
		if err == nil {
			_, ok := RequireWorkspaceRoles(c, uint(workspaceID))
			if !ok {
				return
			}
			var environments []models.Environment
			if err := config.DB.Where("workspace_id = ?", workspaceID).Find(&environments).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch environments"})
				return
			}
			log.Printf("GetEnvironments: Returning %d environments", len(environments))
			c.JSON(http.StatusOK, environments)
			return
		} else {
			// If not a valid uint, it might be a guest ID.
			// Guest data is local only, so we return an empty list for this filter
			c.JSON(http.StatusOK, []models.Environment{})
			return
		}
	}

	var environments []models.Environment
	if err := config.DB.
		Table("environments").
		Joins("JOIN workspace_members wm ON wm.workspace_id = environments.workspace_id AND wm.user_id = ? AND wm.deleted_at IS NULL", userID).
		Where("environments.workspace_id IS NOT NULL").
		Find(&environments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch environments"})
		return
	}

	log.Printf("GetEnvironments: Returning %d environments", len(environments))

	c.JSON(http.StatusOK, environments)
}

// GetEnvironment retrieves a specific environment by ID
func GetEnvironment(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid environment ID"})
		return
	}

	var environment models.Environment
	if err := config.DB.Where("id = ?", id).First(&environment).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Environment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch environment"})
		return
	}
	if environment.WorkspaceID == nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Environment is not assigned to a workspace"})
		return
	}
	_, ok := RequireWorkspaceRoles(c, *environment.WorkspaceID)
	if !ok {
		return
	}

	c.JSON(http.StatusOK, environment)
}

// CreateEnvironment creates a new environment
func CreateEnvironment(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var environment models.Environment
	if err := c.ShouldBindJSON(&environment); err != nil {
		log.Printf("CreateEnvironment: JSON binding error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("CreateEnvironment: Received data: %+v", environment)
	if environment.WorkspaceID == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "workspace_id is required"})
		return
	}
	_, ok := RequireWorkspaceRoles(c, *environment.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
	if !ok {
		return
	}

	environment.UserID = userID

	if err := config.DB.Create(&environment).Error; err != nil {
		log.Printf("CreateEnvironment: Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create environment", "details": err.Error()})
		return
	}

	log.Printf("CreateEnvironment: Successfully created environment with ID: %d", environment.ID)
	c.JSON(http.StatusCreated, environment)
}

// UpdateEnvironment updates an existing environment
func UpdateEnvironment(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid environment ID"})
		return
	}

	var environment models.Environment
	if err := config.DB.Where("id = ?", id).First(&environment).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Environment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch environment"})
		return
	}
	if environment.WorkspaceID == nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Environment is not assigned to a workspace"})
		return
	}
	_, ok := RequireWorkspaceRoles(c, *environment.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
	if !ok {
		return
	}

	var updateData models.Environment
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update fields
	environment.Name = updateData.Name
	environment.BaseURL = updateData.BaseURL
	environment.Variables = updateData.Variables
	environment.IsActive = updateData.IsActive

	if err := config.DB.Save(&environment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update environment"})
		return
	}

	c.JSON(http.StatusOK, environment)
}

// DeleteEnvironment deletes an environment
func DeleteEnvironment(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid environment ID"})
		return
	}

	var environment models.Environment
	if err := config.DB.Where("id = ?", id).First(&environment).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Environment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete environment"})
		return
	}
	if environment.WorkspaceID == nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Environment is not assigned to a workspace"})
		return
	}
	_, ok := RequireWorkspaceRoles(c, *environment.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
	if !ok {
		return
	}

	if err := config.DB.Where("id = ?", id).Delete(&models.Environment{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete environment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Environment deleted successfully"})
}

// SetActiveEnvironment sets an environment as active
func SetActiveEnvironment(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid environment ID"})
		return
	}

	var environment models.Environment
	if err := config.DB.Where("id = ?", id).First(&environment).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Environment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch environment"})
		return
	}
	if environment.WorkspaceID == nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Environment is not assigned to a workspace"})
		return
	}
	_, ok := RequireWorkspaceRoles(c, *environment.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
	if !ok {
		return
	}

	// Start transaction
	tx := config.DB.Begin()

	// Deactivate all environments for this workspace
	if err := tx.Model(&models.Environment{}).Where("workspace_id = ?", *environment.WorkspaceID).Update("is_active", false).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update environments"})
		return
	}

	// Activate the selected environment
	if err := tx.Model(&models.Environment{}).Where("id = ?", id).Update("is_active", true).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to set active environment"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{"message": "Environment activated successfully"})
}

// GetGlobalVariables retrieves all global variables for the authenticated user
func GetGlobalVariables(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var variables []models.GlobalVariable
	if err := config.DB.Where("user_id = ?", userID).Find(&variables).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch global variables"})
		return
	}

	c.JSON(http.StatusOK, variables)
}

// UpdateGlobalVariables updates all global variables for a user
func UpdateGlobalVariables(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var request map[string]string
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Start transaction
	tx := config.DB.Begin()

	// Delete existing global variables for this user
	if err := tx.Where("user_id = ?", userID).Delete(&models.GlobalVariable{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear global variables"})
		return
	}

	// Create new global variables
	for key, value := range request {
		globalVar := models.GlobalVariable{
			UserID: userID,
			Key:    key,
			Value:  value,
		}
		if err := tx.Create(&globalVar).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save global variables"})
			return
		}
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{"message": "Global variables updated successfully"})
}
