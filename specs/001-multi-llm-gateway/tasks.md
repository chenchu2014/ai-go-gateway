# Tasks: Multi-LLM Gateway

**Input**: `/specs/001-multi-llm-gateway/` (plan, research, data-model, contracts)  
**Prerequisites**: Complete Phase 1–2 tasks sequentially before starting user stories. Tests must be authored/run before implementation per Constitution II.

---

## Phase 1 – Setup (Shared Infrastructure)

- [X] T001 [P] [CORE] Bootstrap Go workspace tooling: run `go mod tidy`, install `golangci-lint`, `buf`, `k6`, and document commands in `Makefile` (`cmd/gateway/Makefile` or root).
- [X] T002 [P] [CORE] Add lint/test CI workflow (`.github/workflows/ci.yaml`) covering `gofmt`, `golangci-lint`, `go test ./...`.
- [X] T003 [P] [CORE] Scaffold project skeleton per plan: `cmd/gateway/main.go` (完整实现，184行), `internal/{api,config,governance,providers,routing,observability,server}`, `tests/{unit,contract,integration,load}`, `deploy/observability`.
- [X] T004 [CORE] Create base config loader (`internal/config/config.go`) supporting env vars + etcd/Vault endpoints; include README in `internal/config/README.md`.
- [X] T005 [CORE] Define shared contracts in `pkg/contracts/types.go` referencing `specs/.../contracts/gateway.yaml`; add JSON schema validation helpers.

- [X] T010 [CORE] Implement Vault AppRole client (`internal/config/vault_client.go`) with unit tests in `tests/unit/config/vault_client_test.go`.
- [X] T011 [CORE] Implement etcd watcher for provider/tenant configs (`internal/config/etcd_watcher.go`) + unit tests simulating watch events.
- [X] T012 [CORE] Wire Redis connection pool + Lua rate-limit helper stubs in `internal/governance/redis_store.go`; cover with unit tests for atomic counters.
- [X] T013 [CORE] Add LangChain4j gRPC proto + generated client (`internal/providers/langchain4jpb/` via `buf`); include mock server for tests.
- [X] T014 [CORE] Create Gin server bootstrap with middleware chain (auth, otelgin tracing, governance placeholder) in `internal/server/server.go`; add smoke test using `httptest`.
- [X] T015 [CORE] Implement global error/i18n response formatter referencing `internal/api/i18n/messages.{en,zh}.yaml`; add unit tests ensuring bilingual output.
- [X] T016 [CORE] Establish OpenTelemetry setup (`internal/observability/otel.go`) with Prometheus exporter + buffer config; add unit test verifying exporter config and loss counters.
- [X] T017 [CORE] Provide Docker Compose bundle skeleton for observability (`deploy/observability/docker-compose.yaml`) with collector/prometheus/grafana placeholders.

**Checkpoint**: Foundational infrastructure ready; user story work may now proceed.

---

## Phase 2 – Architecture & Documentation Alignment

- [X] T020 [CORE] Capture system architecture, tech stack, and directory layout commitments in `specs/001-multi-llm-gateway/plan.md`; ensure it reflects Gin + LangChain4j + governance stack expectations.
- [X] T021 [CORE] Record Phase 0 research decisions (storage, Vault strategy, observability buffering, load tooling) in `specs/001-multi-llm-gateway/research.md` with rationale/alternatives for Constitution review.
- [X] T022 [CORE] Define ProviderProfile, TenantPolicy, GatewayRequest, and ObservabilityEvent schemas under `specs/001-multi-llm-gateway/data-model.md`, covering validation + relationships.
- [X] T023 [CORE] Produce developer quickstart in `specs/001-multi-llm-gateway/quickstart.md` (prereqs, bootstrap, observability stack, governance validation steps).
- [X] T024 [CORE] Finalize API contract in `specs/001-multi-llm-gateway/contracts/gateway.yaml`, mapping chat/embedding/governance endpoints and bilingual error payloads.
- [X] T025 [CORE] Generate this task plan (`specs/001-multi-llm-gateway/tasks.md`) reflecting Constitution gating (tests before code, sequential Phases 1–2) and dependency annotations.

**Checkpoint**: Documentation + contracts approved; safe to start User Story 1 workstreams.

---

## Phase 3 – User Story 1: Unified Provider Access (P1) 🎯

**Goal**: Single gateway endpoint routing to multiple providers via LangChain4j with normalized responses.  
**Independent Test**: Invoke `/v1/chat/completions` for two providers, confirm routing + normalization without client changes.

### Tests (write/run before implementation)

- [X] T101 [P] [US1] Contract test `tests/contract/chat_completion_contract_test.go` validating request/response schema vs `contracts/gateway.yaml`.
- [X] T102 [P] [US1] Integration test `tests/integration/chat_routing_test.go` simulating two providers (mock LangChain4j) and verifying routing/failover metadata.
- [X] T103 [US1] Unit test `tests/unit/providers/provider_registry_test.go` verifying provider registry selection + default provider fallback.

### Implementation

- [X] T110 [P] [US1] Implement provider registry + LangChain4j client wrapper (`internal/providers/registry.go`, `internal/providers/langchain4j_client.go`) supporting health metadata.
- [X] T111 [P] [US1] Add routing strategies (`internal/routing/strategy.go`) for priority/latency/cost with config-driven selection.
- [X] T112 [US1] Build chat/embedding handlers in `internal/api/handlers/chat_handler.go` and `internal/api/handlers/embedding_handler.go` consuming registry/routing + emitting bilingual responses.
- [X] T113 [US1] Implement `/v1/providers` + `/v1/governance/policies/{tenantId}` read endpoints referencing etcd snapshots (`internal/api/handlers/provider_status_handler.go`).
- [X] T114 [US1] Update documentation: ensure `contracts/gateway.yaml` changes reflected via `buf generate` if needed and add handler docs to `internal/providers/README.md`.
- [X] T115 [US1] Run `go test ./...` + contract/integration suites; capture artifacts for CI reference.

**Checkpoint**: US1 independently deployable; contract/integration tests must pass.

---

## Phase 4 – User Story 2: Service Governance Controls (P2)

**Goal**: Enforce per-tenant & global rate limits with deterministic policy precedence and structured throttling errors.  
**Independent Test**: Configure tenant policy, overload traffic, observe throttled responses + governance logs.

### Tests

- [X] T201 [P] [US2] Unit tests for rate/burst algorithm `tests/unit/governance/rate_limit_test.go` covering tenant/global overlap.
- [ ] T202 [P] [US2] Contract test `tests/contract/throttle_response_test.go` ensuring error payload schema (bilingual, retry-after).
- [ ] T203 [US2] Load test script `tests/load/rate_limit.js` using k6 to assert ≤1% throttling error and correct retry-after metadata.

### Implementation

- [X] T210 [P] [US2] Implement governance engine (`internal/governance/engine.go`) reading TenantPolicy snapshots + Redis counters; include Lua scripts committed under `internal/governance/scripts/*.lua`.
- [X] T211 [US2] Add Gin middleware `internal/middleware/governance.go` to enforce engine decisions before routing; log structured metadata.
- [ ] T212 [US2] Implement policy admin reader surfaces (if read-only) hooking `/v1/governance/policies/{tenantId}` to etcd snapshot + version metadata.
- [ ] T213 [US2] Extend observability instrumentation to emit governance metrics (violations, retry-after) via Prometheus and traces attributes.
- [ ] T214 [US2] Update Quickstart/governance README describing policy schema + k6 usage; ensure bilingual error catalog includes new codes.
- [ ] T215 [US2] Execute k6 script locally, capture results proving ≤20 ms governance overhead; store summary under `tests/load/README.md`.

**Checkpoint**: US2 ready; governance middleware + metrics validated independently.

---

## Phase 5 – User Story 3: Observability for AI Calls (P3)

**Goal**: Full telemetry (metrics, logs, traces) flowing to Prometheus/Grafana/OTel Collector Docker stack with dashboards + alert hooks.  
**Independent Test**: Generate traffic, verify dashboards show latency/error/quota with tenant/provider labels and tracing spans.

### Tests

- [ ] T301 [P] [US3] Integration test `tests/integration/observability_trace_test.go` ensuring spans emitted for ingress/governance/provider/response.
- [ ] T302 [P] [US3] Metrics e2e test `tests/integration/metrics_scrape_test.go` using Prometheus test harness to assert gauge/counter labels.
- [ ] T303 [US3] Synthetic alert test script `tests/integration/alert_rules_test.go` verifying Prometheus rule fires when error rate threshold exceeded.

### Implementation

- [ ] T310 [P] [US3] Complete OTel exporter wiring (metrics/traces/logs) with buffering/backoff configs from research (`internal/observability/exporters.go`); include unit tests for spillover settings.
- [ ] T311 [P] [US3] Add structured logging with request IDs + governance context via `internal/middleware/logging.go`; ensure logs route to collector/Loki.
- [ ] T312 [US3] Provide Docker Compose configs for collector/prometheus/grafana/tempo (`deploy/observability/docker-compose.yaml`, `deploy/observability/prometheus.yaml`, `deploy/observability/grafana/provisioning/*`).
- [ ] T313 [US3] Create Grafana dashboards (JSON under `deploy/observability/grafana/dashboards/`) for latency/error/quota metrics and governance violations.
- [ ] T314 [US3] Add alert rules (`deploy/observability/prometheus-rules.yaml`) for error rate + telemetry loss; document runbooks in `docs/runbooks/observability.md`.
- [ ] T315 [US3] Update Quickstart Section 7 with Grafana panel IDs + instructions for tempo traces + alert verification.

**Checkpoint**: Observability story validated; telemetry dashboards operational independently.

---

## Phase 6 – Polish & Cross-Cutting

- [ ] T401 [P] [CROSS] Run full `go test ./...`, lint, k6 smoke, and capture CI badge updates.
- [ ] T402 [P] [CROSS] Documentation sweep: update `quickstart.md`, `internal/*/README.md`, `AGENTS.md` notes if new tech introduced.
- [ ] T403 [P] [CROSS] Security review—confirm Vault policies, secret paths, and ensure no secrets in repo; document in `docs/security.md`.
- [ ] T404 [CROSS] Performance verification: execute load suite at 1,000 RPS, collect p95 latency & telemetry loss metrics, record in `tests/load/results/`.
- [ ] T405 [CROSS] UX validation: review bilingual responses against catalog, ensure accessibility (status codes, retry guidance) documented; update i18n catalogs as needed.
- [ ] T406 [CROSS] Prep release checklist in `specs/001-multi-llm-gateway/checklists/release.md` summarizing Constitution gate evidence.

---

## Phase Dependencies & Parallelism

- Phases 1 → 2 must finish sequentially.  
- After Phase 2, US1 (P1) begins; US2 (P2) may start once governance engine scaffolding ready but should not merge before US1 validated.  
- US3 depends on telemetry hooks from US1/US2 but dashboard/Docker work can proceed in parallel once exporters exist.  
- Tests labeled [P] can run concurrently provided they target different packages/files.  
- Cross-cutting polish waits for all primary stories to pass acceptance.
