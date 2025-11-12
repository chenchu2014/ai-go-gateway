package providers

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrProviderNotFound     = errors.New("provider not found")
	ErrNoProvidersAvailable = errors.New("no providers available")
	ErrInvalidConfig        = errors.New("invalid provider configuration")
)

// ProviderRegistry manages multiple LLM providers and handles routing.
type ProviderRegistry struct {
	providers map[string]*ProviderEntry
	mu        sync.RWMutex
	
	healthCache     map[string]*HealthStatus
	healthCacheTTL  time.Duration
	defaultProvider string
}

// ProviderEntry represents a registered provider with metadata.
type ProviderEntry struct {
	ID              string
	Name            string
	Priority        int
	Enabled         bool
	Client          *LangChain4jClient
	Config          ClientConfig
	LastHealthCheck time.Time
}

// HealthStatus tracks provider health.
type HealthStatus struct {
	IsHealthy   bool
	LastCheck   time.Time
	Latency     time.Duration
	ErrorCount  int
}

// NewProviderRegistry creates a new provider registry.
func NewProviderRegistry(defaultProvider string) *ProviderRegistry {
	return &ProviderRegistry{
		providers:       make(map[string]*ProviderEntry),
		healthCache:     make(map[string]*HealthStatus),
		healthCacheTTL:  30 * time.Second,
		defaultProvider: defaultProvider,
	}
}

// Register adds a provider to the registry.
func (r *ProviderRegistry) Register(id, name string, priority int, config ClientConfig) error {
	if id == "" {
		return fmt.Errorf("%w: empty provider ID", ErrInvalidConfig)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.providers[id]; exists {
		return fmt.Errorf("provider %s already registered", id)
	}

	client, err := NewLangChain4jClient(config)
	if err != nil {
		return fmt.Errorf("failed to create client for provider %s: %w", id, err)
	}

	r.providers[id] = &ProviderEntry{
		ID:       id,
		Name:     name,
		Priority: priority,
		Enabled:  true,
		Client:   client,
		Config:   config,
	}

	return nil
}

// GetProvider returns a provider by ID.
func (r *ProviderRegistry) GetProvider(id string) (*ProviderEntry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	provider, exists := r.providers[id]
	if !exists {
		return nil, fmt.Errorf("%w: %s", ErrProviderNotFound, id)
	}

	return provider, nil
}

// SelectProvider returns the best available provider based on strategy.
func (r *ProviderRegistry) SelectProvider(ctx context.Context, strategy string) (*ProviderEntry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	switch strategy {
	case "priority", "":
		return r.selectByPriority(ctx)
	case "latency":
		return r.selectByLatency(ctx)
	case "round-robin":
		return r.selectRoundRobin(ctx)
	default:
		return r.selectByPriority(ctx)
	}
}

// selectByPriority selects the highest priority enabled provider.
func (r *ProviderRegistry) selectByPriority(ctx context.Context) (*ProviderEntry, error) {
	var best *ProviderEntry
	for _, provider := range r.providers {
		if !provider.Enabled {
			continue
		}
		if best == nil || provider.Priority < best.Priority {
			best = provider
		}
	}

	if best == nil {
		return nil, ErrNoProvidersAvailable
	}

	return best, nil
}

// selectByLatency selects the provider with lowest latency.
func (r *ProviderRegistry) selectByLatency(ctx context.Context) (*ProviderEntry, error) {
	var best *ProviderEntry
	var bestLatency time.Duration

	for _, provider := range r.providers {
		if !provider.Enabled {
			continue
		}

		health := r.getHealthStatus(provider.ID)
		if health == nil || !health.IsHealthy {
			continue
		}

		if best == nil || health.Latency < bestLatency {
			best = provider
			bestLatency = health.Latency
		}
	}

	if best == nil {
		return nil, ErrNoProvidersAvailable
	}

	return best, nil
}

// selectRoundRobin implements round-robin selection (简化版).
func (r *ProviderRegistry) selectRoundRobin(ctx context.Context) (*ProviderEntry, error) {
	// 简单实现：按ID排序轮询
	for _, provider := range r.providers {
		if provider.Enabled {
			return provider, nil
		}
	}
	return nil, ErrNoProvidersAvailable
}

// HealthCheck performs health check on a provider.
func (r *ProviderRegistry) HealthCheck(ctx context.Context, providerID string) (bool, error) {
	provider, err := r.GetProvider(providerID)
	if err != nil {
		return false, err
	}

	start := time.Now()
	_, err = provider.Client.HealthCheck(ctx, providerID)
	latency := time.Since(start)

	isHealthy := err == nil

	r.mu.Lock()
	r.healthCache[providerID] = &HealthStatus{
		IsHealthy: isHealthy,
		LastCheck: time.Now(),
		Latency:   latency,
	}
	r.mu.Unlock()

	return isHealthy, err
}

// getHealthStatus retrieves cached health status.
func (r *ProviderRegistry) getHealthStatus(providerID string) *HealthStatus {
	status, exists := r.healthCache[providerID]
	if !exists {
		return nil
	}

	if time.Since(status.LastCheck) > r.healthCacheTTL {
		return nil
	}

	return status
}

// ListProviders returns all registered providers.
func (r *ProviderRegistry) ListProviders() []*ProviderEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()

	providers := make([]*ProviderEntry, 0, len(r.providers))
	for _, p := range r.providers {
		providers = append(providers, p)
	}

	return providers
}

// GetDefaultProvider returns the default provider.
func (r *ProviderRegistry) GetDefaultProvider() (*ProviderEntry, error) {
	if r.defaultProvider != "" {
		return r.GetProvider(r.defaultProvider)
	}

	// Fallback to highest priority
	return r.selectByPriority(context.Background())
}

// Close closes all provider clients.
func (r *ProviderRegistry) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, provider := range r.providers {
		if provider.Client != nil {
			_ = provider.Client.Close()
		}
	}

	return nil
}

