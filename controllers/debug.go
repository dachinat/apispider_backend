package controllers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func DebugBearerAuth(c *gin.Context) {
	validToken := "testtoken123"
	authHeader := c.GetHeader("Authorization")

	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing Authorization header"})
		return
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Authorization header format"})
		return
	}

	token := parts[1]
	if token != validToken {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "authenticated",
		"type":   "bearer",
		"token":  token,
	})
}

func DebugBasicAuth(c *gin.Context) {
	user, password, ok := c.Request.BasicAuth()
	if !ok {
		c.Header("WWW-Authenticate", `Basic realm="Restricted"`)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	if user != "testuser" || password != "testpass" {
		c.Header("WWW-Authenticate", `Basic realm="Restricted"`)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "authenticated",
		"type":   "basic",
		"user":   user,
	})
}

func DebugApiKeyAuth(c *gin.Context) {
	apiKey := c.GetHeader("X-API-KEY")
	if apiKey == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing X-API-KEY header"})
		return
	}

	if apiKey != "testapikey123" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid API Key"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "authenticated",
		"type":   "api-key",
	})
}

func DebugApiKeyQueryAuth(c *gin.Context) {
	apiKey := c.Query("api_key")
	if apiKey == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing api_key query param"})
		return
	}

	if apiKey != "testapikey123" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid API Key"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "authenticated",
		"type":   "api-key-query",
	})
}

func DebugOAuthBearerAuth(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing Authorization header"})
		return
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Authorization header format"})
		return
	}

	token := parts[1]
	if token != "testtoken123" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "authenticated",
		"type":   "oauth2-bearer",
	})
}

func DebugOAuthMacAuth(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing Authorization header"})
		return
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "MAC" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Authorization header format"})
		return
	}

	token := parts[1]
	if token != "testtoken123" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "authenticated",
		"type":   "oauth2-mac",
	})
}

func DebugHawkAuth(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if !strings.HasPrefix(authHeader, "Hawk ") {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing or invalid Authorization header"})
		return
	}

	// Simple parsing
	// TODO: More robust parsing
	header := strings.TrimPrefix(authHeader, "Hawk ")
	params := make(map[string]string)
	for _, part := range strings.Split(header, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 {
			key := kv[0]
			val := strings.Trim(kv[1], "\"")
			params[key] = val
		}
	}

	if params["id"] != "testhawkid" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Hawk ID"})
		return
	}

	// Reconstruct normalized string
	// hawk.1.header\n<ts>\n<nonce>\n<method>\n<resource>\n<host>\n<port>\n\n\n
	ts := params["ts"]
	nonce := params["nonce"]
	method := c.Request.Method
	resource := c.Request.URL.String() // This might include host/schema in some frameworks, but usually just path+query in gin

	// Ensure resource mimics what client sent (path + query)
	// Gin c.Request.URL.String() returns just path+query usually if it was parsed from request line
	if resource == "" {
		resource = c.Request.URL.Path
		if c.Request.URL.RawQuery != "" {
			resource += "?" + c.Request.URL.RawQuery
		}
	}

	host := c.Request.Host // host:port
	port := "80"
	if strings.Contains(host, ":") {
		parts := strings.Split(host, ":")
		host = parts[0]
		port = parts[1]
	}

	normalizedString := fmt.Sprintf("hawk.1.header\n%s\n%s\n%s\n%s\n%s\n%s\n\n\n",
		ts, nonce, method, resource, host, port)

	// Calculate MAC
	key := "testhawkkey"
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(normalizedString))
	expectedMac := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	if params["mac"] != expectedMac {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":        "Invalid MAC signature",
			"expected_mac": expectedMac,
			"your_mac":     params["mac"],
			"normalized":   normalizedString,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "authenticated",
		"type":   "hawk",
	})
}

func DebugAwsAuth(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	amzDate := c.GetHeader("X-Amz-Date")

	if authHeader == "" || amzDate == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing Authorization or X-Amz-Date header"})
		return
	}

	if !strings.HasPrefix(authHeader, "AWS4-HMAC-SHA256 ") {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Authorization header algorithm"})
		return
	}

	if !strings.Contains(authHeader, "Credential=") || !strings.Contains(authHeader, "SignedHeaders=") || !strings.Contains(authHeader, "Signature=") {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Authorization header format"})
		return
	}

	// Check if our test access key is present
	if !strings.Contains(authHeader, "testaccesskey") {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Access Key"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "authenticated",
		"type":   "aws-sigv4-structure-verified",
	})
}

func DebugParams(c *gin.Context) {
	params := c.Request.URL.Query()
	c.JSON(http.StatusOK, gin.H{
		"status": "received",
		"params": params,
	})
}

func DebugHeaders(c *gin.Context) {
	headers := c.Request.Header
	c.JSON(http.StatusOK, gin.H{
		"status":  "received",
		"headers": headers,
	})
}

func DebugFormData(c *gin.Context) {
	contentType := c.Request.Header.Get("Content-Type")

	if strings.Contains(contentType, "application/x-www-form-urlencoded") {
		if err := c.Request.ParseForm(); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form: " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status": "received",
			"values": c.Request.PostForm,
			"files":  map[string]interface{}{},
		})
		return
	}

	// Parse multipart form (max 32MB)
	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse multipart form: " + err.Error()})
		return
	}

	form := c.Request.MultipartForm

	files := make(map[string][]string)
	for key, fileHeaders := range form.File {
		for _, fileHeader := range fileHeaders {
			files[key] = append(files[key], fmt.Sprintf("%s (%d bytes)", fileHeader.Filename, fileHeader.Size))
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "received",
		"values": form.Value,
		"files":  files,
	})
}

func DebugBody(c *gin.Context) {
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read body: " + err.Error()})
		return
	}

	contentType := c.GetHeader("Content-Type")

	c.JSON(http.StatusOK, gin.H{
		"status":       "received",
		"content_type": contentType,
		"body":         string(bodyBytes),
	})
}
