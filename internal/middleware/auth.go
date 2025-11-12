package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const TenantIDKey = "tenant_id"
const TenantIDHeader = "X-Tenant-ID"

// AuthPlaceholder is a placeholder authentication middleware.
// TODO: Implement actual authentication logic (API keys, JWT, etc.)
func AuthPlaceholder() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip auth for health check endpoints
		if c.Request.URL.Path == "/health" || c.Request.URL.Path == "/ready" {
			c.Next()
			return
		}

		// For now, extract tenant ID from header (in production, validate credentials first)
		tenantID := c.GetHeader(TenantIDHeader)

		if tenantID == "" {
			// Set a default tenant for development
			tenantID = "default-tenant"
		}

		// Store tenant ID in context
		c.Set(TenantIDKey, tenantID)

		c.Next()
	}
}

// GetTenantID retrieves the tenant ID from the context.
func GetTenantID(c *gin.Context) string {
	if tenantID, exists := c.Get(TenantIDKey); exists {
		if id, ok := tenantID.(string); ok {
			return id
		}
	}
	return ""
}

// RequireAuth enforces authentication (can be used on specific routes).
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := GetTenantID(c)

		if tenantID == "" || tenantID == "default-tenant" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "Valid tenant credentials required",
				"code":    "AUTH_REQUIRED",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

