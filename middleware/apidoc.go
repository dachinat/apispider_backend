package middleware

import (
	"apispider-backend/config"
	"apispider-backend/controllers"
	"strings"

	"github.com/gin-gonic/gin"
)

// DocSubdomainMiddleware checks if the request is coming from a doc subdomain
// and routes it to the API doc server handler
// Supports formats like: doc-{slug}.apispider.com or {slug}.docs.apispider.com
func DocSubdomainMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip if no doc base domain is configured
		if config.AppConfig.DocBaseDomain == "" {
			c.Next()
			return
		}

		host := c.Request.Host
		// Remove port if present
		if colonIdx := strings.LastIndex(host, ":"); colonIdx != -1 {
			host = host[:colonIdx]
		}

		docBaseDomain := config.AppConfig.DocBaseDomain
		docPrefix := config.AppConfig.DocSubdomainPrefix

		// Check if host ends with the doc base domain and has a subdomain
		if strings.HasSuffix(host, "."+docBaseDomain) {
			// Extract subdomain
			subdomain := strings.TrimSuffix(host, "."+docBaseDomain)

			// Don't process if subdomain is empty or contains dots (nested subdomain)
			if subdomain == "" || strings.Contains(subdomain, ".") {
				c.Next()
				return
			}

			// If prefix is configured, check if subdomain starts with it
			var slug string
			if docPrefix != "" {
				if !strings.HasPrefix(subdomain, docPrefix) {
					c.Next()
					return
				}
				slug = strings.TrimPrefix(subdomain, docPrefix)
			} else {
				slug = subdomain
			}

			// Don't process if slug is empty after removing prefix
			if slug == "" {
				c.Next()
				return
			}

			// Set the slug as param for ServeAPIDoc
			c.Params = append(c.Params, gin.Param{Key: "slug", Value: slug})

			// Check if this is a data request
			path := c.Request.URL.Path
			if path == "/data" || path == "/data/" {
				controllers.ServeAPIDocData(c)
			} else {
				controllers.ServeAPIDoc(c)
			}
			c.Abort()
			return
		}

		c.Next()
	}
}
