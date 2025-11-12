# Implementation Plan: Multi-LLM Gateway

**Branch**: `001-multi-llm-gateway` | **Date**: 2025-11-12 | **Spec**: `/specs/001-multi-llm-gateway/spec.md`  
**Input**: Feature specification from `/specs/001-multi-llm-gateway/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Deliver a Go 1.21 Gin-based API gateway that abstracts multiple mainstream LLM providers, enforces hierarchical governance (rate, burst, concurrency), routes via a LangChain4j gRPC bridge, and exports OpenTelemetry signals consumed by a separately dockerized Prometheus + Grafana + OTel Collector stack. Secrets remain in Vault, configs hot-reload from etcd, and Redis backs high-frequency governance counters.

## Technical Context

**Language/Version**: Go 1.21.x (per go.mod)  
**Primary Dependencies**: Gin (`github.com/gin-gonic/gin`), LangChain4j gRPC bridge client, OpenTelemetry Go SDK, Prometheus `client_golang`, go-redis/v9, HashiCorp Vault client, etcd client-go  
**Storage**: Redis for governance counters + circuit status; etcd for provider/tenant policy configs (watch-based hot reload)  
**Testing**: `go test` + `testify`, `httptest` suites, contract tests with mocked LangChain4j gRPC bridge, k6 load scripts under `tests/load`  
**Target Platform**: Containerized Linux (Docker/Kubernetes) with observability stack deployed via dedicated Docker Compose bundle  
**Project Type**: Backend service (single Go module with `cmd/gateway` entrypoint and `internal/*` packages)  
**Performance Goals**: ≥1,000 RPS sustained, ≤400 ms p95 end-to-end latency (≤20 ms governance overhead), telemetry loss <0.1%, 100% tracing coverage  
**Constraints**: Secrets retrieved from Vault AppRole, bilingual messaging via i18n catalogs, observability components packaged separately, configs hot-reload via etcd watch, telemetry buffering when collector unavailable  
**Scale/Scope**: Multi-tenant org-wide gateway covering ≥3 providers at launch with dashboards for latency/error/quota per tenant/provider

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **Code Quality Discipline**: gofmt/goimports + golangci-lint enforced in CI; shared packages (`internal/providers`, `internal/governance`, `internal/observability`) will ship README/API docs before reuse. Status: PASS.  
- **Testing Standards**: FR-001..FR-008 mapped to suites—unit (governance precedence, normalization), contract (LangChain4j adapters), integration (routing, failover, throttling), load (k6 hitting 1,000 RPS + tracing verification), observability smoke (synthetic traces/metrics). Status: PASS.  
- **User Experience Consistency**: Centralized bilingual i18n catalogs (`messages.en.yaml`, `messages.zh.yaml`) referenced by API errors; Quickstart documents schemas/terminology to align UX. Status: PASS.  
- **Performance Requirements**: Budgets monitored via OTel instrumentation with BatchSpanProcessor + bounded queues/local spill, metrics scraped by Prometheus, traces via collector. k6 scripts assert ≤400 ms p95 and telemetry loss thresholds. Status: PASS.

## Project Structure

### Documentation (this feature)

```text
specs/001-multi-llm-gateway/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
└── tasks.md          # created during Phase 2
```

### Source Code (repository root)

```text
cmd/
└── gateway/              # Gin server entrypoint, config bootstrap

internal/
├── api/                  # HTTP handlers, validation, i18n errors
├── config/               # etcd/Vault/Env loaders + watch handling
├── governance/           # Rate/burst/concurrency engines using Redis
├── middleware/           # Authn, tracing (otelgin), logging, panic recovery
├── providers/            # Provider abstractions + LangChain4j bridge clients
├── routing/              # Strategy + failover orchestration
├── observability/        # OTel setup, Prom metrics, telemetry buffering
└── server/               # Wiring + DI for Gin router

pkg/                      # Shared contracts/utilities (if exported)

deploy/
├── docker/               # Dockerfiles for gateway + runtime deps
└── observability/        # Docker Compose for Prometheus/Grafana/OTel Collector

tests/
├── unit/
├── contract/
├── integration/
└── load/                 # k6 scripts + scenarios
```

**Structure Decision**: Standard Go `cmd` + `internal` layout keeps governance/providers/observability encapsulated, while `deploy/observability` fulfills requirement for standalone telemetry stack and `tests/` mirrors Constitution-mandated suites.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|--------------------------------------|
| LangChain4j gRPC bridge dependency | Needed to satisfy stakeholder requirement to orchestrate providers via LangChain4j while core gateway stays Go | Direct provider SDK integration would duplicate orchestration logic and slow delivery |
