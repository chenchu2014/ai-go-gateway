# Phase 0 Research

## Storage for Governance State & Provider Metadata
- **Decision**: Use managed Redis (AWS ElastiCache–compatible) for mutable governance counters + circuit metadata, and store static provider/tenant configs in etcd (existing control-plane cluster) with watch-based hot reload.
- **Rationale**: Redis offers atomic LUA scripts for hierarchical rate limits and is battle-tested for burst smoothing; etcd already underpins platform configs and exposes native watch APIs so Gin service can refresh without redeploy.
- **Alternatives considered**:
  - PostgreSQL: strong consistency but added latency for every request and poorer fit for high-frequency counters.
  - Flat YAML files + SIGHUP reload: low operational overhead but no distributed consistency guarantees for multi-instance gateway.

## Secret Manager Interface
- **Decision**: Integrate HashiCorp Vault via AppRole; gateway retrieves provider credentials at startup and caches short-lived tokens, refreshing asynchronously before TTL expiry.
- **Rationale**: Vault already approved by platform security, supports audit trails, and prevents secrets from residing in config files; AppRole works for headless services inside Kubernetes.
- **Alternatives considered**:
  - AWS Secrets Manager: viable but adds cloud lock-in; stakeholders requested vendor-neutral solution.
  - Environment variables injected by CI: simpler but complicates rotation without restart and risks accidental leakage.

## Testing Load Tooling
- **Decision**: Adopt `k6` for load/performance budget validation with scripts checked into `tests/load`.
- **Rationale**: k6 integrates well with CI, outputs JSON/Prometheus metrics, and supports distributed execution; team already familiar from other gateways.
- **Alternatives considered**:
  - Vegeta: lightweight but less scriptable for complex governance scenarios.
  - Locust: Python-based; would introduce another runtime contrary to Go-only preference.

## Bilingual Error Copy Source
- **Decision**: Maintain bilingual message catalog in `internal/api/i18n/messages.{en,zh}.yaml`, reviewed quarterly by doc team and referenced via lightweight i18n helper.
- **Rationale**: Keeps terminology centralized, supports future locales, and lets docs team update strings without code changes.
- **Alternatives considered**:
  - Hard-coded bilingual strings inline: faster initially but risks drift and inconsistent translations.
  - External translation service at runtime: unnecessary latency and dependency.

## Telemetry Buffering When Collector Unavailable
- **Decision**: Use OpenTelemetry Go SDK with BatchSpanProcessor + `otlpgrpc` exporters configured for exponential backoff, bounded in-memory queues (spans: 8k, metrics: 4k) plus optional local file spill via `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp` experimental persistent queue; drop oldest non-critical events when buffers full, while emitting Prometheus gauge for loss.
- **Rationale**: Maintains uptime without blocking request path; aligns with observability stack (OTel Collector fronting Prometheus/Grafana/Tempo). Local spill preserves high-value traces during short outages.
- **Alternatives considered**:
  - Blocking exports until collector returns: risks cascading latency.
  - Fire-and-forget UDP metrics: insufficient fidelity and no tracing.

## Gin Gateway & Governance Best Practices
- **Decision**: Structure Gin middleware chain as (authn → tracing → governance → provider routing) with context propagation via `otelgin`; use `sync.Pool` for reusable buffers and enable `http.Server` timeouts per performance budgets.
- **Rationale**: Ensures constitution latency requirement met while keeping instrumentation consistent; layering governance before routing simplifies failure handling.
- **Alternatives considered**:
  - Custom net/http handlers: would lose Gin ergonomics, slower to implement.
  - Pluggable middleware order per tenant: adds complexity and inconsistent observability.

## LangChain4j Integration Pattern
- **Decision**: Interact with LangChain4j via its gRPC bridge (Java service managed separately); gateway calls a lightweight Go client (generated via `buf` from shared proto) that proxies requests to the LangChain4j orchestrator.
- **Rationale**: Keeps Go service lean, reuses LangChain4j provider orchestration, and satisfies stakeholder mandate; gRPC enables streaming responses when providers support it.
- **Alternatives considered**:
  - Direct REST calls to providers from Go: violates requirement to use LangChain4j.
  - Embedding JVM within Go process: operationally complex.

## Prometheus + Grafana + OTel Collector Deployment
- **Decision**: Ship Docker Compose bundle under `/deploy/docker/observability` containing OTel Collector, Prometheus, Grafana, Loki/Tempo (optional). Provide env templates to point gateway exporters to collector service name.
- **Rationale**: Meets requirement for separately deployed observability stack with pre-wired configs, enabling local + staging parity.
- **Alternatives considered**:
  - Helm-only distribution: harder for developers running locally.
  - Single binary (Prometheus only): lacks tracing pipeline.
