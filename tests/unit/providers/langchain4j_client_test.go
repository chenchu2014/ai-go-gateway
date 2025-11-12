package providers_test

import (
	"context"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"
	"personal/ai-go-gateway/internal/providers/langchain4jpb"
)

const bufSize = 1024 * 1024

// setupMockServer creates a mock gRPC server using bufconn for in-memory testing.
func setupMockServer(t *testing.T) (*grpc.Server, *bufconn.Listener, *langchain4jpb.MockOrchestratorServer) {
	t.Helper()

	lis := bufconn.Listen(bufSize)
	srv := grpc.NewServer()
	mockServer := langchain4jpb.NewMockOrchestratorServer()

	langchain4jpb.RegisterOrchestratorServiceServer(srv, mockServer)

	go func() {
		if err := srv.Serve(lis); err != nil {
			t.Logf("Server exited with error: %v", err)
		}
	}()

	return srv, lis, mockServer
}

// bufDialer returns a dialer function for bufconn.
func bufDialer(lis *bufconn.Listener) func(context.Context, string) (net.Conn, error) {
	return func(ctx context.Context, _ string) (net.Conn, error) {
		return lis.Dial()
	}
}

// Note: createTestClient is not used in current tests as we directly use the generated gRPC client.
// The LangChain4jClient wrapper is tested indirectly through integration tests.

func TestLangChain4jClient_ChatCompletion(t *testing.T) {
	srv, lis, mockServer := setupMockServer(t)
	defer srv.Stop()

	ctx := context.Background()

	// Create client connection using bufconn
	conn, err := grpc.DialContext(ctx, "bufnet",
		grpc.WithContextDialer(bufDialer(lis)),
		grpc.WithInsecure(),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("Failed to dial: %v", err)
	}
	defer conn.Close()

	client := langchain4jpb.NewOrchestratorServiceClient(conn)

	t.Run("successful chat completion", func(t *testing.T) {
		req := &langchain4jpb.ChatCompletionRequest{
			ProviderId: "test-provider",
			Model:      "gpt-4",
			Messages: []*langchain4jpb.ChatMessage{
				{
					Role:    "user",
					Content: "Hello, world!",
				},
			},
			Temperature: ptrFloat32(0.7),
			MaxTokens:   ptrInt32(100),
		}

		resp, err := client.ChatCompletion(ctx, req)
		if err != nil {
			t.Fatalf("ChatCompletion failed: %v", err)
		}

		if resp.ProviderId != "test-provider" {
			t.Errorf("expected provider_id 'test-provider', got '%s'", resp.ProviderId)
		}

		if resp.Model != "gpt-4" {
			t.Errorf("expected model 'gpt-4', got '%s'", resp.Model)
		}

		if len(resp.Choices) == 0 {
			t.Fatal("expected at least one choice")
		}

		if resp.Choices[0].Message.Content == "" {
			t.Error("expected non-empty response content")
		}

		if resp.Usage == nil {
			t.Error("expected usage information")
		} else {
			if resp.Usage.TotalTokens <= 0 {
				t.Error("expected positive token count")
			}
		}
	})

	t.Run("custom response via mock hook", func(t *testing.T) {
		customContent := "Custom mock response"
		mockServer.ChatCompletionFunc = func(ctx context.Context, req *langchain4jpb.ChatCompletionRequest) (*langchain4jpb.ChatCompletionResponse, error) {
			return &langchain4jpb.ChatCompletionResponse{
				RequestId:  "custom-123",
				ProviderId: req.ProviderId,
				Model:      req.Model,
				Choices: []*langchain4jpb.ChatChoice{
					{
						Index: 0,
						Message: &langchain4jpb.ChatMessage{
							Role:    "assistant",
							Content: customContent,
						},
						FinishReason: "stop",
					},
				},
				FinishReason: "stop",
				LatencyMs:    100,
			}, nil
		}

		req := &langchain4jpb.ChatCompletionRequest{
			ProviderId: "custom-provider",
			Model:      "custom-model",
			Messages: []*langchain4jpb.ChatMessage{
				{Role: "user", Content: "Test"},
			},
		}

		resp, err := client.ChatCompletion(ctx, req)
		if err != nil {
			t.Fatalf("ChatCompletion failed: %v", err)
		}

		if resp.Choices[0].Message.Content != customContent {
			t.Errorf("expected '%s', got '%s'", customContent, resp.Choices[0].Message.Content)
		}
	})
}

func TestLangChain4jClient_Embedding(t *testing.T) {
	srv, lis, _ := setupMockServer(t)
	defer srv.Stop()

	ctx := context.Background()

	conn, err := grpc.DialContext(ctx, "bufnet",
		grpc.WithContextDialer(bufDialer(lis)),
		grpc.WithInsecure(),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("Failed to dial: %v", err)
	}
	defer conn.Close()

	client := langchain4jpb.NewOrchestratorServiceClient(conn)

	t.Run("successful embedding", func(t *testing.T) {
		req := &langchain4jpb.EmbeddingRequest{
			ProviderId: "test-provider",
			Model:      "text-embedding-ada-002",
			Input:      []string{"Hello world", "Test embedding"},
		}

		resp, err := client.Embedding(ctx, req)
		if err != nil {
			t.Fatalf("Embedding failed: %v", err)
		}

		if resp.ProviderId != "test-provider" {
			t.Errorf("expected provider_id 'test-provider', got '%s'", resp.ProviderId)
		}

		if len(resp.Embeddings) != len(req.Input) {
			t.Errorf("expected %d embeddings, got %d", len(req.Input), len(resp.Embeddings))
		}

		for i, emb := range resp.Embeddings {
			if emb.Index != int32(i) {
				t.Errorf("embedding %d: expected index %d, got %d", i, i, emb.Index)
			}

			if len(emb.Vector) == 0 {
				t.Errorf("embedding %d: expected non-empty vector", i)
			}
		}
	})
}

func TestLangChain4jClient_HealthCheck(t *testing.T) {
	srv, lis, _ := setupMockServer(t)
	defer srv.Stop()

	ctx := context.Background()

	conn, err := grpc.DialContext(ctx, "bufnet",
		grpc.WithContextDialer(bufDialer(lis)),
		grpc.WithInsecure(),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("Failed to dial: %v", err)
	}
	defer conn.Close()

	client := langchain4jpb.NewOrchestratorServiceClient(conn)

	t.Run("successful health check", func(t *testing.T) {
		req := &langchain4jpb.HealthCheckRequest{
			ProviderId: "test-provider",
		}

		resp, err := client.HealthCheck(ctx, req)
		if err != nil {
			t.Fatalf("HealthCheck failed: %v", err)
		}

		if resp.ProviderId != "test-provider" {
			t.Errorf("expected provider_id 'test-provider', got '%s'", resp.ProviderId)
		}

		if resp.Status != "HEALTHY" {
			t.Errorf("expected status 'HEALTHY', got '%s'", resp.Status)
		}

		if resp.LatencyMs <= 0 {
			t.Error("expected positive latency")
		}

		if len(resp.Metadata) == 0 {
			t.Error("expected metadata to be populated")
		}
	})
}

func TestLangChain4jClient_StreamChatCompletion(t *testing.T) {
	srv, lis, _ := setupMockServer(t)
	defer srv.Stop()

	ctx := context.Background()

	conn, err := grpc.DialContext(ctx, "bufnet",
		grpc.WithContextDialer(bufDialer(lis)),
		grpc.WithInsecure(),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("Failed to dial: %v", err)
	}
	defer conn.Close()

	client := langchain4jpb.NewOrchestratorServiceClient(conn)

	t.Run("successful streaming", func(t *testing.T) {
		req := &langchain4jpb.ChatCompletionRequest{
			ProviderId: "test-provider",
			Model:      "gpt-4",
			Messages: []*langchain4jpb.ChatMessage{
				{Role: "user", Content: "Stream test"},
			},
			Stream: true,
		}

		stream, err := client.StreamChatCompletion(ctx, req)
		if err != nil {
			t.Fatalf("StreamChatCompletion failed: %v", err)
		}

		chunks := 0
		fullContent := ""

		for {
			resp, err := stream.Recv()
			if err != nil {
				// EOF is expected at the end of stream
				if err.Error() == "EOF" {
					break
				}
				t.Fatalf("stream.Recv() failed: %v", err)
			}

			chunks++
			if len(resp.Choices) > 0 {
				fullContent += resp.Choices[0].Message.Content
			}
		}

		if chunks == 0 {
			t.Error("expected at least one chunk")
		}

		if fullContent == "" {
			t.Error("expected non-empty accumulated content")
		}

		t.Logf("Received %d chunks, total content: %s", chunks, fullContent)
	})
}

// Helper functions

func ptrFloat32(f float32) *float32 {
	return &f
}

func ptrInt32(i int32) *int32 {
	return &i
}

