# be-rbac

Template backend REST API menggunakan Go, Fiber v3, GORM, MySQL/MariaDB, dan
[`go-common`](https://github.com/dessinyunyun/go-common). Project ini diturunkan
dari `be-rbac`, tetapi sengaja hanya membawa satu domain module: `users`.

Starter mempertahankan pola dependency injection dan alur:

```text
Fiber request context -> handler -> service -> repository -> GORM
```

Operasi yang melakukan I/O menerima `context.Context` sebagai argumen pertama.
Context request yang sama diteruskan sepanjang alur tersebut hingga operasi
GORM; context root proses yang terpisah digunakan untuk startup dan perintah
admin. Helper murni untuk mapping, parsing, validasi, dan konfigurasi tetap
tanpa context. Dependency seperti database, repository, service, logger,
konfigurasi, dan transaction handle tidak disimpan di dalam context.

## Boundary persistence dan credential

Model pada `pkg/model` hanya merepresentasikan persistence GORM dan tidak
menentukan kontrak JSON. Input create membawa plaintext password hanya sampai
service; service mengubahnya dengan bcrypt menjadi `PasswordHash`, lalu
repository menerima create params yang hanya berisi hash. Field Go
`PasswordHash` tetap dipetakan ke kolom database `password`, sehingga pemisahan
ini tidak memerlukan perubahan schema.

Alur read sengaja tidak dibalik melalui credential-bearing DTO:

```text
HTTP CreateUserInput (plaintext)
    -> service bcrypt
    -> repository CreateUserParams (hash)
    -> GORM User.PasswordHash

GORM User
    -> repository mapping
    -> credential-free entity.User
    -> explicit presenter.UserResponse
```

`entity.User` tidak memiliki plaintext password, password hash, embedded GORM
fields, atau soft-delete type dari persistence library. Presenter mendeklarasikan
setiap field public secara eksplisit; perubahan field persistence tidak dapat
menambah field response secara otomatis. Update user saat ini juga tidak
menerima atau menulis credential—perubahan password tetap merupakan use case
terpisah yang belum tersedia.

## Identitas request dan korelasi

Setiap request HTTP masuk mendapat request ID lokal baru. Nilai
`X-Request-ID` dari caller diabaikan karena request ID hanya mengidentifikasi
satu hop pada service ini. Nilai efektif dikembalikan lewat response header
`X-Request-ID`, disimpan sebagai metadata `requestctx`, dan tersedia pada access
serta causal log.

`X-Correlation-ID` adalah metadata observability lintas service yang tidak
dipercaya begitu saja. Nilai inbound hanya diterima jika panjangnya 1--128
karakter ASCII dan cocok dengan
`[A-Za-z0-9][A-Za-z0-9._:-]{0,127}`. Nilai yang tidak ada atau invalid tidak
membuat request gagal; service memakai request ID lokal sebagai fallback dan
tidak merefleksikan atau mencatat nilai mentah yang ditolak. Response selalu
mengembalikan correlation ID efektif melalui `X-Correlation-ID`. CORS hanya
menerima correlation ID sebagai request header, sementara kedua response
header identitas diekspos kepada browser.

Client HTTP outbound yang ditambahkan di masa depan harus meneruskan
correlation ID, bukan memakai request ID lokal sebagai request ID service
tujuan. Service tujuan tetap membuat request ID lokalnya sendiri. Event atau
message boleh membawa correlation ID sebagai metadata, tetapi event/message ID
tetap merupakan identitas terpisah. Request ID dan correlation ID juga tetap
terpisah dari OpenTelemetry `trace_id`/`span_id` serta header W3C
`traceparent`/`tracestate`; HTTP tracing mengekstrak parent W3C tanpa memakai
request ID atau correlation ID sebagai trace identity.

## Konvensi waktu

Instant teknis seperti `created_at`, `updated_at`, dan `deleted_at`
direpresentasikan sebagai `time.Time`, diproses dengan clock GORM UTC, disimpan
melalui session database UTC, dan diserialisasi sebagai UTC. Timestamp log dan
response HTTP juga menggunakan format RFC3339-compatible yang eksplisit dengan
akhiran `Z`. Konversi ke timezone pengguna adalah urusan presentation layer.

Nilai tanggal kalender bukan instant. Filter users saat ini mendefinisikan
`createdFrom` dan `createdTo` sebagai tanggal kalender UTC untuk timestamp
teknis `created_at`. Contohnya, `createdFrom=2026-08-13` menghasilkan batas
inklusif `created_at >= 2026-08-13T00:00:00Z`, sedangkan
`createdTo=2026-08-13` menghasilkan batas eksklusif
`created_at < 2026-08-14T00:00:00Z`. Batas diteruskan ke GORM sebagai
`time.Time`, bukan string timestamp tanpa zona.

Tanggal bisnis di masa depan boleh memakai timezone domain non-UTC, termasuk
Asia/Jakarta bila memang menjadi aturan bisnis, tetapi interpretasi tersebut
harus dinyatakan secara eksplisit sebelum tanggal diubah menjadi rentang
instant. Itu tidak mengubah kebijakan UTC untuk timestamp teknis.

## Kepemilikan migration

SQL berurutan di `db/migration` adalah satu-satunya sumber perubahan schema;
server tidak menggunakan GORM `AutoMigrate`. Menjalankan migration adalah
tindakan admin/deployment yang terpisah dari startup server. Binary server dan
startup container normal hanya memuat konfigurasi, membuka serta memeriksa
koneksi database, lalu melayani HTTP. Keduanya tidak menjalankan migration atau
seed secara implisit.

Kebijakan per environment:

- Development: developer menjalankan `admin migrate ... up` secara eksplisit,
  kemudian seed opsional, sebelum memulai server.
- Integration test: database disposable yang masih kosong diberi versioned SQL
  migration yang sama sebelum test. Test yang membutuhkan MySQL tetap opt-in
  melalui `TEST_MYSQL_DSN`. Identity test tersebut harus boleh membuat dan
  menghapus database disposable bernama `be_rbac_migration_<random>`;
  jangan arahkan ke server yang tidak disiapkan untuk test destruktif ini.
- Production: satu deployment-owned admin step menjalankan migration dan harus
  berhasil sebelum rollout replica aplikasi dimulai. Replica bukan koordinator
  migration; locking dari database/library hanya perlindungan defensif.

Gunakan identity database terpisah bila memungkinkan: identity migration
memerlukan izin DDL, sedangkan identity runtime aplikasi sebaiknya tidak
memiliki izin DDL.

Baseline saat ini sengaja dimulai ulang karena seluruh database be-rbac yang ada
bersifat disposable. Sepuluh migration kanonik membuat schema IAM baru secara
fail-fast: users, refresh token, roles, permissions, dua tabel relasi RBAC,
registry OIDC client, dan authorization yang dimiliki masing-masing client.
Database development/test dengan history lama harus dihapus dan dibuat ulang;
baseline ini tidak menyediakan compatibility atau reconciliation untuk versi
lama. Setelah baseline ini dibagikan, perubahan berikutnya memakai forward
migration baru dan tidak menulis ulang migration yang sudah diterapkan.

Urutan baseline IAM kanonik:

1. `000001_users`
2. `000002_refresh_tokens`
3. `000003_roles`
4. `000004_permissions`
5. `000005_user_has_roles`
6. `000006_role_has_permissions`
7. `000007_oidc_clients`
8. `000008_oidc_client_access_token_audience`
9. `000009_oidc_client_authorization`
10. `000010_iam_authorization_baseline`

## Kepemilikan transaksi

Transaction bisnis dimiliki oleh orchestration application/use case: use case
menentukan seluruh operasi yang harus commit atau rollback bersama. Repository
hanya menjalankan statement memakai database handle yang diberikan saat
repository dibuat; repository tidak membuka, commit, atau rollback transaction
lintas-repository atas keputusannya sendiri. Interface service tetap menerima
`context.Context` dan tipe application/domain, tanpa `*gorm.DB`, `*sql.Tx`, atau
tipe vendor lain. Context membawa cancellation, deadline, dan metadata—bukan
transaction handle.

CRUD users saat ini tidak membutuhkan transaction bisnis eksplisit. Create
melakukan pemeriksaan uniqueness lalu satu insert, dengan unique constraint
database sebagai keputusan akhir saat terjadi race. Update melakukan read,
pemeriksaan uniqueness, satu update, dan readback; delete melakukan read lalu
satu soft-delete statement. Tidak ada operasi tersebut yang mengubah beberapa
repository atau persistence resource sebagai satu invariant. Transaction
per-statement bawaan GORM tetap merupakan detail persistence, bukan boundary
transaction bisnis.

Transaction yang benar-benar lokal pada satu persistence invariant boleh
dimiliki abstraction tersebut. Contohnya, `go-common/gormx/closure` menjaga
mutasi node dan penggantian closure paths dalam satu transaction internal.
Transaction seed dan mekanisme transaction/version milik migration tetap
dimiliki command admin yang menjalankan pekerjaan operasional itu. `go-common`
tidak menyediakan generic Unit of Work atau transaction manager.

Jika `CreateOrder` kelak harus membuat order dan item sekaligus me-reserve
inventory, use case tersebut dapat menambahkan coordinator yang sempit dan
lokal. Adapter GORM-nya dapat memakai satu callback transaction lalu membuat
semua repository terhadap handle yang sama:

```go
db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
	orderRepo := NewOrderRepository(tx)
	itemRepo := NewOrderItemRepository(tx)
	inventoryRepo := NewInventoryRepository(tx)

	return createOrderAtomically(ctx, orderRepo, itemRepo, inventoryRepo, input)
})
```

Ini hanya bentuk konseptual; API coordinator ditentukan setelah workflow nyata
tersedia. Public method service tetap vendor-agnostic, use case menentukan
scope bisnisnya, dan adapter hanya menangani mekanisme begin/commit/rollback.
Caller context harus diteruskan. Error callback, cancellation, atau deadline
harus rollback; panic tidak boleh meninggalkan partial commit; commit error
harus dikembalikan; dan rollback failure tidak boleh diam-diam menggantikan
primary failure di luar semantics library. Model AppError/private cause yang
ada tetap dipakai pada boundary aplikasi.

Saat transaction multi-repository pertama benar-benar dibuat, integration test
wajib membuktikan success commit bersama; kegagalan pada setiap repository,
cancellation, deadline, dan panic tidak meninggalkan partial state; commit
failure terlihat; serta semua repository memakai transaction handle yang sama.
Contract test juga harus menjaga interface service tetap bebas dari tipe GORM.
Tidak ada transaction test spekulatif sebelum boundary tersebut tersedia.

## Kesiapan observability

Application layer tetap context-aware tetapi vendor-neutral. HTTP tracing
middleware memasang SpanContext ke `context.Context`; value tersebut akan
diteruskan oleh handler ke service, repository, dan seluruh statement GORM,
termasuk count/data pagination. Service tidak menerima tracer, span, meter,
atau tipe telemetry lain.

Keempat identity berikut tidak saling menggantikan:

- `request_id`: identity lokal untuk satu inbound HTTP hop; selalu dibuat oleh
  service ini dan tidak diambil dari caller;
- `correlation_id`: metadata aplikasi tervalidasi untuk menghubungkan operasi
  lintas service atau transport;
- `trace_id`: identity distributed trace;
- `span_id`: identity satu operasi di dalam trace.

W3C `traceparent`/`tracestate` tetap terpisah dari header request/correlation.
Trace dan span ID tidak dibuat dari kedua ID tersebut dan tidak disimpan manual
di `requestctx`.

Instrumentation dipasang pada boundary, bukan business code:

- HTTP tracing/metrics: middleware outer dipasang sebelum `RequestContext`; ia
  membungkus identity, access logging, recovery, error rendering, dan handlers;
- DB tracing/metrics di masa depan: satu plugin/instrumented driver pada bootstrap GORM;
- trace-aware logging di masa depan: concrete logger dapat membaca active SpanContext melalui
  `Logger.WithContext(ctx)` tanpa mengubah interface logger atau service;
- HTTP request, worker/message consumer, dan CLI/admin masing-masing memiliki
  execution boundary yang mengelola span lifecycle sendiri. Service tetap tidak
  mengetahui transport pemanggilnya.

Access log menjawab request apa yang terjadi beserta route/status/duration;
causal log menjelaskan penyebab operational failure; trace menunjukkan aliran
latency/failure antar-component; metrics mengukur frekuensi, latency, error,
dan kesehatan. Keempatnya tidak digabung menjadi satu mekanisme. Central error
boundary tetap menentukan safe public response dan causal-log policy; tracing
merekam request failure pada span tanpa mengekspos private cause atau menganggap
setiap 4xx sebagai operational error.

Metric labels harus bounded. Label yang diperbolehkan meliputi normalized
`http_method`, matched `http_route`, `http_status_code`, `error_kind`,
`operation`, dan `component`; `service_name`, `deployment_environment`, atau
`db_system` hanya bila nilainya dikontrol. Jangan memakai `request_id`,
`correlation_id`, `trace_id`, `span_id`, `user_id`, email, username, raw
URL/path, `application_number`, query string, error/exception text, request body,
SQL, atau arbitrary input sebagai metric labels. ID dan arbitrary strings
adalah data log/trace, bukan metric dimensions. Metric HTTP saat ini memakai
`http.server.request.count` dan `http.server.request.duration` dengan method,
matched route (atau bounded `unmatched` fallback), dan status.

Contoh trace yang berguna cukup mengikuti meaningful boundaries, bukan setiap
fungsi:

```text
HTTP POST /orders
`-- optional application CreateOrder span
    |-- DB insert order/items
    `-- outbound inventory request
```

Outbound I/O baru wajib menerima `context.Context` sebagai argumen pertama.
Instrumented HTTP transport dapat meneruskan W3C trace context, sedangkan
correlation ID mengikuti policy aplikasi secara terpisah dan request ID tetap
lokal pada inbound hop tujuan. Belum ada client, broker, cache, atau worker yang
perlu diinstrumentasi sekarang.

Telemetry provider dibuat setelah config/logger dan sebelum DB di composition
root, lalu di-flush dengan timeout saat shutdown sebelum logger disinkronkan.
HTTP middleware tetap berada di boundary luar; CORS mengizinkan `traceparent`
dan `tracestate`, sementara signature handler/service/repository tetap bebas
dari tipe telemetry.

Service ini hanya memiliki domain IAM/RBAC: users, autentikasi dengan refresh
token, roles, permissions, dan tabel relasinya. Domain product/inventory tidak
dimiliki oleh be-rbac.

## Persyaratan

- Go 1.25 atau lebih baru
- MySQL atau MariaDB
- Akses ke module `github.com/dessinyunyun/go-common`

Jika `go-common` masih berupa private repository dan akses GitHub menggunakan
SSH, lakukan konfigurasi sekali pada mesin development:

```bash
go env -w GOPRIVATE=github.com/dessinyunyun/*
git config --global url."git@github.com:".insteadOf "https://github.com/"
```

## Menjalankan secara lokal

Salin konfigurasi contoh terlebih dahulu.

PowerShell:

```powershell
Copy-Item config/example.yaml config/local.yaml
```

Bash:

```bash
cp config/example.yaml config/local.yaml
```

Sesuaikan DSN pada `config/local.yaml`, lalu lakukan tiga langkah eksplisit:

```bash
go mod download
go run ./cmd/admin migrate ./config/local.yaml up
# Opsional, hanya untuk data development:
go run ./cmd/admin seed ./config/local.yaml ./db/seed/init.sql
go run ./cmd -config ./config/local.yaml
```

Server berjalan pada `http://localhost:8080` secara default.

## Endpoint

| Method   | Endpoint            | Kegunaan                                         |
| -------- | ------------------- | ------------------------------------------------ |
| `GET`    | `/`                 | Informasi aplikasi                               |
| `GET`    | `/health`           | Health check                                     |
| `GET`    | `/api/v1/users`     | List, search, filter, sort, dan pagination users |
| `POST`   | `/api/v1/users`     | Membuat user                                     |
| `GET`    | `/api/v1/users/:id` | Detail user                                      |
| `PUT`    | `/api/v1/users/:id` | Memperbarui user                                 |
| `DELETE` | `/api/v1/users/:id` | Soft delete user                                 |

Contoh query list:

```text
GET /api/v1/users?page=1&size=20&query=starter&sortBy=createdAt&sortDir=desc
```

Field sort public `createdAt`, `updatedAt`, dan `fullName` dipetakan ke kolom
database snake_case oleh repository. MySQL/MariaDB menggunakan operator `LIKE`,
bukan `ILIKE`.

## Seed development

Seeder hanya membuat satu record pada tabel `users` dan aman dijalankan ulang:

```text
username: starter
email: starter@example.com
Use the banking iam-seed command to create a local development account.
```

Ganti password tersebut segera. Jangan menjalankan seed development pada
production.

## Konfigurasi

### OIDC Phase A

OIDC Authorization Code + PKCE memakai Redis untuk authorization transaction
dan authorization code yang singkat serta single-use. Runtime membutuhkan
`APP_REDIS_ADDRESS`. Token OIDC ditandatangani RS256 dari private key PEM yang
ditunjuk `APP_OIDC_SIGNING_KEY_FILE`; private key tidak disimpan di repository.
`APP_OIDC_SIGNING_KEY_ID` harus stabil dan cocok dengan key yang dipublikasikan
oleh JWKS. Signing key harus berupa RSA PKCS#1/PKCS#8 minimal 2048 bit. Provision
key dan mount/read permission sebelum memakai endpoint JWKS atau token.

Schema registry client publik dibuat melalui migration `000007_oidc_clients`.
Development seed mendaftarkan Project A sebagai client `project-a` dengan
callback eksak `http://localhost:5174/auth/callback`, access-token audience
`project-a-api`, scope `openid`, dan URI post-logout
`http://localhost:5174/auth/signed-out`. ID token tetap memakai client ID
`project-a` sebagai audience.

Project B didaftarkan sebagai public client `project-b` untuk bukti browser SSO,
dengan callback eksak `http://localhost:5175/auth/callback`, scope `openid`, dan
URI post-logout `http://localhost:5175/auth/signed-out`. ID token memakai audience
`project-b`, sedangkan access token memakai audience `project-b-api`. Access
token tersebut disimpan oleh relying party tetapi belum dipakai karena backend
Project B belum tersedia.

Nexus Inventory didaftarkan sebagai public client `inventory` dengan callback
eksak `http://localhost:5174/auth/callback`, URI post-logout
`http://localhost:5174/auth/signed-out`, access-token audience `inventory-api`,
dan scope `openid`. Semua browser client memakai Authorization Code dengan PKCE
S256; registry tidak menyimpan client secret.

Authorization aplikasi memakai role dan permission yang dimiliki satu OIDC
client, terpisah dari role/permission administrasi IAM lama. Saat authorization
code ditukar, role serta permission aktif milik client tersebut disalin sebagai
snapshot ke access token; ID token tetap hanya membawa identitas. Perubahan atau
pencabutan authorization tidak mengubah token yang sudah terbit. Token tersebut
tetap berlaku sampai kedaluwarsa sesuai access-token TTL yang singkat. Fase ini
tidak melakukan lookup IAM per request maupun token introspection.

### IAM browser session Phase B

Browser SSO memakai opaque session ID dalam cookie HttpOnly dan record session
berumur terbatas di Redis. Cookie tidak berisi JWT atau data user. Default
`SameSite=Lax` memungkinkan cookie ikut pada top-level navigation ke
`/authorize` sambil menahan cross-site POST biasa. Endpoint login/logout session
juga mewajibkan JSON dan `Origin` yang sama persis dengan origin
`iam_frontend_login_url`.

Untuk development HTTP lokal, `browser_session_cookie_secure` sengaja `false`.
Deployment HTTPS production wajib mengubahnya menjadi `true`. Jika frontend IAM
dan issuer benar-benar berada pada site berbeda, gunakan `SameSite=None` hanya
bersama `Secure=true`; default Lax lebih aman untuk deployment same-site.

`POST /api/v1/oidc/session/login` menerima kredensial dan hanya opaque
authorization transaction. Backend memvalidasi transaction, mengautentikasi
user, merotasi session, lalu mengembalikan redirect callback yang diturunkan
dari transaction tersimpan. `POST /api/v1/oidc/session/logout` menghapus session
Redis dan membersihkan cookie. Legacy access/refresh token untuk IAM admin UI
tetap terpisah selama masa transisi.

Discovery juga mempublikasikan `end_session_endpoint` pada `/oidc/logout` untuk
minimal RP-initiated logout. Endpoint memverifikasi `id_token_hint` RS256
(trusted `kid`, signature, issuer, subject, single client audience, expiry, dan
`token_use=id`), mengikat subject tersebut ke browser session yang masih aktif,
lalu menerima `post_logout_redirect_uri` hanya bila sama persis
dengan URI milik client tersebut di registry. Setelah validasi berhasil,
endpoint menghapus browser session IAM dari Redis, membersihkan cookie dengan
atribut yang sama, dan kembali ke URI terdaftar. Operasi ini idempotent bila
session sudah tidak ada.

Logout ini tidak mencoba mengakses storage origin RP lain dan bukan Single
Logout: session lokal Project A, Project B, atau RP lain yang sudah diterbitkan
tetap hidup sampai masing-masing RP membersihkannya. Authorization transaction,
authorization code, serta logout token legacy juga tidak disentuh.

Environment variable berikut dapat mengganti konfigurasi YAML:

```text
APP_DSN
APP_PORT
APP_NAME
APP_REDIS_ADDRESS
APP_REDIS_USERNAME
APP_REDIS_PASSWORD
APP_OIDC_ISSUER
APP_OIDC_IAM_LOGIN_URL
APP_OIDC_SIGNING_KEY_FILE
APP_OIDC_SIGNING_KEY_ID
DB_USER
DB_PASSWORD
DB_HOST
DB_NAME
```

Jika `APP_DSN` tidak tersedia, aplikasi membentuk DSN MySQL dari variabel
`DB_*`. Pada batas pembukaan koneksi, API server dan admin CLI menormalisasi DSN
dengan konfigurasi driver `parseTime=true` dan lokasi UTC, serta menetapkan
`time_zone='+00:00'` pada setiap session MySQL. Dengan demikian pembacaan,
penulisan, dan konversi kolom `TIMESTAMP` tidak mengikuti timezone mesin atau
server database. Admin CLI mengaktifkan multi-statements secara eksplisit untuk
versioned migration yang memiliki beberapa statement dan untuk SQL seeder;
operator tidak perlu menambahkannya sendiri ke DSN admin.

## Perintah database

```bash
# Jalankan semua migration yang belum diterapkan
go run ./cmd/admin migrate ./config/local.yaml up

# Rollback satu migration (destructive/operator action)
go run ./cmd/admin migrate ./config/local.yaml down

# Jalankan beberapa step
go run ./cmd/admin migrate ./config/local.yaml up 1
go run ./cmd/admin migrate ./config/local.yaml down 1

# Hapus seluruh schema yang dikelola migration (break-glass)
go run ./cmd/admin migrate ./config/local.yaml drop

# Ubah metadata versi setelah operator mendiagnosis dirty state (break-glass)
go run ./cmd/admin migrate ./config/local.yaml force 1

# Seed development IAM/RBAC
go run ./cmd/admin seed ./config/local.yaml ./db/seed/init.sql
```

Perintah yang sama tersedia melalui `make migrate`, `make migrate-down`,
`make seed`, dan target lain pada `Makefile`.

Migration yang gagal atau berada pada dirty state dikembalikan sebagai error;
startup server tidak memanggil `force` atau mencoba memperbaikinya. `down`,
`drop`, dan `force` bukan bagian happy path deployment. Jalankan hanya sebagai
tindakan operator dengan versi target yang telah diverifikasi, backup yang
sesuai, dan rencana pemulihan. Seed development juga tidak pernah dijalankan
otomatis dan tidak boleh digunakan di production.

## Docker Compose

```bash
cp sample.env .env
docker compose build --ssh default
docker compose up -d mysql

# One-shot migration service; tidak ikut berjalan pada `docker compose up`:
docker compose --profile admin run --rm migrate

# Opsional, hanya untuk data development:
docker compose --profile admin run --rm seed

docker compose up -d server
```

Build menggunakan SSH forwarding untuk mengambil private module `go-common`;
private key tidak disalin ke image. `docker compose up` tidak mengubah schema
dan tidak menjalankan seed. Entrypoint menerima command eksplisit seperti
`./bin/admin ...` untuk admin run satu kali; tanpa command override, entrypoint
hanya menjalankan server.

## Production deployment

Jalankan admin binary dari release artifact yang sama, dengan working directory
yang berisi `db/migration`, sebagai satu deployment step. Mulai atau roll
replica hanya setelah command tersebut berhasil:

```text
deployment migration identity: ./bin/admin migrate <production-config> up
                               -> exit 0
deployment runtime identity:   rollout application replicas
```

Jangan menaruh command migration di entrypoint setiap replica. Advisory lock
MySQL dari migration library tetap berguna sebagai perlindungan defensif, tetapi
bukan pengganti satu deployment owner.

## Workflow integration test database

Gunakan MySQL instance yang memang disiapkan untuk test destruktif. Test membuat
database acak sendiri, menjalankan production migration SQL, memeriksa schema,
lalu menghapus database tersebut:

```bash
TEST_MYSQL_DSN="<test-admin-dsn>" \
  go test ./cmd/admin -run TestMySQLProductionMigrationContract -count=1
```

Identity pada DSN harus memiliki hak `CREATE/DROP DATABASE` dan hak schema pada
database baru. Dengan alur ini, test memakai versioned SQL yang sama dengan
production, bukan `AutoMigrate` atau schema khusus test. Jika
`TEST_MYSQL_DSN` tidak tersedia, test live-MySQL dilewati dan hasil tersebut
tidak dianggap sebagai verifikasi migration terhadap database nyata.

## Struktur utama

```text
cmd/                    server dan database administration CLI
config/                 loader serta contoh konfigurasi
db/migration/           migration schema IAM/RBAC
db/seed/                seed development IAM/RBAC
pkg/adapter/router/     deklarasi route Fiber
pkg/adapter/presenter/  response DTO
pkg/entity/             input, filter, dan internal DTO
pkg/model/              model GORM
pkg/module/             module auth, user, role, dan permission
```

Untuk menambah module baru, ikuti pola module IAM yang ada: domain rules berada di service,
query database berada di repository, handler hanya menangani transport, dan
route serta dependency dirangkai pada `cmd/server/route.go`.

## Pemeriksaan kualitas

```bash
gofmt -w ./cmd ./config ./pkg
go vet ./...
go test ./...
go build ./...
```

Atau jalankan `make verify` pada environment yang menyediakan GNU Make.
