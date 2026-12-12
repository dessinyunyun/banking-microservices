# Kontrak HTTP

## Lifecycle request

Urutan middleware global:

```text
Request ID
  -> context dan correlation ID
  -> structured request logging
  -> panic recovery
  -> CORS
  -> API version context
  -> authentication/authorization bila diperlukan
  -> handler
  -> service
  -> repository
```

Handler Fiber mengembalikan `error`. `fiber.Config.ErrorHandler` menjadi satu tempat untuk mengubah error domain, validation error, Fiber error, atau error internal menjadi response API.

## Success response

Semua response selain `204 No Content` memakai envelope berikut:

```json
{
  "code": "20001000",
  "message": "ok",
  "data": {},
  "timestamp": "2026-08-09T10:00:00+07:00"
}
```

`code` dibentuk dari status HTTP, application code, dan case code. Client harus memakai status HTTP dan/atau `code`, bukan mencocokkan teks `message`. Response `204` tidak memiliki body.

## Error response

```json
{
  "code": "40001000",
  "message": "Validation failed",
  "errors": [
    {
      "field": "Email",
      "tag": "email",
      "value": "invalid",
      "message": "Email must be a valid email address"
    }
  ],
  "timestamp": "2026-08-09T10:00:00+07:00"
}
```

Error internal yang tidak dikenal tidak dibocorkan ke client. Detail aslinya dicatat melalui structured logger. Error domain yang sengaja dibuat oleh service dipetakan menggunakan `go-common/apperror`.

## Binding dan validation

Gunakan helper pada `go-common/fiberx/request`:

```go
if err := request.Body(c, &input); err != nil {
    return err
}

if err := request.Query(c, &filter); err != nil {
    return err
}

if err := request.URI(c, &params); err != nil {
    return err
}
```

DTO menggunakan tag `json`, `query`, dan `uri` sesuai sumber data, lalu tag `validate` untuk aturan input. Jangan melakukan parsing body/query manual di setiap handler.

## Request tracing

Server menerima atau membuat `X-Request-ID`, lalu mengembalikannya pada response. `X-Correlation-ID` dari client juga dipertahankan; jika kosong nilainya mengikuti request ID. Keduanya dimasukkan ke standard `context.Context` dan log request.

Untuk meneruskan context ke service/repository gunakan `c.Context()`. Jangan menyimpan `fiber.Ctx` di service atau menggunakannya setelah handler selesai.

## Routing

API version saat ini adalah `/api/v1`. Route yang tidak ditemukan dan method yang tidak didukung memakai error envelope yang sama dengan error aplikasi. CORS origin berasal dari `server.allowed_origins` pada config YAML.
