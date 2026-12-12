# Menambah module atau transport

## Module backend

Pola manual yang dipertahankan:

```text
pkg/model/<resource>.go
pkg/entity/<resource>.go
pkg/module/<resource>/repository.go
pkg/module/<resource>/service.go
pkg/module/<resource>/http_handler.go   # only HTTP operations
pkg/module/<resource>/grpc_handler.go   # only gRPC operations
db/migration/<next_version>_<resource>.{up,down}.sql
```

Untuk REST tambahkan presenter dan router. Untuk gRPC tambahkan/ubah kontrak protobuf di contracts. Jangan membuat direktori kosong atau handler transport yang belum dibutuhkan.

1. **Migration/model:** migration adalah pemilik schema/index/constraint. Model GORM hanya memetakan persistence. Gunakan `gormx/model.Fields` bila benar-benar perlu seluruh UUID/audit/soft-delete field; contoh Item/Note sengaja lima field saja.
2. **Entity/input:** entity berisi data aplikasi tanpa Fiber, protobuf, GORM handle, atau Kafka message. Input memiliki validation tags bila sesuai. Mapping persistence berada pada repository; presenter menentukan field publik.
3. **Repository:** interface sempit dan constructor `NewRepository(db)`. Gunakan `db.WithContext(ctx)` pada setiap query. Pakai helper gormx pagination/dberror bila sesuai. Local transaction tetap di repository dan hanya untuk database sendiri.
4. **Service:** interface `Service`, constructor `NewService(repository, dependencies...)`, context argumen pertama. Semantic errors menggunakan go-common status/apperror. Dependency antarfeature/remote berupa interface milik konsumen. Jangan membocorkan GORM atau status gRPC ke kontrak service.
5. **REST handler:** bind Query/URI/Body melalui fiberx/request, panggil service, map melalui presenter, kirim fiberx/response. Return error ke central error handler. Register route dan exact permission melalui pkg/adapter/router.
6. **gRPC handler:** implement generated server interface, validasi transport input, konversi ke application input. Interceptor menangani auth/permission, request context, recovery, dan application-error-to-gRPC mapping.
7. **Composition root:** buat repository → service → handler dengan constructor eksplisit. Tambahkan registration route/RPC dan IAM permission. Tidak perlu DI framework atau base service.
8. **Migration:** jalankan admin terpisah. Jangan menjalankan AutoMigrate atau seed dari server startup.

## Frontend module

Gunakan `frontend/src/modules/items` sebagai referensi untuk respons biasa, atau `notes` untuk normalisasi protobuf JSON:

```text
modules/<feature>/
├── types.ts
├── service.ts
├── permissions.ts
├── routes.tsx
├── hooks/use<Feature>List.ts     # optional when state/effects justify it
└── pages/<Feature>ListPage.tsx
```

Alurnya Page → optional Hook → Module Service → Centralized API Client. `service.ts` memakai Axios pusat dan membuka `response.data.data`; page tidak menyusun token atau URL microservice. Hook mengelola cancellation AbortController, loading, error, dan refresh. Gunakan komponen TablePagination, form, table, Button, layout, dan getErrorMessage existing. Komponen feature baru hanya dibuat bila page benar-benar memerlukannya.

Export route module, lalu tambahkan pada `app/router.tsx` dan `app/navigation.ts`. `RequireAuthenticated`, `RequirePermission`, dan `Can` adalah UX guard; keamanan tetap di backend. Nama permission harus sama persis dengan IAM dan handler/interceptor. Jangan menambahkan Redux, TanStack Query atau HTTP client kedua untuk module biasa. OIDC tetap boleh berkomunikasi langsung dengan IAM.

## Menambah transport pada service existing

Misalnya suatu service REST kemudian membutuhkan gRPC untuk konsumen internal. Service dan repository tetap sama; tambahkan `.proto`, handler gRPC, permission interceptor, registration, dan listener hanya setelah ada kebutuhan tersebut.

```go
repo := example.NewRepository(db)
service := example.NewService(repo)
router.RegisterExamples(httpRoutes, service)
pb.RegisterExampleServiceServer(grpcServer, example.NewGRPCHandler(service))
```

Handler HTTP maupun gRPC memanggil `service` yang sama. Ketika dua transport benar-benar ada, pakai nama `http_handler.go` dan `grpc_handler.go`. Konfigurasi memisahkan `server.http.address` dan `server.grpc.address`; gunakan environment `APP_HTTP_ADDRESS` dan `APP_GRPC_ADDRESS`. Jalankan kedua server dengan error channel dan satu signal context; startup failure salah satu harus menghentikan yang lain, shutdown harus berbatas waktu, lalu tutup DB sekali setelah kedua server berhenti.

Sebaliknya service gRPC dapat menambah handler Fiber: reuse entity/service/repository, tambah request binding/presenter/route serta middleware IAM Fiber. Tentukan apakah endpoint HTTP perlu dipublikasi langsung melalui reverse proxy atau cukup melalui gRPC-Gateway. Jangan menambahkan dua endpoint publik yang identik tanpa alasan konsumen yang nyata.

Kedua contoh saat ini menjalankan kedua server, tetapi tiap operasi hanya terdaftar pada satu native transport. Tidak ada universal transport switch atau abstraksi worker kosong.


## Registrasi operasi pada contoh

REST baru: tambahkan handler Fiber yang memanggil Service, presenter, permission dan route di pkg/adapter/router. Register module di http.go dengan instance dari server.go. Tidak perlu protobuf untuk operasi ini.

RPC baru: tambahkan request/response/method di contracts/proto/example/v1, beserta HTTP annotation jika dipublikasi. Jalankan make proto-generate dan make proto-lint, implement generated interface di grpc_handler.go, tambahkan exact full-method permission interceptor dan register di grpc.go. Gateway mendaftarkan generated handler menggunakan connection service yang benar, lalu path/method publik ke mux. Perluas forwardResponse secara eksplisit bila response wrapper baru perlu dibuka.

Contoh gateway: GET /api/v1/items dan POST /api/v1/items menuju HTTP A; GET /api/v1/items/{id} menuju generated ItemService; GET /api/v1/notes dan GET /api/v1/notes/{id} menuju generated NoteService; POST /api/v1/notes menuju HTTP B. ReverseProxy tetap meneruskan method/body/query/status tanpa handler bisnis baru.

Service dan repository tidak diubah untuk menambah transport pada operasi existing. Pindahkan boundary validation/mapping ke handler yang sesuai; jangan menyalin business rules atau membuka DB kedua.
