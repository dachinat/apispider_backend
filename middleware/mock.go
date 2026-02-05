package middleware

import (
	"apispider-backend/config"
	"apispider-backend/controllers"
	"strings"

	"github.com/gin-gonic/gin"
)

// MockSubdomainMiddleware checks if the request is coming from a mock subdomain
// and routes it to the mock server handler
// Supports formats like: mock-{slug}.apispider.com or {slug}.mocks.apispider.com
func MockSubdomainMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip if no mock base domain is configured
		if config.AppConfig.MockBaseDomain == "" {
			c.Next()
			return
		}

		host := c.Request.Host
		// Remove port if present
		if colonIdx := strings.LastIndex(host, ":"); colonIdx != -1 {
			host = host[:colonIdx]
		}

		mockBaseDomain := config.AppConfig.MockBaseDomain
		mockPrefix := config.AppConfig.MockSubdomainPrefix

		// Check if host ends with the mock base domain and has a subdomain
		if strings.HasSuffix(host, "."+mockBaseDomain) {
			// Extract subdomain
			subdomain := strings.TrimSuffix(host, "."+mockBaseDomain)
			
			// Don't process if subdomain is empty or contains dots (nested subdomain)
			if subdomain == "" || strings.Contains(subdomain, ".") {
				c.Next()
				return
			}

			// If prefix is configured, check if subdomain starts with it
			var slug string
			if mockPrefix != "" {
				if !strings.HasPrefix(subdomain, mockPrefix) {
					c.Next()
					return
				}
				slug = strings.TrimPrefix(subdomain, mockPrefix)
			} else {
				slug = subdomain
			}

			// Don't process if slug is empty after removing prefix
			if slug == "" {
				c.Next()
				return
			}

			// Set the slug and path as params for ServeMock
			c.Params = append(c.Params, gin.Param{Key: "slug", Value: slug})
			c.Params = append(c.Params, gin.Param{Key: "path", Value: c.Request.URL.Path})

			// Call ServeMock directly
			controllers.ServeMock(c)
			c.Abort()
			return
		}

		c.Next()
	}
}
