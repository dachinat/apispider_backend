package controllers

import (
	"log"
	"apispider-backend/config"
	"apispider-backend/models"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// GetHistory retrieves paginated history entries for the authenticated user
func GetHistory(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Query parameters
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	method := c.Query("method")
	status := c.Query("status")
	search := c.Query("search")

	// Limit max to 100
	if limit > 100 {
		limit = 100
	}

	// Build query
	query := config.DB.Where("user_id = ?", userID)

	// Filter by workspace_id if provided
	workspaceIDStr := c.Query("workspace_id")
	log.Printf("GetHistory: userID=%v, workspace_id param=%s", userID, workspaceIDStr)
	if workspaceIDStr != "" {
		workspaceID64, err := strconv.ParseUint(workspaceIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{"data": []models.History{}, "total": 0, "limit": limit, "offset": offset})
			return
		}
		workspaceID := uint(workspaceID64)
		_, ok := RequireWorkspaceRoles(c, workspaceID)
		if !ok {
			return
		}
		query = query.Where("workspace_id = ?", workspaceID)
	} else {
		// Only show history for workspaces the user is currently a member of
		query = query.Joins("JOIN workspace_members wm ON wm.workspace_id = histories.workspace_id AND wm.user_id = ? AND wm.deleted_at IS NULL", userID)
		query = query.Where("histories.workspace_id IS NOT NULL")
	}

	// Apply filters
	if method != "" {
		query = query.Where("method = ?", method)
	}
	if status != "" {
		statusCode, _ := strconv.Atoi(status)
		query = query.Where("status = ?", statusCode)
	}
	if search != "" {
		query = query.Where("url ILIKE ?", "%"+search+"%")
	}

	// Get total count
	var total int64
	query.Model(&models.History{}).Count(&total)
	log.Printf("GetHistory: Found %d total history entries", total)

	// Get history entries
	var history []models.History
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&history).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch history"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   history,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GetHistoryByID retrieves a single history entry
func GetHistoryByID(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var history models.History
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&history).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "History entry not found"})
		return
	}
	if history.WorkspaceID != nil {
		_, ok := RequireWorkspaceRoles(c, *history.WorkspaceID)
		if !ok {
			return
		}
	}

	c.JSON(http.StatusOK, history)
}

// CreateHistory creates a new history entry
func CreateHistory(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input models.HistoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.WorkspaceID != nil {
		_, ok := RequireWorkspaceRoles(c, *input.WorkspaceID)
		if !ok {
			return
		}
	}

	// Debug: Log what we received
	fmt.Printf("CreateHistory received - Status: %d, ResponseBodyLen: %d, ResponseTimeLen: %d, ResponseSizeLen: %d\n",
		input.Status, len(input.ResponseBody), input.ResponseTime, input.ResponseSize)

	// Determine request type from method if not provided
	requestType := input.RequestType
	if requestType == "" {
		if input.Method == "WEBSOCKET" {
			requestType = "websocket"
		} else {
			requestType = "http"
		}
	}

	history := models.History{
		UserID:          userID,
		WorkspaceID:     input.WorkspaceID,
		RequestType:     requestType,
		Method:          input.Method,
		URL:             input.URL,
		Headers:         input.Headers,
		Params:          input.Params,
		AuthType:        input.AuthType,
		AuthData:        input.AuthData,
		BodyType:        input.BodyType,
		BodyMeta:        input.BodyMeta,
		Body:            input.Body,
		Status:          input.Status,
		StatusText:      input.StatusText,
		ResponseHeaders: input.ResponseHeaders,
		ResponseCookies: input.ResponseCookies,
		ResponseBody:    input.ResponseBody,
		ResponseTime:    input.ResponseTime,
		ResponseSize:    input.ResponseSize,
		Error:           input.Error,
	}

	if err := config.DB.Create(&history).Error; err != nil {
		// Log the actual error for debugging
		fmt.Println(history.Method)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create history entry", "details": err.Error()})
		return
	}

	// After creating, enforce the limit of 50 entries per user
	go enforceHistoryLimit(userID)

	c.JSON(http.StatusCreated, history)
}

// DeleteHistory deletes a single history entry
func DeleteHistory(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var history models.History
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&history).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "History entry not found"})
		return
	}
	if history.WorkspaceID != nil {
		_, ok := RequireWorkspaceRoles(c, *history.WorkspaceID)
		if !ok {
			return
		}
	}

	result := config.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.History{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete history entry"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "History entry not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "History entry deleted successfully"})
}

// ClearHistory deletes all history entries for the authenticated user
func ClearHistory(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := config.DB.Where("user_id = ?", userID).Delete(&models.History{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear history"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "History cleared successfully"})
}

// enforceHistoryLimit keeps only the most recent 50 entries per user
func enforceHistoryLimit(userID uint) {
	const maxEntries = 50

	var count int64
	config.DB.Model(&models.History{}).Where("user_id = ?", userID).Count(&count)

	if count > maxEntries {
		// Get IDs of entries to delete (oldest ones)
		var idsToDelete []uint
		config.DB.Model(&models.History{}).
			Where("user_id = ?", userID).
			Order("created_at ASC").
			Limit(int(count-maxEntries)).
			Pluck("id", &idsToDelete)

		if len(idsToDelete) > 0 {
			config.DB.Where("id IN ?", idsToDelete).Delete(&models.History{})
		}
	}
}

// CleanupOldHistory deletes history entries older than 30 days
// This should be called by a scheduled job
func CleanupOldHistory() {
	cutoffDate := time.Now().AddDate(0, 0, -30) // 30 days ago

	result := config.DB.Where("created_at < ?", cutoffDate).Delete(&models.History{})
	if result.Error != nil {
		// Log error but don't fail
		return
	}

	// Log how many entries were deleted (if needed)
	// log.Printf("Cleaned up %d old history entries", result.RowsAffected)
}
