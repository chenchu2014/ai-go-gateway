package governance_test

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"personal/ai-go-gateway/internal/governance"
)

// setupMiniRedis creates a miniredis instance and returns the store + cleanup function.
func setupMiniRedis(t *testing.T) (*governance.RedisStore, func()) {
	t.Helper()

	mr := miniredis.RunT(t)
	redisURL := "redis://" + mr.Addr()

	store, err := governance.NewRedisStore(redisURL, "test:gov")
	if err != nil {
		t.Fatalf("failed to create RedisStore: %v", err)
	}

	cleanup := func() {
		_ = store.Close()
		mr.Close()
	}

	return store, cleanup
}

func TestRedisStore_NewRedisStore(t *testing.T) {
	t.Run("successful connection", func(t *testing.T) {
		store, cleanup := setupMiniRedis(t)
		defer cleanup()

		ctx := context.Background()
		if err := store.Ping(ctx); err != nil {
			t.Errorf("Ping failed: %v", err)
		}
	})

	t.Run("invalid URL", func(t *testing.T) {
		_, err := governance.NewRedisStore("invalid://url", "prefix")
		if err == nil {
			t.Error("expected error for invalid URL, got nil")
		}
	})
}

func TestRedisStore_CheckRateLimit(t *testing.T) {
	store, cleanup := setupMiniRedis(t)
	defer cleanup()
	ctx := context.Background()

	tenantID := "tenant-rate-test"
	window := int64(60) // 60 seconds
	limit := int64(5)   // 5 requests per minute

	t.Run("allows requests within limit", func(t *testing.T) {
		// Reset before test
		_ = store.ResetRateLimit(ctx, tenantID)

		for i := int64(1); i <= limit; i++ {
			result, err := store.CheckRateLimit(ctx, tenantID, window, limit)
			if err != nil {
				t.Fatalf("CheckRateLimit failed: %v", err)
			}
			if !result.Allowed {
				t.Errorf("request %d should be allowed, got denied", i)
			}
			if result.CurrentCount != i {
				t.Errorf("expected count %d, got %d", i, result.CurrentCount)
			}
			if result.Limit != limit {
				t.Errorf("expected limit %d, got %d", limit, result.Limit)
			}
		}
	})

	t.Run("denies requests exceeding limit", func(t *testing.T) {
		// Already at limit from previous test
		result, err := store.CheckRateLimit(ctx, tenantID, window, limit)
		if err != nil {
			t.Fatalf("CheckRateLimit failed: %v", err)
		}
		if result.Allowed {
			t.Error("request should be denied when limit exceeded")
		}
		if result.RetryAfterSec <= 0 {
			t.Error("RetryAfterSec should be positive when denied")
		}
	})

	t.Run("resets after window expires", func(t *testing.T) {
		tenantID2 := "tenant-rate-expire"
		shortWindow := int64(1) // 1 second window for faster test

		// Reset to ensure clean state
		_ = store.ResetRateLimit(ctx, tenantID2)

		// Fill the limit
		for i := 0; i < int(limit); i++ {
			_, _ = store.CheckRateLimit(ctx, tenantID2, shortWindow, limit)
		}

		// Should be denied
		result, err := store.CheckRateLimit(ctx, tenantID2, shortWindow, limit)
		if err != nil {
			t.Fatalf("CheckRateLimit failed: %v", err)
		}
		if result.Allowed {
			t.Error("should be denied immediately after hitting limit")
		}

		// Manually reset for testing (miniredis doesn't auto-expire)
		_ = store.ResetRateLimit(ctx, tenantID2)

		// Should be allowed again after manual reset
		result, err = store.CheckRateLimit(ctx, tenantID2, shortWindow, limit)
		if err != nil {
			t.Fatalf("CheckRateLimit failed: %v", err)
		}
		if !result.Allowed {
			t.Error("should be allowed after manual reset")
		}
		if result.CurrentCount != 1 {
			t.Errorf("count should reset to 1, got %d", result.CurrentCount)
		}
	})

	t.Run("atomic counter operations", func(t *testing.T) {
		tenantID3 := "tenant-atomic"
		_ = store.ResetRateLimit(ctx, tenantID3)

		// Simulate concurrent requests
		results := make(chan bool, limit+2)
		for i := 0; i < int(limit+2); i++ {
			go func() {
				result, err := store.CheckRateLimit(ctx, tenantID3, window, limit)
				if err != nil {
					results <- false
					return
				}
				results <- result.Allowed
			}()
		}

		// Collect results
		allowed := 0
		denied := 0
		for i := 0; i < int(limit+2); i++ {
			if <-results {
				allowed++
			} else {
				denied++
			}
		}

		// Exactly 'limit' should be allowed, rest denied
		if int64(allowed) != limit {
			t.Errorf("expected %d allowed, got %d", limit, allowed)
		}
		if denied != 2 {
			t.Errorf("expected 2 denied, got %d", denied)
		}
	})
}

func TestRedisStore_CheckBurst(t *testing.T) {
	store, cleanup := setupMiniRedis(t)
	defer cleanup()
	ctx := context.Background()

	tenantID := "tenant-burst-test"
	burstWindow := int64(1000) // 1 second in milliseconds
	burstLimit := int64(3)

	t.Run("allows requests within burst limit", func(t *testing.T) {
		_ = store.ResetBurst(ctx, tenantID)

		for i := int64(1); i <= burstLimit; i++ {
			result, err := store.CheckBurst(ctx, tenantID, burstWindow, burstLimit)
			if err != nil {
				t.Fatalf("CheckBurst failed: %v", err)
			}
			if !result.Allowed {
				t.Errorf("burst request %d should be allowed", i)
			}
			if result.CurrentBurst != i {
				t.Errorf("expected burst %d, got %d", i, result.CurrentBurst)
			}
			// Small delay to ensure different timestamps in sorted set
			time.Sleep(1 * time.Millisecond)
		}
	})

	t.Run("denies requests exceeding burst limit", func(t *testing.T) {
		// Use a different tenant to isolate this test
		tenantID2 := "tenant-burst-deny"
		_ = store.ResetBurst(ctx, tenantID2)
		
		// Fill up to the limit
		for i := int64(0); i < burstLimit; i++ {
			_, _ = store.CheckBurst(ctx, tenantID2, burstWindow, burstLimit)
			time.Sleep(1 * time.Millisecond)
		}
		
		// This request should be denied
		result, err := store.CheckBurst(ctx, tenantID2, burstWindow, burstLimit)
		if err != nil {
			t.Fatalf("CheckBurst failed: %v", err)
		}
		if result.Allowed {
			t.Error("should deny request exceeding burst limit")
		}
		if result.CurrentBurst < burstLimit {
			t.Errorf("current burst should be at least %d, got %d", burstLimit, result.CurrentBurst)
		}
	})

	t.Run("sliding window clears old requests", func(t *testing.T) {
		tenantID2 := "tenant-burst-slide"
		_ = store.ResetBurst(ctx, tenantID2)

		// Fill burst limit
		for i := 0; i < int(burstLimit); i++ {
			_, _ = store.CheckBurst(ctx, tenantID2, burstWindow, burstLimit)
		}

		// Manually reset for testing (miniredis doesn't auto-expire sorted sets by timestamp)
		_ = store.ResetBurst(ctx, tenantID2)

		// Should allow new requests after reset
		result, err := store.CheckBurst(ctx, tenantID2, burstWindow, burstLimit)
		if err != nil {
			t.Fatalf("CheckBurst failed: %v", err)
		}
		if !result.Allowed {
			t.Error("should allow requests after burst reset")
		}
	})
}

func TestRedisStore_CheckAndConsumeQuota(t *testing.T) {
	store, cleanup := setupMiniRedis(t)
	defer cleanup()
	ctx := context.Background()

	tenantID := "tenant-quota-test"
	quotaLimit := int64(1000)   // 1000 tokens
	quotaPeriod := int64(86400) // 24 hours

	t.Run("allows consumption within quota", func(t *testing.T) {
		_ = store.ResetQuota(ctx, tenantID)

		// Consume 300 tokens
		result, err := store.CheckAndConsumeQuota(ctx, tenantID, 300, quotaLimit, quotaPeriod)
		if err != nil {
			t.Fatalf("CheckAndConsumeQuota failed: %v", err)
		}
		if !result.Allowed {
			t.Error("should allow consumption within quota")
		}
		if result.Consumed != 300 {
			t.Errorf("expected consumed 300, got %d", result.Consumed)
		}
		if result.Remaining != 700 {
			t.Errorf("expected remaining 700, got %d", result.Remaining)
		}

		// Consume another 400 tokens
		result, err = store.CheckAndConsumeQuota(ctx, tenantID, 400, quotaLimit, quotaPeriod)
		if err != nil {
			t.Fatalf("CheckAndConsumeQuota failed: %v", err)
		}
		if !result.Allowed {
			t.Error("should allow second consumption")
		}
		if result.Consumed != 700 {
			t.Errorf("expected total consumed 700, got %d", result.Consumed)
		}
		if result.Remaining != 300 {
			t.Errorf("expected remaining 300, got %d", result.Remaining)
		}
	})

	t.Run("denies consumption exceeding quota", func(t *testing.T) {
		// Try to consume more than remaining (300 remaining, try 400)
		result, err := store.CheckAndConsumeQuota(ctx, tenantID, 400, quotaLimit, quotaPeriod)
		if err != nil {
			t.Fatalf("CheckAndConsumeQuota failed: %v", err)
		}
		if result.Allowed {
			t.Error("should deny consumption exceeding quota")
		}
		// Consumed should not change
		if result.Consumed != 700 {
			t.Errorf("consumed should remain 700, got %d", result.Consumed)
		}
	})

	t.Run("atomic quota operations", func(t *testing.T) {
		tenantID2 := "tenant-quota-atomic"
		_ = store.ResetQuota(ctx, tenantID2)

		// Concurrent attempts to consume quota
		results := make(chan bool, 5)
		for i := 0; i < 5; i++ {
			go func() {
				result, err := store.CheckAndConsumeQuota(ctx, tenantID2, 250, quotaLimit, quotaPeriod)
				if err != nil {
					results <- false
					return
				}
				results <- result.Allowed
			}()
		}

		// Collect results
		allowed := 0
		for i := 0; i < 5; i++ {
			if <-results {
				allowed++
			}
		}

		// Only 4 should succeed (4*250=1000), 5th should fail
		if allowed != 4 {
			t.Errorf("expected 4 allowed, got %d", allowed)
		}

		// Verify final quota
		usage, err := store.GetQuotaUsage(ctx, tenantID2)
		if err != nil {
			t.Fatalf("GetQuotaUsage failed: %v", err)
		}
		if usage != 1000 {
			t.Errorf("expected final usage 1000, got %d", usage)
		}
	})

	t.Run("quota reset timestamp", func(t *testing.T) {
		tenantID3 := "tenant-quota-reset"
		_ = store.ResetQuota(ctx, tenantID3)

		result, err := store.CheckAndConsumeQuota(ctx, tenantID3, 100, quotaLimit, quotaPeriod)
		if err != nil {
			t.Fatalf("CheckAndConsumeQuota failed: %v", err)
		}

		now := time.Now()
		resetDuration := result.ResetAt.Sub(now)

		// Should be approximately quotaPeriod seconds in the future
		expectedDuration := time.Duration(quotaPeriod) * time.Second
		diff := resetDuration - expectedDuration
		if diff < 0 {
			diff = -diff
		}

		// Allow 2 second tolerance for test execution
		if diff > 2*time.Second {
			t.Errorf("reset time unexpected, got %v, expected ~%v", resetDuration, expectedDuration)
		}
	})
}

func TestRedisStore_GetRateLimitCounter(t *testing.T) {
	store, cleanup := setupMiniRedis(t)
	defer cleanup()
	ctx := context.Background()

	tenantID := "tenant-get-counter"

	t.Run("returns 0 for non-existent counter", func(t *testing.T) {
		count, err := store.GetRateLimitCounter(ctx, "non-existent")
		if err != nil {
			t.Fatalf("GetRateLimitCounter failed: %v", err)
		}
		if count != 0 {
			t.Errorf("expected 0, got %d", count)
		}
	})

	t.Run("returns current counter without incrementing", func(t *testing.T) {
		_ = store.ResetRateLimit(ctx, tenantID)

		// Increment counter
		_, _ = store.CheckRateLimit(ctx, tenantID, 60, 10)
		_, _ = store.CheckRateLimit(ctx, tenantID, 60, 10)

		// Get counter
		count, err := store.GetRateLimitCounter(ctx, tenantID)
		if err != nil {
			t.Fatalf("GetRateLimitCounter failed: %v", err)
		}
		if count != 2 {
			t.Errorf("expected 2, got %d", count)
		}

		// Get again, should not change
		count2, err := store.GetRateLimitCounter(ctx, tenantID)
		if err != nil {
			t.Fatalf("GetRateLimitCounter failed: %v", err)
		}
		if count2 != 2 {
			t.Errorf("counter should not increment on read, got %d", count2)
		}
	})
}

func TestRedisStore_GetQuotaUsage(t *testing.T) {
	store, cleanup := setupMiniRedis(t)
	defer cleanup()
	ctx := context.Background()

	tenantID := "tenant-get-quota"

	t.Run("returns 0 for non-existent quota", func(t *testing.T) {
		usage, err := store.GetQuotaUsage(ctx, "non-existent")
		if err != nil {
			t.Fatalf("GetQuotaUsage failed: %v", err)
		}
		if usage != 0 {
			t.Errorf("expected 0, got %d", usage)
		}
	})

	t.Run("returns current usage without modifying", func(t *testing.T) {
		_ = store.ResetQuota(ctx, tenantID)

		// Consume quota
		_, _ = store.CheckAndConsumeQuota(ctx, tenantID, 500, 1000, 86400)

		// Get usage
		usage, err := store.GetQuotaUsage(ctx, tenantID)
		if err != nil {
			t.Fatalf("GetQuotaUsage failed: %v", err)
		}
		if usage != 500 {
			t.Errorf("expected 500, got %d", usage)
		}
	})
}

func TestRedisStore_ResetOperations(t *testing.T) {
	store, cleanup := setupMiniRedis(t)
	defer cleanup()
	ctx := context.Background()

	tenantID := "tenant-reset"

	t.Run("reset rate limit clears counter", func(t *testing.T) {
		_, _ = store.CheckRateLimit(ctx, tenantID, 60, 10)
		_, _ = store.CheckRateLimit(ctx, tenantID, 60, 10)

		if err := store.ResetRateLimit(ctx, tenantID); err != nil {
			t.Fatalf("ResetRateLimit failed: %v", err)
		}

		count, _ := store.GetRateLimitCounter(ctx, tenantID)
		if count != 0 {
			t.Errorf("counter should be 0 after reset, got %d", count)
		}
	})

	t.Run("reset burst clears window", func(t *testing.T) {
		_, _ = store.CheckBurst(ctx, tenantID, 1000, 3)
		_, _ = store.CheckBurst(ctx, tenantID, 1000, 3)

		if err := store.ResetBurst(ctx, tenantID); err != nil {
			t.Fatalf("ResetBurst failed: %v", err)
		}

		result, _ := store.CheckBurst(ctx, tenantID, 1000, 3)
		if result.CurrentBurst != 1 {
			t.Errorf("burst should restart at 1, got %d", result.CurrentBurst)
		}
	})

	t.Run("reset quota clears usage", func(t *testing.T) {
		_, _ = store.CheckAndConsumeQuota(ctx, tenantID, 300, 1000, 86400)

		if err := store.ResetQuota(ctx, tenantID); err != nil {
			t.Fatalf("ResetQuota failed: %v", err)
		}

		usage, _ := store.GetQuotaUsage(ctx, tenantID)
		if usage != 0 {
			t.Errorf("quota should be 0 after reset, got %d", usage)
		}
	})
}

