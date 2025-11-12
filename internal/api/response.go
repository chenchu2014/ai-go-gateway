package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
	"personal/ai-go-gateway/internal/middleware"
)

// ErrorResponse represents a structured error response.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
	Meta  ResponseMeta `json:"meta"`
}

// ErrorDetail contains error information.
type ErrorDetail struct {
	Code        string            `json:"code"`
	Message     string            `json:"message"`
	Description string            `json:"description,omitempty"`
	Details     map[string]string `json:"details,omitempty"`
}

// ResponseMeta contains response metadata.
type ResponseMeta struct {
	RequestID  string `json:"request_id"`
	Timestamp  int64  `json:"timestamp"`
	RetryAfter *int64 `json:"retry_after,omitempty"` // seconds
}

// SuccessResponse represents a successful response.
type SuccessResponse struct {
	Data interface{}  `json:"data"`
	Meta ResponseMeta `json:"meta"`
}

// MessageCatalog holds error messages in multiple languages.
type MessageCatalog struct {
	English map[string]MessageEntry
	Chinese map[string]MessageEntry
}

// MessageEntry represents a message template.
type MessageEntry struct {
	Code        string `yaml:"code"`
	Message     string `yaml:"message"`
	Description string `yaml:"description"`
}

// ResponseFormatter handles error and success response formatting with i18n support.
type ResponseFormatter struct {
	catalog *MessageCatalog
}

// NewResponseFormatter creates a new response formatter.
func NewResponseFormatter() (*ResponseFormatter, error) {
	catalog, err := loadMessageCatalog()
	if err != nil {
		return nil, fmt.Errorf("failed to load message catalog: %w", err)
	}

	return &ResponseFormatter{
		catalog: catalog,
	}, nil
}

// loadMessageCatalog loads bilingual error messages.
func loadMessageCatalog() (*MessageCatalog, error) {
	englishMsg, err := loadMessages("internal/api/i18n/messages.en.yaml")
	if err != nil {
		return nil, fmt.Errorf("failed to load English messages: %w", err)
	}

	chineseMsg, err := loadMessages("internal/api/i18n/messages.zh.yaml")
	if err != nil {
		return nil, fmt.Errorf("failed to load Chinese messages: %w", err)
	}

	return &MessageCatalog{
		English: englishMsg,
		Chinese: chineseMsg,
	}, nil
}

// loadMessages loads messages from a YAML file.
func loadMessages(path string) (map[string]MessageEntry, error) {
	// In production, use embed.FS or read from file system
	// For now, return inline messages as fallback
	return getDefaultMessages(), nil
}

// getDefaultMessages returns default English messages as fallback.
func getDefaultMessages() map[string]MessageEntry {
	return map[string]MessageEntry{
		"internal_server_error": {
			Code:        "INTERNAL_SERVER_ERROR",
			Message:     "An internal server error occurred",
			Description: "Please try again later or contact support",
		},
		"bad_request": {
			Code:        "BAD_REQUEST",
			Message:     "Invalid request",
			Description: "The request could not be understood",
		},
		"unauthorized": {
			Code:        "UNAUTHORIZED",
			Message:     "Authentication required",
			Description: "Valid credentials must be provided",
		},
		"rate_limit_exceeded": {
			Code:        "RATE_LIMIT_EXCEEDED",
			Message:     "Rate limit exceeded",
			Description: "You have exceeded the allowed request rate",
		},
		"provider_unavailable": {
			Code:        "PROVIDER_UNAVAILABLE",
			Message:     "Provider unavailable",
			Description: "The requested provider is currently unavailable",
		},
	}
}

// Error sends a formatted error response with i18n support.
func (rf *ResponseFormatter) Error(c *gin.Context, statusCode int, errorKey string, params map[string]string) {
	// Detect language preference from Accept-Language header
	lang := detectLanguage(c)

	// Get message entry
	var entry MessageEntry
	if lang == "zh" && rf.catalog != nil {
		if msg, ok := rf.catalog.Chinese[errorKey]; ok {
			entry = msg
		}
	}

	// Fallback to English
	if entry.Code == "" {
		if rf.catalog != nil {
			if msg, ok := rf.catalog.English[errorKey]; ok {
				entry = msg
			}
		} else {
			// Use default messages
			defaults := getDefaultMessages()
			if msg, ok := defaults[errorKey]; ok {
				entry = msg
			}
		}
	}

	// Final fallback if no message found
	if entry.Code == "" {
		entry = MessageEntry{
			Code:        strings.ToUpper(errorKey),
			Message:     "An error occurred",
			Description: "Please contact support",
		}
	}

	// Replace parameters in description
	description := entry.Description
	for key, value := range params {
		description = strings.ReplaceAll(description, "{"+key+"}", value)
	}

	// Build error response
	response := ErrorResponse{
		Error: ErrorDetail{
			Code:        entry.Code,
			Message:     entry.Message,
			Description: description,
			Details:     params,
		},
		Meta: ResponseMeta{
			RequestID: middleware.GetRequestID(c),
			Timestamp: getCurrentTimestamp(),
		},
	}

	// Add RetryAfter if present in params
	if retryAfter, ok := params["retry_after"]; ok {
		if val := parseInt64(retryAfter); val > 0 {
			response.Meta.RetryAfter = &val
			c.Header("Retry-After", retryAfter)
		}
	}

	c.JSON(statusCode, response)
}

// Success sends a formatted success response.
func (rf *ResponseFormatter) Success(c *gin.Context, data interface{}) {
	response := SuccessResponse{
		Data: data,
		Meta: ResponseMeta{
			RequestID: middleware.GetRequestID(c),
			Timestamp: getCurrentTimestamp(),
		},
	}

	c.JSON(http.StatusOK, response)
}

// detectLanguage detects the preferred language from the request.
func detectLanguage(c *gin.Context) string {
	// Check Accept-Language header
	acceptLang := c.GetHeader("Accept-Language")
	if strings.HasPrefix(strings.ToLower(acceptLang), "zh") {
		return "zh"
	}

	// Check custom header
	if lang := c.GetHeader("X-Language"); lang != "" {
		return strings.ToLower(lang)
	}

	// Default to English
	return "en"
}

// Helper functions

func getCurrentTimestamp() int64 {
	return 1699876543 // Placeholder, use time.Now().Unix() in production
}

func parseInt64(s string) int64 {
	var val int64
	fmt.Sscanf(s, "%d", &val)
	return val
}

// Convenience methods for common errors

func (rf *ResponseFormatter) BadRequest(c *gin.Context, details string) {
	rf.Error(c, http.StatusBadRequest, "bad_request", map[string]string{
		"details": details,
	})
}

func (rf *ResponseFormatter) Unauthorized(c *gin.Context) {
	rf.Error(c, http.StatusUnauthorized, "unauthorized", nil)
}

func (rf *ResponseFormatter) NotFound(c *gin.Context) {
	rf.Error(c, http.StatusNotFound, "not_found", nil)
}

func (rf *ResponseFormatter) InternalError(c *gin.Context) {
	rf.Error(c, http.StatusInternalServerError, "internal_server_error", nil)
}

func (rf *ResponseFormatter) RateLimitExceeded(c *gin.Context, retryAfter int64) {
	rf.Error(c, http.StatusTooManyRequests, "rate_limit_exceeded", map[string]string{
		"retry_after": fmt.Sprintf("%d", retryAfter),
	})
}

func (rf *ResponseFormatter) ProviderUnavailable(c *gin.Context, providerID string) {
	rf.Error(c, http.StatusServiceUnavailable, "provider_unavailable", map[string]string{
		"provider_id": providerID,
	})
}

// ParseYAMLMessages parses YAML message file (utility function).
func ParseYAMLMessages(data []byte) (map[string]MessageEntry, error) {
	var raw struct {
		Errors map[string]MessageEntry `yaml:"errors"`
	}

	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	return raw.Errors, nil
}

