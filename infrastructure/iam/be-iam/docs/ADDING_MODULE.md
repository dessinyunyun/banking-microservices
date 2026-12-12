# Adding a CRUD Module

Use the `users` module as the structural example. Copy its boundaries, not its
user-specific business rules.

## File responsibilities

| Location | Responsibility |
| --- | --- |
| `pkg/entity/<module>.go` | Plain application read types, validated HTTP input types, repository command parameters, and filter types. Keep persistence and transport details out. |
| `pkg/model/<module>.go` | GORM persistence model and database column mapping. Mark persistence fields `json:"-"`; this type is never an HTTP response. |
| `pkg/module/<module>/repository.go` | Repository interface, GORM implementation, explicit model/entity mapping, allowed update columns, and caller-context propagation to database I/O. |
| `pkg/module/<module>/repository_error.go` | Optional vendor-error normalization into module-owned classifications while preserving the original cause. Do not create `AppError` here. |
| `pkg/module/<module>/service.go` | Application rules, sensitive-data transformations, semantic error definitions, and repository-error-to-`AppError` translation. Public service signatures remain persistence-agnostic. |
| `pkg/module/<module>/handler.go` | Bind and validate HTTP input, call the service with `c.Context()`, map output through a presenter, and return errors unchanged. |
| `pkg/adapter/presenter/<module>.go` | Explicit public response DTO and entity-to-response mapping. Declare every approved JSON field. |
| `pkg/adapter/router/<module>.go` | Register paths, methods, and any module-specific auth middleware against the service interface. |
| `cmd/server/route.go` | Composition root: construct repository and service, then register the router. Keep wiring explicit. |

## Request and error flow

```text
HTTP route
  -> handler binds/validates input
  -> service applies application rules
  -> repository maps and executes GORM I/O
  -> entity read type
  -> presenter response
```

The handler passes `c.Context()` to the service. The service passes that same
caller context to every repository call. The repository binds it to actual I/O
with `db.WithContext(ctx)` or passes it to context-aware helpers such as GORM
pagination. Do not replace it with `context.Background()` and do not put a
database, repository, service, logger, or transaction handle in context.

Errors travel in the opposite direction:

```text
GORM/driver error
  -> repository classification with private cause preserved
  -> service semantic AppError
  -> handler returns error
  -> central Fiber error boundary renders and logs it
```

Repository code may recognize stable vendor conditions such as not-found,
duplicate constraints, cancellation, or dependency unavailability. Service
code assigns application meaning with `apperror`. Raw SQL, driver messages, and
other private causes must never become public response details.

## Boundary rules

### Persistence and public DTOs

- A persistence model belongs only to GORM. Do not return it from a service or
  serialize it from a handler.
- Map persistence models explicitly into plain entity read types.
- Map entity read types explicitly into presenter response types.
- Do not embed `gormx/model.Fields` in an entity or presenter to obtain JSON
  fields automatically.
- Use an explicit update-column allowlist so an ordinary update cannot write
  credentials or immutable create/delete audit fields.

### Credentials and sensitive data

- Request input may temporarily carry a credential only when the use case
  requires it.
- Transform plaintext in the service before constructing repository parameters;
  the users example hashes a password into `CreateUserParams.PasswordHash`.
- Repository inputs and persistence models may carry only the storage form.
- Entity read types and presenter responses must be structurally unable to
  carry plaintext, hashes, tokens, secrets, or private vendor errors.
- Keep rejected validation values hidden unless a field has been explicitly
  assessed and allowlisted as safe.

### Logging

Services do not causally log errors they return. Preserve and return the cause;
the central HTTP error boundary owns the single causal HTTP log. Access logging
also remains boundary-owned. Add a business/audit event only when it represents
a distinct successful domain event, not as another copy of an error log.

### Time

Technical instants use `time.Time` in UTC. Rely on the configured UTC GORM clock
and UTC database session, pass typed times to GORM, and normalize public instant
fields to UTC in mapping/presentation. A date-only value needs an explicit
domain timezone rule before conversion; never let server-local time decide it.

### Request and correlation identity

Request/correlation middleware owns ID generation and validation. Module code
only consumes metadata already present in `context.Context` when needed (for
example, an audit actor). It must not generate request IDs, trust inbound IDs,
or merge request, correlation, and future trace identities.

## Migrations and transactions

Add ordered SQL files under `db/migration`, for example:

```text
000011_create_iam_resource.up.sql
000011_create_iam_resource.down.sql
```

The current `000001`-`000010` lineage is the canonical IAM history. Migration
`000010` owns the mandatory legacy IAM permissions needed by the shipped
application-authorization administration API. Development seed files may own
bootstrap identities and convenience data, but must not be the only upgrade
path for authorization state required by running software.
After that baseline is shared, add a new forward migration instead of rewriting
applied history. Do not use `AutoMigrate`. Server startup never runs migrations;
the explicit admin/deployment migration step owns them.

Do not add an explicit business transaction around ordinary single-table CRUD.
GORM's statement-level persistence behavior remains sufficient. When a real
future use case must atomically coordinate multiple repositories, that use case
owns a narrow transaction boundary and constructs every participating
repository with the same transaction-scoped handle. Do not introduce a generic
Unit of Work or store a transaction in context.

## Expected tests

- **Repository mapping:** command-to-model and model-to-entity mapping, exact
  update columns, credential/audit-field exclusion, caller context at GORM I/O,
  and vendor error classification with the cause still traversable.
- **Service semantics:** application rules, semantic `AppError` kind/message,
  cancellation/deadline mapping, sensitive-data transformation, and absence of
  a logging dependency.
- **Handler/public contract:** binding, status/code/envelope, exact response
  keys, presenter mapping, pagination shape, and returned service errors.
- **Validation/security:** invalid input, rejected-value privacy, and proof that
  secrets/private causes never appear in responses.
- **Migration/integration where needed:** production migration behavior and
  real database behavior that cannot be proven reliably with unit or dry-run
  tests, such as named constraints, timestamp/session semantics, or audit-field
  persistence.

## Adding a new module

- [ ] Define validated inputs, repository parameters, filters, and a plain read
  entity in `pkg/entity`.
- [ ] Define a private-JSON GORM model in `pkg/model`.
- [ ] Add versioned up/down SQL migrations; do not wire migration into startup.
- [ ] Implement a context-first repository with explicit mapping and update
  columns.
- [ ] Return raw persistence errors; keep semantic sentinels only when raw errors
  lose transaction/domain context.
- [ ] Implement a persistence-agnostic service and translate failures into
  inline `status.New` errors with explicit safe messages. Use `status.Cause(err)`
  only for actual lower-level errors and `status.Database(err)` for technical DB
  failures. Reserve `status.Case` for existing wire/client compatibility.
- [ ] Keep sensitive transformation in the service and exclude sensitive data
  from read/public types.
- [ ] Implement handlers that pass `c.Context()` and return errors unchanged.
- [ ] Define an explicit presenter response contract.
- [ ] Register routes in `pkg/adapter/router`, then wire repository/service once
  in `cmd/server/route.go`.
- [ ] Add repository, service, handler/public-contract, validation/security, and
  necessary integration tests.
- [ ] Run `go test ./...`, `go vet ./...`, `go build ./...`, and
  `git diff --check`.

## Do not copy blindly from users

Username/email uniqueness, bcrypt password hashing, MySQL constraint names,
public unauthenticated routes, audit fields exposed by `UserResponse`, and UTC
calendar semantics for `createdFrom`/`createdTo` are users-specific decisions.
A new module should adopt them only when its own domain and public contract
require them.
