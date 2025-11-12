# Configuration Package

This package centralizes gateway runtime settings. `Load()` reads environment variables for Vault, etcd, Redis, LangChain4j, and observability endpoints, applying safe defaults where possible and rejecting missing required fields. Use `config.MustLoad()` inside `cmd/gateway/main.go` once wiring begins; tests can call `Load()` and override sections via `WithOverrides`.

### Required Environment Variables
- `ETCD_ENDPOINTS` (comma-separated)
- `VAULT_ADDR`, `VAULT_ROLE_ID`, `VAULT_SECRET_ID`
- `REDIS_URL`
- `LANGCHAIN4J_GRPC`

Optional overrides exist for HTTP port, TLS paths, observability endpoints, and governance Redis prefixes. See `config.go` for the full list.
