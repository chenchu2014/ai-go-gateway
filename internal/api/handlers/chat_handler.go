package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"personal/ai-go-gateway/internal/api"
	"personal/ai-go-gateway/internal/middleware"
	"personal/ai-go-gateway/internal/providers"
	"personal/ai-go-gateway/internal/providers/langchain4jpb"
)

// ChatHandler handles chat completion requests.
type ChatHandler struct {
	registry  *providers.ProviderRegistry
	formatter *api.ResponseFormatter
}

// NewChatHandler creates a new chat handler.
func NewChatHandler(registry *providers.ProviderRegistry, formatter *api.ResponseFormatter) *ChatHandler {
	return &ChatHandler{
		registry:  registry,
		formatter: formatter,
	}
}

// ChatCompletionRequest matches the API contract.
type ChatCompletionRequest struct {
	Model       string                 `json:"model" binding:"required"`
	Messages    []ChatMessage          `json:"messages" binding:"required,min=1,dive"`
	Temperature *float32               `json:"temperature,omitempty"`
	MaxTokens   *int32                 `json:"max_tokens,omitempty"`
	Stream      bool                   `json:"stream,omitempty"`
	ProviderID  string                 `json:"provider_id,omitempty"`
	Metadata    map[string]string      `json:"metadata,omitempty"`
}

type ChatMessage struct {
	Role    string `json:"role" binding:"required,oneof=system user assistant"`
	Content string `json:"content" binding:"required"`
}

// ChatCompletionResponse is the normalized response.
type ChatCompletionResponse struct {
	ID       string        `json:"id"`
	Object   string        `json:"object"`
	Created  int64         `json:"created"`
	Model    string        `json:"model"`
	Choices  []ChatChoice  `json:"choices"`
	Usage    *UsageInfo    `json:"usage,omitempty"`
	Meta     ResponseMeta  `json:"meta"`
}

type ChatChoice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type UsageInfo struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type ResponseMeta struct {
	RequestID  string `json:"request_id"`
	ProviderID string `json:"provider_id,omitempty"`
	LatencyMs  int64  `json:"latency_ms,omitempty"`
}

// HandleChatCompletion processes chat completion requests.
func (h *ChatHandler) HandleChatCompletion(c *gin.Context) {
	var req ChatCompletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.formatter.BadRequest(c, err.Error())
		return
	}

	// Get tenant ID from middleware
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		h.formatter.Unauthorized(c)
		return
	}

	// Select provider
	var provider *providers.ProviderEntry
	var err error

	if req.ProviderID != "" {
		// Use specified provider
		provider, err = h.registry.GetProvider(req.ProviderID)
	} else {
		// Use default provider
		provider, err = h.registry.GetDefaultProvider()
	}

	if err != nil {
		h.formatter.ProviderUnavailable(c, req.ProviderID)
		return
	}

	// Convert to gRPC request
	grpcReq := &langchain4jpb.ChatCompletionRequest{
		ProviderId: provider.ID,
		Model:      req.Model,
		Messages:   convertMessages(req.Messages),
		Stream:     req.Stream,
		Metadata:   req.Metadata,
	}

	if req.Temperature != nil {
		grpcReq.Temperature = req.Temperature
	}
	if req.MaxTokens != nil {
		grpcReq.MaxTokens = req.MaxTokens
	}

	// Call provider
	start := time.Now()
	grpcResp, err := provider.Client.ChatCompletion(c.Request.Context(), grpcReq)
	latency := time.Since(start)

	if err != nil {
		h.formatter.Error(c, http.StatusServiceUnavailable, "provider_error", map[string]string{
			"error":       err.Error(),
			"provider_id": provider.ID,
		})
		return
	}

	// Check for provider-level errors
	if grpcResp.Error != nil {
		h.formatter.Error(c, http.StatusBadGateway, "provider_error", map[string]string{
			"error":       grpcResp.Error.Message,
			"code":        grpcResp.Error.Code,
			"provider_id": provider.ID,
		})
		return
	}

	// Normalize response
	response := ChatCompletionResponse{
		ID:      grpcResp.RequestId,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   grpcResp.Model,
		Choices: convertChoices(grpcResp.Choices),
		Meta: ResponseMeta{
			RequestID:  middleware.GetRequestID(c),
			ProviderID: provider.ID,
			LatencyMs:  latency.Milliseconds(),
		},
	}

	if grpcResp.Usage != nil {
		response.Usage = &UsageInfo{
			PromptTokens:     int(grpcResp.Usage.PromptTokens),
			CompletionTokens: int(grpcResp.Usage.CompletionTokens),
			TotalTokens:      int(grpcResp.Usage.TotalTokens),
		}
	}

	c.JSON(http.StatusOK, response)
}

// Helper functions

func convertMessages(messages []ChatMessage) []*langchain4jpb.ChatMessage {
	result := make([]*langchain4jpb.ChatMessage, len(messages))
	for i, msg := range messages {
		result[i] = &langchain4jpb.ChatMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}
	return result
}

func convertChoices(choices []*langchain4jpb.ChatChoice) []ChatChoice {
	result := make([]ChatChoice, len(choices))
	for i, choice := range choices {
		result[i] = ChatChoice{
			Index: int(choice.Index),
			Message: ChatMessage{
				Role:    choice.Message.Role,
				Content: choice.Message.Content,
			},
			FinishReason: choice.FinishReason,
		}
	}
	return result
}

