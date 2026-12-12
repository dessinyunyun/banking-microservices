# Project instructions

Build a reusable microservices foundation, not a banking application. Explain work and architectural trade-offs in Bahasa Indonesia. Source code, comments, identifiers and suggested commit messages must be English.

## Sources and protection

- Canonical backend: https://github.com/dessinyunyun/be-starter
- Canonical frontend: https://github.com/dessinyunyun/fe-starter
- Independent IAM: https://github.com/dessinyunyun/dessinyunyun-be-starter-rbac-auth
- Shared Go utilities: https://github.com/dessinyunyun/go-common
- Existing IAM login UI: https://github.com/dessinyunyun/fe-rbac
- README records exact revisions; docs/15-source-review.md records source findings.
- Treat original repositories as read-only. Do not overwrite uncommitted work, reset, push, create remote repositories, or modify originals without explicit approval. Prefer project-local adaptations.
- Never copy nested .git directories, credentials, private keys or local environment files. Both IAM source directories are tracked here. Keep upstream checkouts untouched.

## Architecture and stack

- Preserve Go, Fiber v3 for REST services, GORM/MySQL, go-common/Zap, YAML plus environment overrides, golang-migrate and existing OpenTelemetry foundations.
- Use feature modules with handler.go, service.go and repository.go, constructor-based DI and narrow consumer-owned dependency interfaces.
- Handler owns transport binding, validation, identity extraction and presentation. Service owns application/business logic and semantic errors. Repository owns persistence and local transactions.
- Propagate context.Context to every I/O operation and use db.WithContext(ctx). Service interfaces must not expose Fiber, protobuf, gRPC status, Kafka messages or GORM transaction handles.
- Use one canonical hybrid application pattern. Service boundaries follow business responsibility and database ownership, never transport. Both examples enable HTTP and gRPC by default; either transport can be disabled independently. Future modules may use one or both handlers without duplicating an operation across native transports.
- example-service-a owns Items (HTTP list/create, gRPC get). example-service-b owns Notes (HTTP create, gRPC list/get). Inject one shared business service and verifier into both transports. Preserve the existing database names and volumes.
- cmd/server/server.go composes shared services and coordinates listeners/shutdown; http.go and grpc.go initialize only enabled transports. Bind all enabled listeners before serving. Drain both servers before closing the shared database.
- Do not create generic repositories, base services, DI frameworks, universal transport abstractions, empty future folders or unnecessary shared modules.
- Remote dependencies use consumer-owned interfaces and explicit HTTP/gRPC adapters, with long-lived clients/connections. Do not import another service's implementation.

## Transport, IAM and contracts

- REST uses Fiber request/response helpers from go-common, explicit router permissions and presenter DTOs.
- Gateway intentionally uses net/http for standard reverse proxy and generated gRPC-Gateway. It owns no business logic or database access.
- Preserve HTTP method/query/body/status semantics, response envelopes and 204 without body. Notes use protobuf JSON inside the gateway envelope; totalElements is a string on the wire.
- Authenticate at gateway and service boundaries. Exact operation authorization belongs to service routes/interceptors. Never trust caller user/role/permission headers.
- Reuse the adapted IAM RS256/JWKS verifier; do not rewrite JWT algorithms or disable signature, issuer, audience, expiry or token-use checks. Coordinate verifier upstream fixes across the three application-local copies.
- IAM supports Authorization Code + S256 PKCE; legacy refresh tokens are not OIDC refresh grant support. Do not add OAuth grants or refresh mechanisms without approval.
- Keep issuer reachable and identical in browser and containers. See docs/06-iam.md before changing domains, cookies, callback or login origins.
- Edit .proto source, then use pinned tools and Buf to regenerate. Never manually edit generated protobuf, gateway or OpenAPI files. Review buf.lock dependency changes.

## Data, configuration and operations

- Each deployable Go application has its own module, config, lifecycle and Dockerfile. Contracts are a separate module; go.work is for development. Document any module replacement; never replace go-common with an undocumented local checkout.
- Each service owns its database, migration and credentials. Never directly read/write another service's database or share persistence models.
- SQL migrations are explicit admin operations. Never enable AutoMigrate, run destructive migrations automatically, or delete existing volumes.
- Preserve UTC database/session/time serialization. Keep bounded connection pools and graceful shutdown.
- Use YAML configuration plus explicit environment overrides. Keep secrets in ignored local files/runtime mounts, and SSH credentials in BuildKit mounts, never images or logs.
- Reuse go-common logging/requestctx. Request IDs are per hop, correlation IDs are validated and propagated, trace IDs are separate W3C/OTel identities. Do not log tokens, credentials, bodies or sensitive user data.
- Docker DNS is local service discovery. Kafka is an optional single-broker KRaft profile with no business producer/consumer yet.

## Frontend

- Preserve React/TypeScript/Vite/Tailwind/TailAdmin, Axios, React Router, OIDC/session/authorization code and the existing layout/components.
- Follow Page → optional Hook → Module Service → Centralized API Client. Keep explicit route/navigation composition and per-module exact permissions.
- Browser business calls only go through gateway REST. Direct IAM protocol calls remain allowed.
- Do not add Redux, TanStack Query, micro-frontends or a new state-management architecture without a concrete requirement.

## Scope and verification

- Current business examples are only Items and Notes. Do not add banking features or future distributed-system patterns automatically.
- Do not add testing infrastructure, new tests, mocks, coverage or CI testing pipelines during this foundation phase. Do not run a comprehensive test suite. Dependency resolution, compilation, protobuf generation/lint and Compose configuration validation are appropriate.
- Preserve tests in the original repositories. Never claim production validation or runtime behavior that was not verified.
- Future-only topics are documented in docs/16-roadmap.md: banking services, real inter-service calls, Kafka workflows, outbox, idempotency, saga/recovery, retries, circuit breaker, DLQ, ledger/ACID, distributed tracing, testing and production hardening.
