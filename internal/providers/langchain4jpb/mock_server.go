package langchain4jpb

import (
	"context"
	"time"
)

// MockOrchestratorServer implements OrchestratorServiceServer for testing.
type MockOrchestratorServer struct {
	UnimplementedOrchestratorServiceServer

	// Hooks for custom behavior
	ChatCompletionFunc        func(context.Context, *ChatCompletionRequest) (*ChatCompletionResponse, error)
	StreamChatCompletionFunc  func(*ChatCompletionRequest, OrchestratorService_StreamChatCompletionServer) error
	EmbeddingFunc             func(context.Context, *EmbeddingRequest) (*EmbeddingResponse, error)
	HealthCheckFunc           func(context.Context, *HealthCheckRequest) (*HealthCheckResponse, error)
}

// NewMockOrchestratorServer creates a mock server with default behaviors.
func NewMockOrchestratorServer() *MockOrchestratorServer {
	return &MockOrchestratorServer{
		ChatCompletionFunc: defaultChatCompletion,
		EmbeddingFunc:      defaultEmbedding,
		HealthCheckFunc:    defaultHealthCheck,
	}
}

// ChatCompletion implements the mock chat completion.
func (m *MockOrchestratorServer) ChatCompletion(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	if m.ChatCompletionFunc != nil {
		return m.ChatCompletionFunc(ctx, req)
	}
	return defaultChatCompletion(ctx, req)
}

// StreamChatCompletion implements the mock streaming chat completion.
func (m *MockOrchestratorServer) StreamChatCompletion(req *ChatCompletionRequest, stream OrchestratorService_StreamChatCompletionServer) error {
	if m.StreamChatCompletionFunc != nil {
		return m.StreamChatCompletionFunc(req, stream)
	}
	return defaultStreamChatCompletion(req, stream)
}

// Embedding implements the mock embedding.
func (m *MockOrchestratorServer) Embedding(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error) {
	if m.EmbeddingFunc != nil {
		return m.EmbeddingFunc(ctx, req)
	}
	return defaultEmbedding(ctx, req)
}

// HealthCheck implements the mock health check.
func (m *MockOrchestratorServer) HealthCheck(ctx context.Context, req *HealthCheckRequest) (*HealthCheckResponse, error) {
	if m.HealthCheckFunc != nil {
		return m.HealthCheckFunc(ctx, req)
	}
	return defaultHealthCheck(ctx, req)
}

// Default implementations

func defaultChatCompletion(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	return &ChatCompletionResponse{
		RequestId:  "mock-request-123",
		ProviderId: req.ProviderId,
		Model:      req.Model,
		Choices: []*ChatChoice{
			{
				Index: 0,
				Message: &ChatMessage{
					Role:    "assistant",
					Content: "This is a mock response from the test server.",
				},
				FinishReason: "stop",
			},
		},
		Usage: &Usage{
			PromptTokens:     10,
			CompletionTokens: 15,
			TotalTokens:      25,
		},
		FinishReason: "stop",
		LatencyMs:    50,
	}, nil
}

func defaultStreamChatCompletion(req *ChatCompletionRequest, stream OrchestratorService_StreamChatCompletionServer) error {
	// Send multiple chunks to simulate streaming
	chunks := []string{"This ", "is ", "a ", "mock ", "stream ", "response."}

	for i, chunk := range chunks {
		resp := &ChatCompletionResponse{
			RequestId:  "mock-stream-123",
			ProviderId: req.ProviderId,
			Model:      req.Model,
			Choices: []*ChatChoice{
				{
					Index: 0,
					Message: &ChatMessage{
						Role:    "assistant",
						Content: chunk,
					},
					FinishReason: func() string {
						if i == len(chunks)-1 {
							return "stop"
						}
						return ""
					}(),
				},
			},
			FinishReason: func() string {
				if i == len(chunks)-1 {
					return "stop"
				}
				return ""
			}(),
			LatencyMs: 10,
		}

		if err := stream.Send(resp); err != nil {
			return err
		}

		// Simulate delay between chunks
		time.Sleep(10 * time.Millisecond)
	}

	return nil
}

func defaultEmbedding(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error) {
	embeddings := make([]*Embedding, len(req.Input))
	for i := range req.Input {
		// Generate a simple mock embedding vector (e.g., 384 dimensions)
		vector := make([]float32, 384)
		for j := range vector {
			vector[j] = float32(i+j) * 0.01 // Simple pattern for testing
		}

		embeddings[i] = &Embedding{
			Index:  int32(i),
			Vector: vector,
		}
	}

	return &EmbeddingResponse{
		RequestId:  "mock-embedding-123",
		ProviderId: req.ProviderId,
		Model:      req.Model,
		Embeddings: embeddings,
		Usage: &Usage{
			PromptTokens:     int32(len(req.Input) * 5),
			CompletionTokens: 0,
			TotalTokens:      int32(len(req.Input) * 5),
		},
		LatencyMs: 30,
	}, nil
}

func defaultHealthCheck(ctx context.Context, req *HealthCheckRequest) (*HealthCheckResponse, error) {
	return &HealthCheckResponse{
		ProviderId: req.ProviderId,
		Status:     "HEALTHY",
		LatencyMs:  5,
		Metadata: map[string]string{
			"version": "mock-1.0.0",
			"region":  "test",
		},
	}, nil
}

