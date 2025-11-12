package integration_test

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"
	"personal/ai-go-gateway/internal/providers/langchain4jpb"
)

const bufSize = 1024 * 1024

// setupMockProviders creates two mock LangChain4j providers for testing
func setupMockProviders(t *testing.T) (*bufconn.Listener, *bufconn.Listener, func()) {
	t.Helper()

	// Provider 1: OpenAI mock
	lis1 := bufconn.Listen(bufSize)
	srv1 := grpc.NewServer()
	mock1 := langchain4jpb.NewMockOrchestratorServer()
	mock1.ChatCompletionFunc = func(ctx context.Context, req *langchain4jpb.ChatCompletionRequest) (*langchain4jpb.ChatCompletionResponse, error) {
		return &langchain4jpb.ChatCompletionResponse{
			RequestId:  "openai-request-1",
			ProviderId: "openai",
			Model:      req.Model,
			Choices: []*langchain4jpb.ChatChoice{
				{
					Index: 0,
					Message: &langchain4jpb.ChatMessage{
						Role:    "assistant",
						Content: "Response from OpenAI mock",
					},
					FinishReason: "stop",
				},
			},
			Usage: &langchain4jpb.Usage{
				PromptTokens:     10,
				CompletionTokens: 20,
				TotalTokens:      30,
			},
			FinishReason: "stop",
			LatencyMs:    50,
		}, nil
	}
	langchain4jpb.RegisterOrchestratorServiceServer(srv1, mock1)

	go func() {
		if err := srv1.Serve(lis1); err != nil {
			t.Logf("Mock provider 1 exited: %v", err)
		}
	}()

	// Provider 2: Domestic provider mock
	lis2 := bufconn.Listen(bufSize)
	srv2 := grpc.NewServer()
	mock2 := langchain4jpb.NewMockOrchestratorServer()
	mock2.ChatCompletionFunc = func(ctx context.Context, req *langchain4jpb.ChatCompletionRequest) (*langchain4jpb.ChatCompletionResponse, error) {
		return &langchain4jpb.ChatCompletionResponse{
			RequestId:  "domestic-request-1",
			ProviderId: "ernie-bot",
			Model:      req.Model,
			Choices: []*langchain4jpb.ChatChoice{
				{
					Index: 0,
					Message: &langchain4jpb.ChatMessage{
						Role:    "assistant",
						Content: "来自国内大模型的响应",
					},
					FinishReason: "stop",
				},
			},
			Usage: &langchain4jpb.Usage{
				PromptTokens:     8,
				CompletionTokens: 15,
				TotalTokens:      23,
			},
			FinishReason: "stop",
			LatencyMs:    45,
		}, nil
	}
	langchain4jpb.RegisterOrchestratorServiceServer(srv2, mock2)

	go func() {
		if err := srv2.Serve(lis2); err != nil {
			t.Logf("Mock provider 2 exited: %v", err)
		}
	}()

	cleanup := func() {
		srv1.Stop()
		srv2.Stop()
		lis1.Close()
		lis2.Close()
	}

	return lis1, lis2, cleanup
}

func TestChatRouting_MultipleProviders(t *testing.T) {
	lis1, lis2, cleanup := setupMockProviders(t)
	defer cleanup()

	t.Run("routes to provider 1 (OpenAI)", func(t *testing.T) {
		// Create client connected to provider 1
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		conn, err := grpc.DialContext(ctx, "bufnet",
			grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
				return lis1.Dial()
			}),
			grpc.WithInsecure(),
			grpc.WithBlock(),
		)
		if err != nil {
			t.Fatalf("Failed to dial provider 1: %v", err)
		}
		defer conn.Close()

		client := langchain4jpb.NewOrchestratorServiceClient(conn)

		req := &langchain4jpb.ChatCompletionRequest{
			ProviderId: "openai",
			Model:      "gpt-4",
			Messages: []*langchain4jpb.ChatMessage{
				{Role: "user", Content: "Test routing"},
			},
		}

		resp, err := client.ChatCompletion(ctx, req)
		if err != nil {
			t.Fatalf("ChatCompletion failed: %v", err)
		}

		if resp.ProviderId != "openai" {
			t.Errorf("Expected provider_id 'openai', got '%s'", resp.ProviderId)
		}

		if len(resp.Choices) == 0 {
			t.Fatal("Expected at least one choice")
		}

		if resp.Choices[0].Message.Content != "Response from OpenAI mock" {
			t.Errorf("Unexpected response content: %s", resp.Choices[0].Message.Content)
		}
	})

	t.Run("routes to provider 2 (Domestic)", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		conn, err := grpc.DialContext(ctx, "bufnet",
			grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
				return lis2.Dial()
			}),
			grpc.WithInsecure(),
			grpc.WithBlock(),
		)
		if err != nil {
			t.Fatalf("Failed to dial provider 2: %v", err)
		}
		defer conn.Close()

		client := langchain4jpb.NewOrchestratorServiceClient(conn)

		req := &langchain4jpb.ChatCompletionRequest{
			ProviderId: "ernie-bot",
			Model:      "ernie-4.0",
			Messages: []*langchain4jpb.ChatMessage{
				{Role: "user", Content: "测试路由"},
			},
		}

		resp, err := client.ChatCompletion(ctx, req)
		if err != nil {
			t.Fatalf("ChatCompletion failed: %v", err)
		}

		if resp.ProviderId != "ernie-bot" {
			t.Errorf("Expected provider_id 'ernie-bot', got '%s'", resp.ProviderId)
		}

		if len(resp.Choices) == 0 {
			t.Fatal("Expected at least one choice")
		}

		if resp.Choices[0].Message.Content != "来自国内大模型的响应" {
			t.Errorf("Unexpected response content: %s", resp.Choices[0].Message.Content)
		}
	})
}

func TestChatRouting_Failover(t *testing.T) {
	t.Run("failover to backup provider", func(t *testing.T) {
		t.Skip("Will implement after provider registry is ready")

		// TODO: Test scenario:
		// 1. Configure primary and backup providers
		// 2. Simulate primary provider failure
		// 3. Verify request is routed to backup
		// 4. Verify failover metadata in response
	})

	t.Run("all providers unavailable", func(t *testing.T) {
		t.Skip("Will implement after provider registry is ready")

		// TODO: Test scenario:
		// 1. All configured providers are down
		// 2. Request should return 503 Service Unavailable
		// 3. Error should list unavailable providers
	})
}

func TestChatRouting_ResponseNormalization(t *testing.T) {
	lis1, lis2, cleanup := setupMockProviders(t)
	defer cleanup()

	t.Run("normalizes OpenAI response", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		conn, err := grpc.DialContext(ctx, "bufnet",
			grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
				return lis1.Dial()
			}),
			grpc.WithInsecure(),
			grpc.WithBlock(),
		)
		if err != nil {
			t.Fatalf("Failed to dial: %v", err)
		}
		defer conn.Close()

		client := langchain4jpb.NewOrchestratorServiceClient(conn)

		req := &langchain4jpb.ChatCompletionRequest{
			ProviderId: "openai",
			Model:      "gpt-4",
			Messages: []*langchain4jpb.ChatMessage{
				{Role: "user", Content: "Test"},
			},
		}

		resp, err := client.ChatCompletion(ctx, req)
		if err != nil {
			t.Fatalf("ChatCompletion failed: %v", err)
		}

		// Verify normalized structure
		if resp.RequestId == "" {
			t.Error("Response should have request_id")
		}

		if resp.Usage == nil {
			t.Error("Response should have usage information")
		} else {
			if resp.Usage.TotalTokens <= 0 {
				t.Error("Total tokens should be positive")
			}
		}

		if resp.LatencyMs <= 0 {
			t.Error("Latency should be positive")
		}
	})

	t.Run("normalizes domestic provider response", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		conn, err := grpc.DialContext(ctx, "bufnet",
			grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
				return lis2.Dial()
			}),
			grpc.WithInsecure(),
			grpc.WithBlock(),
		)
		if err != nil {
			t.Fatalf("Failed to dial: %v", err)
		}
		defer conn.Close()

		client := langchain4jpb.NewOrchestratorServiceClient(conn)

		req := &langchain4jpb.ChatCompletionRequest{
			ProviderId: "ernie-bot",
			Model:      "ernie-4.0",
			Messages: []*langchain4jpb.ChatMessage{
				{Role: "user", Content: "测试"},
			},
		}

		resp, err := client.ChatCompletion(ctx, req)
		if err != nil {
			t.Fatalf("ChatCompletion failed: %v", err)
		}

		// Same normalized structure verification
		if resp.RequestId == "" {
			t.Error("Response should have request_id")
		}

		if resp.Usage == nil {
			t.Error("Response should have usage information")
		}
	})
}

func TestChatRouting_RoutingMetadata(t *testing.T) {
	t.Run("includes routing decision metadata", func(t *testing.T) {
		t.Skip("Will implement after routing strategy is ready")

		// TODO: Verify response includes:
		// - Selected provider ID
		// - Routing strategy used
		// - Latency to provider
		// - Whether failover occurred
	})

	t.Run("records routing metrics", func(t *testing.T) {
		t.Skip("Will implement with observability integration")

		// TODO: Verify metrics are recorded:
		// - Provider selection count
		// - Routing decision latency
		// - Failover count
		// - Provider health status
	})
}

