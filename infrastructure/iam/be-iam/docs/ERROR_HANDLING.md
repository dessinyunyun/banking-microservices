# Error handling

Uses go-common `v0.7.5-0.20260919163002-1d78b73fda42` without local replaces.
Repositories return raw errors. Services interpret absence and duplicates with
`dberror.IsNotFound` and `IsDuplicate`, construct public errors with `status.New`,
and use `status.Database` for technical DB failures. `Cause` preserves real
lower-level errors privately; business prechecks do not manufacture causes.
Existing duplicate meanings are generic per operation, so no new field-specific
constraint interpretation or constraint map is introduced.

## Compatibility cases

All occurrences below retain the existing `EntityNotFound`/`EntityConflict`
case 1 contract (40401001 / 40901001). No exact numeric-code branch was found
in iam-frontend. Existing published wire codes are the reason for every Case;
no new cases were allocated. BadRequest remains default case 0 (40001000).

| Kind | Public message | Occurrences (file:line) |
|---|---|---|
| Conflict | Application permission already exists | `pkg/module/appauthorization/service.go:146`, `pkg/module/appauthorization/service.go:160`, `pkg/module/appauthorization/service.go:177`, `pkg/module/appauthorization/service.go:197`, `pkg/module/appauthorization/service.go:210` |
| Conflict | Application role already exists | `pkg/module/appauthorization/service.go:65`, `pkg/module/appauthorization/service.go:79`, `pkg/module/appauthorization/service.go:96`, `pkg/module/appauthorization/service.go:116`, `pkg/module/appauthorization/service.go:129` |
| Conflict | Entity in request conflicts with entity in server | `pkg/module/user/service.go:51`, `pkg/module/user/service.go:64`, `pkg/module/user/service.go:96`, `pkg/module/user/service.go:111`, `pkg/module/user/service.go:128`, `pkg/module/user/service.go:144`, `pkg/module/user/service.go:163`, `pkg/module/user/service.go:179`, `pkg/module/user/service.go:195`, `pkg/module/user/service.go:211` |
| Conflict | Permission already exists | `pkg/module/permission/service.go:55`, `pkg/module/permission/service.go:70`, `pkg/module/permission/service.go:86`, `pkg/module/permission/service.go:99`, `pkg/module/permission/service.go:115`, `pkg/module/permission/service.go:127`, `pkg/module/permission/service.go:132`, `pkg/module/permission/service.go:142`, `pkg/module/permission/service.go:157`, `pkg/module/permission/service.go:170` |
| Conflict | Permission is already assigned to this role | `pkg/module/appauthorization/service.go:227`, `pkg/module/appauthorization/service.go:252`, `pkg/module/appauthorization/service.go:265` |
| Conflict | Role already exists | `pkg/module/role/service.go:30`, `pkg/module/role/service.go:67`, `pkg/module/role/service.go:80`, `pkg/module/role/service.go:86`, `pkg/module/role/service.go:96`, `pkg/module/role/service.go:109`, `pkg/module/role/service.go:114`, `pkg/module/role/service.go:124`, `pkg/module/role/service.go:143`, `pkg/module/role/service.go:163` |
| Conflict | User already has this application role | `pkg/module/appauthorization/service.go:282`, `pkg/module/appauthorization/service.go:313`, `pkg/module/appauthorization/service.go:326` |
| Conflict | User username already exist | `pkg/module/user/service.go:70`, `pkg/module/user/service.go:134` |
| NotFound | Application not found | `pkg/module/oidcclient/service.go:22`, `pkg/module/oidcclient/service.go:33` |
| NotFound | Application permission not found | `pkg/module/appauthorization/service.go:143`, `pkg/module/appauthorization/service.go:157`, `pkg/module/appauthorization/service.go:174`, `pkg/module/appauthorization/service.go:194`, `pkg/module/appauthorization/service.go:207` |
| NotFound | Application role not found | `pkg/module/appauthorization/service.go:62`, `pkg/module/appauthorization/service.go:76`, `pkg/module/appauthorization/service.go:93`, `pkg/module/appauthorization/service.go:113`, `pkg/module/appauthorization/service.go:126` |
| NotFound | Entity requested is not found | `pkg/module/permission/service.go:52`, `pkg/module/permission/service.go:67`, `pkg/module/permission/service.go:83`, `pkg/module/permission/service.go:112`, `pkg/module/permission/service.go:139`, `pkg/module/permission/service.go:154`, `pkg/module/permission/service.go:167` |
| NotFound | Role not found | `pkg/module/role/service.go:27`, `pkg/module/role/service.go:64`, `pkg/module/role/service.go:93`, `pkg/module/role/service.go:121`, `pkg/module/role/service.go:140`, `pkg/module/role/service.go:160` |
| NotFound | Role-permission assignment not found | `pkg/module/appauthorization/service.go:224`, `pkg/module/appauthorization/service.go:249`, `pkg/module/appauthorization/service.go:262` |
| NotFound | User not found | `pkg/module/user/service.go:48`, `pkg/module/user/service.go:93`, `pkg/module/user/service.go:108`, `pkg/module/user/service.go:141`, `pkg/module/user/service.go:160`, `pkg/module/user/service.go:176`, `pkg/module/user/service.go:192`, `pkg/module/user/service.go:208` |
| NotFound | User-role assignment not found | `pkg/module/appauthorization/service.go:279`, `pkg/module/appauthorization/service.go:310`, `pkg/module/appauthorization/service.go:323` |

## Preserved security and domain behavior

- Username lookup failure is still forwarded by credential authentication:
  unknown username currently yields User-not-found 40401001; wrong password
  yields InvalidCredential. This existing distinction was not redesigned.
- Missing SQL refresh tokens still become InvalidToken, not entity 404.
- IAM session invalidates missing users by the same not-found kind/case,
  accepting both old definitions and inline errors.
- Missing/disabled OIDC clients still become the same protocol errors; only
  their raw/normalized DB predicate changed. Redirects and OAuth JSON stay intact.
- Redis session, transaction and authorization-code repositories, signing, PKCE,
  issuer/audience, client validation, and authorization evaluation are unchanged.
- `ErrAlreadyActive` is retained for a record/relation observed active before
  INSERT in application authorization. It is not a driver duplicate alias.
- Parent lookup, cross-application checks, lock order, transactions and restoration
  remain unchanged. Existing transaction parent absence uses the operation's
  existing public message; no new existence-disclosure behavior was introduced.
- Global relation duplicates remain 400; Permission Create precheck remains 400
  while database duplicates remain 409. All previous messages are retained.

## Tests and cleanup

Ordinary modules use repository_test.go and service_test.go. Credential tests
moved into auth/service_test.go with existing tests preserved. OIDC browser,
logout, signer tests and IAM session handler tests remain at their protocol or
HTTP boundary. Non-module tests remain untouched.

The unused DB-only appfailure wrapper, seven translators (including client),
and ordinary aliases/message-only error variables are removed. No constraint
maps or service_error/repository_error production files existed to delete.
SQL mock tests cover raw errors, transaction failures and restoration. Live MySQL
tests require TEST_MYSQL_DSN. Test signing keys are generated locally; Redis
repository tests exercise their existing test doubles rather than a live server.
