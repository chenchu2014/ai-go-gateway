package governance

import (
	"context"
	"fmt"
	"time"
)

// Engine enforces governance policies for requests.
type Engine struct {
	store  *RedisStore
	config EngineConfig
}

// EngineConfig holds configuration for the governance engine.
type EngineConfig struct {
	EnableRateLimit  bool
	EnableBurst      bool
	EnableQuota      bool
	DefaultRateLimit int64
	DefaultBurst     int64
}

// PolicyDecision represents the result of a governance check.
type PolicyDecision struct {
	Allowed       bool
	Reason        string
	RetryAfterSec *int64
	RetryAfterMs  *int64
	QuotaRemaining *int64
	Metadata      map[string]string
}

// TenantPolicy represents a tenant's governance policy.
type TenantPolicy struct {
	TenantID           string
	RateLimitPerMin    int64
	BurstLimit         int64
	ConcurrencyCeiling int64
	QuotaTokens        int64
	QuotaPeriod        int64
	Enabled            bool
}

// GlobalPolicy represents global limits.
type GlobalPolicy struct {
	MaxRatePerMin  int64
	MaxBurst       int64
	MaxConcurrency int64
}

// NewEngine creates a new governance engine.
func NewEngine(store *RedisStore, config EngineConfig) *Engine {
	return &Engine{
		store:  store,
		config: config,
	}
}

// CheckPolicy checks if a request should be allowed based on governance policies.
func (e *Engine) CheckPolicy(ctx context.Context, tenantID string, tokensToConsume int64) (*PolicyDecision, error) {
	decision := &PolicyDecision{
		Allowed:  true,
		Metadata: make(map[string]string),
	}

	// Load tenant policy (in real implementation, load from etcd)
	policy := e.loadTenantPolicy(tenantID)

	// Check rate limit
	if e.config.EnableRateLimit && policy.RateLimitPerMin > 0 {
		rateResult, err := e.store.CheckRateLimit(ctx, tenantID, 60, policy.RateLimitPerMin)
		if err != nil {
			return nil, fmt.Errorf("rate limit check failed: %w", err)
		}

		if !rateResult.Allowed {
			decision.Allowed = false
			decision.Reason = "rate_limit_exceeded"
			decision.RetryAfterSec = &rateResult.RetryAfterSec
			decision.Metadata["rate_limit"] = fmt.Sprintf("%d/%d", rateResult.CurrentCount, rateResult.Limit)
			return decision, nil
		}

		decision.Metadata["rate_count"] = fmt.Sprintf("%d", rateResult.CurrentCount)
	}

	// Check burst limit
	if e.config.EnableBurst && policy.BurstLimit > 0 {
		burstResult, err := e.store.CheckBurst(ctx, tenantID, 1000, policy.BurstLimit)
		if err != nil {
			return nil, fmt.Errorf("burst check failed: %w", err)
		}

		if !burstResult.Allowed {
			decision.Allowed = false
			decision.Reason = "burst_limit_exceeded"
			decision.RetryAfterMs = &burstResult.RetryAfterMs
			decision.Metadata["burst_count"] = fmt.Sprintf("%d/%d", burstResult.CurrentBurst, burstResult.BurstLimit)
			return decision, nil
		}
	}

	// Check quota
	if e.config.EnableQuota && policy.QuotaTokens > 0 && tokensToConsume > 0 {
		quotaResult, err := e.store.CheckAndConsumeQuota(ctx, tenantID, tokensToConsume, policy.QuotaTokens, policy.QuotaPeriod)
		if err != nil {
			return nil, fmt.Errorf("quota check failed: %w", err)
		}

		if !quotaResult.Allowed {
			decision.Allowed = false
			decision.Reason = "quota_exceeded"
			decision.QuotaRemaining = &quotaResult.Remaining
			decision.Metadata["quota_consumed"] = fmt.Sprintf("%d/%d", quotaResult.Consumed, quotaResult.QuotaLimit)
			decision.Metadata["reset_at"] = quotaResult.ResetAt.Format(time.RFC3339)
			return decision, nil
		}

		decision.QuotaRemaining = &quotaResult.Remaining
		decision.Metadata["quota_remaining"] = fmt.Sprintf("%d", quotaResult.Remaining)
	}

	return decision, nil
}

// CheckGlobalPolicy checks global limits.
func (e *Engine) CheckGlobalPolicy(ctx context.Context, global GlobalPolicy) (*PolicyDecision, error) {
	decision := &PolicyDecision{
		Allowed:  true,
		Metadata: make(map[string]string),
	}

	if global.MaxRatePerMin > 0 {
		result, err := e.store.CheckRateLimit(ctx, "global", 60, global.MaxRatePerMin)
		if err != nil {
			return nil, err
		}

		if !result.Allowed {
			decision.Allowed = false
			decision.Reason = "global_rate_limit_exceeded"
			decision.RetryAfterSec = &result.RetryAfterSec
			return decision, nil
		}
	}

	return decision, nil
}

// loadTenantPolicy loads policy for a tenant (placeholder, will load from etcd).
func (e *Engine) loadTenantPolicy(tenantID string) TenantPolicy {
	// TODO: Load from etcd in Phase 4
	// For now, return default policy
	return TenantPolicy{
		TenantID:        tenantID,
		RateLimitPerMin: e.config.DefaultRateLimit,
		BurstLimit:      e.config.DefaultBurst,
		QuotaTokens:     100000,
		QuotaPeriod:     86400, // 24 hours
		Enabled:         true,
	}
}

// GetPolicyStatus returns current policy status for a tenant.
func (e *Engine) GetPolicyStatus(ctx context.Context, tenantID string) (map[string]interface{}, error) {
	policy := e.loadTenantPolicy(tenantID)

	// Get current usage
	rateCount, _ := e.store.GetRateLimitCounter(ctx, tenantID)
	quotaUsage, _ := e.store.GetQuotaUsage(ctx, tenantID)

	return map[string]interface{}{
		"tenant_id":         tenantID,
		"rate_limit":        policy.RateLimitPerMin,
		"current_rate":      rateCount,
		"burst_limit":       policy.BurstLimit,
		"quota_limit":       policy.QuotaTokens,
		"quota_consumed":    quotaUsage,
		"quota_remaining":   policy.QuotaTokens - quotaUsage,
		"enabled":           policy.Enabled,
	}, nil
}

