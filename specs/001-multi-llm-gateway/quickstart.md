# Quickstart – Multi-LLM Gateway

## 1. Prerequisites
- Go 1.21.x toolchain (`go env GOROOT` must point to 1.21).  
- Docker & Docker Compose v2 (required for observability stack).  
- Access to HashiCorp Vault (AppRole ID/SecretID), Redis, and etcd endpoints.  
- LangChain4j bridge URL (gRPC) with at least 3 configured providers.  
- k6 (optional) for validating performance budgets locally.

## 2. Clone & Bootstrap
```bash
git clone <repo-url>
cd ai-go-gateway
cp .env.example .env                   # contains Vault/Redis/etcd endpoints
make tools.install                     # installs golangci-lint, buf, k6 helpers
```

## 3. Configure Providers & Tenants
1. **Vault**: store provider credentials under `secret/data/llm/{provider}`.  
2. **etcd**: apply initial configs (examples under `deploy/config/examples/`):
   ```bash
   etcdctl put /ai-gateway/providers/openai @deploy/config/examples/provider-openai.json
   etcdctl put /ai-gateway/tenants/demo @deploy/config/examples/tenant-demo.json
   ```
3. **Env vars**: export AppRole ids and service endpoints:
   ```bash
   export VAULT_ADDR=https://vault.internal
   export VAULT_ROLE_ID=...
   export VAULT_SECRET_ID=...
   export REDIS_URL=redis://localhost:6379
   export ETCD_ENDPOINTS=http://localhost:2379
   export LANGCHAIN4J_GRPC=grpc://langchain4j:9090
   ```

## 4. Run Observability Stack
```bash
cd deploy/observability
docker compose up -d                   # starts otel-collector, prometheus, grafana
```
Grafana becomes available at http://localhost:3000 (login: admin/admin). Dashboards auto-provision from `dashboards/`.

## 5. Launch Gateway
```bash
cd /path/to/ai-go-gateway
go run ./cmd/gateway \
  --config.etcd-prefix=/ai-gateway \
  --observability.collector-endpoint=otel-collector:4317 \
  --observability.prometheus-port=9464
```
The server exposes HTTPS on port 8443 by default (configurable via flags/env). Healthcheck is `/healthz`.

## 6. Test Provider Routing
```bash
curl -X POST https://localhost:8443/v1/chat/completions \
  -H "X-Tenant-ID: demo" \
  -H "Authorization: Bearer <service-token>" \
  -d '{
        "provider_hint": "openai",
        "messages": [{"role":"user","content":"你好，介绍一下服务治理。"}]
      }'
```
- Expect normalized response with bilingual metadata.  
- Repeat with `provider_hint: "domestic_llm"` to verify multi-provider routing and fallback behavior.

## 7. Validate Governance & Observability
1. Run `k6 run tests/load/rate-limit.js` to trigger throttling.  
2. Check Grafana dashboards (`Gateway Overview`, `Governance Violations`).  
3. View traces in Tempo/Jaeger tab via Grafana to ensure spans: ingress → governance → provider → response.

## 8. Next Steps
- Extend provider configs by adding new etcd keys (no client changes).  
- Customize rate limits per tenant via `tenant_policy` documents.  
- Update docs/Quickstart whenever UX-affecting responses change to satisfy Constitution III.
