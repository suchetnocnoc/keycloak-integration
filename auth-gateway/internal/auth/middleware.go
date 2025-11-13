package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthRequired ensures that a valid session cookie exists
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie("auth_session")
		if err != nil || cookie == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"details": "Session cookie is missing.",
			})
			c.Abort()
			return
		}

		if _, exists := tokenStore[cookie]; !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"details": "Invalid or expired session ID in token store.",
			})
			c.Abort()
			return
		}

		// Attach session ID to context for downstream handlers
		c.Set("sessionID", cookie)
		c.Next()
	}
}

// CORSMiddleware sets CORS headers for browser requests
func CORSMiddleware(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin == allowedOrigin {
			c.Header("Access-Control-Allow-Origin", origin)
		}
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
