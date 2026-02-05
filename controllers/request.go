package controllers

import (
	"apispider-backend/config"
	"apispider-backend/models"
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetRequests(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	collectionID := c.Query("collection_id")
	if collectionID != "" {
		var collection models.Collection
		if err := config.DB.Where("id = ?", collectionID).First(&collection).Error; err != nil {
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

		var requests []models.Request
		if err := config.DB.Where("collection_id = ?", collectionID).Find(&requests).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch requests"})
			return
		}
		c.JSON(http.StatusOK, requests)
		return
	}

	var requests []models.Request
	if err := config.DB.
		Table("requests").
		Joins("JOIN collections c ON c.id = requests.collection_id").
		Joins("JOIN workspace_members wm ON wm.workspace_id = c.workspace_id AND wm.user_id = ? AND wm.deleted_at IS NULL", userID).
		Find(&requests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch requests"})
		return
	}

	c.JSON(http.StatusOK, requests)
}

func GetRequest(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var request models.Request
	if err := config.DB.Where("id = ?", id).First(&request).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Request not found"})
		return
	}

	var collection models.Collection
	if err := config.DB.Where("id = ?", request.CollectionID).First(&collection).Error; err != nil {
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

	c.JSON(http.StatusOK, request)
}

func CreateRequest(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input models.RequestInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var collection models.Collection
	if err := config.DB.Where("id = ?", input.CollectionID).First(&collection).Error; err != nil {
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

	request := models.Request{
		UserID:               userID,
		CollectionID:         input.CollectionID,
		Name:                 input.Name,
		Method:               input.Method,
		URL:                  input.URL,
		RequestType:          input.RequestType,
		Headers:              input.Headers,
		Params:               input.Params,
		AuthType:             input.AuthType,
		AuthData:             input.AuthData,
		BodyType:             input.BodyType,
		BodyJson:             input.BodyJson,
		BodyXml:              input.BodyXml,
		BodyText:             input.BodyText,
		BodyGraphQLQuery:     input.BodyGraphQLQuery,
		BodyGraphQLVariables: input.BodyGraphQLVariables,
		FormData:             input.FormData,
		URLEncoded:           input.URLEncoded,
		Body:                 input.Body,
	}

	// Set default request_type if empty
	if request.RequestType == "" {
		request.RequestType = "http"
	}

	// Set default values if empty
	if request.Headers == "" {
		request.Headers = "{}"
	}
	if request.Params == "" {
		request.Params = "{}"
	}
	if request.AuthData == "" {
		request.AuthData = "{}"
	}
	if request.FormData == "" {
		request.FormData = "[]"
	}
	if request.URLEncoded == "" {
		request.URLEncoded = "{}"
	}

	if err := config.DB.Create(&request).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
		return
	}

	c.JSON(http.StatusCreated, request)
}

func UpdateRequest(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var request models.Request
	if err := config.DB.Where("id = ?", id).First(&request).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Request not found"})
		return
	}

	var collection models.Collection
	if err := config.DB.Where("id = ?", request.CollectionID).First(&collection).Error; err != nil {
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

	var input models.RequestInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	request.Name = input.Name
	request.Method = input.Method
	request.URL = input.URL
	request.RequestType = input.RequestType
	request.Headers = input.Headers
	request.Params = input.Params
	request.AuthType = input.AuthType
	request.AuthData = input.AuthData
	request.BodyType = input.BodyType
	request.BodyJson = input.BodyJson
	request.BodyXml = input.BodyXml
	request.BodyText = input.BodyText
	request.BodyGraphQLQuery = input.BodyGraphQLQuery
	request.BodyGraphQLVariables = input.BodyGraphQLVariables
	request.FormData = input.FormData
	request.URLEncoded = input.URLEncoded
	request.Body = input.Body
	request.CollectionID = input.CollectionID

	// Set default request_type if empty
	if request.RequestType == "" {
		request.RequestType = "http"
	}

	if err := config.DB.Save(&request).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update request"})
		return
	}

	c.JSON(http.StatusOK, request)
}

func DeleteRequest(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	id := c.Param("id")

	var request models.Request
	if err := config.DB.Where("id = ?", id).First(&request).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Request not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete request"})
		return
	}
	var collection models.Collection
	if err := config.DB.Where("id = ?", request.CollectionID).First(&collection).Error; err != nil {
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

	result := config.DB.Where("id = ?", id).Delete(&models.Request{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete request"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Request not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Request deleted"})
}

// isLocalURL checks if the URL points to localhost or a private IP address
func isLocalURL(urlStr string) bool {
	u, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	host := u.Hostname()
	if host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "0.0.0.0" {
		return true
	}

	// Check if host is a private IP
	// TODO: More robust IP check
	if strings.HasPrefix(host, "192.168.") ||
		strings.HasPrefix(host, "10.") ||
		strings.HasPrefix(host, "172.16.") ||
		strings.HasPrefix(host, "172.17.") ||
		strings.HasPrefix(host, "172.18.") ||
		strings.HasPrefix(host, "172.19.") ||
		strings.HasPrefix(host, "172.20.") ||
		strings.HasPrefix(host, "172.21.") ||
		strings.HasPrefix(host, "172.22.") ||
		strings.HasPrefix(host, "172.23.") ||
		strings.HasPrefix(host, "172.24.") ||
		strings.HasPrefix(host, "172.25.") ||
		strings.HasPrefix(host, "172.26.") ||
		strings.HasPrefix(host, "172.27.") ||
		strings.HasPrefix(host, "172.28.") ||
		strings.HasPrefix(host, "172.29.") ||
		strings.HasPrefix(host, "172.30.") ||
		strings.HasPrefix(host, "172.31.") {
		return true
	}

	return false
}

func ExecuteRequest(c *gin.Context) {
	// Verify user is authenticated
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var reqExec models.RequestExecution

	if err := c.ShouldBindJSON(&reqExec); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Security check: Don't allow requests to localhost or private IPs via backend
	if isLocalURL(reqExec.URL) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Localhost requests are only allowed via the ApiSpider Agent. Please download and start the agent.",
		})
		return
	}

	if reqExec.WorkspaceID != nil {
		_, ok := RequireWorkspaceRoles(c, *reqExec.WorkspaceID)
		if !ok {
			return
		}
	}

	// Log the request execution for audit trail
	log.Printf("ExecuteRequest: userID=%v, method=%s, url=%s, authType=%s", userID, reqExec.Method, reqExec.URL, reqExec.AuthType)

	startTime := time.Now()

	// Initial request headers
	headers := make(map[string]string)
	for k, v := range reqExec.Headers {
		headers[k] = v
	}

	// Prepare body
	var requestBody io.Reader
	if len(reqExec.FormData) > 0 {
		// Construct multipart body
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)

		for _, item := range reqExec.FormData {
			if itemMap, ok := item.(map[string]interface{}); ok {
				key, _ := itemMap["key"].(string)
				value, _ := itemMap["value"].(string)
				typeStr, _ := itemMap["type"].(string)

				if key != "" {
					if typeStr == "file" {
						// Extract real file content from Base64 value passed from frontend
						fileName, _ := itemMap["fileName"].(string)
						if fileName == "" {
							fileName = "unknown_file"
						}

						part, err := writer.CreateFormFile(key, fileName)
						if err == nil {
							// If value is present, it's base64 encoded content
							if value != "" {
								decoded, decodeErr := base64.StdEncoding.DecodeString(value)
								if decodeErr == nil {
									part.Write(decoded)
								} else {
									// Fallback if decode fails
									part.Write([]byte(value))
								}
							} else {
								part.Write([]byte(""))
							}
						}
					} else {
						writer.WriteField(key, value)
					}
				}
			}
		}
		writer.Close()
		requestBody = body
		headers["Content-Type"] = writer.FormDataContentType()
	} else if reqExec.Body != "" && strings.Contains(reqExec.Headers["Content-Type"], "application/octet-stream") {
		// Treat as binary if Content-Type is application/octet-stream
		decoded, err := base64.StdEncoding.DecodeString(reqExec.Body)
		if err == nil {
			requestBody = bytes.NewBuffer(decoded)
		} else {
			// fallback
			requestBody = bytes.NewBufferString(reqExec.Body)
		}
	} else {
		requestBody = bytes.NewBufferString(reqExec.Body)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Helper function to create and send request
	sendRequest := func(headers map[string]string) (*http.Response, error) {
		req, err := http.NewRequest(reqExec.Method, reqExec.URL, requestBody)
		if err != nil {
			return nil, err
		}

		// Set headers from request
		for key, value := range headers {
			if key != "Accept-Encoding" {
				req.Header.Set(key, value)
			}
		}

		return client.Do(req)
	}

	// Apply Authentication
	switch reqExec.AuthType {
	case "basic":
		username, _ := reqExec.AuthData["username"].(string)
		password, _ := reqExec.AuthData["password"].(string)
		if username != "" || password != "" {
			auth := username + ":" + password
			headers["Authorization"] = "Basic " + base64.StdEncoding.EncodeToString([]byte(auth))
		}
	case "bearer":
		token, _ := reqExec.AuthData["token"].(string)
		if token != "" {
			headers["Authorization"] = "Bearer " + token
		}
	case "api-key":
		key, _ := reqExec.AuthData["key"].(string)
		value, _ := reqExec.AuthData["value"].(string)
		addTo, _ := reqExec.AuthData["addTo"].(string)

		if key != "" && value != "" {
			if addTo == "query" {
				// Append to URL
				if strings.Contains(reqExec.URL, "?") {
					reqExec.URL += "&" + url.QueryEscape(key) + "=" + url.QueryEscape(value)
				} else {
					reqExec.URL += "?" + url.QueryEscape(key) + "=" + url.QueryEscape(value)
				}
			} else {
				// Default to header
				headers[key] = value
			}
		}
	case "oauth2":
		accessToken, _ := reqExec.AuthData["accessToken"].(string)
		tokenType, _ := reqExec.AuthData["tokenType"].(string)
		if tokenType == "" {
			tokenType = "Bearer"
		}
		if accessToken != "" {
			headers["Authorization"] = tokenType + " " + accessToken
		}
	}

	// First attempt
	resp, err := sendRequest(headers)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Request failed: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	// Go's http.Client automatically decompresses gzip/deflate responses
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read response"})
		return
	}

	duration := time.Since(startTime).Milliseconds()

	respHeaders := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			respHeaders[key] = values[0]
		}
	}

	response := models.RequestResponse{
		Status:     resp.StatusCode,
		StatusText: resp.Status,
		Headers:    respHeaders,
		Body:       string(bodyBytes),
		Duration:   duration,
	}

	// Debug: Log the response being returned
	fmt.Printf("ExecuteRequest response - Status: %d, BodyLength: %d\n", response.Status, len(response.Body))

	c.JSON(http.StatusOK, response)
}
