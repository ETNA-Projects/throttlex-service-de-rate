// Package middleware provides HTTP middleware for the Gin framework.
// auth.go implements API Key authentication and role-based access control.
package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIKeyStore defines the minimal interface for API key lookup.
// Any repository implementing this method can be used as a backing store.
type APIKeyStore interface {
	GetByKey(ctx context.Context, key string) (tenantID, role string, err error)
}

// APIKeyAuth returns a Gin middleware that validates the X-API-Key header.
// On success, it sets "authTenantId" and "authRole" in the Gin context.
// On failure, it aborts with 401 Unauthorized.
func APIKeyAuth(store APIKeyStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if key == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing X-API-Key header",
			})
			return
		}

		tenantID, role, err := store.GetByKey(c.Request.Context(), key)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid API key",
			})
			return
		}

		c.Set("authTenantId", tenantID)
		c.Set("authRole", role)
		c.Next()
	}
}

// RequireAdmin returns a Gin middleware that restricts access to admin role.
// Must be used after APIKeyAuth middleware.
// Returns 403 Forbidden if the authenticated role is not "admin".
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("authRole")
		if role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "admin access required",
			})
			return
		}
		c.Next()
	}
}
