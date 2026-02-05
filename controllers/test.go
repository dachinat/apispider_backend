package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// TestCookies sets various cookies for testing
func TestCookies(c *gin.Context) {
	// Cookie 1: Basic session cookie with HttpOnly and Secure
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "session_id",
		Value:    "abc123xyz789",
		Path:     "/",
		Domain:   "",
		Expires:  time.Now().Add(24 * time.Hour),
		MaxAge:   86400,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})

	// Cookie 2: User preference cookie
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "user_pref",
		Value:    "dark_mode",
		Path:     "/",
		MaxAge:   2592000, // 30 days
		HttpOnly: false,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})

	// Cookie 3: Authentication token
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "auth_token",
		Value:    "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9",
		Path:     "/api",
		Expires:  time.Now().Add(7 * 24 * time.Hour),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})

	// Cookie 4: Tracking cookie with None SameSite
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "tracking_id",
		Value:    "track_12345",
		Path:     "/",
		MaxAge:   31536000, // 1 year
		HttpOnly: false,
		Secure:   true,
		SameSite: http.SameSiteNoneMode,
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "Cookies set successfully!",
		"cookies": []string{
			"session_id (HttpOnly, Secure, SameSite=Strict)",
			"user_pref (SameSite=Lax)",
			"auth_token (HttpOnly, Secure, SameSite=Strict)",
			"tracking_id (Secure, SameSite=None)",
		},
	})
}
