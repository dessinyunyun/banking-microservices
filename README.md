# banking-microservices

Fondasi microservices Go yang dapat dikembangkan secara mandiri. Contoh **Service A (Item)** dan **Service B (Note)** menjalankan HTTP dan gRPC dalam satu proses, serta menunjukkan pola starter yang sama tanpa fitur bisnis perbankan. Frontend mengakses keduanya melalui REST di satu API Gateway.

Implementasi ini diturunkan dari source milik Anda, bukan template baru. Ini fondasi berorientasi operasional, **belum divalidasi untuk produksi**. Pengujian otomatis dan fitur distributed system lanjutan di luar scope.

## Memperbarui laptop kedua

Setelah push atau merge ke `main`, jalankan `.\dev.ps1 check` dari root untuk membandingkan versi. Saat siap, jalankan `.\dev.ps1 deploy`. Perintah bekerja satu kali dan hanya membangun aplikasi terdampak. Lihat [panduan deploy manual](docs/ci-cd.md).

## Referensi yang digunakan

Untuk dua laptop, ikuti [panduan development native](docs/remote-development.md). Lihat [setup server](docs/server.md), [CI/CD](docs/ci-cd.md), dan [inventory](docs/service-inventory.md). Jalur Docker lokal tetap tersedia sebagai alternatif.

[Catatan verifikasi awal](docs/remote-verification.md) memuat hasil uji kedua laptop dan batas pengujian deployment.

Source kedua aplikasi IAM berada langsung di monorepo, dalam 'infrastructure/iam/be-iam' dan 'infrastructure/iam/fe-iam'. Tabel berikut mencatat revisi asal sebelum adaptasi. Kedua lisensi MIT dipertahankan. go-common tetap dependency eksternal berversi.

| Repository | Commit yang digunakan | Pemakaian |
| --- | --- | --- |
| [be-starter](https://github.com/dessinyunyun/be-starter) | `dd271c9a29b029508bec114cebad3c1fd398a324` | Composition root, configuration, verifier, admin, Fiber, GORM, telemetry |
| [fe-starter](https://github.com/dessinyunyun/fe-starter) | `4763dc248c5c69768701b767ed90526f473fe90e` | React app, OIDC, session, API client, authorization, TailAdmin |
| [IAM](https://github.com/dessinyunyun/dessinyunyun-be-starter-rbac-auth) | `899b23bfd149c8e1e0697faa8cb55f4bf920a97d` | Backend di `infrastructure/iam/be-iam` |
| [go-common](https://github.com/dessinyunyun/go-common) | `1d78b73fda420af3c8447be4b87ebe72531b85b2` | Module version `v0.7.5-0.20260919163002-1d78b73fda42` |
| [IAM login UI](https://github.com/dessinyunyun/fe-rbac) | `fa1abab24096f7b99885bfc9aea9832941783cd2` | UI di `infrastructure/iam/fe-iam` |

Lihat [riwayat peninjauan source](docs/source-review.md) untuk konteks awal. Snapshot assessment di docs menggambarkan kondisi sebelum implementasi remote.

## Stack dan struktur

Go toolchain 1.26.1 untuk workspace/build; Fiber v3.4.0, GORM v1.30.3, driver MySQL v1.6.0, go-common/Zap, YAML + environment overrides, golang-migrate v4.19.1 (diselaraskan dengan IAM untuk kompatibilitas workspace). gRPC v1.83.0, protobuf v1.36.11, gRPC-Gateway v2.29.0, Buf v1.50.0. React 19, TypeScript, Vite 6, Tailwind, Axios, React Router mengikuti lockfile frontend. Infrastruktur: MySQL 8.4, Redis 7.4, Kafka 3.9.1 KRaft opsional.

```text
banking-microservices/
├── api-gateway/                 # net/http, reverse proxy, generated gateway
├── services/
│   ├── example-service-a/       # Item: HTTP + gRPC, one process
│   └── example-service-b/       # Note: HTTP + gRPC, one process
├── contracts/                  # proto, gen/go, gen/openapi, Buf, go.mod
├── frontend/                   # fe-starter + modules/items, modules/notes
├── infrastructure/
│   ├── iam/                    # build adapters, config template, registration SQL
│   └── mysql/                  # database/user initialization
├── scripts/setup.py            # local config only, not a scaffolding generator
├── docs/
├── go.work
├── compose.yaml                # optional Kafka profile
├── Makefile
└── AGENTS.md
```

Batas service mengikuti tanggung jawab bisnis dan kepemilikan data, bukan protokol. Gateway tidak memiliki database atau business service. Kedua service memiliki lifecycle, module, config, migration, kredensial, dan image masing-masing. Tidak ada module common baru, generic repository, atau duplikasi endpoint. Lihat [diagram dan keputusan arsitektur](docs/architecture.md).

## Development harian dengan dua laptop

Mulai dari [setup laptop utama](docs/remote-development.md). Setelah setup, jalankan `.\dev.ps1 start` dari root, lalu buka [aplikasi](http://iam.localhost:5174/items). Pilih `.\dev.ps1 start frontend` untuk Vite atau `.\dev.ps1 start example-service-a` untuk Service A dan gateway native. Tutup sesi sebelumnya dengan Ctrl+C.

## Alternatif satu laptop dengan Docker

Ikuti [panduan Docker lokal](docs/first-run.md) untuk langkah Compose, registrasi OIDC, seed dan login.

Prasyarat: Docker Desktop Linux engine aktif, Compose dengan BuildKit/additional contexts, Git SSH yang bisa membaca repository privat, verified GitHub `known_hosts`, Python 3, OpenSSL, GNU Make dan shell `sh`. Untuk Go/frontend langsung: Go 1.26.1 dan Node 22+. Di Windows gunakan Git Bash untuk Make; `python scripts/setup.py` dan `docker compose ...` juga dapat dijalankan dari PowerShell.

1. Clone monorepo sekali. Kedua direktori IAM sudah disertakan. Untuk jalur Docker lokal, gunakan nilai IAM_SOURCE dan IAM_FRONTEND_SOURCE bawaan.

2. Pastikan `iam.localhost` mengarah ke `127.0.0.1` di host. Browser modern biasanya mengenali `.localhost`; bila resolver OS tidak mengenalinya, tambahkan `127.0.0.1 iam.localhost` ke hosts file. Di Windows file tersebut berada di `C:/Windows/System32/drivers/etc/hosts`. Di container, Docker DNS menyediakan alias yang sama untuk IAM.
3. Jalankan setup. Tidak ada file existing yang ditimpa, database yang diubah, atau secret yang dicetak.

```sh
make setup
# Review path IAM_SOURCE, IAM_FRONTEND_SOURCE, SSH_KNOWN_HOSTS in .env.
# Ensure your SSH agent has the existing GitHub key loaded.
docker compose --profile kafka config --quiet
make build
make infra-up
make iam-migrate
make iam-register
make iam-seed
make migrate-up
make up
```

`make build` meneruskan SSH agent melalui BuildKit SSH mount, dan verified known_hosts melalui secret mount. Private key Git tidak disalin ke image. RSA signing key IAM dan konfigurasi legacy secret hanya di-mount saat runtime. Jika Docker Desktop tidak dapat meneruskan agent Windows, jalankan build dari Git Bash/WSL dengan SSH agent yang kompatibel; jangan menaruh token dalam Dockerfile atau build argument.

URL browser:

| Fungsi | URL |
| --- | --- |
| Frontend | `http://iam.localhost:5174` |
| IAM login UI | `http://iam.localhost:5173/signin` |
| IAM discovery | `http://iam.localhost:8081/.well-known/openid-configuration` |
| Gateway health | `http://localhost:8080/health` |
| Public API | `http://localhost:8080/api/v1` |

Gunakan hostname frontend tersebut, karena callback OIDC didaftarkan secara exact. Login UI dan IAM memakai host yang sama agar browser session cookie SameSite=Lax tidak menjadi third-party cookie. Aplikasi tetap memakai Authorization Code + S256 PKCE tanpa client secret atau refresh grant baru. Seed membuat user `superadmin` dengan role IAM `super_admin` dan role aplikasi `example_editor`; password awal ada di file lokal `.secrets/iam-seed-admin-password`. Role `example_viewer` tersedia untuk akses baca. Akun existing tidak direset. Baca [panduan IAM](docs/iam.md) untuk detail user dan role.

```sh
make logs
make ps
make down                 # does not delete volumes
make kafka-up             # optional infrastructure only
```

## Endpoint contoh

Semua endpoint bisnis memerlukan **OIDC access token** dengan audience `banking-api`. Token legacy `/auth/login` dan ID token OIDC bukan access token untuk service ini.

| HTTP publik | Transport downstream | Permission |
| --- | --- | --- |
| `GET /api/v1/items?page=1&size=20` | Fiber REST | `item:read` |
| `GET /api/v1/items/{id}` | `ItemService.GetItem` | `item:read` |
| `POST /api/v1/items` | Fiber REST | `item:create` |
| `GET /api/v1/notes?page=1&size=20` | `NoteService.ListNotes` | `note:read` |
| `GET /api/v1/notes/{id}` | `NoteService.GetNote` | `note:read` |
| `POST /api/v1/notes` | Fiber REST | `note:create` |

Body create Item: `{"name":"First item","description":"Example"}`. Body create Note: `{"title":"First note","content":"Example"}`. Nama/judul maksimal 150 karakter, deskripsi/content maksimal 1000. ID berupa UUID. Pagination dimulai dari 1; default 20, maksimal 100. REST juga mempertahankan kemampuan search/sort terbatas dari go-common; kontrak Note sengaja hanya page/size.

Respons menggunakan `code`, `message`, `data`, `timestamp`; field resource memakai camelCase seperti starter (`createdAt`, `updatedAt`). GET 200, POST 201, malformed input 400, authentication 401, permission 403, missing record 404, timeout 504. Respons 204 tidak dibungkus body. REST proxy mempertahankan method, query, body, status, dan respons downstream; hop-by-hop headers ditangani reverse proxy standar.

Note memakai protobuf JSON: `totalElements` bertipe string karena protobuf int64. `modules/notes/service.ts` menormalisasinya ke number untuk komponen pagination. Timestamp protobuf adalah RFC3339 UTC. Envelope hanya ditambahkan di gateway; native gRPC menerima protobuf asli. OpenAPI hasil generator menggambarkan protobuf JSON asli, belum envelope gateway, dan hanya memuat operasi gRPC. POST Item/Note menggunakan HTTP native dengan status 201.

## Konfigurasi dan database

YAML selalu dibaca, kemudian environment override diterapkan. Secret tidak disimpan dalam YAML yang dilacak Git. `APP_DSN` wajib diberikan ke business service; alternatifnya isi config/local.yaml atau `DB_USER`, `DB_PASSWORD`, `DB_HOST`, `DB_NAME`. `.env` Compose tidak otomatis dimuat oleh binary Go.

| Setting | Fungsi |
| --- | --- |
| `APP_HTTP_ADDRESS` | Listen address HTTP service (`APP_PORT` legacy tetap diterima); gateway memakai APP_PORT |
| `APP_GRPC_ADDRESS` | Listen address gRPC pada masing-masing service |
| `APP_RESOURCE_SERVER_ISSUER` | Issuer exact; default `http://iam.localhost:8081` |
| `APP_RESOURCE_SERVER_AUDIENCE` | Default `banking-api` |
| `APP_ITEM_HTTP_URL`, `APP_NOTE_HTTP_URL` | HTTP upstream per aplikasi pada gateway |
| `APP_ALLOWED_ORIGINS` | CORS gateway, comma-separated |
| `APP_REQUEST_TIMEOUT_SECONDS` | Deadline gateway 1–120 detik; default 10 |
| `APP_TELEMETRY_ENABLED` | Export OTLP, default false untuk aplikasi baru |
| `APP_TELEMETRY_SERVICE_NAME`, `APP_OTLP_ENDPOINT` | Identitas exporter dan endpoint |

Satu MySQL bisnis melayani `example_rest_db`/`rest_user` dan `example_grpc_db`/`grpc_user`. Grant hanya pada database masing-masing. IAM memakai MySQL/volume sendiri dengan `iam_user`. Admin migration lokal memakai credential pemilik service; pemisahan user runtime dan DDL menjadi hardening berikutnya. Connection pool bisnis: maksimum 20 open, 5 idle, umur 30 menit. DSN menormalisasi waktu/session MySQL ke UTC. Tidak ada AutoMigrate atau migration otomatis saat server start.

```sh
make migrate-up
make seed SERVICE=example-service-a       # optional
make seed SERVICE=example-service-b       # optional
make migrate-down SERVICE=example-service-a  # explicit, destructive one-step rollback
```

Init database/user hanya berjalan pada **volume baru**. Mengubah password `.env` tidak merotasi user dalam volume yang sudah ada. Lakukan perubahan kredensial secara eksplisit; jangan menghapus volume untuk menyelesaikan ketidaksesuaian config.

## Go modules, protobuf, dan pengembangan

`go.work` memudahkan editor/development. Gateway dan kedua service juga mempunyai `replace` **relatif dalam monorepo** menuju contracts; karena module belum dipublikasikan, `v0.0.0` hanya penanda lokal. Ini sengaja terdokumentasi, tidak mengarah ke checkout go-common. Docker menyalin contracts pada posisi relatif yang sama dan membangun dengan `GOWORK=off`. Service dapat dibangun sendiri dari direktori module dalam checkout monorepo; menyalin direktori Note saja memerlukan contracts atau versi contracts terpublikasi. Tidak ada dependency antarbusiness service.

```sh
make tools
make proto-lint
make proto-generate
cd frontend
npm ci
cd ..
make compile
```

Buf dependency dikunci di `contracts/buf.lock`, generator lokal dipin melalui `make tools`, dan semua hasil generation dilacak Git. Untuk mengubah dependency protobuf secara sengaja: `cd contracts && buf dep update`, review lockfile, lalu generate. Jangan mengedit `*.pb.go`, `*.pb.gw.go`, atau Swagger hasil generator.

Panduan: [menambah microservice hybrid](docs/adding-service.md), [menambah module dan transport](docs/adding-module.md), [arsitektur](docs/architecture.md).

## Status verifikasi dan batasan

- Berhasil: dependency resolution, `go build ./...` dengan `GOWORK=off` pada empat module, build gabungan dengan workspace aktif, `buf format`, `buf lint`, `buf generate`, build TypeScript/Vite, dan validasi Compose dengan profil Kafka. Compatibility adjustment: migrate v4.19.1 menghindari benturan genproto lama saat workspace aktif.
- Verifikasi tambahan: image IAM dan frontend IAM berhasil dibangun; seed admin berhasil dijalankan pada database lokal dan diulang tanpa mereset akun existing. CSS Tailwind frontend IAM berhasil disajikan.
- Belum diverifikasi: unit/integration/e2e/load test, migrasi dari database kosong, login browser lengkap, operasi bisnis melalui service yang hidup, atau Kafka runtime.
- Tiga warning CSS minifier berasal dari stylesheet TailAdmin yang diwarisi (`:is()` kosong). Build frontend tetap selesai.
- IAM revision ini selalu membuat exporter tracing/metrics dan belum memiliki switch untuk menonaktifkannya. Tanpa collector dapat muncul error export/shutdown telemetry. Source IAM sengaja tidak diubah; collector tidak ditambahkan di scope ini.
- Compose untuk development: HTTP dan gRPC internal tanpa TLS, Kafka satu broker, UI memakai Vite dev server. Port host hanya bind loopback. Health adalah liveness, bukan jaminan schema/dependency siap.
- Deadline REST diterapkan juga secara lokal pada service. Fiber tidak otomatis menjamin propagasi disconnect browser melalui context; gRPC meneruskan deadline/cancellation RPC secara native.
- Revocation access token mengikuti TTL IAM/JWKS cache; perubahan role tidak langsung mengubah token yang sudah diterbitkan. Bukan implementasi logout lintas semua relying party.
- Tidak ada claim production-ready atau runtime verification yang belum dilakukan.

Tahap selanjutnya hanya ketika diminta: [roadmap](docs/roadmap.md).


## Konfigurasi hybrid dan perubahan nama

Kedua service menggunakan konfigurasi identik berikut. Hanya komponen enabled yang diinisialisasi dan dilayani:

```yaml
server:
  http:
    enabled: true
    address: ":8080"
  grpc:
    enabled: true
    address: ":50051"
```

HTTP saja: `APP_HTTP_ENABLED=true APP_GRPC_ENABLED=false`. gRPC saja: kebalikannya. Keduanya: kedua flag true (default). Kedua flag false ditolak. Address harus host:port dengan port 1–65535 dan tidak boleh sama ketika keduanya aktif. Mode satu transport hanya menyediakan operasi yang memang didaftarkan pada transport itu; tidak memindahkan operasi secara otomatis.

Gateway memakai empat setting: `APP_ITEM_HTTP_URL`, `APP_ITEM_GRPC_ADDRESS`, `APP_NOTE_HTTP_URL`, `APP_NOTE_GRPC_ADDRESS`. Compose mengarahkannya ke service-a/b pada 8080/50051. Untuk dua aplikasi di host yang sama, gunakan HTTP A :8082, gRPC A :50051, HTTP B :8083, gRPC B :50052 sesuai config gateway lokal.

Direktori/module/hostname lama diganti menjadi example-service-a dan example-service-b. Nama database example_rest_db/example_grpc_db, user, migration dan volume tetap. File config/local.yaml existing tidak ditimpa: migrasikan bagian server/grpc lama ke server.http/server.grpc di atas, sambil mempertahankan DSN/secret Anda. Config gateway lokal yang dibuat sendiri juga perlu empat upstream baru. `make setup` tetap tidak menimpa konfigurasi existing.

RPC internal CreateNote dihapus sesuai perpindahan operasi ke HTTP; GetItem ditambahkan. Native downstream Item HTTP GET-by-ID tidak lagi terdaftar. Semua path publik gateway dan kebutuhan frontend tetap. Klien gRPC internal lama harus diregenerasi; frontend tidak membutuhkan perubahan.

Untuk container lama yang masih berjalan, hentikan hanya service dengan nama lama sebelum menjalankan Compose baru. Jangan gunakan down -v atau mereset database. Refactor tidak menjalankan perubahan container/database secara otomatis.
