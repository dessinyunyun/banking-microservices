# Banking Project — Architecture and Infrastructure Assessment

> Snapshot historis sebelum implementasi. Untuk kondisi operasional gunakan remote-development.md, server.md, ci-cd.md, dan service-inventory.md.

Tanggal: **12 Desember 2026, Asia/Jakarta**. Semua path relatif terhadap root `banking-microservices`, yaitu folder `compose.yaml`. Scope mencakup parent repository dan kedua checkout IAM yang diabaikan Git parent.

## 1. Kesimpulan, metode, dan batas bukti

**Fondasi aplikasi sudah tersedia, tetapi konfigurasi aktual belum siap langsung untuk remote development dua laptop atau CI/CD dari branch main.** Blocker utama: parent belum memiliki commit/remote, endpoint hanya loopback/internal Docker, domain OIDC dan advertised listener Kafka masih localhost, serta pipeline belum tersedia.

Assessment hanya membaca source/config/dokumentasi dan metadata Git lokal. Tidak menjalankan build, tests, container, migration, seed, instalasi, SSH, fetch, commit, atau push. Satu-satunya file yang ditulis adalah dokumen ini. Konfigurasi lampiran berasal dari source/template, bukan hasil interpolasi `.env`. Credential lokal tidak disertakan.

- **Terverifikasi statis**: kondisi file dan metadata Git pada inspeksi ini.
- **Riwayat terdokumentasi**: README/first-run mencatat build dan seed pernah berhasil; tidak diuji ulang dalam assessment.
- **Usulan**: perubahan untuk target dua laptop; belum diimplementasikan.
- Kondisi container hidup, laptop server, kapasitas hardware, firewall/LAN/VPN, serta kondisi live GitHub tidak diverifikasi.

## 2. Project overview

Nama project: `banking-microservices`. Tujuan aktual adalah reusable Go microservices foundation dengan contoh Item/Note, **belum aplikasi bisnis banking**. Tidak ditemukan Account, Customer, Transaction, Notification atau Ledger service. [Sumber: README.md, services/, docs/roadmap.md]

Arsitektur aplikasi adalah modular layered services: transport HTTP/gRPC → application service/entity → repository interface → GORM/MySQL. Satu proses A/B membuat satu DB, verifier dan instance business service yang dipakai bersama kedua transport. Composition root melakukan bind port sebelum melayani dan coordinated shutdown. Gateway hanya routing/transport/security middleware, tanpa business repository atau database. Frontend mengikuti Page → optional Hook → module service → API client. Batas service mengikuti tanggung jawab data, bukan pemisahan REST versus gRPC. [Sumber: services/*/cmd/server/{server,http,grpc}.go, pkg/module/, frontend/src/modules/, docs/architecture.md]

| Area | Kondisi aktual | Status |
| --- | --- | --- |
| Gateway | Routing HTTP/gRPC, IAM verification, CORS, timeout, request logging | Implementasi tersedia |
| Service A | Item: HTTP list/create, gRPC get-by-ID, GORM dan migration | Contoh fungsional; bukan seluruh CRUD |
| Service B | Note: HTTP create, gRPC list/get, GORM dan migration | Contoh fungsional |
| Main UI | React Item/Note, OIDC login, session dan permission | Adaptasi starter/TailAdmin |
| IAM backend/UI | User/role/permission, client authorization, legacy login, OIDC+PKCE | Aplikasi independen existing yang diintegrasikan |
| Contracts | Proto, generated Go/gRPC/Gateway/Swagger | Dipakai gateway/A/B |
| Kafka | Broker Compose tunggal | Infrastructure scaffold; tidak ada producer/consumer bisnis |
| Observability | Zap, request/correlation IDs, OTel exporter | Sebagian; collector/dashboard belum ada |
| Remote dev, CI/CD | Belum ada environment overlay atau pipeline | Belum diimplementasikan |
| Banking, outbox, saga, retries, DLQ, inter-service business calls | Roadmap | Belum diimplementasikan |

Stack terverifikasi dari `go.work`, `go.mod`, `package.json`, `compose.yaml`:

- Go workspace/build 1.26.1; IAM go directive 1.25.0, namun image integrasi memakai 1.26.1.
- Fiber v3.4.0 untuk A/B/IAM; gateway standard `net/http`; GORM 1.30.3, GORM MySQL 1.6.0, mysql driver 1.8.1; golang-migrate v4.19.1.
- gRPC 1.83.0, protobuf 1.36.11, grpc-gateway 2.29.0; Buf 1.50.0 pada Makefile; OTel 1.45.0.
- go-common `v0.7.5-0.20260919163002-1d78b73fda42`, shared library eksternal versioned.
- Manifest UI: React ^19, TypeScript ~5.7.2, Vite ^6.1.0, Tailwind/PostCSS plugin ^4.0.8, Axios ^1.18.1, React Router DOM ^7.18.1; Docker Node 22 Alpine. Angka dengan rentang adalah deklarasi manifest; exact npm dependency resolution dikunci `package-lock.json`, bukan klaim versi runtime terpasang.

```text
banking-microservices/
├── api-gateway/                 # Go module; cmd/config/pkg
├── services/
│   ├── example-service-a/       # Item; cmd/admin; db/migration
│   └── example-service-b/       # Note; cmd/admin; db/migration
├── contracts/                  # proto, gen/go, gen/openapi, Buf, go.mod
├── frontend/                   # Main React/Vite application
├── infrastructure/
│   ├── mysql/init.sh
│   └── iam/
│       ├── be-iam/             # Independent ignored Git checkout
│       ├── fe-iam/             # Independent ignored Git checkout
│       ├── seed-admin/         # Local Go command + embedded SQL
│       ├── Dockerfile, Dockerfile.frontend
│       ├── config.example.yaml
│       ├── banking-client.sql
│       └── assign-demo-user.sql
├── scripts/setup.py
├── docs/
├── .env.example, .gitignore, .dockerignore
├── compose.yaml, Makefile, go.work, go.work.sum
└── .secrets/                    # Ignored local files; contents excluded
```

## 3. Application and service inventory

### 3.1 Runtime, port, dependency, health

Host mappings semuanya bind **127.0.0.1**, bukan LAN. Port internal berlaku dalam container. `—` berarti tidak tersedia/tidak berlaku.

| Komponen / lokasi | Entry point / stack | HTTP internal → host | gRPC internal → host | DB dan dependency | Health/status |
| --- | --- | --- | --- | --- | --- |
| Main UI `frontend/` | index.html → src/main.tsx; React/Vite | 5174 → 5174 | — | Gateway bisnis; IAM OIDC; tanpa DB | Tidak ada probe khusus; Vite dev server |
| IAM UI `infrastructure/iam/fe-iam/` | index.html → src/main.tsx; React/Vite | 5173 → 5173 | — | IAM HTTP auth/admin; tanpa DB | Tidak ada probe khusus; UI tersedia |
| Gateway `api-gateway/` | cmd/main.go; net/http | 8080 → 8080 | Outbound client saja | A/B; IAM JWKS; tanpa DB | GET /health; tanpa Compose healthcheck |
| A `services/example-service-a/` | cmd/main.go → cmd/server; Fiber+gRPC | 8080 → tidak publish | 50051 → tidak publish | example_rest_db/rest_user pada mysql; IAM JWKS | HTTP /health + gRPC health; contoh Item |
| B `services/example-service-b/` | cmd/main.go → cmd/server; Fiber+gRPC | 8080 → tidak publish | 50051 → tidak publish | example_grpc_db/grpc_user pada mysql; IAM JWKS | HTTP /health + gRPC health; contoh Note |
| IAM `infrastructure/iam/be-iam/` | cmd/main.go; Fiber | 8081 → 8081 via template integrasi | — | iam/iam_user pada iam-mysql; Redis wajib; OTLP exporter | GET /health; tanpa Compose healthcheck |
| Admin seed `infrastructure/iam/seed-admin/` | main.go, dibangun dalam module IAM | — | — | DB IAM setelah migration/registrasi; password file | One-shot profile tools, bukan server |
| Contracts `contracts/` | Library/generated code | — | — | Build dependency gateway/A/B | Bukan runtime; tanpa Dockerfile/health |

Health aplikasi adalah liveness, bukan validasi schema/dependency. A/B memasang grpc.health.v1.Health dengan status SERVING; tidak ada Compose healthcheck A/B. [Sumber: services/*/cmd/server/grpc.go, pkg/adapter/router/health.go; api-gateway/pkg/adapter/gateway/gateway.go; IAM cmd/server/route.go]

### 3.2 Environment dan konfigurasi

Go membaca YAML lalu environment override. `.env` root digunakan Compose, tidak otomatis dimuat binary Go native. Template A/B memiliki DSN kosong sehingga perlu input DB valid. Nama secret berikut bukan nilai credential.

| Komponen | Input/override tersedia |
| --- | --- |
| Compose | MYSQL_ROOT_PASSWORD, REST_DB_PASSWORD, GRPC_DB_PASSWORD, IAM_ROOT_PASSWORD, IAM_DB_PASSWORD, IAM_SOURCE, IAM_FRONTEND_SOURCE, SSH_KNOWN_HOSTS; secret files hasil setup |
| A/B | APP_DSN; alternatif DB_USER, DB_PASSWORD, DB_HOST, DB_NAME atau YAML database.dsn. APP_HTTP_ENABLED, APP_GRPC_ENABLED, APP_HTTP_ADDRESS, APP_GRPC_ADDRESS; APP_PORT legacy fallback HTTP; APP_NAME; APP_RESOURCE_SERVER_ISSUER, APP_RESOURCE_SERVER_AUDIENCE; APP_TELEMETRY_ENABLED, APP_TELEMETRY_SERVICE_NAME, APP_OTLP_ENDPOINT |
| Gateway | APP_PORT, APP_NAME; APP_ITEM_HTTP_URL, APP_ITEM_GRPC_ADDRESS, APP_NOTE_HTTP_URL, APP_NOTE_GRPC_ADDRESS; APP_ALLOWED_ORIGINS, APP_REQUEST_TIMEOUT_SECONDS; resource-server/telemetry override seperti A/B |
| IAM | APP_DSN atau DB_* fallback; APP_PORT, APP_NAME; APP_REDIS_ADDRESS, APP_REDIS_USERNAME, APP_REDIS_PASSWORD; APP_OIDC_ISSUER, APP_OIDC_IAM_LOGIN_URL, APP_OIDC_SIGNING_KEY_FILE, APP_OIDC_SIGNING_KEY_ID. CORS, legacy secrets, cookie, TTL dan telemetry melalui YAML; jangan mengasumsikan flag disable telemetry milik A/B tersedia pada IAM |
| Main UI | VITE_API_URL, VITE_OIDC_ISSUER, VITE_OIDC_CLIENT_ID, VITE_OIDC_REDIRECT_URI, VITE_OIDC_POST_LOGOUT_REDIRECT_URI, VITE_OIDC_DEFAULT_ROUTE; VITE_APP_NAME, VITE_LOCALE, VITE_TIME_ZONE |
| IAM UI | VITE_API_URL, VITE_APP_NAME, VITE_LOCALE, VITE_TIME_ZONE; fallback API source localhost:8080/api/v1, Compose mengatur iam.localhost:8081/api/v1 |
| Admin seed | APP_DSN, file /run/secrets/iam_seed_password; username superadmin tetap di implementasi |

[Sumber: config/config.go masing-masing aplikasi, frontend/.env.example, IAM UI src/config/env.ts, compose.yaml, seed-admin/main.go]

**Configurable di binary tidak berarti otomatis dioverride dari `.env` Compose.** URL UI/upstream gateway ditulis literal dalam Compose. Environment host tidak diteruskan bila tidak dideklarasikan. CORS/issuer/key/cookie IAM memakai template YAML; callback OIDC berada dalam SQL insert-only.

### 3.3 Native development tanpa Docker di laptop 1

Perintah ini didukung struktur source, tetapi **belum diverifikasi remote**. Perlu Go 1.26.1, Node 22/npm, akses dependency privat, DB/Redis/IAM reachable, schema siap, YAML dan secret lokal valid. Compose sekarang belum membuka DB/Redis/A/B untuk native client remote.

| Komponen | Working directory | Perintah | Prasyarat konfigurasi |
| --- | --- | --- | --- |
| Main UI | frontend | npm ci; npm run dev | .env lokal, port 5174; API/issuer/callback reachable browser |
| IAM UI | infrastructure/iam/fe-iam | npm ci; npm run dev -- --port 5173 | VITE_API_URL menuju IAM, origin diizinkan |
| Gateway | api-gateway | go run ./cmd -config config/example.yaml | Upstream default A 8082/50051, B 8083/50052; override remote sesuai kebutuhan |
| A | services/example-service-a | go run ./cmd -config config/local.yaml | APP_DSN; APP_HTTP_ADDRESS=:8082, APP_GRPC_ADDRESS=:50051 |
| B | services/example-service-b | go run ./cmd -config config/local.yaml | APP_DSN; APP_HTTP_ADDRESS=:8083, APP_GRPC_ADDRESS=:50052 |
| IAM | infrastructure/iam/be-iam | go run ./cmd -config <path-YAML-lokal>, GOWORK=off | DB, Redis, port 8081, issuer/login URL/CORS, signing-key path host, legacy secrets |
| Admin seed | Root via Docker | docker compose run --rm --no-deps iam-seed | Belum ada native wrapper/path password configurable; hardcoded /run/secrets/... |

Jalankan proses pada terminal berbeda. PowerShell env: `$env:APP_HTTP_ADDRESS = ':8082'`; Git Bash: `export APP_HTTP_ADDRESS=:8082`. Untuk IAM gunakan `$env:GOWORK = 'off'` atau `export GOWORK=off` karena nested module IAM tidak masuk go.work parent. Config lokal hasil setup A/B menyalin default **8080/50051 untuk keduanya**, jadi harus override agar tidak bentrok saat native bersamaan. Gateway juga memakai 8080.

Native migration dari folder A/B: `go run ./cmd/admin migrate config/local.yaml up`; seed contoh: `go run ./cmd/admin seed config/local.yaml db/seed/examples.sql`. IAM memakai admin dengan YAML lokal sendiri. Jangan menjalankan default seed upstream IAM untuk banking karena berisi aplikasi contoh lain. Native IAM tidak bisa langsung memakai path/container hostname dalam template integrasi tanpa penyesuaian. [Sumber: Makefile masing-masing, setup.py, config templates]

## 4. Infrastructure inventory

| Komponen | Image/version dan port | Pemakai/config | Volume | Health/restart | Resource limit; kebutuhan |
| --- | --- | --- | --- | --- | --- |
| Business MySQL | mysql:8.4.4; internal 3306, tidak publish | A/B; init database/user terpisah | mysql-data:/var/lib/mysql | SELECT 1 TCP 5s/5s/30 retries; unless-stopped | Tidak ada; wajib A/B |
| IAM MySQL | mysql:8.4.4; internal 3306, tidak publish | IAM dan admin seed | iam-mysql-data:/var/lib/mysql | Sama; unless-stopped | Tidak ada; wajib IAM |
| Redis | redis:7.4.2-alpine; internal 6379, tidak publish | IAM OIDC transaction/code/session; appendonly yes | redis-data:/data | redis-cli ping 5s/3s/20; unless-stopped | Tidak ada; wajib IAM |
| Kafka | apache/kafka:3.9.1; broker 9092/controller 9093; host 127.0.0.1:19092 | KRaft node tunggal, replication 1, plaintext, auto-create false; belum client aplikasi | kafka-data:/tmp/kraft-combined-logs | Tidak ada healthcheck; default no restart | Tidak ada; opsional profile kafka |
| Migration | golang-migrate/v4 v4.19.1 dalam admin | IAM 000001–000011; A/B migration sendiri | schema_migrations pada DB pemilik | One-shot/exit status | Bootstrap wajib, bukan daemon |
| OTel export | OTel 1.45.0, contoh OTLP HTTP localhost:4318 | IAM metrics/traces selalu dibuat; A/B/gateway disabled default | Tidak ada collector/storage | Tidak ada | Collector tidak disediakan |
| PostgreSQL/RabbitMQ/Prometheus/Grafana/Jaeger/Loki | Tidak ditemukan dalam konfigurasi project | — | — | — | Tidak diimplementasikan |

Tidak ada resource reservation, backup job, central log retention, TLS termination atau registry discovery eksternal pada root Compose. MySQL init script hanya berjalan pada volume baru; perubahan password `.env` tidak merotasi user existing. [Sumber: compose.yaml, infrastructure/mysql/init.sh, IAM cmd/main.go dan pkg/telemetry/metrics.go, pkg/module/oidc/repository.go, pkg/module/iamsession/repository.go]

## 5. Komunikasi, ownership, dependency

```mermaid
flowchart LR
  Browser[Browser / main frontend] -->|REST bearer token| GW[Gateway :8080]
  Browser -->|OIDC authorize / token / logout| IAM[IAM :8081]
  UI[IAM UI :5173] -->|Login / admin API| IAM
  GW -->|HTTP list/create Item| A[Service A HTTP + gRPC]
  GW -->|gRPC GetItem| A
  GW -->|HTTP create Note| B[Service B HTTP + gRPC]
  GW -->|gRPC ListNotes / GetNote| B
  GW -.->|Discovery / JWKS| IAM
  A -.->|Discovery / JWKS| IAM
  B -.->|Discovery / JWKS| IAM
  A --> DA[(example_rest_db)]
  B --> DB[(example_grpc_db)]
  IAM --> DI[(IAM MySQL)]
  IAM --> R[(Redis)]
  K[Kafka optional - no application integration]
  C[contracts module] -.-> GW
  C -.-> A
  C -.-> B
```

DA/DB adalah dua database pada satu instance MySQL. IAM memakai instance/volume sendiri. Tidak ada direct business call A→B/B→A atau lintas DB service.

| Consumer | Gateway | A | B | IAM | Business MySQL | IAM MySQL | Redis | Kafka |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Main UI/browser | HTTP | — | — | OIDC HTTP | — | — | — | — |
| IAM UI/browser | — | — | — | HTTP auth/admin | — | — | — | — |
| Gateway | — | HTTP+gRPC | HTTP+gRPC | JWKS/discovery | — | — | — | — |
| A | — | — | — | JWKS/discovery | example_rest_db | — | — | — |
| B | — | — | — | JWKS/discovery | example_grpc_db | — | — | — |
| IAM | — | — | — | — | — | iam | Session/OIDC | — |
| iam-seed | — | — | — | HTTP server tidak diperlukan | — | iam | — | — |

Routing aktual [api-gateway/pkg/adapter/gateway/gateway.go; contracts/proto/example/v1/*.proto; services/*/pkg/adapter/router dan pkg/iamtoken]:

| Public method/path | Downstream | Permission |
| --- | --- | --- |
| GET /api/v1/items | A HTTP | item:read |
| POST /api/v1/items | A HTTP | item:create |
| GET /api/v1/items/{id} | A gRPC GetItem | item:read |
| GET /api/v1/notes | B gRPC ListNotes | note:read |
| GET /api/v1/notes/{id} | B gRPC GetNote | note:read |
| POST /api/v1/notes | B HTTP | note:create |

Gateway memvalidasi token; A/B memvalidasi lagi dan memeriksa exact permission. RS256 token diverifikasi via JWKS, issuer exact `http://iam.localhost:8081`, audience `banking-api`, expiry dan token-use. Browser memakai Authorization Code + S256 PKCE; tidak ada client secret browser atau OIDC refresh grant. IAM direct login memakai legacy auth; token legacy bukan access token service bisnis. `super_admin` IAM terpisah dari `example_editor`/`example_viewer` per client. Caller identity headers tidak dipercaya.

Gateway mempertahankan semantik HTTP proxy; RPC diadaptasi menjadi JSON envelope melalui response.go. Generated Swagger hanya operasi gRPC mapping, bukan semua endpoint HTTP native/envelope final. Deadline default 10 detik; internal HTTP/gRPC plaintext. Discovery memakai Docker DNS service names, bukan registry atau DNS lintas laptop.

Go workspace memuat gateway/contracts/A/B. Gateway `replace contracts => ../contracts`, A/B `=> ../../contracts`, require v0.0.0 placeholder lokal. IAM module independen `github.com/dessinyunyun/iam`. go-common versioned digunakan gateway/A/B/IAM tanpa local replace. Verifier IAM disalin/adaptasi pada aplikasi sehingga perubahan perlu sinkronisasi manual. Relative contracts membuat service build mandiri dalam checkout monorepo, bukan folder service yang dicopy sendiri. [Sumber: go.work, masing-masing go.mod, pkg/iamtoken/]

## 6. Docker configuration dan operasi

### 6.1 Semua Dockerfile yang ditemukan

| Dockerfile | Context aktif | Build/runtime | Catatan |
| --- | --- | --- | --- |
| api-gateway/dockerfile.api | Root | Go 1.26.1 Alpine → Alpine 3.22 non-root | Copy contracts, server, YAML |
| services/example-service-a/dockerfile.api | Root | Sama, server+admin | Copy contracts, migrations, seed |
| services/example-service-b/dockerfile.api | Root | Sama | Pola identik A |
| infrastructure/iam/Dockerfile | Root + named iam_source | Go 1.26.1 Alpine → Alpine 3.22 non-root | Selective COPY source; server/admin/seed-admin; runtime secrets |
| infrastructure/iam/Dockerfile.frontend | Root + named iam_frontend_source | node:22-alpine, npm ci | COPY src/public/config termasuk PostCSS; Vite 5173; scripts/check-icons.mjs tidak ikut sehingga bukan target npm run build di container |
| frontend/Dockerfile | frontend/ | node:22-alpine, npm ci | Vite dev server 5174 |
| infrastructure/iam/be-iam/dockerfile.api | Checkout IAM; bukan root Compose | golang:1.25-alpine → alpine:3.20 | COPY config, entrypoint APP_ENV default docker, EXPOSE 8080, ssh-keyscan |
| infrastructure/iam/fe-iam/Dockerfile | Checkout UI; bukan root Compose | node:22-alpine | npm ci, COPY ., Vite 5173 |

Root Go builds memakai GOWORK=off, GOPRIVATE, BuildKit SSH agent + known_hosts secret. Tidak ada registry push/release tag immutable. Image backend `banking-*:local`; UI dinamai Compose. Source tidak bind-mounted, jadi perubahan host membutuhkan rebuild meskipun UI memakai Vite dev server.

Compose membuat default bridge network project; alias IAM `iam.localhost`. Tidak ada custom network topology. Mount IAM: dua SQL read-only serta config/private-key secrets. Seed mendapat password secret sendiri. IAM/gateway/A/B restart unless-stopped; kedua UI/seed/Kafka default no restart. Hanya MySQL/Redis punya Compose healthcheck. `depends_on` biasa tidak menjamin readiness aplikasi. Root Compose lengkap pada lampiran mencakup semua environment, mounts, dependencies, healthchecks dan port mappings.

### 6.2 Operasi yang tersedia (tidak dijalankan saat assessment)

Root bootstrap:

```sh
python scripts/setup.py
docker compose --profile kafka --profile tools config --quiet
docker compose build
docker compose up -d --wait mysql iam-mysql redis
make iam-migrate
make iam-register
make iam-seed
make migrate-up
docker compose up -d
```

GNU Make + sh diperlukan untuk shortcut Make (Git Bash/WSL pada Windows). Ekspansi semua command admin tersedia pada lampiran Makefile. Urutan IAM: migration → registrasi client → seed user/role → login. Setup hanya membuat file yang belum ada, random secrets dan RSA key dengan OpenSSL, tidak menjalankan DB/containers. Password seed lokal di-hash bcrypt; rerun mempertahankan password user existing.

Individual service setelah dependency/image/schema siap:

```sh
docker compose up -d example-service-a
docker compose up -d example-service-b
docker compose up -d api-gateway
docker compose up -d frontend
docker compose up -d iam iam-frontend
```

`up` dapat memulai depends_on. Selective deployment secara teknis didukung, tetapi belum menjadi pipeline:

```sh
docker compose build example-service-a
docker compose up -d --no-deps example-service-a
```

Infrastructure saja: `docker compose up -d --wait mysql iam-mysql redis`. Kafka opsional: `docker compose --profile kafka up -d kafka`. Status/log: `docker compose ps`, `docker compose logs -f --tail=100`. Stop tanpa hapus volume: `docker compose --profile kafka down`. Jangan gunakan down -v untuk redeploy. Volume bertahan bila identity project/volume tidak berubah; backup belum otomatis.

### 6.3 Compose upstream IAM, bukan integrasi banking aktif

`infrastructure/iam/be-iam/docker-compose.yml`: MySQL 8.0.20 host 3306, server host 8080, profile admin migrate/seed, DB_* dan APP_ENV/docker.yaml. Tidak menyediakan Redis walaupun IAM entrypoint membutuhkan Redis. Menjalankannya bersamaan root Compose bisa konflik port 8080 dan menghasilkan environment/data berbeda. Restart mysql/server unless-stopped; admin no; mysql health mysqladmin ping; satu mysql-data; tanpa resource limits atau custom network. File disertakan lengkap pada lampiran, tidak dieksekusi.

## 7. Development workflow

| Kebutuhan | Workflow/keterbatasan aktual | Sumber |
| --- | --- | --- |
| Laptop baru | Source parent + dua clone IAM terpisah pinned revision, SSH privat/known_hosts, Python/OpenSSL, setup, Docker jalur all-in-one | first-run.md, setup.py |
| FE native | npm ci; npm run dev dari folder UI | package.json, vite.config.ts |
| Satu/beberapa backend | go run ./cmd -config; terminal terpisah, DSN/issuer/port sesuai | Makefile/config tiap module |
| Build | make compile: empat module Go + main UI; npm ci harus tersedia dahulu | Root Makefile |
| Protobuf | make tools memasang Buf/plugin pinned; proto-lint; proto-generate | Makefile, contracts/buf.* |
| Migration | Binary admin eksplisit; tidak ada AutoMigrate/startup migration | cmd/admin, db/migration |
| Tests parent | Tidak ditemukan *_test.go di gateway/A/B/contracts atau npm test script | File inventory/package scripts |
| Tests IAM | Unit/integration source tersedia; go test ./... atau make test; integration membutuhkan environment sesuai test | be-iam/Makefile, cmd/admin/*integration_test.go, pkg/**/*_test.go |
| Lint UI | npm run lint; build menjalankan lint:icons, tsc -b, vite build | Kedua package.json |
| Tambah service | Salin A/B, ubah module/import/name/Dockerfile; daftarkan go.work, DB/migration/Compose/gateway/permissions | adding-service.md |
| Tambah module | Model/entity/repository/service/HTTP/gRPC handler/router/presenter/migration; proto untuk RPC | adding-module.md |
| Tambah FE | Adaptasi app + OIDC client/callback/role/port/Compose manual | Belum generator otomatis |

Tests tidak dijalankan. AGENTS membatasi penambahan test infrastructure/comprehensive suite pada fase fondasi. Tests upstream IAM bukan bukti coverage parent. Tidak ditemukan script PowerShell orchestration. Script relevan: setup.py, infrastructure/mysql/init.sh, frontend/scripts/check-icons.mjs, IAM UI scripts/check-icons.mjs, IAM cmd/entrypoint.sh. `make tools`/generation bukan read-only; hanya didokumentasikan.

Integration migration tests IAM menggunakan `TEST_MYSQL_DSN` dan skip bila tidak diisi; tests membuat database disposable dan membutuhkan privilege yang sesuai. Jangan mengarahkannya ke credential runtime/main tanpa review. `cmd/admin/migration_integration_test.go` masih memanggil `assertMigrationVersion(..., 10, false)` untuk migration up, sedangkan directory migration memiliki 000011. Ini **potensi kegagalan test akibat expectation tertinggal**, bukan hasil test yang dieksekusi. Perlu diselesaikan sebelum menjadikan suite upstream sebagai CI gate.

Docs yang diinspeksi: README, architecture.md, first-run.md, iam.md, adding-service.md, adding-module.md, source-review.md, roadmap.md. Fungsi masing-masing: overview/run; boundary hybrid; bootstrap; OIDC/cookies/roles; ekspansi service/module; asal/revision; future scope. Isi penting untuk assessment dirangkum di sini agar pembaca tidak perlu source lain.

## 8. Git, repository strategy dan CI/CD

| Repository | Status lokal | Remote/default branch |
| --- | --- | --- |
| Parent | HEAD symbolic refs/heads/main; unborn, tanpa commit/tracked files; seluruh source parent untracked | Tidak ada remote; default branch GitHub tidak dapat diverifikasi |
| infrastructure/iam/be-iam | main clean; 899b23bfd149c8e1e0697faa8cb55f4bf920a97d | git@github.com:dessinyunyun/dessinyunyun-be-starter-rbac-auth.git; origin/HEAD lokal → origin/main |
| infrastructure/iam/fe-iam | main clean; fa1abab24096f7b99885bfc9aea9832941783cd2 | git@github.com:dessinyunyun/fe-rbac.git; origin/HEAD lokal → origin/main |

Metadata origin/HEAD bukan verifikasi live GitHub. Tidak ada fetch. Tidak ada .gitmodules/submodule parent. IAM ignored, bukan gitlink. Tidak ditemukan .github/workflows pada parent atau dua checkout IAM, Jenkinsfile, atau .gitlab-ci.yml. **Tidak ada workflow CI/CD existing untuk dilampirkan**; pipeline eksternal GitHub tidak diperiksa.

Strategi: parent monorepo foundation + dua repo IAM + go-common eksternal. Frontend, gateway, A/B, contracts, infrastructure adapters dan docs dapat disimpan dalam satu monorepo. Source IAM tidak akan ikut clone parent selama ignored: perlu keputusan vendor/submodule/subtree/monorepo migration atau automated pinned checkout. Belum ada checkout lock/automation selain revision docs. Menambahkan remote parent saja tidak menyelesaikan ini.

go.sum/package-lock.json/buf.lock tersedia; source Docker memakai tag, bukan digest pin. Module path GitHub pada go.mod bukan bukti parent remote telah dibuat. Selective deployment dari main membutuhkan baseline commit/remote, trigger, runner, credentials, registry/tag strategy dan serialization yang belum ada.

## 9. Remote development readiness

| Target | Kondisi sekarang | Gap/risiko dan usulan perubahan, belum diterapkan |
| --- | --- | --- |
| Laptop 1 tanpa Docker | Native binaries tersedia | Perlu Go/Node, credentials, endpoint infrastructure laptop 2 reachable |
| Remote DB/Redis | Tidak ada publish port | Blocker; desain private LAN/VPN binding, firewall, auth/TLS sesuai kebutuhan |
| Remote A/B HTTP/gRPC | Internal Docker saja | Blocker gateway native menuju versi main; expose terkontrol dan host ports unik |
| Gateway mixed local/remote | Empat upstream configurable | Bisa gateway laptop 1 → A localhost/B remote. Gateway laptop 2 tidak dapat memakai localhost untuk laptop 1; perlu address/firewall balik |
| Remote gateway/IAM/UI | Host bind 127.0.0.1 | Blocker LAN; tentukan bind/domain/reverse proxy |
| OIDC lintas laptop | iam.localhost/localhost menunjuk mesin masing-masing | Blocker issuer/discovery/callback; domain bersama reachable browser/native/container, CORS/cookies/exact redirects konsisten; evaluasi HTTPS |
| Environment endpoint | Binary configurable, Compose sebagian literal | Perlu environment overlay/wiring; .env saja tidak override literal. SQL insert-only tidak memperbarui callback existing |
| Kafka remote | EXTERNAL://localhost:19092, loopback bind | Bootstrap reachable saja tidak cukup; metadata broker harus mengiklankan alamat laptop 2 yang reachable |
| Main branch di server | Parent belum commit/remote/workflow | Belum ada versi main yang dapat di-fetch/deploy |
| Selective rebuild/deploy | Compose mendukung per-service build/up | Perlu affected mapping, immutable tags, deploy lock, readiness, rollback |
| Persistent data | Named volumes | Tidak down -v, pertahankan project/volume identity; backup belum tersedia |
| Migration dev versus main | DB per service, tanpa isolasi branch/developer | Migration atau dev writes dapat memengaruhi main; butuh database terisolasi atau aturan expand/contract dan koordinasi |
| Duplicate consumer/job | Tidak ditemukan Kafka consumer/business cron scheduler | Risiko belum berlaku pada contoh; jangan klaim consumer-group/job lock sudah ada. IAM tambahan tetap berbagi Redis/session dan exporter telemetry |
| Independent service | Module/lifecycle/DB ownership terpisah | Runtime bergantung DB/IAM, build relative contracts. Disable transport menghilangkan operasi terkait, tidak memindahkannya |
| Service/FE baru | Pola manual terdokumentasi | Update explicit DB/routes/Compose/permissions/CI mapping; bukan auto-discovery |
| Clone laptop baru | Belum one-command | Parent belum remote, IAM ignored, private dependencies, key/config/migrations perlu bootstrap |
| Observability | IAM always-on exporter, tanpa collector | Error localhost:4318 terpisah dari login; collector atau disable configurable perlu keputusan lanjutan |
| Resource laptop 2 | Tanpa limits/reservations | RAM/CPU/disk belum diukur; dua MySQL, Redis, Kafka opsional, Go/Vite/build concurrency perlu sizing |

### 9.1 Affected-service mapping yang dapat dirancang untuk CI/CD

Ini analisis dependency, **bukan pipeline yang sudah tersedia**.

| Perubahan | Kandidat rebuild/validation |
| --- | --- |
| services/example-service-a/** | A; gateway/client bila kontrak berubah |
| services/example-service-b/** | B; gateway/client bila kontrak berubah |
| api-gateway/** | Gateway |
| contracts/**, proto/generated Go | Gateway+A+B, generation/lint/compatibility |
| frontend/** | Main UI |
| infrastructure/iam/Dockerfile, seed-admin/**, revision be-iam | IAM image; seed tetap eksplisit, bukan otomatis tiap deploy |
| infrastructure/iam/Dockerfile.frontend, revision fe-iam | IAM UI |
| go-common version pada module | Pemakai yang mengubah dependency, tidak otomatis repo lain |
| go.work, compose, root build scripts | Evaluasi semua komponen terdampak |
| migration/registration SQL | Review data operation/compatibility terpisah; tidak rollback/reset otomatis |
| docs/** saja | Dokumentasi, tanpa aplikasi redeploy |

Diff parent tidak melihat perubahan nested IAM. Perlu trigger lintas repo atau pinned revision versioned agar affected analysis benar. Perubahan contracts juga memerlukan backward compatibility dan urutan rollout, bukan hanya rebuild.

### 9.2 Urutan keputusan sebelum implementasi

1. Repository strategy, baseline commit/remote, retrieval dan pinning IAM.
2. Network/domain/firewall kedua laptop, lokasi gateway, OIDC/CORS/cookie.
3. Isolasi data dev versus main, migration policy dan backup.
4. Compose overlay, endpoint exposure, image identity, readiness.
5. Runner/trigger/registry, affected mapping, locking deployment, rollback.
6. Observability dan resource budgets berdasarkan pengukuran.

Tidak ada keputusan tersebut yang diterapkan dalam assessment.

## 10. Ketidaksesuaian dan batas klaim

- README/first-run mencatat image IAM/UI dan seed pernah berhasil, termasuk rerun. Ini riwayat, bukan verifikasi login end-to-end/remote pada tanggal assessment.
- Istilah monorepo dalam README tidak berarti parent sudah versioned di GitHub; semua source parent masih untracked dan IAM ignored.
- Gateway native default A 8082/50051 dan B 8083/50052, tetapi setup A/B menyalin default 8080/50051 yang sama; perlu override native.
- Compose/Dockerfile upstream IAM berbeda versi/port dari integrasi banking dan tidak menyediakan Redis. Jangan memakai keduanya secara bergantian tanpa meninjau environment.
- Observability di roadmap tidak berarti instrumentation belum ada; exporter ada, collector belum. Kafka Compose bukan asynchronous business integration.
- Setup tidak migration/seed dan tidak memperbarui existing config. Rerun setup tidak menyelesaikan config lama secara otomatis.
- Health endpoint source tidak sama dengan Docker readiness; aplikasi tidak memiliki Compose healthcheck.
- Test migration upstream IAM masih mengharapkan versi 10 walaupun migration 11 tersedia; lihat detail pada bagian workflow. Keberadaan suite belum membuktikan suite pass.
- Origin 127.0.0.1, localhost, iam.localhost berbeda. IAM template hanya mengizinkan origin iam.localhost yang tercantum; ini relevan direct login dan terpisah dari error OTLP.

## 11. Lampiran konfigurasi aktual

Blok berikut diambil dari source saat inspeksi. `${...}` dan `REPLACE_*` adalah referensi/template, bukan credential asli. `.env` dan `.secrets/*` tidak disalin. Tidak ada GitHub Actions workflow existing untuk dilampirkan.

### compose.yaml

```yaml
name: banking-microservices

x-go-build: &go-build
  context: .
  ssh: [default]
  secrets: [known_hosts]

services:
  mysql:
    image: mysql:8.4.4
    environment:
      MYSQL_ROOT_PASSWORD: ${MYSQL_ROOT_PASSWORD:?Run make setup}
      REST_DB_PASSWORD: ${REST_DB_PASSWORD:?Run make setup}
      GRPC_DB_PASSWORD: ${GRPC_DB_PASSWORD:?Run make setup}
    volumes:
      - mysql-data:/var/lib/mysql
      - ./infrastructure/mysql/init.sh:/docker-entrypoint-initdb.d/01-business.sh:ro
    healthcheck:
      test: [CMD-SHELL, 'MYSQL_PWD="$$MYSQL_ROOT_PASSWORD" mysql --protocol=TCP -h127.0.0.1 -uroot -e "SELECT 1" >/dev/null 2>&1']
      interval: 5s
      timeout: 5s
      retries: 30
    restart: unless-stopped

  iam-mysql:
    image: mysql:8.4.4
    environment:
      MYSQL_ROOT_PASSWORD: ${IAM_ROOT_PASSWORD:?Run make setup}
      MYSQL_DATABASE: iam
      MYSQL_USER: iam_user
      MYSQL_PASSWORD: ${IAM_DB_PASSWORD:?Run make setup}
    volumes: [iam-mysql-data:/var/lib/mysql]
    healthcheck:
      test: [CMD-SHELL, 'MYSQL_PWD="$$MYSQL_ROOT_PASSWORD" mysql --protocol=TCP -h127.0.0.1 -uroot -e "SELECT 1" >/dev/null 2>&1']
      interval: 5s
      timeout: 5s
      retries: 30
    restart: unless-stopped

  redis:
    image: redis:7.4.2-alpine
    command: [redis-server, --appendonly, 'yes']
    volumes: [redis-data:/data]
    healthcheck:
      test: [CMD, redis-cli, ping]
      interval: 5s
      timeout: 3s
      retries: 20
    restart: unless-stopped

  iam:
    image: banking-iam:local
    build:
      <<: *go-build
      dockerfile: infrastructure/iam/Dockerfile
      additional_contexts:
        iam_source: ${IAM_SOURCE:?Set IAM_SOURCE}
    environment:
      APP_DSN: iam_user:${IAM_DB_PASSWORD}@tcp(iam-mysql:3306)/iam?parseTime=true
    secrets: [iam_config, oidc_private_key]
    volumes:
      - ./infrastructure/iam/banking-client.sql:/app/integration/banking-client.sql:ro
      - ./infrastructure/iam/assign-demo-user.sql:/app/integration/assign-demo-user.sql:ro
    ports: ['127.0.0.1:8081:8081']
    networks:
      default:
        aliases: [iam.localhost]
    depends_on:
      iam-mysql: {condition: service_healthy}
      redis: {condition: service_healthy}
    restart: unless-stopped

  iam-seed:
    image: banking-iam:local
    profiles: [tools]
    entrypoint: [/app/bin/seed-admin]
    environment:
      APP_DSN: iam_user:${IAM_DB_PASSWORD}@tcp(iam-mysql:3306)/iam?parseTime=true
    secrets: [iam_seed_password]
    depends_on:
      iam-mysql: {condition: service_healthy}

  iam-frontend:
    build:
      context: .
      dockerfile: infrastructure/iam/Dockerfile.frontend
      additional_contexts:
        iam_frontend_source: ${IAM_FRONTEND_SOURCE:?Set IAM_FRONTEND_SOURCE}
    environment:
      VITE_API_URL: http://iam.localhost:8081/api/v1
      VITE_APP_NAME: IAM
    ports: ['127.0.0.1:5173:5173']
    depends_on: [iam]

  example-service-a:
    image: banking-example-service-a:local
    build:
      <<: *go-build
      dockerfile: services/example-service-a/dockerfile.api
    environment:
      APP_DSN: rest_user:${REST_DB_PASSWORD}@tcp(mysql:3306)/example_rest_db?parseTime=true
    depends_on:
      mysql: {condition: service_healthy}
    restart: unless-stopped

  example-service-b:
    image: banking-example-service-b:local
    build:
      <<: *go-build
      dockerfile: services/example-service-b/dockerfile.api
    environment:
      APP_DSN: grpc_user:${GRPC_DB_PASSWORD}@tcp(mysql:3306)/example_grpc_db?parseTime=true
    depends_on:
      mysql: {condition: service_healthy}
    restart: unless-stopped

  api-gateway:
    image: banking-api-gateway:local
    build:
      <<: *go-build
      dockerfile: api-gateway/dockerfile.api
    environment:
      APP_ITEM_HTTP_URL: http://example-service-a:8080
      APP_NOTE_GRPC_ADDRESS: example-service-b:50051
      APP_ITEM_GRPC_ADDRESS: example-service-a:50051
      APP_NOTE_HTTP_URL: http://example-service-b:8080
      APP_ALLOWED_ORIGINS: http://iam.localhost:5174
    ports: ['127.0.0.1:8080:8080']
    depends_on: [example-service-a, example-service-b, iam]
    restart: unless-stopped

  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
    environment:
      VITE_APP_NAME: Banking Microservices
      VITE_API_URL: http://localhost:8080/api/v1
      VITE_OIDC_ISSUER: http://iam.localhost:8081
      VITE_OIDC_CLIENT_ID: banking-frontend
      VITE_OIDC_REDIRECT_URI: http://iam.localhost:5174/auth/callback
      VITE_OIDC_POST_LOGOUT_REDIRECT_URI: http://iam.localhost:5174/auth/signed-out
      VITE_OIDC_DEFAULT_ROUTE: /items
    ports: ['127.0.0.1:5174:5174']
    depends_on: [api-gateway]

  kafka:
    image: apache/kafka:3.9.1
    profiles: [kafka]
    environment:
      CLUSTER_ID: MkU3OEVBNTcwNTJENDM2Qk
      KAFKA_NODE_ID: 1
      KAFKA_PROCESS_ROLES: broker,controller
      KAFKA_LISTENERS: INTERNAL://:9092,CONTROLLER://:9093,EXTERNAL://:19092
      KAFKA_ADVERTISED_LISTENERS: INTERNAL://kafka:9092,EXTERNAL://localhost:19092
      KAFKA_LISTENER_SECURITY_PROTOCOL_MAP: INTERNAL:PLAINTEXT,CONTROLLER:PLAINTEXT,EXTERNAL:PLAINTEXT
      KAFKA_INTER_BROKER_LISTENER_NAME: INTERNAL
      KAFKA_CONTROLLER_LISTENER_NAMES: CONTROLLER
      KAFKA_CONTROLLER_QUORUM_VOTERS: 1@kafka:9093
      KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
      KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR: 1
      KAFKA_TRANSACTION_STATE_LOG_MIN_ISR: 1
      KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS: 0
      KAFKA_AUTO_CREATE_TOPICS_ENABLE: 'false'
      KAFKA_LOG_DIRS: /tmp/kraft-combined-logs
    ports: ['127.0.0.1:19092:19092']
    volumes: [kafka-data:/tmp/kraft-combined-logs]

secrets:
  iam_seed_password:
    file: ./.secrets/iam-seed-admin-password
  known_hosts:
    file: ${SSH_KNOWN_HOSTS:?Set SSH_KNOWN_HOSTS}
  iam_config:
    file: ./.secrets/iam.yaml
  oidc_private_key:
    file: ./.secrets/oidc-private.pem

volumes:
  mysql-data:
  iam-mysql-data:
  redis-data:
  kafka-data:
```


### infrastructure/iam/be-iam/docker-compose.yml

```yaml
services:
  mysql:
    image: mysql:8.0.20
    restart: unless-stopped
    ports:
      - "3306:3306"
    environment:
      MYSQL_ROOT_PASSWORD: ${DB_ROOT_PASSWORD}
      MYSQL_USER: ${DB_USER}
      MYSQL_PASSWORD: ${DB_PASSWORD}
      MYSQL_DATABASE: ${DB_NAME}
    healthcheck:
      test:
        [
          "CMD",
          "mysqladmin",
          "ping",
          "-h",
          "localhost",
          "-u",
          "root",
          "-p${DB_ROOT_PASSWORD}",
        ]
      interval: 5s
      timeout: 5s
      retries: 20
    volumes:
      - mysql-data:/var/lib/mysql

  server:
    image: be-rbac-api:local
    build:
      context: .
      dockerfile: dockerfile.api
      ssh:
        - default
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      APP_ENV: ${APP_ENV:-docker}
      APP_DSN: ${DB_USER}:${DB_PASSWORD}@tcp(mysql:3306)/${DB_NAME}?parseTime=true
    depends_on:
      mysql:
        condition: service_healthy

  migrate:
    image: be-rbac-api:local
    profiles: ["admin"]
    restart: "no"
    environment:
      APP_ENV: ${APP_ENV:-docker}
      APP_DSN: ${DB_USER}:${DB_PASSWORD}@tcp(mysql:3306)/${DB_NAME}?parseTime=true
    depends_on:
      mysql:
        condition: service_healthy
    command: ["./bin/admin", "migrate", "/app/config/docker.yaml", "up"]

  seed:
    image: be-rbac-api:local
    profiles: ["admin"]
    restart: "no"
    environment:
      APP_ENV: ${APP_ENV:-docker}
      APP_DSN: ${DB_USER}:${DB_PASSWORD}@tcp(mysql:3306)/${DB_NAME}?parseTime=true
    depends_on:
      mysql:
        condition: service_healthy
    command:
      [
        "./bin/admin",
        "seed",
        "/app/config/docker.yaml",
        "/app/db/seed/init.sql",
      ]

volumes:
  mysql-data:
```


### .env.example

```dotenv
COMPOSE_PROJECT_NAME=banking-microservices
# setup.py generates random local values; do not commit .env.
MYSQL_ROOT_PASSWORD=REPLACE_MYSQL_ROOT_PASSWORD
REST_DB_PASSWORD=REPLACE_REST_DB_PASSWORD
GRPC_DB_PASSWORD=REPLACE_GRPC_DB_PASSWORD
IAM_ROOT_PASSWORD=REPLACE_IAM_ROOT_PASSWORD
IAM_DB_PASSWORD=REPLACE_IAM_DB_PASSWORD
# Independent IAM checkouts inside infrastructure/iam.
IAM_SOURCE=./infrastructure/iam/be-iam
IAM_FRONTEND_SOURCE=./infrastructure/iam/fe-iam
SSH_KNOWN_HOSTS=REPLACE_SSH_KNOWN_HOSTS
```


### frontend/.env.example

```dotenv
VITE_APP_NAME=Banking Microservices
VITE_API_URL=http://localhost:8080/api/v1
VITE_LOCALE=id-ID
VITE_TIME_ZONE=Asia/Jakarta
VITE_OIDC_ISSUER=http://iam.localhost:8081
VITE_OIDC_CLIENT_ID=banking-frontend
VITE_OIDC_REDIRECT_URI=http://iam.localhost:5174/auth/callback
VITE_OIDC_POST_LOGOUT_REDIRECT_URI=http://iam.localhost:5174/auth/signed-out
VITE_OIDC_DEFAULT_ROUTE=/items
```


### api-gateway/config/example.yaml

```yaml
app:
  name: api-gateway
  version: "0.1.0"
server:
  port: ":8080"
  allowed_origins: ["http://iam.localhost:5174"]
resource_server:
  issuer: "http://iam.localhost:8081"
  audience: "banking-api"
gateway:
  item_http_url: "http://localhost:8082"
  note_grpc_address: "localhost:50052"
  item_grpc_address: "localhost:50051"
  note_http_url: "http://localhost:8083"
  timeout_seconds: 10
telemetry:
  enabled: false
  service_name: api-gateway
  otlp_endpoint: "localhost:4318"
```


### services/example-service-a/config/example.yaml

```yaml
app:
  name: example-service-a
  version: "0.1.0"
database:
  dsn: ""
server:
  http:
    enabled: true
    address: ":8080"
  grpc:
    enabled: true
    address: ":50051"
resource_server:
  issuer: "http://iam.localhost:8081"
  audience: "banking-api"
telemetry:
  enabled: false
  service_name: example-service-a
  otlp_endpoint: "localhost:4318"
```


### services/example-service-b/config/example.yaml

```yaml
app:
  name: example-service-b
  version: "0.1.0"
database:
  dsn: ""
server:
  http:
    enabled: true
    address: ":8080"
  grpc:
    enabled: true
    address: ":50051"
resource_server:
  issuer: "http://iam.localhost:8081"
  audience: "banking-api"
telemetry:
  enabled: false
  service_name: example-service-b
  otlp_endpoint: "localhost:4318"
```


### infrastructure/iam/config.example.yaml

```yaml
app:
  name: IAM
  version: "1.0.0"
database:
  dsn: ""
server:
  port: ":8081"
  allowed_origins:
    - "http://iam.localhost:5173"
    - "http://iam.localhost:5174"
redis:
  address: "redis:6379"
auth:
  secretkey: "REPLACE_ACCESS_SECRET"
  refreshsecretkey: "REPLACE_REFRESH_SECRET"
  accesstokenexpire: 900
  refreshtokenexpire: 604800
  issuer: "iam"
  audience: "api-users"
oidc:
  issuer: "http://iam.localhost:8081"
  authorization_endpoint_path: "/authorize"
  token_endpoint_path: "/token"
  end_session_endpoint_path: "/oidc/logout"
  jwks_path: "/jwks.json"
  iam_frontend_login_url: "http://iam.localhost:5173/signin"
  signing_private_key_file: "/run/secrets/oidc_private_key"
  signing_key_id: "banking-local-1"
  authorization_transaction_ttl: 300
  authorization_code_ttl: 60
  access_token_ttl: 900
  browser_session_ttl: 28800
  browser_session_cookie_name: "banking_iam_session"
  browser_session_cookie_secure: false
  browser_session_cookie_same_site: "Lax"
telemetry:
  service_name: iam
  endpoint: "localhost:4318"
```


### Makefile

```makefile
SHELL := sh
.DEFAULT_GOAL := help
PYTHON ?= python
COMPOSE := docker compose
TOOLS := $(CURDIR)/.tools
export PATH := $(TOOLS):$(PATH)

.PHONY: help setup tools proto-generate proto-lint infra-up infra-down build compile up down logs ps migrate-up migrate-down seed iam-migrate iam-register iam-assign-demo iam-up kafka-up frontend-dev

help:
	@echo "setup tools proto-generate proto-lint infra-up build compile migrate-up iam-migrate iam-register iam-seed iam-up up down logs ps frontend-dev kafka-up"
	@echo "migrate-down SERVICE=example-service-a (explicit one-step rollback); seed SERVICE=example-service-a"
	@echo "iam-assign-demo grants only the example_editor application role to existing username starter"

setup:
	$(PYTHON) scripts/setup.py

tools:
	GOWORK=off GOBIN="$(TOOLS)" go install github.com/bufbuild/buf/cmd/buf@v1.50.0
	GOWORK=off GOBIN="$(TOOLS)" go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
	GOWORK=off GOBIN="$(TOOLS)" go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
	GOWORK=off GOBIN="$(TOOLS)" go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.29.0
	GOWORK=off GOBIN="$(TOOLS)" go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.29.0

proto-generate:
	cd contracts && buf format -w && buf generate

proto-lint:
	cd contracts && buf lint

infra-up:
	$(COMPOSE) up -d --wait mysql iam-mysql redis

infra-down:
	$(COMPOSE) stop mysql iam-mysql redis

build:
	$(COMPOSE) build

compile:
	cd contracts && GOWORK=off go build -mod=readonly ./...
	cd api-gateway && GOWORK=off go build -mod=readonly ./...
	cd services/example-service-a && GOWORK=off go build -mod=readonly ./...
	cd services/example-service-b && GOWORK=off go build -mod=readonly ./...
	cd frontend && npm run build

migrate-up:
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin example-service-a migrate /app/config/example.yaml up
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin example-service-b migrate /app/config/example.yaml up

migrate-down:
	@case "$(SERVICE)" in example-service-a|example-service-b) ;; *) echo "Set SERVICE to one example service"; exit 1;; esac
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin $(SERVICE) migrate /app/config/example.yaml down 1

seed:
	@case "$(SERVICE)" in example-service-a|example-service-b) ;; *) echo "Set SERVICE to one example service"; exit 1;; esac
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin $(SERVICE) seed /app/config/example.yaml /app/db/seed/examples.sql

iam-migrate:
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin iam migrate /run/secrets/iam_config up

iam-register:
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin iam seed /run/secrets/iam_config /app/integration/banking-client.sql

.PHONY: iam-seed
iam-seed:
	$(COMPOSE) run --rm --no-deps iam-seed

iam-assign-demo:
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin iam seed /run/secrets/iam_config /app/integration/assign-demo-user.sql

iam-up:
	$(COMPOSE) up -d iam iam-frontend

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) --profile kafka down

logs:
	$(COMPOSE) logs -f --tail=100

ps:
	$(COMPOSE) --profile kafka ps

kafka-up:
	$(COMPOSE) --profile kafka up -d kafka

frontend-dev:
	cd frontend && npm run dev -- --host 0.0.0.0
```


### api-gateway/Makefile

```makefile
SHELL := sh
CONFIG ?= config/example.yaml
.DEFAULT_GOAL := help
.PHONY: help run build
help:
	@echo "run build (CONFIG=config/example.yaml)"
run:
	go run ./cmd -config $(CONFIG)
build:
	GOWORK=off go build -mod=readonly ./...
```


### services/example-service-a/Makefile

```makefile
SHELL := sh
ENV ?= local
.DEFAULT_GOAL := help
.PHONY: help run build migrate-up migrate-down seed
help:
	@echo "run build migrate-up migrate-down seed (ENV=local|example)"
run:
	go run ./cmd -config config/$(ENV).yaml
build:
	GOWORK=off go build -mod=readonly ./...
migrate-up:
	go run ./cmd/admin migrate config/$(ENV).yaml up
migrate-down:
	go run ./cmd/admin migrate config/$(ENV).yaml down 1
seed:
	go run ./cmd/admin seed config/$(ENV).yaml db/seed/examples.sql
```


### services/example-service-b/Makefile

```makefile
SHELL := sh
ENV ?= local
.DEFAULT_GOAL := help
.PHONY: help run build migrate-up migrate-down seed
help:
	@echo "run build migrate-up migrate-down seed (ENV=local|example)"
run:
	go run ./cmd -config config/$(ENV).yaml
build:
	GOWORK=off go build -mod=readonly ./...
migrate-up:
	go run ./cmd/admin migrate config/$(ENV).yaml up
migrate-down:
	go run ./cmd/admin migrate config/$(ENV).yaml down 1
seed:
	go run ./cmd/admin seed config/$(ENV).yaml db/seed/examples.sql
```


### infrastructure/iam/be-iam/Makefile

```makefile
SHELL := /bin/bash

ENV ?= local
CONFIG := config/$(ENV).yaml

.PHONY: build build-win run migrate migrate-up migrate-down migrate-create seed tidy fmt vet test lint verify

build:
	go build -o bin/server ./cmd
	go build -o bin/admin ./cmd/admin

build-win:
	GOOS=windows GOARCH=amd64 go build -o bin/server.exe ./cmd
	GOOS=windows GOARCH=amd64 go build -o bin/admin.exe ./cmd/admin

run:
	go run ./cmd -config $(CONFIG)

migrate:
	go run ./cmd/admin migrate $(CONFIG) up

migrate-up:
	go run ./cmd/admin migrate $(CONFIG) up $(step)

migrate-down:
	go run ./cmd/admin migrate $(CONFIG) down $(step)

migrate-create:
	go run -tags mysql github.com/golang-migrate/migrate/v4/cmd/migrate@latest create -ext sql -dir ./db/migration -seq $(name)

seed:
	go run ./cmd/admin seed $(CONFIG) ./db/seed/init.sql

tidy:
	go mod tidy

fmt:
	gofmt -w $$(find . -type f -name '*.go' -not -path './vendor/*')

vet:
	go vet ./...

test:
	go test ./...

lint:
	golangci-lint run ./...

verify: fmt vet test build
```


### go.work

```go
go 1.26.1

use (
	./api-gateway
	./contracts
	./services/example-service-b
	./services/example-service-a
)
```


### contracts/buf.yaml

```yaml
version: v2
modules:
  - path: proto
deps:
  - buf.build/googleapis/googleapis
lint:
  use: [STANDARD]
breaking:
  use: [FILE]
```


### contracts/buf.gen.yaml

```yaml
version: v2
plugins:
  - local: protoc-gen-go
    out: gen/go
    opt: paths=source_relative
  - local: protoc-gen-go-grpc
    out: gen/go
    opt: paths=source_relative
  - local: protoc-gen-grpc-gateway
    out: gen/go
    opt: paths=source_relative
  - local: protoc-gen-openapiv2
    out: gen/openapi
```


### api-gateway/dockerfile.api

```dockerfile
# syntax=docker/dockerfile:1.7
FROM golang:1.26.1-alpine AS builder
RUN apk add --no-cache git openssh-client ca-certificates && mkdir -p /root/.ssh
ENV GOWORK=off GOPRIVATE=github.com/dessinyunyun/*
WORKDIR /src/api-gateway
COPY contracts /src/contracts
COPY api-gateway/go.mod api-gateway/go.sum ./
RUN --mount=type=ssh,required=true --mount=type=secret,id=known_hosts,target=/root/.ssh/known_hosts,required=true     git config --global url."git@github.com:".insteadOf "https://github.com/" && go mod download
COPY api-gateway/cmd ./cmd
COPY api-gateway/config ./config
COPY api-gateway/pkg ./pkg
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/server ./cmd

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=builder /out/server /app/bin/server
COPY api-gateway/config/example.yaml /app/config/example.yaml
USER app
ENTRYPOINT ["/app/bin/server"]
CMD ["-config", "/app/config/example.yaml"]
```


### services/example-service-a/dockerfile.api

```dockerfile
# syntax=docker/dockerfile:1.7
FROM golang:1.26.1-alpine AS builder
RUN apk add --no-cache git openssh-client ca-certificates && mkdir -p /root/.ssh
ENV GOWORK=off GOPRIVATE=github.com/dessinyunyun/*
WORKDIR /src/services/example-service-a
COPY contracts /src/contracts
COPY services/example-service-a/go.mod services/example-service-a/go.sum ./
RUN --mount=type=ssh,required=true --mount=type=secret,id=known_hosts,target=/root/.ssh/known_hosts,required=true     git config --global url."git@github.com:".insteadOf "https://github.com/" && go mod download
COPY services/example-service-a/cmd ./cmd
COPY services/example-service-a/config ./config
COPY services/example-service-a/pkg ./pkg
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/server ./cmd
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/admin ./cmd/admin

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=builder /out/server /app/bin/server
COPY --from=builder /out/admin /app/bin/admin
COPY services/example-service-a/db /app/db
COPY services/example-service-a/config/example.yaml /app/config/example.yaml
USER app
ENTRYPOINT ["/app/bin/server"]
CMD ["-config", "/app/config/example.yaml"]
```


### services/example-service-b/dockerfile.api

```dockerfile
# syntax=docker/dockerfile:1.7
FROM golang:1.26.1-alpine AS builder
RUN apk add --no-cache git openssh-client ca-certificates && mkdir -p /root/.ssh
ENV GOWORK=off GOPRIVATE=github.com/dessinyunyun/*
WORKDIR /src/services/example-service-b
COPY contracts /src/contracts
COPY services/example-service-b/go.mod services/example-service-b/go.sum ./
RUN --mount=type=ssh,required=true --mount=type=secret,id=known_hosts,target=/root/.ssh/known_hosts,required=true     git config --global url."git@github.com:".insteadOf "https://github.com/" && go mod download
COPY services/example-service-b/cmd ./cmd
COPY services/example-service-b/config ./config
COPY services/example-service-b/pkg ./pkg
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/server ./cmd
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/admin ./cmd/admin

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=builder /out/server /app/bin/server
COPY --from=builder /out/admin /app/bin/admin
COPY services/example-service-b/db /app/db
COPY services/example-service-b/config/example.yaml /app/config/example.yaml
USER app
ENTRYPOINT ["/app/bin/server"]
CMD ["-config", "/app/config/example.yaml"]
```


### infrastructure/iam/Dockerfile

```dockerfile
# syntax=docker/dockerfile:1.7
# External named context is the independently maintained IAM checkout.
FROM golang:1.26.1-alpine AS builder
RUN apk add --no-cache git openssh-client ca-certificates && mkdir -p /root/.ssh
WORKDIR /src
ENV GOWORK=off GOPRIVATE=github.com/dessinyunyun/*
COPY --from=iam_source go.mod go.sum ./
RUN --mount=type=ssh,required=true --mount=type=secret,id=known_hosts,target=/root/.ssh/known_hosts,required=true     git config --global url."git@github.com:".insteadOf "https://github.com/" && go mod download
COPY --from=iam_source cmd ./cmd
COPY --from=iam_source pkg ./pkg
COPY --from=iam_source config/*.go ./config/
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/server ./cmd
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/admin ./cmd/admin
COPY infrastructure/iam/seed-admin ./cmd/seed-admin
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/seed-admin ./cmd/seed-admin
FROM alpine:3.22
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=builder /out/server /app/bin/server
COPY --from=builder /out/admin /app/bin/admin
COPY --from=builder /out/seed-admin /app/bin/seed-admin
COPY --from=iam_source db /app/db
USER app
ENTRYPOINT ["/app/bin/server"]
CMD ["-config", "/run/secrets/iam_config"]
```


### infrastructure/iam/Dockerfile.frontend

```dockerfile
FROM node:22-alpine
WORKDIR /app
COPY --from=iam_frontend_source package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY --from=iam_frontend_source src ./src
COPY --from=iam_frontend_source public ./public
COPY --from=iam_frontend_source index.html vite.config.ts postcss.config.js tsconfig*.json ./
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0", "--port", "5173"]
```


### frontend/Dockerfile

```dockerfile
FROM node:22-alpine

WORKDIR /app

COPY package.json package-lock.json ./

RUN npm ci

COPY . .

EXPOSE 5174

CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]
```


### infrastructure/iam/be-iam/dockerfile.api

```dockerfile
# syntax=docker/dockerfile:1.7

FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git openssh-client
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=ssh mkdir -p /root/.ssh \
    && ssh-keyscan github.com >> /root/.ssh/known_hosts \
    && git config --global url."git@github.com:".insteadOf "https://github.com/" \
    && GOPRIVATE=github.com/dessinyunyun/* go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o /out/server ./cmd
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o /out/admin ./cmd/admin

FROM alpine:3.20

RUN addgroup -S app && adduser -S app -G app
WORKDIR /app

COPY --from=builder /out/server /app/bin/server
COPY --from=builder /out/admin /app/bin/admin
COPY config /app/config
COPY db /app/db
COPY cmd/entrypoint.sh /app/entrypoint.sh

RUN chmod +x /app/bin/server /app/bin/admin /app/entrypoint.sh \
    && chown -R app:app /app

USER app
EXPOSE 8080
ENTRYPOINT ["/app/entrypoint.sh"]
```


### infrastructure/iam/fe-iam/Dockerfile

```dockerfile
FROM node:22-alpine

WORKDIR /app

COPY package.json package-lock.json ./

RUN npm ci

COPY . .

EXPOSE 5173

CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]
```


### frontend/package.json ? scripts

```json
{
  "dev": "vite",
  "build": "npm run lint:icons && tsc -b && vite build",
  "lint:icons": "node scripts/check-icons.mjs",
  "lint": "eslint .",
  "preview": "vite preview"
}
```


### infrastructure/iam/fe-iam/package.json ? scripts

```json
{
  "dev": "vite",
  "build": "npm run lint:icons && tsc -b && vite build",
  "lint:icons": "node scripts/check-icons.mjs",
  "lint": "eslint .",
  "preview": "vite preview"
}
```


### api-gateway/pkg/adapter/gateway/gateway.go ? adapter dan routing

```go
	if err := pb.RegisterNoteServiceHandler(ctx, mux, noteConn); err != nil {
		return nil, err
	}
	if err := pb.RegisterItemServiceHandler(ctx, mux, itemConn); err != nil {
		return nil, err
	}
	routes := http.NewServeMux()
	routes.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	routes.Handle("GET /api/v1/items", authenticate(itemProxy, verifier))
	routes.Handle("POST /api/v1/items", authenticate(itemProxy, verifier))
	routes.Handle("GET /api/v1/items/{id}", authenticate(mux, verifier))
	routes.Handle("GET /api/v1/notes", authenticate(mux, verifier))
	routes.Handle("GET /api/v1/notes/{id}", authenticate(mux, verifier))
	routes.Handle("POST /api/v1/notes", authenticate(noteProxy, verifier))
```


## 12. Hal yang masih perlu diverifikasi pada tahap berikutnya

Hasil login/browser terbaru, fresh bootstrap migration, kondisi main live GitHub, kapasitas dan network laptop kedua, schema remote, serta pilihan runner/registry/domain belum diverifikasi. Seluruh command operasi dalam dokumen adalah referensi untuk tahap berikutnya, tidak dijalankan selama assessment.
