# 09 · Arsitektur

Browser memanggil satu API Gateway untuk data bisnis. Gateway meneruskan operasi ke Service A untuk Item dan Service B untuk Note. Keduanya mendukung HTTP dan gRPC. Nama database lama tetap dipakai untuk menjaga data yang sudah ada.

| Saat menelusuri kode | Mulai di |
| --- | --- |
| URL publik dan pemilihan transport | [`api-gateway/pkg/adapter/gateway/gateway.go`](../api-gateway/pkg/adapter/gateway/gateway.go) |
| Kontrak RPC dan pemetaan ke HTTP | [`item.proto`](../contracts/proto/example/v1/item.proto) dan [`note.proto`](../contracts/proto/example/v1/note.proto) |
| Dependency di dalam proses Go | [`server.go` untuk A](../services/example-service-a/cmd/server/server.go) dan [`server.go` untuk B](../services/example-service-b/cmd/server/server.go) |
| Alamat upstream dan port pada tiap mode | [Inventaris service](10-service-inventory.md) |

## Komponen dan alur data

```mermaid
flowchart LR
    Browser[React frontend] -->|REST| Gateway[API Gateway net/http]
    Gateway -->|HTTP list/create + gRPC get| Item[Service A: HTTP + gRPC - Item]
    Gateway -->|HTTP create + gRPC list/get| Note[Service B: HTTP + gRPC - Note]
    Item --> RestDB[(example_rest_db)]
    Note --> GrpcDB[(example_grpc_db)]
    Browser -->|OIDC PKCE| IAM[IAM backend]
    Login[IAM frontend] --> IAM
    IAM --> IAMDB[(IAM MySQL)]
    IAM --> Redis[(Redis sessions)]
    Gateway -. Discovery / JWKS cache .-> IAM
    Item -. Discovery / JWKS cache .-> IAM
    Note -. Discovery / JWKS cache .-> IAM
    Kafka[Kafka KRaft optional - no business consumers]
```

## Alur HTTP untuk daftar Item

Gateway memeriksa token dan memakai `ReverseProxy` untuk meneruskan request. Service memeriksa kembali token dan izin operasi. Identitas berasal dari token terverifikasi.

```mermaid
sequenceDiagram
    participant UI as React
    participant GW as Gateway
    participant REST as Item Fiber
    participant DB as example_rest_db
    UI->>GW: GET /api/v1/items + Bearer
    GW->>GW: Verify token, correlation, deadline
    GW->>REST: Original method/query/body + token
    REST->>REST: Verify token + item:read
    REST->>DB: Handler → Service → Repository.WithContext
    DB-->>REST: Item page
    REST-->>GW: go-common envelope + HTTP status
    GW-->>UI: Preserve body/status
```

## Alur gRPC untuk detail Note

Handler hasil generator gRPC-Gateway memetakan HTTP annotation ke gRPC client, memakai satu connection long-lived per aplikasi. Hanya header Authorization yang secara khusus diteruskan runtime, ditambah metadata yang dipilih server (`x-correlation-id`, W3C trace context). Header Grpc-Metadata, user/role/permission palsu, dan Grpc-Timeout caller tidak dipercaya.

```mermaid
sequenceDiagram
    participant UI as React
    participant GW as Gateway
    participant RPC as Note gRPC
    participant DB as example_grpc_db
    UI->>GW: GET /api/v1/notes/id + Bearer
    GW->>GW: Authentication + generated binding
    GW->>RPC: GetNote protobuf + token + deadline
    RPC->>RPC: Interceptor verifies note:read
    RPC->>DB: Handler → Service → Repository.WithContext
    DB-->>RPC: Entity Note
    RPC-->>GW: Generated GetNoteResponse
    GW-->>UI: HTTP 200 + go-common envelope
```

## Pembagian tanggung jawab dalam modul

Handler memvalidasi request dan mengubah format input serta output. Service menerapkan aturan bisnis dan mengubah error teknis menjadi error aplikasi. Repository mengakses GORM, memetakan model ke entity dan mengelola transaksi lokal. Interface service memakai `context.Context` serta tipe aplikasi.

```mermaid
flowchart LR
    HTTP[HTTP handler - when needed] --> Service[Service + entity + context.Context]
    GRPC[gRPC handler - when needed] --> Service
    Future[Future event handler - not implemented] -.-> Service
    Service --> Repo[Repository interface]
    Repo --> GORM[GORM repository]
    GORM --> DB[(Owned database)]
```

A dan B mengaktifkan HTTP dan gRPC secara default. Keduanya memakai instance service dan repository yang sama per modul, dengan satu handler native untuk setiap operasi. Belum ada handler event atau panggilan bisnis antarkedua service. Lihat [langkah penambahan modul](11-adding-module.md).

## Login dan pemeriksaan access token

[Konfigurasi IAM](06-iam.md#referensi-integrasi-oidc) menentukan client, callback, issuer dan audience yang diharapkan.

```mermaid
sequenceDiagram
    participant RP as Frontend
    participant UI as IAM login UI
    participant IAM as Existing IAM
    participant API as Gateway / Service
    RP->>IAM: Discovery + authorize (state, nonce, S256)
    IAM-->>UI: Redirect login transaction when required
    UI->>IAM: Browser session login with credentials
    IAM-->>RP: Exact registered callback + code
    RP->>IAM: Token exchange with code_verifier
    IAM-->>RP: RS256 ID token + access token
    RP->>RP: Validate ID token and restore session
    RP->>API: Bearer access token
    API->>IAM: Discovery/JWKS on cache miss
    API->>API: Verify signature, issuer, audience, expiry, permission
```

## Kepemilikan database

```mermaid
flowchart TB
    Rest[Service A + rest_user] --> R[(example_rest_db)]
    Grpc[Service B + grpc_user] --> G[(example_grpc_db)]
    IAM[IAM process + iam_user] --> I[(iam database)]
    subgraph BusinessMySQL[One business MySQL server]
        R
        G
    end
    subgraph IAMMySQL[Independent IAM MySQL server]
        I
    end
```

Setiap akun dibatasi ke database pemilik. Masing-masing service menjalankan migrasi melalui binary admin terpisah. Hindari foreign key, query dan model persistence lintas service. Pada [mode native](07-remote-development.md#akun-dan-isolasi) akun development memakai schema `_dev` secara default.

## Networking dan observability

Di jaringan Compose, nama seperti `example-service-a` menunjuk ke service melalui DNS. Setiap container memiliki ruang port sendiri. A dan B masing-masing memakai HTTP 8080 dan gRPC 50051.

| Mode | Akses aplikasi |
| --- | --- |
| Dua laptop | `compose.server.yaml` menerbitkan port tujuan di jaringan NAT WSL. `dev.ps1 start` membuat tunnel SSH ke alamat WSL saat ini dan mengikat ujung lokal ke `127.0.0.1`. |
| Gateway native | Gateway lokal meneruskan request ke alamat loopback service native atau ke port tunnel untuk service server. Gateway di server tetap menggunakan jaringan Compose. |
| Docker lokal | `compose.yaml` menerbitkan gateway di `127.0.0.1:8080`. Port bisnis A dan B hanya dipakai di dalam jaringan Compose. |

Lihat [pemetaan port](10-service-inventory.md). Akses aplikasi melalui tunnel dan [transfer Git untuk deploy](08-deploy-manual.md) adalah dua koneksi terpisah. Deploy dapat dijalankan tanpa sesi `start`.

Setiap hop membuat request ID baru. Correlation ID menerima hanya format ASCII terbatas 1–128 karakter dan dipertahankan lintas hop; nilai invalid diganti. Trace ID/span ID berasal dari OpenTelemetry, tidak dibentuk dari request/correlation ID. Browser membuat correlation ID, gateway menyaringnya, HTTP/gRPC downstream menerimanya. Response publik membawa ID gateway; log service memiliki request ID sendiri dan correlation ID yang sama.

Logger go-common/Zap tidak mencatat token, request body, password, signing key, atau query SQL berisi data pengguna. Provider OTel starter dipertahankan; ekspor default nonaktif untuk aplikasi baru, tanpa collector tambahan. Shutdown menghentikan server lalu menutup DB/connection/provider; gRPC punya fallback Stop setelah 10 detik. Error startup dikembalikan sebagai exit nonzero.

## Kafka opsional

Untuk dua laptop, gunakan `.\dev.ps1 kafka-on` dan `.\dev.ps1 kafka-off`. Klien native memakai `127.0.0.1:19092` selama tunnel terbuka. Untuk Docker lokal, `make kafka-up` menjalankan broker di mesin yang sama. Container menggunakan `kafka:9092`. Listener controller 9093 tidak dipublish. Replication factor satu hanya cocok development; topic tidak dibuat otomatis. Volume `kafka-data` menyimpan log. Tidak ada produser, konsumer, event schema, retry, DLQ, saga, atau outbox pada fase ini.


## Satu lifecycle per aplikasi

cmd/main.go memuat config/logger/provider, membuka satu pool DB dan membuat satu verifier. cmd/server/server.go membuat repository dan business service sekali; http.go/grpc.go menerima service/verifier yang sama. Listener HTTP dan gRPC dibuka seluruhnya sebelum Serve dimulai. Jika bind kedua gagal, listener pertama ditutup sebelum proses keluar. Jika salah satu Serve berakhir tanpa shutdown, error dikembalikan setelah seluruh server dihentikan.

Signal menutup listener lalu drain HTTP/gRPC secara bersamaan dengan batas 10 detik. gRPC menggunakan GracefulStop dengan fallback Stop. Coordinator menunggu Serve selesai; main kemudian menutup pool DB dan telemetry. HTTP menggunakan server fasthttp milik Fiber yang sudah diinisialisasi melalui Handler(), sehingga listener dapat dimiliki coordinator tanpa lifecycle framework.

```mermaid
flowchart LR
  Main[One main / config / logger / verifier / DB] --> Compose[server.go composition]
  Compose --> Shared[One repository and business service]
  Shared --> HTTP[http.go - Fiber when enabled]
  Shared --> RPC[grpc.go - gRPC when enabled]
  HTTP --> Drain[Coordinated shutdown]
  RPC --> Drain
  Drain --> Close[Close shared DB and telemetry]
```

---

← [08 · Perbarui server saat diperlukan](08-deploy-manual.md) · [Indeks](README.md) · [10 · Cari service dan port](10-service-inventory.md) →
