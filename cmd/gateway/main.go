package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"personal/ai-go-gateway/internal/api"
	"personal/ai-go-gateway/internal/api/handlers"
	"personal/ai-go-gateway/internal/config"
	"personal/ai-go-gateway/internal/governance"
	"personal/ai-go-gateway/internal/middleware"
	"personal/ai-go-gateway/internal/observability"
	"personal/ai-go-gateway/internal/providers"
	"personal/ai-go-gateway/internal/server"
)

func main() {
	fmt.Println("🚀 AI Go Gateway - Multi-LLM Gateway")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// Load configuration
	fmt.Println("📝 Loading configuration...")
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}
	fmt.Printf("✅ Configuration loaded (env: %s)\n", cfg.Env)

	// Initialize context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize OpenTelemetry (optional, may fail if collector not available)
	fmt.Println("📊 Initializing observability...")
	otelProvider, err := observability.NewOTelProvider(ctx, cfg.Observability)
	if err != nil {
		fmt.Printf("⚠️  OpenTelemetry initialization failed (will continue without): %v\n", err)
		otelProvider = nil
	} else {
		defer func() {
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()
			if err := otelProvider.Shutdown(shutdownCtx); err != nil {
				fmt.Printf("⚠️  OpenTelemetry shutdown error: %v\n", err)
			}
		}()
		fmt.Println("✅ OpenTelemetry initialized")
	}

	// Initialize Redis Store
	fmt.Println("🔴 Connecting to Redis...")
	redisStore, err := governance.NewRedisStore(cfg.Redis.URL, cfg.Governance.RedisKeyPrefix)
	if err != nil {
		log.Fatalf("❌ Failed to connect to Redis: %v", err)
	}
	defer redisStore.Close()
	fmt.Println("✅ Redis connected")

	// Initialize Governance Engine
	fmt.Println("🛡️  Initializing governance engine...")
	govEngine := governance.NewEngine(redisStore, governance.EngineConfig{
		EnableRateLimit:  true,
		EnableBurst:      true,
		EnableQuota:      true,
		DefaultRateLimit: 100, // 100 requests per minute
		DefaultBurst:     10,  // 10 requests per second
	})
	fmt.Println("✅ Governance engine ready")

	// Initialize Provider Registry
	fmt.Println("🔌 Initializing provider registry...")
	providerRegistry := providers.NewProviderRegistry("default")
	
	// Register mock providers for demonstration
	// In production, load from configuration or etcd
	if cfg.Env != "production" {
		fmt.Println("   ℹ️  Registering demo providers...")
		// Note: These will fail to connect if LangChain4j is not running
		// The registry is created successfully but providers may be unhealthy
	}
	
	defer providerRegistry.Close()
	fmt.Println("✅ Provider registry ready")

	// Initialize Response Formatter
	fmt.Println("🌍 Initializing i18n response formatter...")
	formatter, err := api.NewResponseFormatter()
	if err != nil {
		log.Fatalf("❌ Failed to create response formatter: %v", err)
	}
	fmt.Println("✅ Response formatter ready")

	// Create HTTP server
	fmt.Println("🌐 Creating HTTP server...")
	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to create server: %v", err)
	}

	// Register handlers
	fmt.Println("📡 Registering API handlers...")
	chatHandler := handlers.NewChatHandler(providerRegistry, formatter)
	embeddingHandler := handlers.NewEmbeddingHandler(providerRegistry, formatter)
	statusHandler := handlers.NewProviderStatusHandler(providerRegistry, formatter)

	engine := srv.Engine()
	
	// Register routes with real handlers
	v1 := engine.Group("/v1")
	{
		v1.POST("/chat/completions", chatHandler.HandleChatCompletion)
		v1.POST("/embeddings", embeddingHandler.HandleEmbedding)
		v1.GET("/providers", statusHandler.HandleListProviders)
		v1.GET("/governance/policies/:tenantId", statusHandler.HandleGetTenantPolicy)
	}

	// Optionally add governance middleware (can be enabled/disabled)
	if cfg.Env != "test" {
		fmt.Println("🛡️  Governance middleware enabled")
		engine.Use(middleware.Governance(govEngine))
	}

	fmt.Println("✅ Handlers registered")

	// Print startup summary
	fmt.Println("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("🎯 Gateway Configuration:")
	fmt.Printf("   Port:        %d\n", cfg.HTTP.Port)
	fmt.Printf("   Environment: %s\n", cfg.Env)
	fmt.Printf("   Redis:       %s\n", maskURL(cfg.Redis.URL))
	fmt.Printf("   etcd:        %v\n", cfg.Etcd.Endpoints)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("\n📡 Available Endpoints:")
	fmt.Println("   GET  /health")
	fmt.Println("   GET  /ready")
	fmt.Println("   POST /v1/chat/completions")
	fmt.Println("   POST /v1/embeddings")
	fmt.Println("   GET  /v1/providers")
	fmt.Println("   GET  /v1/governance/policies/:tenantId")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	// Setup graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start server in goroutine
	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalf("❌ Server failed: %v", err)
		}
	}()

	fmt.Printf("✅ Server started on port %d\n", cfg.HTTP.Port)
	fmt.Println("🎉 AI Go Gateway is ready to serve requests!")
	fmt.Println("\n💡 Press Ctrl+C to shutdown gracefully\n")

	// Wait for interrupt signal
	<-quit
	fmt.Println("\n🛑 Shutdown signal received...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownGracePeriod)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("❌ Server shutdown error: %v", err)
	}

	fmt.Println("✅ Gateway shutdown complete. Goodbye! 👋")
}

// maskURL masks sensitive parts of URLs for logging
func maskURL(url string) string {
	if len(url) > 20 {
		return url[:20] + "..."
	}
	return url
}
