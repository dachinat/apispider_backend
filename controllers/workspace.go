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

type workspaceResponse struct {
	ID          uint                 `json:"id"`
	UserID      uint                 `json:"user_id"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Role        models.WorkspaceRole `json:"role"`
}

// GetWorkspaces retrieves all workspaces for the authenticated user
func GetWorkspaces(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := EnsureOwnerWorkspaceMemberships(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate workspace membership"})
		return
	}

	var workspaces []workspaceResponse
	if err := config.DB.
		Table("workspaces").
		Select("workspaces.id, workspaces.user_id, workspaces.name, workspaces.description, wm.role as role").
		Joins("JOIN workspace_members wm ON wm.workspace_id = workspaces.id AND wm.user_id = ? AND wm.deleted_at IS NULL", userID).
		Order("workspaces.created_at ASC").
		Find(&workspaces).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch workspaces"})
		return
	}

	c.JSON(http.StatusOK, workspaces)
}

// GetWorkspace retrieves a specific workspace by ID
func GetWorkspace(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workspace ID"})
		return
	}
	workspaceID := uint(id)

	_, ok := RequireWorkspaceRoles(c, workspaceID)
	if !ok {
		return
	}

	var workspace workspaceResponse
	if err := config.DB.
		Table("workspaces").
		Select("workspaces.id, workspaces.user_id, workspaces.name, workspaces.description, wm.role as role").
		Joins("JOIN workspace_members wm ON wm.workspace_id = workspaces.id AND wm.user_id = ? AND wm.deleted_at IS NULL", userID).
		Where("workspaces.id = ?", id).
		First(&workspace).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch workspace"})
		return
	}

	c.JSON(http.StatusOK, workspace)
}

// CreateWorkspace creates a new workspace
func CreateWorkspace(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input models.Workspace
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("CreateWorkspace: JSON binding error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := EnsureOwnerWorkspaceMemberships(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate workspace membership"})
		return
	}

	var workspace models.Workspace
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		workspace = models.Workspace{
			UserID:      userID,
			Name:        input.Name,
			Description: input.Description,
		}
		if err := tx.Create(&workspace).Error; err != nil {
			return err
		}

		member := models.WorkspaceMember{
			WorkspaceID: workspace.ID,
			UserID:      userID,
			Role:        models.WorkspaceRoleAdmin,
		}
		if err := tx.Create(&member).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		log.Printf("CreateWorkspace: Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workspace", "details": err.Error()})
		return
	}

	log.Printf("CreateWorkspace: Successfully created workspace with ID: %d", workspace.ID)
	c.JSON(http.StatusCreated, workspaceResponse{
		ID:          workspace.ID,
		UserID:      workspace.UserID,
		Name:        workspace.Name,
		Description: workspace.Description,
		Role:        models.WorkspaceRoleAdmin,
	})
}

// UpdateWorkspace updates an existing workspace
func UpdateWorkspace(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workspace ID"})
		return
	}
	workspaceID := uint(id)

	member, ok := RequireWorkspaceRoles(c, workspaceID, models.WorkspaceRoleAdmin)
	if !ok {
		return
	}

	var workspace models.Workspace
	if err := config.DB.Where("id = ?", id).First(&workspace).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch workspace"})
		return
	}

	var updateData models.Workspace
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update fields
	workspace.Name = updateData.Name
	workspace.Description = updateData.Description

	if err := config.DB.Save(&workspace).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update workspace"})
		return
	}

	c.JSON(http.StatusOK, workspaceResponse{
		ID:          workspace.ID,
		UserID:      workspace.UserID,
		Name:        workspace.Name,
		Description: workspace.Description,
		Role:        member.Role,
	})
}

// DeleteWorkspace deletes a workspace
func DeleteWorkspace(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workspace ID"})
		return
	}
	workspaceID := uint(id)

	_, ok := RequireWorkspaceRoles(c, workspaceID, models.WorkspaceRoleAdmin)
	if !ok {
		return
	}

	// Check workspace exists and that caller is the owner
	var workspace models.Workspace
	if err := config.DB.Where("id = ?", id).First(&workspace).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch workspace"})
		return
	}
	if workspace.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only the workspace owner can delete the workspace"})
		return
	}

	// Check if this is the user's only workspace membership
	var membershipCount int64
	config.DB.Model(&models.WorkspaceMember{}).Where("user_id = ?", userID).Count(&membershipCount)
	if membershipCount <= 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot delete your only workspace"})
		return
	}

	// Use transaction to ensure all related data is soft deleted together
	err = config.DB.Transaction(func(tx *gorm.DB) error {
		// Soft delete all environments associated with this workspace
		if err := tx.Where("workspace_id = ?", id).Delete(&models.Environment{}).Error; err != nil {
			return err
		}

		// Soft delete all collections associated with this workspace
		// First, get all collections to delete their requests
		var collections []models.Collection
		if err := tx.Where("workspace_id = ?", id).Find(&collections).Error; err != nil {
			return err
		}

		// Soft delete all requests in those collections
		for _, collection := range collections {
			if err := tx.Where("collection_id = ?", collection.ID).Delete(&models.Request{}).Error; err != nil {
				return err
			}
		}

		// Now soft delete the collections
		if err := tx.Where("workspace_id = ?", id).Delete(&models.Collection{}).Error; err != nil {
			return err
		}

		// Soft delete all history entries associated with this workspace
		if err := tx.Where("workspace_id = ?", id).Delete(&models.History{}).Error; err != nil {
			return err
		}

		// Delete invitations for this workspace
		if err := tx.Where("workspace_id = ?", id).Delete(&models.WorkspaceInvitation{}).Error; err != nil {
			return err
		}

		// Delete memberships for this workspace
		if err := tx.Where("workspace_id = ?", id).Delete(&models.WorkspaceMember{}).Error; err != nil {
			return err
		}

		// Finally, soft delete the workspace itself
		if err := tx.Delete(&workspace).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		log.Printf("DeleteWorkspace: Transaction error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete workspace and associated data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Workspace deleted successfully"})
}
