// Package middleware provides HTTP middleware for the Gin framework.
// cors.go implements CORS headers for the dashboard frontend.
package middleware

import (
	"github.com/gin-gonic/gin"
)

// CORS returns a middleware that sets permissive CORS headers.
// Used to allow the Next.js dashboard to call the API from localhost:3000.
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, HEAD, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, X-API-Key")
		c.Header("Access-Control-Expose-Headers", "X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
