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

// EmbeddingHandler handles embedding requests.
type EmbeddingHandler struct {
	registry  *providers.ProviderRegistry
	formatter *api.ResponseFormatter
}

// NewEmbeddingHandler creates a new embedding handler.
func NewEmbeddingHandler(registry *providers.ProviderRegistry, formatter *api.ResponseFormatter) *EmbeddingHandler {
	return &EmbeddingHandler{
		registry:  registry,
		formatter: formatter,
	}
}

// EmbeddingRequest matches the API contract.
type EmbeddingRequest struct {
	Model      string            `json:"model" binding:"required"`
	Input      []string          `json:"input" binding:"required,min=1"`
	ProviderID string            `json:"provider_id,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// EmbeddingResponse is the normalized response.
type EmbeddingResponse struct {
	Object string             `json:"object"`
	Data   []EmbeddingData    `json:"data"`
	Model  string             `json:"model"`
	Usage  *UsageInfo         `json:"usage,omitempty"`
	Meta   ResponseMeta       `json:"meta"`
}

type EmbeddingData struct {
	Object    string    `json:"object"`
	Index     int       `json:"index"`
	Embedding []float32 `json:"embedding"`
}

// HandleEmbedding processes embedding requests.
func (h *EmbeddingHandler) HandleEmbedding(c *gin.Context) {
	var req EmbeddingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.formatter.BadRequest(c, err.Error())
		return
	}

	// Get tenant ID
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		h.formatter.Unauthorized(c)
		return
	}

	// Select provider
	var provider *providers.ProviderEntry
	var err error

	if req.ProviderID != "" {
		provider, err = h.registry.GetProvider(req.ProviderID)
	} else {
		provider, err = h.registry.GetDefaultProvider()
	}

	if err != nil {
		h.formatter.ProviderUnavailable(c, req.ProviderID)
		return
	}

	// Convert to gRPC request
	grpcReq := &langchain4jpb.EmbeddingRequest{
		ProviderId: provider.ID,
		Model:      req.Model,
		Input:      req.Input,
		Metadata:   req.Metadata,
	}

	// Call provider
	start := time.Now()
	grpcResp, err := provider.Client.Embedding(c.Request.Context(), grpcReq)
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
	data := make([]EmbeddingData, len(grpcResp.Embeddings))
	for i, emb := range grpcResp.Embeddings {
		data[i] = EmbeddingData{
			Object:    "embedding",
			Index:     int(emb.Index),
			Embedding: emb.Vector,
		}
	}

	response := EmbeddingResponse{
		Object: "list",
		Data:   data,
		Model:  grpcResp.Model,
		Meta: ResponseMeta{
			RequestID:  middleware.GetRequestID(c),
			ProviderID: provider.ID,
			LatencyMs:  latency.Milliseconds(),
		},
	}

	if grpcResp.Usage != nil {
		response.Usage = &UsageInfo{
			PromptTokens: int(grpcResp.Usage.PromptTokens),
			TotalTokens:  int(grpcResp.Usage.TotalTokens),
		}
	}

	c.JSON(http.StatusOK, response)
}

