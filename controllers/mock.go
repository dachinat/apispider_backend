package controllers

import (
	"apispider-backend/config"
	"apispider-backend/models"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MockEndpointInput struct {
	ID           uint   `json:"id"`
	Method       string `json:"method"`
	Path         string `json:"path"`
	ResponseCode int    `json:"response_code"`
	ResponseBody string `json:"response_body"`
	Delay        int    `json:"delay"`
}

type MockServerInput struct {
	Name        string              `json:"name"`
	WorkspaceID *uint               `json:"workspace_id"`
	Endpoints   []MockEndpointInput `json:"endpoints"`
	IsPublished bool                `json:"is_published"`
}

func generateSlug() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// GetMockConfig returns the mock server configuration for the frontend
func GetMockConfig(c *gin.Context) {
	mockBaseDomain := config.AppConfig.MockBaseDomain
	mockPrefix := config.AppConfig.MockSubdomainPrefix
	port := config.AppConfig.Port
	includePort := getEnvBool("MOCK_INCLUDE_PORT", false)

	// Determine the mock URL format
	var mockURLFormat string
	var mockBaseURL string

	if mockBaseDomain != "" {
		// Subdomain-based: mock-{slug}.apispider.com
		mockBaseURL = mockBaseDomain
		// Only include port for local development if explicitly enabled
		if includePort && port != "80" && port != "443" {
			mockBaseURL = mockBaseDomain + ":" + port
		}
		mockURLFormat = "subdomain"
	} else {
		// Path-based: localhost:8080/mock/{slug}
		mockURLFormat = "path"
		mockBaseURL = ""
	}

	c.JSON(http.StatusOK, gin.H{
		"format":       mockURLFormat,
		"base_domain":  mockBaseDomain,
		"base_url":     mockBaseURL,
		"prefix":       mockPrefix,
		"port":         port,
	})
}

func getEnvBool(key string, defaultVal bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val == "true" || val == "1" || val == "yes"
}

func GetMocks(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	workspaceIDStr := c.Query("workspace_id")
	if workspaceIDStr != "" {
		workspaceID64, err := strconv.ParseUint(workspaceIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusOK, []models.MockServer{})
			return
		}
		workspaceID := uint(workspaceID64)

		_, ok := RequireWorkspaceRoles(c, workspaceID)
		if !ok {
			return
		}

		var mocks []models.MockServer
		if err := config.DB.Where("workspace_id = ?", workspaceID).Find(&mocks).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch mocks"})
			return
		}
		c.JSON(http.StatusOK, mocks)
		return
	}

	var mocks []models.MockServer
	if err := config.DB.
		Table("mock_servers").
		Joins("JOIN workspace_members wm ON wm.workspace_id = mock_servers.workspace_id AND wm.user_id = ? AND wm.deleted_at IS NULL", userID).
		Where("mock_servers.workspace_id IS NOT NULL").
		Find(&mocks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch mocks"})
		return
	}

	c.JSON(http.StatusOK, mocks)
}

func GetMock(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var mock models.MockServer
	if err := config.DB.Preload("Endpoints").Where("id = ?", id).First(&mock).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mock server not found"})
		return
	}

	if mock.WorkspaceID != nil {
		_, ok := RequireWorkspaceRoles(c, *mock.WorkspaceID)
		if !ok {
			return
		}
	} else if mock.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized access"})
		return
	}

	c.JSON(http.StatusOK, mock)
}

func CreateMock(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input MockServerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.WorkspaceID != nil {
		_, ok := RequireWorkspaceRoles(c, *input.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
		if !ok {
			return
		}
	}

	mock := models.MockServer{
		UserID:      userID,
		WorkspaceID: input.WorkspaceID,
		Name:        input.Name,
		Slug:        generateSlug(),
		IsPublished: input.IsPublished,
	}

	for _, ep := range input.Endpoints {
		mock.Endpoints = append(mock.Endpoints, models.MockEndpoint{
			Method:       ep.Method,
			Path:         ep.Path,
			ResponseCode: ep.ResponseCode,
			ResponseBody: ep.ResponseBody,
			Delay:        ep.Delay,
		})
	}

	if err := config.DB.Create(&mock).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create mock server"})
		return
	}

	c.JSON(http.StatusCreated, mock)
}

func UpdateMock(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var mock models.MockServer
	if err := config.DB.Where("id = ?", id).First(&mock).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mock server not found"})
		return
	}

	if mock.WorkspaceID != nil {
		_, ok := RequireWorkspaceRoles(c, *mock.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
		if !ok {
			return
		}
	} else if mock.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized access"})
		return
	}

	var input MockServerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mock.Name = input.Name
	mock.IsPublished = input.IsPublished

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&mock).Error; err != nil {
			return err
		}

		// Delete existing endpoints and recreate
		if err := tx.Where("mock_server_id = ?", mock.ID).Delete(&models.MockEndpoint{}).Error; err != nil {
			return err
		}

		for _, ep := range input.Endpoints {
			endpoint := models.MockEndpoint{
				MockServerID: mock.ID,
				Method:       ep.Method,
				Path:         ep.Path,
				ResponseCode: ep.ResponseCode,
				ResponseBody: ep.ResponseBody,
				Delay:        ep.Delay,
			}
			if err := tx.Create(&endpoint).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update mock server"})
		return
	}

	// Reload with endpoints
	config.DB.Preload("Endpoints").First(&mock, mock.ID)
	c.JSON(http.StatusOK, mock)
}

func DeleteMock(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var mock models.MockServer
	if err := config.DB.Where("id = ?", id).First(&mock).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mock server not found"})
		return
	}

	if mock.WorkspaceID != nil {
		_, ok := RequireWorkspaceRoles(c, *mock.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
		if !ok {
			return
		}
	} else if mock.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized access"})
		return
	}

	if err := config.DB.Delete(&mock).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete mock server"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Mock server deleted"})
}

func ServeMock(c *gin.Context) {
	slug := c.Param("slug")
	path := c.Param("path")

	var mock models.MockServer
	if err := config.DB.Preload("Endpoints").Where("slug = ? AND is_published = ?", slug, true).First(&mock).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mock server not found or not published"})
		return
	}

	method := c.Request.Method
	// Normalize path - Gin *path might have leading slash or not depending on route
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	var matchedEndpoint *models.MockEndpoint
	for _, ep := range mock.Endpoints {
		if strings.EqualFold(ep.Method, method) && ep.Path == path {
			matchedEndpoint = &ep
			break
		}
	}

	if matchedEndpoint == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Endpoint not found"})
		return
	}

	if matchedEndpoint.Delay > 0 {
		// Respect maximum delay
		delay := matchedEndpoint.Delay
		if delay > 190000 {
			delay = 190000
		}
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}

	// Try to parse body as JSON, if fails send as raw string
	c.Header("Content-Type", "application/json") // Default to JSON for mock
	if matchedEndpoint.ResponseBody != "" {
		var jsonData interface{}
		if err := json.Unmarshal([]byte(matchedEndpoint.ResponseBody), &jsonData); err == nil {
			c.JSON(matchedEndpoint.ResponseCode, jsonData)
		} else {
			// Not JSON, send as string but check if it looks like JSON anyway
			if strings.HasPrefix(strings.TrimSpace(matchedEndpoint.ResponseBody), "{") || strings.HasPrefix(strings.TrimSpace(matchedEndpoint.ResponseBody), "[") {
				c.Data(matchedEndpoint.ResponseCode, "application/json", []byte(matchedEndpoint.ResponseBody))
			} else {
				c.Header("Content-Type", "text/plain")
				c.String(matchedEndpoint.ResponseCode, matchedEndpoint.ResponseBody)
			}
		}
	} else {
		c.Status(matchedEndpoint.ResponseCode)
	}
}
