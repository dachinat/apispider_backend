package controllers

import (
	"apispider-backend/config"
	"apispider-backend/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetCollections(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Filter by workspace_id if provided
	workspaceIDStr := c.Query("workspace_id")
	if workspaceIDStr != "" {
		workspaceID64, err := strconv.ParseUint(workspaceIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusOK, []models.Collection{})
			return
		}
		workspaceID := uint(workspaceID64)

		_, ok := RequireWorkspaceRoles(c, workspaceID)
		if !ok {
			return
		}

		var collections []models.Collection
		if err := config.DB.Where("workspace_id = ?", workspaceID).Find(&collections).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch collections: " + err.Error()})
			return
		}

		// Get request counts for each collection
		type CollectionWithCount struct {
			models.Collection
			RequestCount int64 `json:"request_count"`
		}
		var result []CollectionWithCount
		for _, col := range collections {
			var count int64
			config.DB.Model(&models.Request{}).Where("collection_id = ?", col.ID).Count(&count)
			result = append(result, CollectionWithCount{
				Collection:   col,
				RequestCount: count,
			})
		}
		c.JSON(http.StatusOK, result)
		return
	}

	// No workspace_id filter: return collections from all workspaces the user is a member of
	var collections []models.Collection
	if err := config.DB.
		Table("collections").
		Joins("JOIN workspace_members wm ON wm.workspace_id = collections.workspace_id AND wm.user_id = ? AND wm.deleted_at IS NULL", userID).
		Where("collections.workspace_id IS NOT NULL").
		Find(&collections).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch collections: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, collections)
}

func GetCollection(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var collection models.Collection
	if err := config.DB.Where("id = ?", id).First(&collection).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Collection not found"})
		return
	}
	if collection.WorkspaceID == nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Collection is not assigned to a workspace"})
		return
	}
	_, ok := RequireWorkspaceRoles(c, *collection.WorkspaceID)
	if !ok {
		return
	}
	if err := config.DB.Preload("Requests").First(&collection, collection.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch collection"})
		return
	}

	c.JSON(http.StatusOK, collection)
}

func CreateCollection(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Use CollectionInput instead of Collection
	var input models.CollectionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.WorkspaceID == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "workspace_id is required"})
		return
	}
	_, ok := RequireWorkspaceRoles(c, *input.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
	if !ok {
		return
	}

	// Create the actual collection with workspace_id
	collection := models.Collection{
		UserID:      userID,
		Name:        input.Name,
		Description: input.Description,
		WorkspaceID: input.WorkspaceID,
	}

	if err := config.DB.Create(&collection).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create collection"})
		return
	}

	c.JSON(http.StatusCreated, collection)
}

func UpdateCollection(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var collection models.Collection
	if err := config.DB.Where("id = ?", id).First(&collection).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Collection not found"})
		return
	}
	if collection.WorkspaceID == nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Collection is not assigned to a workspace"})
		return
	}
	_, ok := RequireWorkspaceRoles(c, *collection.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
	if !ok {
		return
	}

	// Use CollectionInput instead of Collection
	var input models.CollectionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	collection.Name = input.Name
	collection.Description = input.Description

	if err := config.DB.Save(&collection).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update collection"})
		return
	}

	c.JSON(http.StatusOK, collection)
}

func DeleteCollection(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var collection models.Collection
	if err := config.DB.Where("id = ?", id).First(&collection).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Collection not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete collection"})
		return
	}
	if collection.WorkspaceID == nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Collection is not assigned to a workspace"})
		return
	}
	_, ok := RequireWorkspaceRoles(c, *collection.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
	if !ok {
		return
	}

	result := config.DB.Where("id = ?", id).Delete(&models.Collection{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete collection"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Collection not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Collection deleted"})
}
