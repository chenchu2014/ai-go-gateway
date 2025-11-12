package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// GatewayClient 是网关的 Go 客户端
type GatewayClient struct {
	BaseURL    string
	TenantID   string
	HTTPClient *http.Client
}

// NewGatewayClient 创建新的网关客户端
func NewGatewayClient(baseURL, tenantID string) *GatewayClient {
	return &GatewayClient{
		BaseURL:  baseURL,
		TenantID: tenantID,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

// ChatCompletionRequest 聊天完成请求
type ChatCompletionRequest struct {
	Model       string                 `json:"model"`
	Messages    []ChatMessage          `json:"messages"`
	Temperature *float32               `json:"temperature,omitempty"`
	MaxTokens   *int32                 `json:"max_tokens,omitempty"`
	ProviderID  string                 `json:"provider_id,omitempty"`
}

// ChatMessage 聊天消息
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionResponse 聊天完成响应
type ChatCompletionResponse struct {
	ID      string        `json:"id"`
	Object  string        `json:"object"`
	Model   string        `json:"model"`
	Choices []ChatChoice  `json:"choices"`
	Usage   *UsageInfo    `json:"usage,omitempty"`
	Meta    ResponseMeta  `json:"meta"`
}

// ChatChoice 聊天选择
type ChatChoice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

// UsageInfo 使用信息
type UsageInfo struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ResponseMeta 响应元数据
type ResponseMeta struct {
	RequestID  string `json:"request_id"`
	ProviderID string `json:"provider_id,omitempty"`
	LatencyMs  int64  `json:"latency_ms,omitempty"`
}

// ChatCompletion 发送聊天完成请求
func (c *GatewayClient) ChatCompletion(req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	url := c.BaseURL + "/v1/chat/completions"

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Tenant-ID", c.TenantID)
	httpReq.Header.Set("Accept-Language", "zh-CN")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error [%d]: %s", resp.StatusCode, string(bodyBytes))
	}

	var result ChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &result, nil
}

// EmbeddingRequest 嵌入请求
type EmbeddingRequest struct {
	Model      string   `json:"model"`
	Input      []string `json:"input"`
	ProviderID string   `json:"provider_id,omitempty"`
}

// EmbeddingResponse 嵌入响应
type EmbeddingResponse struct {
	Object string          `json:"object"`
	Data   []EmbeddingData `json:"data"`
	Model  string          `json:"model"`
	Usage  *UsageInfo      `json:"usage,omitempty"`
	Meta   ResponseMeta    `json:"meta"`
}

// EmbeddingData 嵌入数据
type EmbeddingData struct {
	Object    string    `json:"object"`
	Index     int       `json:"index"`
	Embedding []float32 `json:"embedding"`
}

// Embedding 生成嵌入向量
func (c *GatewayClient) Embedding(req EmbeddingRequest) (*EmbeddingResponse, error) {
	url := c.BaseURL + "/v1/embeddings"

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Tenant-ID", c.TenantID)

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error [%d]: %s", resp.StatusCode, string(bodyBytes))
	}

	var result EmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &result, nil
}

// ListProviders 列出所有提供商
func (c *GatewayClient) ListProviders() (map[string]interface{}, error) {
	url := c.BaseURL + "/v1/providers"

	httpReq, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("X-Tenant-ID", c.TenantID)

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return result, nil
}

// 使用示例
func main() {
	client := NewGatewayClient("http://localhost:8443", "demo-tenant")

	fmt.Println("🚀 AI Gateway Client Example")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// 1. 聊天完成
	fmt.Println("\n1️⃣  Chat Completion:")
	chatReq := ChatCompletionRequest{
		Model: "gpt-4",
		Messages: []ChatMessage{
			{Role: "user", Content: "你好，介绍一下Go语言"},
		},
		Temperature: floatPtr(0.7),
		MaxTokens:   int32Ptr(500),
	}

	chatResp, err := client.ChatCompletion(chatReq)
	if err != nil {
		fmt.Printf("❌ Chat completion failed: %v\n", err)
	} else {
		fmt.Printf("✅ Response: %s\n", chatResp.Choices[0].Message.Content)
		fmt.Printf("📊 Tokens used: %d\n", chatResp.Usage.TotalTokens)
		fmt.Printf("⚡ Latency: %dms\n", chatResp.Meta.LatencyMs)
		fmt.Printf("🔌 Provider: %s\n", chatResp.Meta.ProviderID)
	}

	// 2. 生成嵌入
	fmt.Println("\n2️⃣  Embedding:")
	embReq := EmbeddingRequest{
		Model: "text-embedding-ada-002",
		Input: []string{"Go语言", "Python语言"},
	}

	embResp, err := client.Embedding(embReq)
	if err != nil {
		fmt.Printf("❌ Embedding failed: %v\n", err)
	} else {
		fmt.Printf("✅ Generated %d embeddings\n", len(embResp.Data))
		if len(embResp.Data) > 0 {
			fmt.Printf("📊 Vector dimension: %d\n", len(embResp.Data[0].Embedding))
		}
	}

	// 3. 列出提供商
	fmt.Println("\n3️⃣  List Providers:")
	providers, err := client.ListProviders()
	if err != nil {
		fmt.Printf("❌ List providers failed: %v\n", err)
	} else {
		fmt.Printf("✅ Available providers: %v\n", providers)
	}

	fmt.Println("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("✅ Client example completed!")
}

func floatPtr(f float32) *float32 { return &f }
func int32Ptr(i int32) *int32     { return &i }

