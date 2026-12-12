# Arsitektur

Setiap proses memiliki composition root eksplisit. Pilihan transport mengikuti konsumen, kontrak, kebutuhan streaming, biaya operasional, dan integrasi. REST paling langsung untuk browser; gRPC memberi kontrak protobuf untuk konsumen internal. Kafka baru tersedia sebagai infrastruktur; belum ada producer/consumer atau framework transport universal.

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

REST menggunakan ReverseProxy standar, bukan satu handler gateway per endpoint. Autentikasi gateway memvalidasi token sebelum forwarding; authorization operation-specific tetap dimiliki service. Service memverifikasi lagi token yang sama agar tidak bergantung pada identity header dari caller.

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

Generated gRPC-Gateway handler memetakan HTTP annotation ke gRPC client, memakai satu connection long-lived per aplikasi. Hanya header Authorization yang secara khusus diteruskan runtime, ditambah metadata yang dipilih server (`x-correlation-id`, W3C trace context). Header Grpc-Metadata, user/role/permission palsu, dan Grpc-Timeout caller tidak dipercaya.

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

Service dan Repository tidak menerima Fiber context atau protobuf messages. Handler bertanggung jawab atas binding/validation transport, mapping input/output, serta status transport. Service mengatur semantic/business rules dan mengubah technical repository error menjadi application error. Repository mengakses GORM, memetakan model ke entity, dan memiliki local transaction jika use case membutuhkannya.

```mermaid
flowchart LR
    HTTP[HTTP handler - when needed] --> Service[Service + entity + context.Context]
    GRPC[gRPC handler - when needed] --> Service
    Future[Future event handler - not implemented] -.-> Service
    Service --> Repo[Repository interface]
    Repo --> GORM[GORM repository]
    GORM --> DB[(Owned database)]
```

Diagram menunjukkan alternatif, bukan kewajiban menjalankan ketiga handler. Kedua aplikasi menjalankan HTTP dan gRPC default, dengan service/repository yang sama per module. Setiap operasi hanya punya satu native handler. Tidak ada dependency bisnis antarkedua contoh. Jika nanti dibutuhkan, interface milik konsumen mengikuti `ProjectFinder`; adapter HTTP atau gRPC memetakan wire DTO menjadi entity milik konsumen dan meneruskan cancellation/metadata. Koneksi tidak dibuat per request.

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

```mermaid
flowchart TB
    Rest[REST process + rest_user] --> R[(example_rest_db)]
    Grpc[gRPC process + grpc_user] --> G[(example_grpc_db)]
    IAM[IAM process + iam_user] --> I[(iam database)]
    subgraph BusinessMySQL[One business MySQL server]
        R
        G
    end
    subgraph IAMMySQL[Independent IAM MySQL server]
        I
    end
```

Database grants menegakkan batas akses; tidak ada cross-service foreign key/query/model. Migration dijalankan per service melalui admin, tidak otomatis oleh startup. Volume dibuat khusus project Compose baru, tidak menggunakan database existing Anda.

## Networking dan observability

Di jaringan Compose, nama seperti `example-service-a` menunjuk ke service melalui DNS. Setiap container memiliki ruang port sendiri. A dan B masing-masing memakai HTTP 8080 dan gRPC 50051.

| Mode | Akses aplikasi |
| --- | --- |
| Dua laptop | `compose.server.yaml` menerbitkan port tujuan di jaringan NAT WSL. `dev.ps1 start` membuat tunnel SSH ke alamat WSL saat ini dan mengikat ujung lokal ke `127.0.0.1`. |
| Gateway native | Gateway lokal meneruskan request ke alamat loopback service native atau ke port tunnel untuk service server. Gateway di server tetap menggunakan jaringan Compose. |
| Docker lokal | `compose.yaml` menerbitkan gateway di `127.0.0.1:8080`. Port bisnis A dan B hanya dipakai di dalam jaringan Compose. |

Lihat [pemetaan port](service-inventory.md). Akses aplikasi melalui tunnel dan [transfer Git untuk deploy](ci-cd.md) adalah dua koneksi terpisah. Deploy dapat dijalankan tanpa sesi `start`.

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

Gateway mendaftarkan GET/POST collection dan GET detail secara eksplisit. GET Item detail masuk generated ItemService handler, sedangkan POST Note masuk reverse proxy service B. Tidak ada catch-all reverse proxy per service yang menutupi route protobuf.
