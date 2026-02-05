package middleware

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ANSI color codes
const (
	// Reset
	Reset = "\033[0m"

	// Regular colors
	Black   = "\033[30m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"

	// Bold colors
	BoldBlack   = "\033[1;30m"
	BoldRed     = "\033[1;31m"
	BoldGreen   = "\033[1;32m"
	BoldYellow  = "\033[1;33m"
	BoldBlue    = "\033[1;34m"
	BoldMagenta = "\033[1;35m"
	BoldCyan    = "\033[1;36m"
	BoldWhite   = "\033[1;37m"

	// Background colors
	BgBlack   = "\033[40m"
	BgRed     = "\033[41m"
	BgGreen   = "\033[42m"
	BgYellow  = "\033[43m"
	BgBlue    = "\033[44m"
	BgMagenta = "\033[45m"
	BgCyan    = "\033[46m"
	BgWhite   = "\033[47m"

	// Dim
	Dim = "\033[2m"
)

// LoggerMiddleware provides enhanced request logging with colors, IP, user agent, request ID, etc.
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Start timer
		startTime := time.Now()

		// Generate request ID
		requestID := uuid.New().String()[:8]
		c.Set("requestID", requestID)
		c.Header("X-Request-ID", requestID)

		// Get client IP (handles proxies)
		clientIP := c.ClientIP()

		// Get request details
		method := c.Request.Method
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		userAgent := c.Request.UserAgent()
		referer := c.Request.Referer()

		// Log incoming request
		methodColor := getMethodColor(method)
		log.Printf("%s[%s]%s %s⟶%s  %s%-7s%s %s%s%s %s│%s IP: %s%s%s %s│%s UA: %s%s%s",
			Dim, requestID, Reset,
			Cyan, Reset,
			methodColor, method, Reset,
			BoldWhite, path, Reset,
			Dim, Reset,
			Yellow, clientIP, Reset,
			Dim, Reset,
			Dim, truncateString(userAgent, 50), Reset,
		)

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(startTime)

		// Get response status
		statusCode := c.Writer.Status()
		responseSize := c.Writer.Size()

		// Get user ID if authenticated
		userID, exists := c.Get("userID")
		userStr := "-"
		if exists {
			userStr = fmt.Sprintf("%v", userID)
		}

		// Get colors based on status and latency
		statusColor := getStatusColor(statusCode)
		latencyColor := getLatencyColor(latency)

		// Build colored log message
		log.Printf("%s[%s]%s %s⟵%s  %s %s %s%-25s%s %s│%s %s%12v%s %s│%s Size: %s%-8d%s %s│%s User: %s%-6s%s %s│%s IP: %s%s%s%s",
			Dim, requestID, Reset,
			statusColor, Reset,
			getStatusBadge(statusCode),
			methodColor+method+Reset,
			BoldWhite, truncateString(path, 25), Reset,
			Dim, Reset,
			latencyColor, latency.Round(time.Microsecond), Reset,
			Dim, Reset,
			Cyan, responseSize, Reset,
			Dim, Reset,
			Magenta, userStr, Reset,
			Dim, Reset,
			Yellow, clientIP, Reset,
			getQueryAndReferer(query, referer),
		)
	}
}

// getMethodColor returns color based on HTTP method
func getMethodColor(method string) string {
	switch method {
	case "GET":
		return BoldGreen
	case "POST":
		return BoldCyan
	case "PUT":
		return BoldYellow
	case "PATCH":
		return BoldMagenta
	case "DELETE":
		return BoldRed
	case "OPTIONS":
		return Dim
	case "HEAD":
		return Dim
	default:
		return White
	}
}

// getStatusColor returns color based on HTTP status code
func getStatusColor(code int) string {
	switch {
	case code >= 200 && code < 300:
		return Green
	case code >= 300 && code < 400:
		return Cyan
	case code >= 400 && code < 500:
		return Yellow
	case code >= 500:
		return Red
	default:
		return White
	}
}

// getStatusBadge returns a colored status badge
func getStatusBadge(code int) string {
	switch {
	case code >= 200 && code < 300:
		return fmt.Sprintf("%s%s %d %s", BgGreen, BoldBlack, code, Reset)
	case code >= 300 && code < 400:
		return fmt.Sprintf("%s%s %d %s", BgCyan, BoldBlack, code, Reset)
	case code >= 400 && code < 500:
		return fmt.Sprintf("%s%s %d %s", BgYellow, BoldBlack, code, Reset)
	case code >= 500:
		return fmt.Sprintf("%s%s %d %s", BgRed, BoldWhite, code, Reset)
	default:
		return fmt.Sprintf("%s%s %d %s", BgWhite, BoldBlack, code, Reset)
	}
}

// getLatencyColor returns color based on response latency
func getLatencyColor(latency time.Duration) string {
	switch {
	case latency < 100*time.Millisecond:
		return Green
	case latency < 500*time.Millisecond:
		return Yellow
	case latency < 1*time.Second:
		return BoldYellow
	default:
		return BoldRed
	}
}

// getQueryAndReferer returns formatted query and referer if present
func getQueryAndReferer(query, referer string) string {
	result := ""
	if query != "" {
		result += fmt.Sprintf(" %s│%s Query: %s%s%s", Dim, Reset, Dim, truncateString(query, 50), Reset)
	}
	if referer != "" {
		result += fmt.Sprintf(" %s│%s Ref: %s%s%s", Dim, Reset, Dim, truncateString(referer, 30), Reset)
	}
	return result
}

// truncateString truncates a string to maxLen and adds "..." if truncated
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
