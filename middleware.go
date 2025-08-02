package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ClerkAuthMiddleware validates the Clerk user ID from the header
func ClerkAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user ID from header (you might want to validate JWT token here)
		userID := c.GetHeader("X-Clerk-User-ID")

		// For production, you should validate the Clerk JWT token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing authentication"})
			c.Abort()
			return
		}

		// In production, validate the JWT token with Clerk's public key
		// For now, we'll just check if it exists
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Set user ID in context
		c.Set("userID", userID)
		c.Next()
	}
}
