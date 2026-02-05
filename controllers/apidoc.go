package controllers

import (
	"apispider-backend/config"
	"apispider-backend/models"
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed templates/*.html
var docTemplateFS embed.FS

var docTemplates *template.Template

func init() {
	var err error
	docTemplates, err = template.ParseFS(docTemplateFS, "templates/*.html")
	if err != nil {
		panic(err)
	}
}

func generateDocSlug() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// GetAPIDocConfig returns the API doc configuration for the frontend
func GetAPIDocConfig(c *gin.Context) {
	docBaseDomain := config.AppConfig.DocBaseDomain
	docPrefix := config.AppConfig.DocSubdomainPrefix
	port := config.AppConfig.Port
	includePort := getEnvBool("DOC_INCLUDE_PORT", false)

	var docURLFormat string
	var docBaseURL string

	if docBaseDomain != "" {
		docBaseURL = docBaseDomain
		if includePort && port != "80" && port != "443" {
			docBaseURL = docBaseDomain + ":" + port
		}
		docURLFormat = "subdomain"
	} else {
		docURLFormat = "path"
		docBaseURL = ""
	}

	c.JSON(http.StatusOK, gin.H{
		"format":      docURLFormat,
		"base_domain": docBaseDomain,
		"base_url":    docBaseURL,
		"prefix":      docPrefix,
		"port":        port,
	})
}

func getDocEnvBool(key string, defaultVal bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val == "true" || val == "1" || val == "yes"
}

// GetAPIDocs returns all API docs for the user/workspace
func GetAPIDocs(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	workspaceIDStr := c.Query("workspace_id")
	if workspaceIDStr != "" {
		workspaceID64, err := strconv.ParseUint(workspaceIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusOK, []models.APIDoc{})
			return
		}
		workspaceID := uint(workspaceID64)

		_, ok := RequireWorkspaceRoles(c, workspaceID)
		if !ok {
			return
		}

		var docs []models.APIDoc
		if err := config.DB.Where("workspace_id = ?", workspaceID).Find(&docs).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch API docs"})
			return
		}
		c.JSON(http.StatusOK, docs)
		return
	}

	var docs []models.APIDoc
	if err := config.DB.
		Table("api_docs").
		Joins("JOIN workspace_members wm ON wm.workspace_id = api_docs.workspace_id AND wm.user_id = ? AND wm.deleted_at IS NULL", userID).
		Where("api_docs.workspace_id IS NOT NULL").
		Find(&docs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch API docs"})
		return
	}

	c.JSON(http.StatusOK, docs)
}

// GetAPIDoc returns a single API doc by ID
func GetAPIDoc(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var doc models.APIDoc
	if err := config.DB.Where("id = ?", id).First(&doc).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "API doc not found"})
		return
	}

	if doc.WorkspaceID != nil {
		_, ok := RequireWorkspaceRoles(c, *doc.WorkspaceID)
		if !ok {
			return
		}
	} else if doc.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized access"})
		return
	}

	c.JSON(http.StatusOK, doc)
}

// CreateAPIDoc creates a new API doc
func CreateAPIDoc(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input models.APIDocInput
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

	doc := models.APIDoc{
		UserID:        userID,
		WorkspaceID:   input.WorkspaceID,
		Name:          input.Name,
		Slug:          generateDocSlug(),
		IsPublished:   input.IsPublished,
		Summary:       input.Summary,
		CollectionIDs: input.CollectionIDs,
		Theme:         input.Theme,
		LogoURLLight:  input.LogoURLLight,
		LogoURLDark:   input.LogoURLDark,
		FooterText:    input.FooterText,
	}

	if doc.Theme == "" {
		doc.Theme = "apispider-light"
	}

	if err := config.DB.Create(&doc).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create API doc"})
		return
	}

	c.JSON(http.StatusCreated, doc)
}

// UpdateAPIDoc updates an existing API doc
func UpdateAPIDoc(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var doc models.APIDoc
	if err := config.DB.Where("id = ?", id).First(&doc).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "API doc not found"})
		return
	}

	if doc.WorkspaceID != nil {
		_, ok := RequireWorkspaceRoles(c, *doc.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
		if !ok {
			return
		}
	} else if doc.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized access"})
		return
	}

	var input models.APIDocInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	doc.Name = input.Name
	doc.IsPublished = input.IsPublished
	doc.Summary = input.Summary
	doc.CollectionIDs = input.CollectionIDs
	doc.Theme = input.Theme
	doc.LogoURLLight = input.LogoURLLight
	doc.LogoURLDark = input.LogoURLDark
	doc.FooterText = input.FooterText

	// If publishing, create a snapshot of collections and requests
	if input.IsPublished && doc.WorkspaceID != nil {
		snapshot, err := createCollectionsSnapshot(doc.CollectionIDs, *doc.WorkspaceID)
		if err == nil {
			doc.Snapshot = snapshot
		}
	}

	if err := config.DB.Save(&doc).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update API doc"})
		return
	}

	c.JSON(http.StatusOK, doc)
}

// createCollectionsSnapshot creates a JSON snapshot of collections and their requests
func createCollectionsSnapshot(collectionIDsJSON string, workspaceID uint) (string, error) {
	// Parse selected collection IDs
	var selectedCollectionIDs []uint
	if collectionIDsJSON != "" {
		if err := json.Unmarshal([]byte(collectionIDsJSON), &selectedCollectionIDs); err != nil {
			return "", err
		}
	}

	if len(selectedCollectionIDs) == 0 {
		return "[]", nil
	}

	// Fetch collections
	var collections []models.Collection
	if err := config.DB.Where("workspace_id = ? AND id IN ?", workspaceID, selectedCollectionIDs).Find(&collections).Error; err != nil {
		return "", err
	}

	// Fetch requests for these collections
	var collectionIDs []uint
	for _, col := range collections {
		collectionIDs = append(collectionIDs, col.ID)
	}

	var requests []models.Request
	if len(collectionIDs) > 0 {
		// Only fetch HTTP requests, exclude WebSocket and Socket.IO
		if err := config.DB.Where("collection_id IN ? AND (request_type = ? OR request_type = ? OR request_type IS NULL)", collectionIDs, "http", "").Find(&requests).Error; err != nil {
			return "", err
		}
	}

	// Group requests by collection
	requestsByCollection := make(map[uint][]models.Request)
	for _, req := range requests {
		requestsByCollection[req.CollectionID] = append(requestsByCollection[req.CollectionID], req)
	}

	// Build snapshot
	type CollectionSnapshot struct {
		ID          uint             `json:"id"`
		Name        string           `json:"name"`
		Description string           `json:"description"`
		Requests    []models.Request `json:"requests"`
	}

	var snapshot []CollectionSnapshot
	for _, col := range collections {
		snapshot = append(snapshot, CollectionSnapshot{
			ID:          col.ID,
			Name:        col.Name,
			Description: col.Description,
			Requests:    requestsByCollection[col.ID],
		})
	}

	snapshotJSON, err := json.Marshal(snapshot)
	if err != nil {
		return "", err
	}

	return string(snapshotJSON), nil
}

// DeleteAPIDoc deletes an API doc
func DeleteAPIDoc(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var doc models.APIDoc
	if err := config.DB.Where("id = ?", id).First(&doc).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "API doc not found"})
		return
	}

	if doc.WorkspaceID != nil {
		_, ok := RequireWorkspaceRoles(c, *doc.WorkspaceID, models.WorkspaceRoleAdmin, models.WorkspaceRoleEditor)
		if !ok {
			return
		}
	} else if doc.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized access"})
		return
	}

	if err := config.DB.Delete(&doc).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete API doc"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "API doc deleted"})
}

// ServeAPIDocData returns the JSON data for a published API doc (collections + requests)
func ServeAPIDocData(c *gin.Context) {
	slug := c.Param("slug")

	var doc models.APIDoc
	if err := config.DB.Where("slug = ? AND is_published = ?", slug, true).First(&doc).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "API documentation not found or not published"})
		return
	}

	// Use snapshot if available (preferred - static data from publish time)
	if doc.Snapshot != "" {
		var collections []map[string]interface{}
		if err := json.Unmarshal([]byte(doc.Snapshot), &collections); err == nil {
			c.JSON(http.StatusOK, gin.H{
				"doc":         doc,
				"collections": collections,
			})
			return
		}
	}

	// Fallback to live data if no snapshot (for backwards compatibility)
	// Parse selected collection IDs from the doc
	var selectedCollectionIDs []uint
	if doc.CollectionIDs != "" {
		var ids []uint
		if err := json.Unmarshal([]byte(doc.CollectionIDs), &ids); err == nil {
			selectedCollectionIDs = ids
		}
	}

	// Fetch collections for the workspace
	var collections []models.Collection
	if doc.WorkspaceID != nil {
		if len(selectedCollectionIDs) > 0 {
			// Filter by selected collection IDs
			if err := config.DB.Where("workspace_id = ? AND id IN ?", *doc.WorkspaceID, selectedCollectionIDs).Find(&collections).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch collections"})
				return
			}
		} else {
			// No collections selected - return empty
			collections = []models.Collection{}
		}
	}

	// Fetch requests for each collection
	var collectionIDs []uint
	for _, col := range collections {
		collectionIDs = append(collectionIDs, col.ID)
	}

	var requests []models.Request
	if len(collectionIDs) > 0 {
		// Only fetch HTTP requests, exclude WebSocket and Socket.IO
		if err := config.DB.Where("collection_id IN ? AND (request_type = ? OR request_type = ? OR request_type IS NULL)", collectionIDs, "http", "").Find(&requests).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch requests"})
			return
		}
	}

	// Group requests by collection
	requestsByCollection := make(map[uint][]models.Request)
	for _, req := range requests {
		requestsByCollection[req.CollectionID] = append(requestsByCollection[req.CollectionID], req)
	}

	// Build response
	type CollectionWithRequests struct {
		models.Collection
		Requests []models.Request `json:"requests"`
	}

	var collectionsWithRequests []CollectionWithRequests
	for _, col := range collections {
		collectionsWithRequests = append(collectionsWithRequests, CollectionWithRequests{
			Collection: col,
			Requests:   requestsByCollection[col.ID],
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"doc":         doc,
		"collections": collectionsWithRequests,
	})
}

// ServeAPIDoc serves the published API documentation HTML page
func ServeAPIDoc(c *gin.Context) {
	slug := c.Param("slug")

	var doc models.APIDoc
	if err := config.DB.Where("slug = ? AND is_published = ?", slug, true).First(&doc).Error; err != nil {
		var body bytes.Buffer
		err := docTemplates.ExecuteTemplate(&body, "404.html", gin.H{
			"FrontendBaseURL": config.AppConfig.FrontendBaseURL,
		})
		if err != nil {
			c.String(http.StatusInternalServerError, "Error rendering 404 template")
			return
		}
		c.Data(http.StatusNotFound, "text/html; charset=utf-8", body.Bytes())
		return
	}

	// Determine data URL based on how the request was accessed
	// Check if accessed via subdomain (middleware sets this) or path-based
	var dataURL string
	if isSubdomainAccess(c) {
		// Subdomain access: doc-{slug}.apispider.com -> /data
		dataURL = "/data"
	} else {
		// Path-based access: /doc/{slug} -> /doc/{slug}/data
		dataURL = "/doc/" + slug + "/data"
	}

	// Generate the HTML page
	html := generateAPIDocHTML(doc, dataURL)
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// isSubdomainAccess checks if the request came through subdomain routing
func isSubdomainAccess(c *gin.Context) bool {
	if config.AppConfig.DocBaseDomain == "" {
		return false
	}

	host := c.Request.Host
	// Remove port if present
	if colonIdx := strings.LastIndex(host, ":"); colonIdx != -1 {
		host = host[:colonIdx]
	}

	// Check if host ends with the doc base domain and has a subdomain
	return strings.HasSuffix(host, "."+config.AppConfig.DocBaseDomain)
}

func generateAPIDocHTML(doc models.APIDoc, dataURL string) string {
	isSystem := doc.Theme == "system"
	theme := doc.Theme
	if theme == "" || theme == "light" || theme == "apispider-light" {
		theme = "apispider-light"
	} else if theme == "dark" || theme == "apispider-dark" {
		theme = "apispider-dark"
	}

	logoHTML := ""
	if isSystem {
		lightLogo := doc.LogoURLLight
		darkLogo := doc.LogoURLDark
		if darkLogo == "" {
			darkLogo = doc.LogoURLLight
		}

		if lightLogo != "" {
			logoHTML += `<img src="` + lightLogo + `" alt="Logo" class="logo-light w-10 h-10 object-contain rounded-xl shadow-xl rotate-3 shrink-0" />`
		}
		if darkLogo != "" {
			logoHTML += `<img src="` + darkLogo + `" alt="Logo" class="logo-dark w-10 h-10 object-contain rounded-xl shadow-xl rotate-3 shrink-0" />`
		}
	} else {
		selectedLogo := ""
		if theme == "apispider-dark" {
			if doc.LogoURLDark != "" {
				selectedLogo = doc.LogoURLDark
			} else if doc.LogoURLLight != "" {
				selectedLogo = doc.LogoURLLight
			}
		} else {
			if doc.LogoURLLight != "" {
				selectedLogo = doc.LogoURLLight
			} else if doc.LogoURLDark != "" {
				selectedLogo = doc.LogoURLDark
			}
		}

		if selectedLogo != "" {
			logoHTML = `<img src="` + selectedLogo + `" alt="Logo" class="w-10 h-10 object-contain rounded-xl shadow-xl rotate-3 shrink-0" />`
		}
	}

	initialTheme := theme
	if isSystem {
		initialTheme = "apispider-light"
	}

	var body bytes.Buffer
	err := docTemplates.ExecuteTemplate(&body, "apidoc.html", gin.H{
		"Doc":          doc,
		"DataURL":      dataURL,
		"InitialTheme": initialTheme,
		"LogoHTML":     template.HTML(logoHTML),
	})
	if err != nil {
		return "Error rendering template: " + err.Error()
	}
	return body.String()
}
