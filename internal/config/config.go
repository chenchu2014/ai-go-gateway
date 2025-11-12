package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultHTTPPort            = 8443
	defaultReadHeaderTimeout   = 5 * time.Second
	defaultShutdownGracePeriod = 20 * time.Second
	defaultEtcdPrefix          = "/ai-gateway"
	defaultEtcdDialTimeout     = 5 * time.Second
	defaultPrometheusPort      = 9464
	defaultLangChainTimeout    = 15 * time.Second
)

// Config aggregates all runtime settings required by the gateway.
type Config struct {
	Env            string
	HTTP           HTTPConfig
	Observability  ObservabilityConfig
	Etcd           EtcdConfig
	Vault          VaultConfig
	Redis          RedisConfig
	LangChain4j    LangChain4jConfig
	Governance     GovernanceConfig
	TelemetryCache string
}

type HTTPConfig struct {
	Port                int
	ReadHeaderTimeout   time.Duration
	ShutdownGracePeriod time.Duration
	TLSCertFile         string
	TLSKeyFile          string
}

type ObservabilityConfig struct {
	CollectorEndpoint string
	PrometheusPort    int
}

type EtcdConfig struct {
	Endpoints   []string
	Prefix      string
	DialTimeout time.Duration
}

type VaultConfig struct {
	Address   string
	RoleID    string
	SecretID  string
	Namespace string
	MountPath string
}

type RedisConfig struct {
	URL string
}

type LangChain4jConfig struct {
	GRPCEndpoint string
	Timeout      time.Duration
}

type GovernanceConfig struct {
	RedisKeyPrefix string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() (Config, error) {
	cfg := Config{
		Env: os.Getenv("ENVIRONMENT"),
		HTTP: HTTPConfig{
			Port:                mustParseInt(getEnvDefault("GATEWAY_PORT", fmt.Sprint(defaultHTTPPort))),
			ReadHeaderTimeout:   mustParseDuration(getEnvDefault("GATEWAY_READ_HEADER_TIMEOUT", defaultReadHeaderTimeout.String())),
			ShutdownGracePeriod: mustParseDuration(getEnvDefault("GATEWAY_SHUTDOWN_GRACE", defaultShutdownGracePeriod.String())),
			TLSCertFile:         os.Getenv("GATEWAY_TLS_CERT"),
			TLSKeyFile:          os.Getenv("GATEWAY_TLS_KEY"),
		},
		Observability: ObservabilityConfig{
			CollectorEndpoint: getEnvDefault("OBSERVABILITY_COLLECTOR_ENDPOINT", "otel-collector:4317"),
			PrometheusPort:    mustParseInt(getEnvDefault("OBSERVABILITY_PROM_PORT", fmt.Sprint(defaultPrometheusPort))),
		},
		Etcd: EtcdConfig{
			Endpoints:   splitAndTrim(os.Getenv("ETCD_ENDPOINTS")),
			Prefix:      getEnvDefault("ETCD_PREFIX", defaultEtcdPrefix),
			DialTimeout: mustParseDuration(getEnvDefault("ETCD_DIAL_TIMEOUT", defaultEtcdDialTimeout.String())),
		},
		Vault: VaultConfig{
			Address:   os.Getenv("VAULT_ADDR"),
			RoleID:    os.Getenv("VAULT_ROLE_ID"),
			SecretID:  os.Getenv("VAULT_SECRET_ID"),
			Namespace: os.Getenv("VAULT_NAMESPACE"),
			MountPath: getEnvDefault("VAULT_MOUNT_PATH", "secret/data"),
		},
		Redis: RedisConfig{
			URL: os.Getenv("REDIS_URL"),
		},
		LangChain4j: LangChain4jConfig{
			GRPCEndpoint: os.Getenv("LANGCHAIN4J_GRPC"),
			Timeout:      mustParseDuration(getEnvDefault("LANGCHAIN4J_TIMEOUT", defaultLangChainTimeout.String())),
		},
		Governance: GovernanceConfig{
			RedisKeyPrefix: getEnvDefault("GOVERNANCE_REDIS_PREFIX", "gateway:gov"),
		},
		TelemetryCache: getEnvDefault("OTEL_CACHE_DIR", ".otel-cache"),
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	var missing []string
	if len(c.Etcd.Endpoints) == 0 {
		missing = append(missing, "ETCD_ENDPOINTS")
	}
	if c.Vault.Address == "" {
		missing = append(missing, "VAULT_ADDR")
	}
	if c.Vault.RoleID == "" {
		missing = append(missing, "VAULT_ROLE_ID")
	}
	if c.Vault.SecretID == "" {
		missing = append(missing, "VAULT_SECRET_ID")
	}
	if c.Redis.URL == "" {
		missing = append(missing, "REDIS_URL")
	}
	if c.LangChain4j.GRPCEndpoint == "" {
		missing = append(missing, "LANGCHAIN4J_GRPC")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required configuration: %s", strings.Join(missing, ", "))
	}
	return nil
}

func getEnvDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func splitAndTrim(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func mustParseInt(value string) int {
	i, err := strconv.Atoi(value)
	if err != nil {
		panic(fmt.Sprintf("invalid integer %q: %v", value, err))
	}
	return i
}

func mustParseDuration(value string) time.Duration {
	d, err := time.ParseDuration(value)
	if err != nil {
		panic(fmt.Sprintf("invalid duration %q: %v", value, err))
	}
	return d
}

// MustLoad loads the config and panics if any required values are missing.
func MustLoad() Config {
	cfg, err := Load()
	if err != nil {
		panic(err)
	}
	return cfg
}

// WithOverrides allows tests to patch configuration for targeted sections.
func (c Config) WithOverrides(opts ...func(*Config)) Config {
	out := c
	for _, opt := range opts {
		opt(&out)
	}
	return out
}

// ValidateOrDefault is a helper to ensure minimal config requirements from callers wrapping Load.
func ValidateOrDefault(cfg Config) (Config, error) {
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// ErrMissingEnv is returned when required environment variables are absent.
var ErrMissingEnv = errors.New("missing required environment variables")
