package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"personal/ai-go-gateway/internal/api"
	"personal/ai-go-gateway/internal/middleware"
)

func setupTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Add a dummy request
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	// Add request ID middleware
	c.Set("request_id", "test-request-123")

	return c, w
}

func TestResponseFormatter_Error(t *testing.T) {
	formatter, err := api.NewResponseFormatter()
	if err != nil {
		t.Fatalf("Failed to create formatter: %v", err)
	}

	t.Run("basic error response", func(t *testing.T) {
		c, w := setupTestContext()

		formatter.Error(c, http.StatusBadRequest, "bad_request", nil)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", w.Code)
		}

		var response api.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to parse response: %v", err)
		}

		if response.Error.Code == "" {
			t.Error("expected error code to be set")
		}

		if response.Error.Message == "" {
			t.Error("expected error message to be set")
		}

		if response.Meta.RequestID != "test-request-123" {
			t.Errorf("expected request ID 'test-request-123', got '%s'", response.Meta.RequestID)
		}
	})

	t.Run("error with parameters", func(t *testing.T) {
		c, w := setupTestContext()

		params := map[string]string{
			"retry_after": "30",
			"tenant_id":   "tenant-456",
		}

		formatter.Error(c, http.StatusTooManyRequests, "rate_limit_exceeded", params)

		if w.Code != http.StatusTooManyRequests {
			t.Errorf("expected status 429, got %d", w.Code)
		}

		var response api.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to parse response: %v", err)
		}

		if response.Meta.RetryAfter == nil {
			t.Error("expected RetryAfter to be set")
		} else if *response.Meta.RetryAfter != 30 {
			t.Errorf("expected RetryAfter 30, got %d", *response.Meta.RetryAfter)
		}

		// Check Retry-After header
		retryHeader := w.Header().Get("Retry-After")
		if retryHeader != "30" {
			t.Errorf("expected Retry-After header '30', got '%s'", retryHeader)
		}
	})

	t.Run("language detection - English default", func(t *testing.T) {
		c, w := setupTestContext()
		c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

		formatter.Error(c, http.StatusUnauthorized, "unauthorized", nil)

		var response api.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to parse response: %v", err)
		}

		// Should use English message by default
		if response.Error.Code != "UNAUTHORIZED" {
			t.Errorf("expected code 'UNAUTHORIZED', got '%s'", response.Error.Code)
		}
	})

	t.Run("language detection - Chinese from header", func(t *testing.T) {
		c, w := setupTestContext()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Language", "zh-CN")
		c.Request = req

		formatter.Error(c, http.StatusNotFound, "not_found", nil)

		var response api.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to parse response: %v", err)
		}

		// Should use Chinese message
		if response.Error.Code == "" {
			t.Error("expected error code to be set")
		}
	})

	t.Run("fallback for unknown error key", func(t *testing.T) {
		c, w := setupTestContext()

		formatter.Error(c, http.StatusInternalServerError, "unknown_error_key", nil)

		var response api.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to parse response: %v", err)
		}

		// Should have a fallback message
		if response.Error.Code == "" {
			t.Error("expected fallback error code")
		}

		if response.Error.Message == "" {
			t.Error("expected fallback error message")
		}
	})
}

func TestResponseFormatter_Success(t *testing.T) {
	formatter, err := api.NewResponseFormatter()
	if err != nil {
		t.Fatalf("Failed to create formatter: %v", err)
	}

	t.Run("success response with data", func(t *testing.T) {
		c, w := setupTestContext()

		data := map[string]interface{}{
			"id":   "123",
			"name": "test",
		}

		formatter.Success(c, data)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		var response api.SuccessResponse
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to parse response: %v", err)
		}

		if response.Data == nil {
			t.Error("expected data to be set")
		}

		if response.Meta.RequestID != "test-request-123" {
			t.Errorf("expected request ID 'test-request-123', got '%s'", response.Meta.RequestID)
		}
	})
}

func TestResponseFormatter_ConvenienceMethods(t *testing.T) {
	formatter, err := api.NewResponseFormatter()
	if err != nil {
		t.Fatalf("Failed to create formatter: %v", err)
	}

	testCases := []struct {
		name           string
		method         func(*gin.Context)
		expectedStatus int
		expectedCode   string
	}{
		{
			name: "BadRequest",
			method: func(c *gin.Context) {
				formatter.BadRequest(c, "invalid input")
			},
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "BAD_REQUEST",
		},
		{
			name: "Unauthorized",
			method: func(c *gin.Context) {
				formatter.Unauthorized(c)
			},
			expectedStatus: http.StatusUnauthorized,
			expectedCode:   "UNAUTHORIZED",
		},
		{
			name: "NotFound",
			method: func(c *gin.Context) {
				formatter.NotFound(c)
			},
			expectedStatus: http.StatusNotFound,
			expectedCode:   "NOT_FOUND",
		},
		{
			name: "InternalError",
			method: func(c *gin.Context) {
				formatter.InternalError(c)
			},
			expectedStatus: http.StatusInternalServerError,
			expectedCode:   "INTERNAL_SERVER_ERROR",
		},
		{
			name: "RateLimitExceeded",
			method: func(c *gin.Context) {
				formatter.RateLimitExceeded(c, 60)
			},
			expectedStatus: http.StatusTooManyRequests,
			expectedCode:   "RATE_LIMIT_EXCEEDED",
		},
		{
			name: "ProviderUnavailable",
			method: func(c *gin.Context) {
				formatter.ProviderUnavailable(c, "openai")
			},
			expectedStatus: http.StatusServiceUnavailable,
			expectedCode:   "PROVIDER_UNAVAILABLE",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			c, w := setupTestContext()

			tc.method(c)

			if w.Code != tc.expectedStatus {
				t.Errorf("expected status %d, got %d", tc.expectedStatus, w.Code)
			}

			var response api.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("Failed to parse response: %v", err)
			}

			if response.Error.Code != tc.expectedCode {
				t.Errorf("expected code '%s', got '%s'", tc.expectedCode, response.Error.Code)
			}
		})
	}
}

func TestResponseFormatter_WithMiddleware(t *testing.T) {
	formatter, err := api.NewResponseFormatter()
	if err != nil {
		t.Fatalf("Failed to create formatter: %v", err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.RequestID())

	router.GET("/test-error", func(c *gin.Context) {
		formatter.Error(c, http.StatusBadRequest, "bad_request", nil)
	})

	router.GET("/test-success", func(c *gin.Context) {
		formatter.Success(c, gin.H{"status": "ok"})
	})

	t.Run("error response with middleware", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test-error", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", w.Code)
		}

		var response api.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to parse response: %v", err)
		}

		if response.Meta.RequestID == "" {
			t.Error("expected request ID to be set by middleware")
		}
	})

	t.Run("success response with middleware", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test-success", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		var response api.SuccessResponse
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to parse response: %v", err)
		}

		if response.Meta.RequestID == "" {
			t.Error("expected request ID to be set by middleware")
		}
	})
}

