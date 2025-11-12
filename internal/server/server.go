package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"personal/ai-go-gateway/internal/config"
	"personal/ai-go-gateway/internal/middleware"
)

// Server wraps the Gin HTTP server with lifecycle management.
type Server struct {
	engine     *gin.Engine
	httpServer *http.Server
	config     config.Config
	
	// Dependencies (optional for testing)
	registry  interface{}
	formatter interface{}
}

// New creates a new Server instance with the given configuration.
func New(cfg config.Config) (*Server, error) {
	// Set Gin mode based on environment
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else if cfg.Env == "test" {
		gin.SetMode(gin.TestMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	engine := gin.New()

	// Install middleware chain
	installMiddleware(engine, cfg)

	// Register routes
	registerRoutes(engine)

	// Create HTTP server
	addr := fmt.Sprintf(":%d", cfg.HTTP.Port)
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           engine,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		ReadTimeout:       cfg.HTTP.ReadHeaderTimeout + 30*time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	return &Server{
		engine:     engine,
		httpServer: httpServer,
		config:     cfg,
	}, nil
}

// installMiddleware sets up the middleware chain.
func installMiddleware(engine *gin.Engine, cfg config.Config) {
	// Recovery middleware (handles panics)
	engine.Use(gin.Recovery())

	// Request ID middleware
	engine.Use(middleware.RequestID())

	// Logging middleware (structured logging with request context)
	engine.Use(middleware.Logger())

	// CORS middleware (if needed)
	engine.Use(middleware.CORS())

	// OpenTelemetry tracing middleware (placeholder, will be implemented in T016)
	// engine.Use(middleware.OpenTelemetry())

	// Authentication middleware (placeholder)
	// Will validate tenant/service credentials
	engine.Use(middleware.AuthPlaceholder())

	// Governance middleware (placeholder, will be fully implemented in Phase 4)
	// Rate limiting and policy enforcement
	engine.Use(middleware.GovernancePlaceholder())

	// Metrics middleware (request count, latency, etc.)
	engine.Use(middleware.Metrics())
}

// registerRoutes sets up API routes.
func registerRoutes(engine *gin.Engine) {
	// Health check endpoint
	engine.GET("/health", handleHealth)
	engine.GET("/ready", handleReady)

	// API v1 routes
	v1 := engine.Group("/v1")
	{
		// Chat completion endpoint (to be implemented in Phase 3)
		v1.POST("/chat/completions", handleChatCompletionPlaceholder)

		// Embedding endpoint (to be implemented in Phase 3)
		v1.POST("/embeddings", handleEmbeddingPlaceholder)

		// Provider status endpoint
		v1.GET("/providers", handleProvidersPlaceholder)

		// Governance policy endpoint
		v1.GET("/governance/policies/:tenantId", handlePolicyPlaceholder)
	}
}

// Start starts the HTTP server.
func (s *Server) Start() error {
	addr := s.httpServer.Addr
	fmt.Printf("🚀 Starting gateway server on %s\n", addr)

	// Start server (blocks until shutdown)
	if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server failed: %w", err)
	}

	return nil
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	fmt.Println("🛑 Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(ctx, s.config.HTTP.ShutdownGracePeriod)
	defer cancel()

	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown failed: %w", err)
	}

	fmt.Println("✓ Server stopped gracefully")
	return nil
}

// Engine returns the underlying Gin engine (useful for testing).
func (s *Server) Engine() *gin.Engine {
	return s.engine
}

// Handler implementations

func handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"time":   time.Now().Unix(),
	})
}

func handleReady(c *gin.Context) {
	// TODO: Check dependencies (Redis, etcd, LangChain4j)
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
		"checks": gin.H{
			"redis":       "ok", // placeholder
			"etcd":        "ok", // placeholder
			"langchain4j": "ok", // placeholder
		},
	})
}

func handleChatCompletionPlaceholder(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"error": "Chat completion endpoint will be implemented in Phase 3 (US1)",
	})
}

func handleEmbeddingPlaceholder(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"error": "Embedding endpoint will be implemented in Phase 3 (US1)",
	})
}

func handleProvidersPlaceholder(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"providers": []gin.H{
			{
				"id":     "openai",
				"name":   "OpenAI",
				"status": "active",
			},
		},
	})
}

func handlePolicyPlaceholder(c *gin.Context) {
	tenantID := c.Param("tenantId")
	c.JSON(http.StatusOK, gin.H{
		"tenant_id":       tenantID,
		"rate_limit":      100,
		"burst_limit":     10,
		"quota_remaining": 50000,
	})
}

