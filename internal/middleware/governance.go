package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"personal/ai-go-gateway/internal/governance"
)

// Governance middleware enforces rate limits and policies.
func Governance(engine *governance.Engine) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip governance for health endpoints
		if c.Request.URL.Path == "/health" || c.Request.URL.Path == "/ready" {
			c.Next()
			return
		}

		tenantID := GetTenantID(c)
		if tenantID == "" {
			c.Next() // Let auth middleware handle this
			return
		}

		// Check governance policy
		decision, err := engine.CheckPolicy(c.Request.Context(), tenantID, 0)
		if err != nil {
			// Log error but don't block request on transient failures
			c.Set("governance_error", err.Error())
			c.Next()
			return
		}

		// Store decision in context for observability
		c.Set("governance_decision", decision)

		if !decision.Allowed {
			// Build error response
			response := gin.H{
				"error": gin.H{
					"code":        decision.Reason,
					"message":     getGovernanceMessage(decision.Reason),
					"description": getGovernanceDescription(decision.Reason),
				},
				"meta": gin.H{
					"request_id": GetRequestID(c),
					"tenant_id":  tenantID,
				},
			}

		if decision.RetryAfterSec != nil {
			response["meta"].(gin.H)["retry_after"] = *decision.RetryAfterSec
			c.Header("Retry-After", fmt.Sprintf("%d", *decision.RetryAfterSec))
		}

			c.JSON(http.StatusTooManyRequests, response)
			c.Abort()
			return
		}

		c.Next()
	}
}

// GovernancePlaceholder is kept for backward compatibility.
func GovernancePlaceholder() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

func getGovernanceMessage(reason string) string {
	messages := map[string]string{
		"rate_limit_exceeded":  "Rate limit exceeded",
		"burst_limit_exceeded": "Too many requests in a short time",
		"quota_exceeded":       "Token quota exceeded",
	}
	if msg, ok := messages[reason]; ok {
		return msg
	}
	return "Governance policy violated"
}

func getGovernanceDescription(reason string) string {
	descriptions := map[string]string{
		"rate_limit_exceeded":  "You have exceeded the allowed request rate",
		"burst_limit_exceeded": "Please slow down and retry later",
		"quota_exceeded":       "Your token quota has been exhausted",
	}
	if desc, ok := descriptions[reason]; ok {
		return desc
	}
	return "This request violates tenant policy"
}

