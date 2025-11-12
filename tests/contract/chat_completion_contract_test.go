package contract_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"personal/ai-go-gateway/internal/config"
	"personal/ai-go-gateway/internal/server"
)

// ChatCompletionRequest matches the contract schema
type ChatCompletionRequest struct {
	Model       string          `json:"model" binding:"required"`
	Messages    []ChatMessage   `json:"messages" binding:"required,min=1"`
	Temperature *float32        `json:"temperature,omitempty"`
	MaxTokens   *int            `json:"max_tokens,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
	ProviderID  string          `json:"provider_id,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type ChatMessage struct {
	Role    string `json:"role" binding:"required,oneof=system user assistant"`
	Content string `json:"content" binding:"required"`
}

// ChatCompletionResponse matches the expected contract
type ChatCompletionResponse struct {
	ID       string        `json:"id"`
	Object   string        `json:"object"`
	Created  int64         `json:"created"`
	Model    string        `json:"model"`
	Choices  []ChatChoice  `json:"choices"`
	Usage    *Usage        `json:"usage,omitempty"`
	Meta     ResponseMeta  `json:"meta"`
}

type ChatChoice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type ResponseMeta struct {
	RequestID  string `json:"request_id"`
	ProviderID string `json:"provider_id,omitempty"`
	Latency    int64  `json:"latency_ms,omitempty"`
}

// ErrorResponse matches the error contract
type ErrorResponse struct {
	Error ErrorDetail  `json:"error"`
	Meta  ResponseMeta `json:"meta"`
}

type ErrorDetail struct {
	Code        string            `json:"code"`
	Message     string            `json:"message"`
	Description string            `json:"description,omitempty"`
	Details     map[string]string `json:"details,omitempty"`
}

func setupTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	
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

	return httptest.NewServer(srv.Engine())
}

func TestChatCompletionContract_RequestSchema(t *testing.T) {
	ts := setupTestServer(t)
	defer ts.Close()

	tests := []struct {
		name           string
		request        interface{}
		expectedStatus int
		checkResponse  func(*testing.T, []byte)
	}{
		{
			name: "valid minimal request",
			request: ChatCompletionRequest{
				Model: "gpt-4",
				Messages: []ChatMessage{
					{Role: "user", Content: "Hello"},
				},
			},
			expectedStatus: http.StatusNotImplemented, // Will be 200 after implementation
		},
		{
			name: "valid request with all fields",
			request: ChatCompletionRequest{
				Model: "gpt-4",
				Messages: []ChatMessage{
					{Role: "system", Content: "You are helpful"},
					{Role: "user", Content: "Hello"},
				},
				Temperature: ptrFloat32(0.7),
				MaxTokens:   ptrInt(500),
				ProviderID:  "openai",
				Metadata: map[string]string{
					"user_id": "test-user",
				},
			},
			expectedStatus: http.StatusNotImplemented,
		},
		{
			name: "missing model field",
			request: map[string]interface{}{
				"messages": []map[string]string{
					{"role": "user", "content": "Hello"},
				},
			},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, body []byte) {
				var errResp ErrorResponse
				if err := json.Unmarshal(body, &errResp); err != nil {
					t.Errorf("Failed to parse error response: %v", err)
				}
				if errResp.Error.Code == "" {
					t.Error("Error code should be set")
				}
			},
		},
		{
			name: "empty messages array",
			request: ChatCompletionRequest{
				Model:    "gpt-4",
				Messages: []ChatMessage{},
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "invalid role in message",
			request: map[string]interface{}{
				"model": "gpt-4",
				"messages": []map[string]string{
					{"role": "invalid_role", "content": "Hello"},
				},
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.request)
			
			req, err := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", bytes.NewReader(body))
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Tenant-ID", "test-tenant")

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}

			if tt.checkResponse != nil {
				respBody, _ := io.ReadAll(resp.Body)
				tt.checkResponse(t, respBody)
			}
		})
	}
}

func TestChatCompletionContract_ResponseSchema(t *testing.T) {
	// This test will validate the response structure after implementation
	t.Run("response has required fields", func(t *testing.T) {
		t.Skip("Skipping until handler is implemented")
		
		// TODO: After implementation, validate:
		// - id field (string)
		// - object field (should be "chat.completion")
		// - created field (unix timestamp)
		// - model field (matches request)
		// - choices array (non-empty)
		// - usage object (with token counts)
		// - meta object (with request_id, provider_id, latency)
	})

	t.Run("choices have correct structure", func(t *testing.T) {
		t.Skip("Skipping until handler is implemented")
		
		// TODO: Validate each choice has:
		// - index (integer, sequential)
		// - message (with role and content)
		// - finish_reason (string)
	})

	t.Run("meta includes request tracking", func(t *testing.T) {
		t.Skip("Skipping until handler is implemented")
		
		// TODO: Validate meta has:
		// - request_id (non-empty UUID)
		// - provider_id (matches routing decision)
		// - latency_ms (positive integer)
	})
}

func TestChatCompletionContract_ErrorResponses(t *testing.T) {
	ts := setupTestServer(t)
	defer ts.Close()

	tests := []struct {
		name           string
		setupRequest   func() *http.Request
		expectedStatus int
		expectedCode   string
	}{
		{
			name: "missing tenant header",
			setupRequest: func() *http.Request {
				body, _ := json.Marshal(ChatCompletionRequest{
					Model: "gpt-4",
					Messages: []ChatMessage{
						{Role: "user", Content: "Test"},
					},
				})
				req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", bytes.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				// No X-Tenant-ID header
				return req
			},
			expectedStatus: http.StatusOK, // Currently auth is placeholder, will be enforced later
		},
		{
			name: "malformed JSON",
			setupRequest: func() *http.Request {
				req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", bytes.NewReader([]byte("{invalid json}")))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("X-Tenant-ID", "test-tenant")
				return req
			},
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "BAD_REQUEST",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := tt.setupRequest()

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}

			if tt.expectedCode != "" {
				var errResp ErrorResponse
				body, _ := io.ReadAll(resp.Body)
				if err := json.Unmarshal(body, &errResp); err != nil {
					t.Errorf("Failed to parse error response: %v", err)
					return
				}

				if errResp.Error.Code != tt.expectedCode {
					t.Errorf("Expected error code %s, got %s", tt.expectedCode, errResp.Error.Code)
				}

				if errResp.Meta.RequestID == "" {
					t.Error("Error response should include request_id in meta")
				}
			}
		})
	}
}

func TestChatCompletionContract_Headers(t *testing.T) {
	ts := setupTestServer(t)
	defer ts.Close()

	t.Run("response includes request ID header", func(t *testing.T) {
		body, _ := json.Marshal(ChatCompletionRequest{
			Model: "gpt-4",
			Messages: []ChatMessage{
				{Role: "user", Content: "Test"},
			},
		})

		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Tenant-ID", "test-tenant")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		requestID := resp.Header.Get("X-Request-ID")
		if requestID == "" {
			t.Error("Response should include X-Request-ID header")
		}
	})

	t.Run("custom request ID is preserved", func(t *testing.T) {
		customID := "custom-request-123"
		body, _ := json.Marshal(ChatCompletionRequest{
			Model: "gpt-4",
			Messages: []ChatMessage{
				{Role: "user", Content: "Test"},
			},
		})

		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Tenant-ID", "test-tenant")
		req.Header.Set("X-Request-ID", customID)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		responseID := resp.Header.Get("X-Request-ID")
		if responseID != customID {
			t.Errorf("Expected request ID %s, got %s", customID, responseID)
		}
	})
}

// Helper functions

func ptrFloat32(f float32) *float32 {
	return &f
}

func ptrInt(i int) *int {
	return &i
}

