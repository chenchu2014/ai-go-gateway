package providers

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"personal/ai-go-gateway/internal/providers/langchain4jpb"
)

// LangChain4jClient wraps the gRPC client for LangChain4j orchestrator.
type LangChain4jClient struct {
	conn   *grpc.ClientConn
	client langchain4jpb.OrchestratorServiceClient
	config ClientConfig
}

// ClientConfig holds configuration for the LangChain4j client.
type ClientConfig struct {
	Endpoint       string
	Timeout        time.Duration
	MaxRetries     int
	UseInsecure    bool
	ConnectTimeout time.Duration
}

// NewLangChain4jClient creates a new LangChain4j client with the given configuration.
func NewLangChain4jClient(cfg ClientConfig) (*LangChain4jClient, error) {
	if cfg.Endpoint == "" {
		return nil, fmt.Errorf("endpoint is required")
	}

	// Set defaults
	if cfg.Timeout == 0 {
		cfg.Timeout = 15 * time.Second
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = 5 * time.Second
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}

	// Prepare dial options
	dialOpts := []grpc.DialOption{
		grpc.WithBlock(),
	}

	if cfg.UseInsecure {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	// Connect with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, cfg.Endpoint, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to LangChain4j at %s: %w", cfg.Endpoint, err)
	}

	return &LangChain4jClient{
		conn:   conn,
		client: langchain4jpb.NewOrchestratorServiceClient(conn),
		config: cfg,
	}, nil
}

// ChatCompletion sends a chat completion request.
func (c *LangChain4jClient) ChatCompletion(ctx context.Context, req *langchain4jpb.ChatCompletionRequest) (*langchain4jpb.ChatCompletionResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	resp, err := c.client.ChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("chat completion failed: %w", err)
	}

	return resp, nil
}

// StreamChatCompletion initiates a streaming chat completion.
func (c *LangChain4jClient) StreamChatCompletion(ctx context.Context, req *langchain4jpb.ChatCompletionRequest) (langchain4jpb.OrchestratorService_StreamChatCompletionClient, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	stream, err := c.client.StreamChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("stream chat completion failed: %w", err)
	}

	return stream, nil
}

// Embedding generates embeddings for the given input.
func (c *LangChain4jClient) Embedding(ctx context.Context, req *langchain4jpb.EmbeddingRequest) (*langchain4jpb.EmbeddingResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	resp, err := c.client.Embedding(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("embedding failed: %w", err)
	}

	return resp, nil
}

// HealthCheck verifies provider health.
func (c *LangChain4jClient) HealthCheck(ctx context.Context, providerID string) (*langchain4jpb.HealthCheckResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	req := &langchain4jpb.HealthCheckRequest{
		ProviderId: providerID,
	}

	resp, err := c.client.HealthCheck(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("health check failed: %w", err)
	}

	return resp, nil
}

// Close closes the gRPC connection.
func (c *LangChain4jClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// Ping verifies the connection is alive.
func (c *LangChain4jClient) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	// Use HealthCheck with empty provider to test connectivity
	_, err := c.client.HealthCheck(ctx, &langchain4jpb.HealthCheckRequest{
		ProviderId: "ping",
	})

	return err
}

