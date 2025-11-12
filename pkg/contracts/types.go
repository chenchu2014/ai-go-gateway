package contracts

import (
	"errors"
	"fmt"
)

// RoutingStrategy enumerates available routing strategies.
type RoutingStrategy string

const (
	RoutingStrategyPriority RoutingStrategy = "PRIORITY_LIST"
	RoutingStrategyLatency  RoutingStrategy = "LATENCY_OPTIMIZED"
	RoutingStrategyCost     RoutingStrategy = "COST_AWARE"
)

// ChatCompletionRequest mirrors the endpoint contract in specs/001-multi-llm-gateway/contracts/gateway.yaml.
type ChatCompletionRequest struct {
	ProviderHint   string           `json:"provider_hint,omitempty"`
	Routing        RoutingStrategy  `json:"routing_strategy,omitempty"`
	Messages       []ChatMessage    `json:"messages"`
	Temperature    *float64         `json:"temperature,omitempty"`
	MaxTokens      *int             `json:"max_tokens,omitempty"`
	Tools          []ToolDefinition `json:"tools,omitempty"`
	Metadata       map[string]any   `json:"metadata,omitempty"`
	Sensitive      bool             `json:"sensitive,omitempty"`
	ResponseFormat string           `json:"response_format,omitempty"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ToolDefinition struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// ChatCompletionResponse normalizes provider output.
type ChatCompletionResponse struct {
	RequestID  string           `json:"request_id"`
	ProviderID string           `json:"provider_id"`
	Choices    []ChatChoice     `json:"choices"`
	Usage      UsageBreakdown   `json:"usage"`
	Governance GovernanceRecord `json:"governance"`
}

type ChatChoice struct {
	Index   int         `json:"index"`
	Message ChatMessage `json:"message"`
}

type UsageBreakdown struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type GovernanceRecord struct {
	PolicyID          string `json:"policy_id"`
	Action            string `json:"action"`
	RetryAfterSeconds int    `json:"retry_after_seconds,omitempty"`
}

type EmbeddingRequest struct {
	ProviderHint string         `json:"provider_hint,omitempty"`
	Model        string         `json:"model,omitempty"`
	Input        EmbeddingInput `json:"input"`
}

type EmbeddingInput struct {
	Text  string   `json:"text,omitempty"`
	Array []string `json:"array,omitempty"`
}

type EmbeddingResponse struct {
	RequestID  string            `json:"request_id"`
	ProviderID string            `json:"provider_id"`
	Embeddings []EmbeddingVector `json:"embeddings"`
	Governance GovernanceRecord  `json:"governance"`
}

type EmbeddingVector struct {
	Index  int       `json:"index"`
	Vector []float64 `json:"vector"`
}

type ProviderStatus struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Status           string `json:"status"`
	LatencyP95Millis int    `json:"latency_p95_ms"`
	FailoverPriority int    `json:"failover_priority"`
}

type TenantPolicy struct {
	TenantID           string            `json:"tenant_id"`
	RateLimitPerMin    int               `json:"rate_limit_per_min"`
	BurstLimit         int               `json:"burst_limit"`
	ConcurrencyCeiling int               `json:"concurrency_ceiling"`
	AllowedProviders   []string          `json:"allowed_providers"`
	DefaultProvider    string            `json:"default_provider"`
	RetryStrategy      string            `json:"retry_strategy"`
	PolicyVersion      int               `json:"policy_version"`
	Metadata           map[string]string `json:"metadata,omitempty"`
}

type ErrorResponse struct {
	ErrorCode         string            `json:"error_code"`
	MessageEN         string            `json:"message_en"`
	MessageZH         string            `json:"message_zh"`
	PolicyID          string            `json:"policy_id,omitempty"`
	ProviderChain     []string          `json:"provider_chain,omitempty"`
	RetryAfterSeconds int               `json:"retry_after_seconds,omitempty"`
	TraceID           string            `json:"trace_id,omitempty"`
	Metadata          map[string]string `json:"metadata,omitempty"`
}

// Validate ensures the request adheres to required shape.
func (r ChatCompletionRequest) Validate() error {
	if len(r.Messages) == 0 {
		return errors.New("at least one message is required")
	}
	for i, msg := range r.Messages {
		if msg.Role == "" {
			return fmt.Errorf("message[%d] missing role", i)
		}
		if msg.Content == "" {
			return fmt.Errorf("message[%d] missing content", i)
		}
	}
	if r.Temperature != nil {
		if *r.Temperature < 0 || *r.Temperature > 2 {
			return errors.New("temperature must be between 0 and 2")
		}
	}
	if r.MaxTokens != nil && *r.MaxTokens <= 0 {
		return errors.New("max_tokens must be positive")
	}
	return nil
}

// Validate ensures the embedding request contains input.
func (r EmbeddingRequest) Validate() error {
	if !r.Input.HasValue() {
		return errors.New("embedding input cannot be empty")
	}
	return nil
}

// HasValue reports whether either representation is provided.
func (in EmbeddingInput) HasValue() bool {
	return in.Text != "" || len(in.Array) > 0
}

// Validate ensures policy documents satisfy contract-level constraints before caching.
func (p TenantPolicy) Validate() error {
	if p.TenantID == "" {
		return errors.New("tenant_id required")
	}
	if len(p.AllowedProviders) == 0 {
		return errors.New("allowed_providers must specify at least one provider")
	}
	if p.DefaultProvider == "" {
		return errors.New("default_provider required")
	}
	if p.RateLimitPerMin <= 0 {
		return errors.New("rate_limit_per_min must be positive")
	}
	if p.BurstLimit < p.RateLimitPerMin {
		return errors.New("burst_limit must be >= rate_limit_per_min")
	}
	if p.ConcurrencyCeiling <= 0 {
		return errors.New("concurrency_ceiling must be positive")
	}
	return nil
}
