package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"personal/ai-go-gateway/internal/config"
	"personal/ai-go-gateway/internal/server"
)

func TestServer_New(t *testing.T) {
	t.Run("creates server successfully", func(t *testing.T) {
		cfg := config.Config{
			Env: "test",
			HTTP: config.HTTPConfig{
				Port:                8080,
				ReadHeaderTimeout:   5 * time.Second,
				ShutdownGracePeriod: 10 * time.Second,
			},
		}

		srv, err := server.New(cfg)
		if err != nil {
			t.Fatalf("Failed to create server: %v", err)
		}

		if srv == nil {
			t.Fatal("Server is nil")
		}

		if srv.Engine() == nil {
			t.Error("Gin engine is nil")
		}
	})
}

func TestServer_HealthEndpoints(t *testing.T) {
	cfg := config.Config{
		Env: "test",
		HTTP: config.HTTPConfig{
			Port:                8080,
			ReadHeaderTimeout:   5 * time.Second,
			ShutdownGracePeriod: 10 * time.Second,
		},
	}

	srv, err := server.New(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	t.Run("health endpoint returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		w := httptest.NewRecorder()

		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		body := w.Body.String()
		if body == "" {
			t.Error("expected non-empty response body")
		}
	})

	t.Run("ready endpoint returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/ready", nil)
		w := httptest.NewRecorder()

		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
	})
}

func TestServer_APIEndpoints(t *testing.T) {
	cfg := config.Config{
		Env: "test",
		HTTP: config.HTTPConfig{
			Port:                8080,
			ReadHeaderTimeout:   5 * time.Second,
			ShutdownGracePeriod: 10 * time.Second,
		},
	}

	srv, err := server.New(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	testCases := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
	}{
		{
			name:           "chat completions placeholder",
			method:         http.MethodPost,
			path:           "/v1/chat/completions",
			expectedStatus: http.StatusNotImplemented,
		},
		{
			name:           "embeddings placeholder",
			method:         http.MethodPost,
			path:           "/v1/embeddings",
			expectedStatus: http.StatusNotImplemented,
		},
		{
			name:           "providers endpoint",
			method:         http.MethodGet,
			path:           "/v1/providers",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "policy endpoint",
			method:         http.MethodGet,
			path:           "/v1/governance/policies/tenant-123",
			expectedStatus: http.StatusOK,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			w := httptest.NewRecorder()

			srv.Engine().ServeHTTP(w, req)

			if w.Code != tc.expectedStatus {
				t.Errorf("expected status %d, got %d", tc.expectedStatus, w.Code)
			}
		})
	}
}

func TestServer_MiddlewareChain(t *testing.T) {
	cfg := config.Config{
		Env: "test",
		HTTP: config.HTTPConfig{
			Port:                8080,
			ReadHeaderTimeout:   5 * time.Second,
			ShutdownGracePeriod: 10 * time.Second,
		},
	}

	srv, err := server.New(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	t.Run("request ID is added to response", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		w := httptest.NewRecorder()

		srv.Engine().ServeHTTP(w, req)

		requestID := w.Header().Get("X-Request-ID")
		if requestID == "" {
			t.Error("expected X-Request-ID header in response")
		}
	})

	t.Run("custom request ID is preserved", func(t *testing.T) {
		customID := "custom-request-id-123"
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.Header.Set("X-Request-ID", customID)
		w := httptest.NewRecorder()

		srv.Engine().ServeHTTP(w, req)

		responseID := w.Header().Get("X-Request-ID")
		if responseID != customID {
			t.Errorf("expected request ID %s, got %s", customID, responseID)
		}
	})

	t.Run("CORS headers are added", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		w := httptest.NewRecorder()

		srv.Engine().ServeHTTP(w, req)

		cors := w.Header().Get("Access-Control-Allow-Origin")
		if cors == "" {
			t.Error("expected CORS header in response")
		}
	})

	t.Run("OPTIONS request returns 204", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/v1/chat/completions", nil)
		w := httptest.NewRecorder()

		srv.Engine().ServeHTTP(w, req)

		if w.Code != http.StatusNoContent {
			t.Errorf("expected status 204 for OPTIONS, got %d", w.Code)
		}
	})
}

func TestServer_Shutdown(t *testing.T) {
	cfg := config.Config{
		Env: "test",
		HTTP: config.HTTPConfig{
			Port:                8080,
			ReadHeaderTimeout:   5 * time.Second,
			ShutdownGracePeriod: 2 * time.Second,
		},
	}

	srv, err := server.New(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	// Start server in goroutine
	go func() {
		_ = srv.Start()
	}()

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	// Shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = srv.Shutdown(ctx)
	if err != nil {
		t.Errorf("Shutdown failed: %v", err)
	}
}

func TestServer_TenantID(t *testing.T) {
	cfg := config.Config{
		Env: "test",
		HTTP: config.HTTPConfig{
			Port:                8080,
			ReadHeaderTimeout:   5 * time.Second,
			ShutdownGracePeriod: 10 * time.Second,
		},
	}

	srv, err := server.New(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	t.Run("tenant ID from header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/providers", nil)
		req.Header.Set("X-Tenant-ID", "test-tenant-123")
		w := httptest.NewRecorder()

		srv.Engine().ServeHTTP(w, req)

		// Request should succeed
		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
	})

	t.Run("default tenant when header missing", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/providers", nil)
		// No X-Tenant-ID header
		w := httptest.NewRecorder()

		srv.Engine().ServeHTTP(w, req)

		// Request should still succeed with default tenant
		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
	})
}

