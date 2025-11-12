package governance

import (
	"context"
	_ "embed"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore wraps a Redis client for governance operations (rate limiting, quota tracking).
// It uses Lua scripts to ensure atomic counter updates and policy checks.
type RedisStore struct {
	client     redis.UniversalClient
	keyPrefix  string
	rateLua    *redis.Script // Lua script for rate limiting
	burstLua   *redis.Script // Lua script for burst control
	quotaLua   *redis.Script // Lua script for quota tracking
}

// RateLimitResult represents the outcome of a rate limit check.
type RateLimitResult struct {
	Allowed       bool
	CurrentCount  int64
	Limit         int64
	ResetAt       time.Time
	RetryAfterSec int64
}

// BurstCheckResult represents the outcome of a burst control check.
type BurstCheckResult struct {
	Allowed      bool
	CurrentBurst int64
	BurstLimit   int64
	RetryAfterMs int64
}

// QuotaResult represents the outcome of a quota check/update.
type QuotaResult struct {
	Allowed       bool
	Consumed      int64
	Remaining     int64
	QuotaLimit    int64
	ResetAt       time.Time
}

//go:embed scripts/rate_limit.lua
var rateLimitScript string

//go:embed scripts/burst_check.lua
var burstCheckScript string

//go:embed scripts/quota_check.lua
var quotaCheckScript string

// NewRedisStore creates a RedisStore instance with embedded Lua scripts.
// redisURL supports redis://, rediss://, or redis-sentinel:// schemes.
func NewRedisStore(redisURL, keyPrefix string) (*RedisStore, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Redis URL: %w", err)
	}

	client := redis.NewClient(opts)

	// Verify connectivity
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisStore{
		client:    client,
		keyPrefix: keyPrefix,
		rateLua:   redis.NewScript(rateLimitScript),
		burstLua:  redis.NewScript(burstCheckScript),
		quotaLua:  redis.NewScript(quotaCheckScript),
	}, nil
}

// CheckRateLimit atomically checks and updates rate limit counters for a given tenant.
// window is the time window in seconds (e.g., 60 for per-minute limit).
// limit is the maximum allowed requests in the window.
func (rs *RedisStore) CheckRateLimit(ctx context.Context, tenantID string, window int64, limit int64) (*RateLimitResult, error) {
	key := fmt.Sprintf("%s:rate:%s", rs.keyPrefix, tenantID)
	now := time.Now().Unix()

	// Script arguments: KEYS[1]=key, ARGV[1]=now, ARGV[2]=window, ARGV[3]=limit
	result, err := rs.rateLua.Run(ctx, rs.client, []string{key}, now, window, limit).Result()
	if err != nil {
		return nil, fmt.Errorf("rate limit script failed: %w", err)
	}

	resultSlice := result.([]interface{})
	allowed := resultSlice[0].(int64) == 1
	currentCount := resultSlice[1].(int64)
	ttl := resultSlice[2].(int64)

	resetAt := time.Unix(now+ttl, 0)
	retryAfter := int64(0)
	if !allowed {
		retryAfter = ttl
	}

	return &RateLimitResult{
		Allowed:       allowed,
		CurrentCount:  currentCount,
		Limit:         limit,
		ResetAt:       resetAt,
		RetryAfterSec: retryAfter,
	}, nil
}

// CheckBurst atomically checks burst control for sudden traffic spikes.
// burstWindow is typically shorter (e.g., 1 second) than rate limit window.
// burstLimit is the maximum allowed requests in the burst window.
func (rs *RedisStore) CheckBurst(ctx context.Context, tenantID string, burstWindow int64, burstLimit int64) (*BurstCheckResult, error) {
	key := fmt.Sprintf("%s:burst:%s", rs.keyPrefix, tenantID)
	nowMs := time.Now().UnixMilli()

	// Script arguments: KEYS[1]=key, ARGV[1]=nowMs, ARGV[2]=burstWindowMs, ARGV[3]=burstLimit
	result, err := rs.burstLua.Run(ctx, rs.client, []string{key}, nowMs, burstWindow, burstLimit).Result()
	if err != nil {
		return nil, fmt.Errorf("burst check script failed: %w", err)
	}

	resultSlice := result.([]interface{})
	allowed := resultSlice[0].(int64) == 1
	currentBurst := resultSlice[1].(int64)
	retryAfterMs := resultSlice[2].(int64)

	return &BurstCheckResult{
		Allowed:      allowed,
		CurrentBurst: currentBurst,
		BurstLimit:   burstLimit,
		RetryAfterMs: retryAfterMs,
	}, nil
}

// CheckAndConsumeQuota atomically checks and consumes token quota for a tenant.
// quotaLimit is the total allowed tokens (e.g., monthly quota).
// tokensToConsume is the number of tokens requested for this operation.
// quotaPeriod is the reset period in seconds (e.g., 2592000 for 30 days).
func (rs *RedisStore) CheckAndConsumeQuota(ctx context.Context, tenantID string, tokensToConsume int64, quotaLimit int64, quotaPeriod int64) (*QuotaResult, error) {
	key := fmt.Sprintf("%s:quota:%s", rs.keyPrefix, tenantID)
	now := time.Now().Unix()

	// Script arguments: KEYS[1]=key, ARGV[1]=now, ARGV[2]=tokensToConsume, ARGV[3]=quotaLimit, ARGV[4]=quotaPeriod
	result, err := rs.quotaLua.Run(ctx, rs.client, []string{key}, now, tokensToConsume, quotaLimit, quotaPeriod).Result()
	if err != nil {
		return nil, fmt.Errorf("quota check script failed: %w", err)
	}

	resultSlice := result.([]interface{})
	allowed := resultSlice[0].(int64) == 1
	consumed := resultSlice[1].(int64)
	remaining := resultSlice[2].(int64)
	resetTs := resultSlice[3].(int64)

	return &QuotaResult{
		Allowed:    allowed,
		Consumed:   consumed,
		Remaining:  remaining,
		QuotaLimit: quotaLimit,
		ResetAt:    time.Unix(resetTs, 0),
	}, nil
}

// ResetRateLimit clears rate limit counters for a tenant (for testing/admin operations).
func (rs *RedisStore) ResetRateLimit(ctx context.Context, tenantID string) error {
	key := fmt.Sprintf("%s:rate:%s", rs.keyPrefix, tenantID)
	return rs.client.Del(ctx, key).Err()
}

// ResetBurst clears burst counters for a tenant.
func (rs *RedisStore) ResetBurst(ctx context.Context, tenantID string) error {
	key := fmt.Sprintf("%s:burst:%s", rs.keyPrefix, tenantID)
	return rs.client.Del(ctx, key).Err()
}

// ResetQuota clears quota counters for a tenant.
func (rs *RedisStore) ResetQuota(ctx context.Context, tenantID string) error {
	key := fmt.Sprintf("%s:quota:%s", rs.keyPrefix, tenantID)
	return rs.client.Del(ctx, key).Err()
}

// GetRateLimitCounter retrieves current rate limit counter without incrementing (for monitoring).
func (rs *RedisStore) GetRateLimitCounter(ctx context.Context, tenantID string) (int64, error) {
	key := fmt.Sprintf("%s:rate:%s", rs.keyPrefix, tenantID)
	val, err := rs.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to get rate limit counter: %w", err)
	}
	count, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid counter value: %w", err)
	}
	return count, nil
}

// GetQuotaUsage retrieves current quota usage without modifying it.
func (rs *RedisStore) GetQuotaUsage(ctx context.Context, tenantID string) (int64, error) {
	key := fmt.Sprintf("%s:quota:%s", rs.keyPrefix, tenantID)
	val, err := rs.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to get quota usage: %w", err)
	}
	usage, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid quota value: %w", err)
	}
	return usage, nil
}

// Close closes the Redis client connection.
func (rs *RedisStore) Close() error {
	return rs.client.Close()
}

// Ping verifies Redis connectivity.
func (rs *RedisStore) Ping(ctx context.Context) error {
	return rs.client.Ping(ctx).Err()
}

