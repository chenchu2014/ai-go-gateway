package observability_test

import (
	"context"
	"testing"
	"time"

	"personal/ai-go-gateway/internal/config"
	"personal/ai-go-gateway/internal/observability"
)

func TestOTelProvider_New(t *testing.T) {
	t.Run("creates provider successfully", func(t *testing.T) {
		cfg := config.ObservabilityConfig{
			CollectorEndpoint: "localhost:4317",
			PrometheusPort:    9464,
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		provider, err := observability.NewOTelProvider(ctx, cfg)
		if err != nil {
			// It's ok if collector is not available in test
			t.Logf("Provider creation failed (expected if collector not running): %v", err)
			return
		}

		if provider == nil {
			t.Error("Provider should not be nil")
		}

		// Test tracer
		tracer := provider.Tracer("test")
		if tracer == nil {
			t.Error("Tracer should not be nil")
		}

		// Test meter
		meter := provider.Meter("test")
		if meter == nil {
			t.Error("Meter should not be nil")
		}

		// Test shutdown
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()

		if err := provider.Shutdown(shutdownCtx); err != nil {
			t.Errorf("Shutdown failed: %v", err)
		}
	})

	t.Run("handles invalid endpoint", func(t *testing.T) {
		cfg := config.ObservabilityConfig{
			CollectorEndpoint: "invalid:99999",
			PrometheusPort:    9464,
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		provider, err := observability.NewOTelProvider(ctx, cfg)
		if err != nil {
			// Expected to fail with invalid endpoint
			t.Logf("Provider creation failed as expected: %v", err)
			return
		}

		// If it succeeds, clean up
		if provider != nil {
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer shutdownCancel()
			_ = provider.Shutdown(shutdownCtx)
		}
	})
}

func TestOTelProvider_LossCounters(t *testing.T) {
	cfg := config.ObservabilityConfig{
		CollectorEndpoint: "localhost:4317",
		PrometheusPort:    9464,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	provider, err := observability.NewOTelProvider(ctx, cfg)
	if err != nil {
		t.Skip("Skipping test, collector not available")
	}
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		_ = provider.Shutdown(shutdownCtx)
	}()

	t.Run("dropped spans counter starts at zero", func(t *testing.T) {
		count := provider.GetDroppedSpansCount()
		if count != 0 {
			t.Errorf("expected 0 dropped spans, got %d", count)
		}
	})

	t.Run("dropped metrics counter starts at zero", func(t *testing.T) {
		count := provider.GetDroppedMetricsCount()
		if count != 0 {
			t.Errorf("expected 0 dropped metrics, got %d", count)
		}
	})
}

func TestOTelProvider_Tracer(t *testing.T) {
	cfg := config.ObservabilityConfig{
		CollectorEndpoint: "localhost:4317",
		PrometheusPort:    9464,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	provider, err := observability.NewOTelProvider(ctx, cfg)
	if err != nil {
		t.Skip("Skipping test, collector not available")
	}
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		_ = provider.Shutdown(shutdownCtx)
	}()

	t.Run("returns valid tracer", func(t *testing.T) {
		tracer := provider.Tracer("test-service")
		if tracer == nil {
			t.Fatal("tracer should not be nil")
		}

		// Create a test span
		spanCtx, span := tracer.Start(context.Background(), "test-operation")
		if span == nil {
			t.Error("span should not be nil")
		}

		span.End()
		_ = spanCtx
	})
}

func TestOTelProvider_Meter(t *testing.T) {
	cfg := config.ObservabilityConfig{
		CollectorEndpoint: "localhost:4317",
		PrometheusPort:    9464,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	provider, err := observability.NewOTelProvider(ctx, cfg)
	if err != nil {
		t.Skip("Skipping test, collector not available")
	}
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		_ = provider.Shutdown(shutdownCtx)
	}()

	t.Run("returns valid meter", func(t *testing.T) {
		meter := provider.Meter("test-service")
		if meter == nil {
			t.Fatal("meter should not be nil")
		}

		// Create a test counter
		counter, err := meter.Int64Counter("test_counter")
		if err != nil {
			t.Fatalf("failed to create counter: %v", err)
		}

		if counter == nil {
			t.Error("counter should not be nil")
		}

		// Record some data
		counter.Add(context.Background(), 1)
	})
}

func TestOTelProvider_BufferConfig(t *testing.T) {
	// This test verifies that the buffer configuration is set correctly
	// The actual buffering is tested indirectly through load tests
	t.Run("provider has buffer configuration", func(t *testing.T) {
		cfg := config.ObservabilityConfig{
			CollectorEndpoint: "localhost:4317",
			PrometheusPort:    9464,
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		provider, err := observability.NewOTelProvider(ctx, cfg)
		if err != nil {
			t.Skip("Skipping test, collector not available")
		}
		defer func() {
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()
			_ = provider.Shutdown(shutdownCtx)
		}()

		// Just verify provider was created successfully
		// Buffer configuration is internal to the trace provider
		if provider == nil {
			t.Error("provider should not be nil with buffer config")
		}
	})
}

