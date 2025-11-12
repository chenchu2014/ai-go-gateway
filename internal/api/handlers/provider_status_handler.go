package handlers

import (
	"github.com/gin-gonic/gin"
	"personal/ai-go-gateway/internal/api"
	"personal/ai-go-gateway/internal/providers"
)

// ProviderStatusHandler handles provider status queries.
type ProviderStatusHandler struct {
	registry  *providers.ProviderRegistry
	formatter *api.ResponseFormatter
}

// NewProviderStatusHandler creates a new provider status handler.
func NewProviderStatusHandler(registry *providers.ProviderRegistry, formatter *api.ResponseFormatter) *ProviderStatusHandler {
	return &ProviderStatusHandler{
		registry:  registry,
		formatter: formatter,
	}
}

// ProviderStatus represents provider status information.
type ProviderStatus struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Priority int    `json:"priority"`
	Enabled  bool   `json:"enabled"`
}

// HandleListProviders lists all registered providers.
func (h *ProviderStatusHandler) HandleListProviders(c *gin.Context) {
	providers := h.registry.ListProviders()

	statusList := make([]ProviderStatus, len(providers))
	for i, p := range providers {
		status := "active"
		if !p.Enabled {
			status = "disabled"
		}

		statusList[i] = ProviderStatus{
			ID:       p.ID,
			Name:     p.Name,
			Status:   status,
			Priority: p.Priority,
			Enabled:  p.Enabled,
		}
	}

	h.formatter.Success(c, gin.H{
		"providers": statusList,
	})
}

// TenantPolicyResponse represents tenant policy information.
type TenantPolicyResponse struct {
	TenantID       string   `json:"tenant_id"`
	AllowedProviders []string `json:"allowed_providers"`
	RateLimit      int      `json:"rate_limit_per_min"`
	BurstLimit     int      `json:"burst_limit"`
	QuotaRemaining int      `json:"quota_remaining"`
}

// HandleGetTenantPolicy retrieves tenant policy (placeholder).
func (h *ProviderStatusHandler) HandleGetTenantPolicy(c *gin.Context) {
	tenantID := c.Param("tenantId")

	// TODO: Load from etcd in Phase 4
	// For now, return mock data
	policy := TenantPolicyResponse{
		TenantID:         tenantID,
		AllowedProviders: []string{"openai", "ernie-bot"},
		RateLimit:        100,
		BurstLimit:       10,
		QuotaRemaining:   50000,
	}

	h.formatter.Success(c, policy)
}

