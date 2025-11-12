package governance_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"personal/ai-go-gateway/internal/governance"
)

func TestRateLimitAlgorithm_BasicRateLimit(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()

	store, err := governance.NewRedisStore("redis://"+mr.Addr(), "test:gov")
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	tenantID := "tenant-rate-algo"
	window := int64(60)  // 60 seconds
	limit := int64(100)  // 100 requests per minute

	t.Run("allows requests within limit", func(t *testing.T) {
		_ = store.ResetRateLimit(ctx, tenantID)

		for i := 0; i < 100; i++ {
			result, err := store.CheckRateLimit(ctx, tenantID, window, limit)
			if err != nil {
				t.Fatalf("CheckRateLimit failed: %v", err)
			}
			if !result.Allowed {
				t.Errorf("Request %d should be allowed", i)
			}
		}
	})

	t.Run("denies requests exceeding limit", func(t *testing.T) {
		result, err := store.CheckRateLimit(ctx, tenantID, window, limit)
		if err != nil {
			t.Fatalf("CheckRateLimit failed: %v", err)
		}
		if result.Allowed {
			t.Error("Request should be denied after limit exceeded")
		}
		if result.RetryAfterSec <= 0 {
			t.Error("RetryAfterSec should be positive")
		}
	})
}

func TestRateLimitAlgorithm_BurstControl(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()

	store, err := governance.NewRedisStore("redis://"+mr.Addr(), "test:gov")
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	tenantID := "tenant-burst-algo"
	burstWindow := int64(1000) // 1 second
	burstLimit := int64(10)    // 10 requests per second

	t.Run("allows burst within limit", func(t *testing.T) {
		_ = store.ResetBurst(ctx, tenantID)

		for i := 0; i < 10; i++ {
			result, err := store.CheckBurst(ctx, tenantID, burstWindow, burstLimit)
			if err != nil {
				t.Fatalf("CheckBurst failed: %v", err)
			}
			if !result.Allowed {
				t.Errorf("Burst request %d should be allowed", i)
			}
			time.Sleep(1 * time.Millisecond) // Small delay for distinct timestamps
		}
	})

	t.Run("denies burst exceeding limit", func(t *testing.T) {
		result, err := store.CheckBurst(ctx, tenantID, burstWindow, burstLimit)
		if err != nil {
			t.Fatalf("CheckBurst failed: %v", err)
		}
		if result.Allowed {
			t.Error("Burst request should be denied")
		}
	})
}

func TestRateLimitAlgorithm_TenantAndGlobalOverlap(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()

	store, err := governance.NewRedisStore("redis://"+mr.Addr(), "test:gov")
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	defer store.Close()

	ctx := context.Background()

	t.Run("tenant limit stricter than global", func(t *testing.T) {
		tenantID := "tenant-strict"
		tenantLimit := int64(50)
		globalLimit := int64(100)

		_ = store.ResetRateLimit(ctx, tenantID)
		_ = store.ResetRateLimit(ctx, "global")

		// Fill tenant limit
		for i := 0; i < 50; i++ {
			_, _ = store.CheckRateLimit(ctx, tenantID, 60, tenantLimit)
		}

		// Should be denied by tenant limit even though global allows
		tenantResult, _ := store.CheckRateLimit(ctx, tenantID, 60, tenantLimit)
		if tenantResult.Allowed {
			t.Error("Should be denied by tenant limit")
		}

		// Global should still allow
		globalResult, _ := store.CheckRateLimit(ctx, "global", 60, globalLimit)
		if !globalResult.Allowed {
			t.Error("Global should still allow")
		}
	})

	t.Run("global limit stricter than tenant", func(t *testing.T) {
		tenantID := "tenant-loose"
		tenantLimit := int64(100)
		globalLimit := int64(50)

		_ = store.ResetRateLimit(ctx, tenantID)
		_ = store.ResetRateLimit(ctx, "global")

		// Fill global limit
		for i := 0; i < 50; i++ {
			_, _ = store.CheckRateLimit(ctx, "global", 60, globalLimit)
		}

		// Global should be denied
		globalResult, _ := store.CheckRateLimit(ctx, "global", 60, globalLimit)
		if globalResult.Allowed {
			t.Error("Global should be denied")
		}

		// Tenant should still allow (if global wasn't checked)
		tenantResult, _ := store.CheckRateLimit(ctx, tenantID, 60, tenantLimit)
		if !tenantResult.Allowed {
			t.Error("Tenant should still allow")
		}
	})
}

func TestRateLimitAlgorithm_ConcurrentRequests(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()

	store, err := governance.NewRedisStore("redis://"+mr.Addr(), "test:gov")
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	tenantID := "tenant-concurrent"
	limit := int64(100)

	_ = store.ResetRateLimit(ctx, tenantID)

	t.Run("atomic counter under concurrent load", func(t *testing.T) {
		concurrency := 200
		var wg sync.WaitGroup
		results := make(chan bool, concurrency)

		for i := 0; i < concurrency; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				result, err := store.CheckRateLimit(ctx, tenantID, 60, limit)
				if err != nil {
					results <- false
					return
				}
				results <- result.Allowed
			}()
		}

		wg.Wait()
		close(results)

		allowed := 0
		denied := 0
		for result := range results {
			if result {
				allowed++
			} else {
				denied++
			}
		}

		// Exactly 'limit' should be allowed
		if int64(allowed) != limit {
			t.Errorf("Expected %d allowed, got %d", limit, allowed)
		}

		// Rest should be denied
		if denied != concurrency-int(limit) {
			t.Errorf("Expected %d denied, got %d", concurrency-int(limit), denied)
		}
	})
}

func TestRateLimitAlgorithm_SlidingWindow(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()

	store, err := governance.NewRedisStore("redis://"+mr.Addr(), "test:gov")
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	tenantID := "tenant-sliding"

	t.Run("window slides correctly", func(t *testing.T) {
		window := int64(2) // 2 seconds window
		limit := int64(5)

		_ = store.ResetRateLimit(ctx, tenantID)

		// Fill limit
		for i := 0; i < 5; i++ {
			_, _ = store.CheckRateLimit(ctx, tenantID, window, limit)
		}

		// Should be denied
		result, _ := store.CheckRateLimit(ctx, tenantID, window, limit)
		if result.Allowed {
			t.Error("Should be denied immediately")
		}

		// Manually reset to simulate window expiry
		_ = store.ResetRateLimit(ctx, tenantID)

		// Should allow new requests
		result, _ = store.CheckRateLimit(ctx, tenantID, window, limit)
		if !result.Allowed {
			t.Error("Should allow after window reset")
		}
	})
}

func TestRateLimitAlgorithm_QuotaTracking(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()

	store, err := governance.NewRedisStore("redis://"+mr.Addr(), "test:gov")
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	tenantID := "tenant-quota"
	quotaLimit := int64(1000)    // 1000 tokens
	quotaPeriod := int64(86400)  // 24 hours

	t.Run("tracks quota consumption accurately", func(t *testing.T) {
		_ = store.ResetQuota(ctx, tenantID)

		// Consume 300 tokens
		result1, _ := store.CheckAndConsumeQuota(ctx, tenantID, 300, quotaLimit, quotaPeriod)
		if !result1.Allowed {
			t.Error("First consumption should be allowed")
		}
		if result1.Remaining != 700 {
			t.Errorf("Expected 700 remaining, got %d", result1.Remaining)
		}

		// Consume 500 more tokens
		result2, _ := store.CheckAndConsumeQuota(ctx, tenantID, 500, quotaLimit, quotaPeriod)
		if !result2.Allowed {
			t.Error("Second consumption should be allowed")
		}
		if result2.Remaining != 200 {
			t.Errorf("Expected 200 remaining, got %d", result2.Remaining)
		}

		// Try to consume 300 (exceeds remaining)
		result3, _ := store.CheckAndConsumeQuota(ctx, tenantID, 300, quotaLimit, quotaPeriod)
		if result3.Allowed {
			t.Error("Third consumption should be denied")
		}
		if result3.Consumed != 800 {
			t.Errorf("Consumed should still be 800, got %d", result3.Consumed)
		}
	})
}

func TestRateLimitAlgorithm_ResetBehavior(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()

	store, err := governance.NewRedisStore("redis://"+mr.Addr(), "test:gov")
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	tenantID := "tenant-reset"

	t.Run("rate limit resets correctly", func(t *testing.T) {
		_ = store.ResetRateLimit(ctx, tenantID)

		// Add some requests
		for i := 0; i < 10; i++ {
			_, _ = store.CheckRateLimit(ctx, tenantID, 60, 100)
		}

		// Verify count
		count, _ := store.GetRateLimitCounter(ctx, tenantID)
		if count != 10 {
			t.Errorf("Expected count 10, got %d", count)
		}

		// Reset
		_ = store.ResetRateLimit(ctx, tenantID)

		// Verify reset
		count, _ = store.GetRateLimitCounter(ctx, tenantID)
		if count != 0 {
			t.Errorf("Expected count 0 after reset, got %d", count)
		}
	})
}

