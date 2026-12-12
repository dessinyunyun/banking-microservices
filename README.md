# banking-microservices

Monorepo Go dan React untuk pengembangan microservices. Service A mengelola Item, Service B mengelola Note. Keduanya melayani HTTP dan gRPC. Frontend mengakses satu API Gateway melalui REST dan login melalui IAM.

## Mulai dari sini

Buka **[urutan dokumentasi](docs/README.md)**. Untuk instalasi baru, ikuti [01 · Laptop utama](docs/01-laptop-utama.md) sampai [05 · Login pertama](docs/05-first-run.md) dan [06 · Akun seed](docs/06-iam.md#ambil-password-awal). Jika sudah pernah menjalankan proyek, gunakan [07 · Kembali bekerja setelah jeda](docs/07-remote-development.md).

Jika kedua laptop sudah siap, jalankan satu perintah berikut dari **root proyek laptop utama**, folder yang berisi `dev.ps1`. Docker berjalan di laptop kedua.

| Kebutuhan | Perintah PowerShell |
| --- | --- |
| Buka aplikasi yang terpasang di server | `.\dev.ps1 start` |
| Kembangkan frontend dengan Vite | `.\dev.ps1 start frontend` |
| Kembangkan Service A dengan gateway lokal | `.\dev.ps1 start example-service-a` |
| Periksa kondisi server | `.\dev.ps1 status` |

Pilih satu sesi `start` dan biarkan terminal terbuka. Buka [aplikasi utama](http://iam.localhost:5174/items) atau [administrasi IAM](http://iam.localhost:5173/signin). Tekan Ctrl+C untuk menutup sesi. Lihat [kombinasi service dan akun](docs/07-remote-development.md) serta [indeks dokumentasi](docs/README.md).

Untuk menambah fitur, ikuti [11 · Modul atau endpoint](docs/11-adding-module.md). Untuk komponen dengan database dan rilis tersendiri, ikuti [12 · Service baru](docs/12-adding-service.md).

## Deploy manual ke laptop kedua

**Push dan merge ke `main` tidak langsung memperbarui server.** Saat siap, jalankan `.\dev.ps1 deploy` di laptop utama. Anda boleh memakai terminal kedua selagi sesi development berjalan.

```powershell
.\dev.ps1 check
.\dev.ps1 deploy
.\dev.ps1 status
```

`check` bersifat opsional. `deploy` membandingkan versi sekali lalu mengirim perubahan dari GitHub `main` melalui SSH. Jika versinya sama, proses selesai tanpa mengunduh source atau me-restart container. Tidak ada polling berkala. [Panduan deploy](docs/08-deploy-manual.md) menjelaskan pemilihan service, migrasi dan pemulihan.

Untuk instalasi satu mesin, gunakan [panduan Docker lokal](docs/13-docker-local.md).

## Stack dan struktur

Go 1.26.1, Fiber v3, GORM, MySQL 8.4, golang-migrate, Redis, Kafka opsional, gRPC, protobuf, Buf dan gRPC-Gateway. Kedua UI menggunakan React, TypeScript, Vite dan Tailwind. Versi dependency mengikuti `go.mod` dan lockfile masing-masing aplikasi.

```text
banking-microservices/
├── api-gateway/           # HTTP dan gRPC upstream
├── services/              # example-service-a dan example-service-b
├── contracts/             # proto, Go, OpenAPI dan konfigurasi Buf
├── frontend/              # UI utama
├── infrastructure/
│   ├── iam/               # be-iam, fe-iam, konfigurasi dan seed
│   ├── server/            # inventaris, build, penerimaan Git dan deploy
│   └── mysql/             # inisialisasi database bisnis
├── scripts/               # development native dan transfer Git
├── docs/
├── dev.ps1                # perintah dari laptop utama
├── go.work
├── compose.yaml           # konfigurasi dasar dan Docker lokal
└── compose.server.yaml    # konfigurasi khusus laptop kedua
```

Setiap service memiliki module, database, kredensial, migrasi dan image sendiri. Lihat [arsitektur](docs/09-architecture.md) serta [inventaris port dan dependensi](docs/10-service-inventory.md).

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

Untuk database development gunakan `.\dev.ps1 migrate-dev example-service-a example-service-b`. Migrasi server utama mengikuti [prosedur rilis](docs/08-deploy-manual.md#migrasi-dan-kegagalan). Pada instalasi Docker lokal, inisialisasi user dan database hanya berlaku untuk volume baru. Mengganti password di `.env` tidak merotasi kredensial yang sudah tersimpan.

## Go modules, protobuf, dan pengembangan

`go.work` memudahkan editor/development. Gateway dan kedua service juga mempunyai `replace` **relatif dalam monorepo** menuju contracts; karena module belum dipublikasikan, `v0.0.0` hanya penanda lokal. Ini sengaja terdokumentasi, tidak mengarah ke checkout go-common. Docker menyalin contracts pada posisi relatif yang sama dan membangun dengan `GOWORK=off`. Service dapat dibangun sendiri dari direktori module dalam checkout monorepo; menyalin direktori Note saja memerlukan contracts atau versi contracts terpublikasi. Tidak ada dependency antarbusiness service.

Untuk mengubah kontrak, jalankan langkah berikut dari root di shell dengan GNU Make. Bagian `cd frontend` hanya untuk instalasi dependency UI sebelum kompilasi gabungan.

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

### Konfigurasi transport

`APP_HTTP_ENABLED` dan `APP_GRPC_ENABLED` memilih transport pada service A dan B. Setidaknya satu harus aktif. Setiap transport hanya melayani operasi yang didaftarkan kepadanya. Gateway menggunakan `APP_ITEM_HTTP_URL`, `APP_ITEM_GRPC_ADDRESS`, `APP_NOTE_HTTP_URL` dan `APP_NOTE_GRPC_ADDRESS`. Perintah `dev.ps1 start` memilih upstream sesuai kombinasi service native dan remote.

## Batas verifikasi

Lingkungan ini ditujukan untuk development. [Catatan verifikasi](docs/14-remote-verification.md) memisahkan hasil pengujian aktual dari batas pengujian. Lihat juga [roadmap](docs/16-roadmap.md).

## Asal source

Backend dan UI IAM dilacak langsung di monorepo. Kedua lisensi MIT dipertahankan. `go-common` tetap menjadi dependency eksternal berversi. Tabel ini menunjukkan revisi asal sebelum adaptasi.

| Repository | Commit yang digunakan | Pemakaian |
| --- | --- | --- |
| [be-starter](https://github.com/dessinyunyun/be-starter) | `dd271c9a29b029508bec114cebad3c1fd398a324` | Composition root, configuration, verifier, admin, Fiber, GORM, telemetry |
| [fe-starter](https://github.com/dessinyunyun/fe-starter) | `4763dc248c5c69768701b767ed90526f473fe90e` | React app, OIDC, session, API client, authorization, TailAdmin |
| [IAM](https://github.com/dessinyunyun/dessinyunyun-be-starter-rbac-auth) | `899b23bfd149c8e1e0697faa8cb55f4bf920a97d` | Backend di `infrastructure/iam/be-iam` |
| [go-common](https://github.com/dessinyunyun/go-common) | `1d78b73fda420af3c8447be4b87ebe72531b85b2` | Module version `v0.7.5-0.20260919163002-1d78b73fda42` |
| [IAM login UI](https://github.com/dessinyunyun/fe-rbac) | `fa1abab24096f7b99885bfc9aea9832941783cd2` | UI di `infrastructure/iam/fe-iam` |

Lihat [catatan peninjauan source](docs/15-source-review.md) untuk keputusan adaptasi.
