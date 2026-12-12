# Menambah microservice hybrid

Untuk mode dua laptop, ikuti juga [daftar registrasi dan port](service-inventory.md) agar script native dan deployment mengetahui aplikasi baru.

Gunakan satu pola aplikasi untuk HTTP, gRPC, atau keduanya. Pilih boundary berdasarkan business responsibility dan data ownership; menambah protokol tidak membutuhkan service baru.

1. Salin example-service-a atau example-service-b tanpa binary, local config, secrets atau .git. Ubah go.mod (`go mod edit -module=...`), import prefix, app name, Dockerfile COPY/WORKDIR dan telemetry identity.
2. Daftarkan `go work use ./services/<name>`. Pertahankan dependency go-common berversi dan replace contracts relatif `../../contracts`; jalankan GOWORK=off go mod tidy/build dari module.
3. Buat database/user/grant sendiri dan migration SQL. Jangan mengubah nama database service lain. Init MySQL hanya berlaku untuk volume baru; database baru pada volume existing dibuat melalui langkah admin eksplisit.
4. cmd/main.go membuka satu DB dan verifier. cmd/server/server.go membuat satu instance service per feature, lalu menginjeksikannya ke HTTP/gRPC. http.go dan grpc.go hanya memiliki registrasi transport. Pertahankan lifecycle prebind dan coordinated shutdown.
5. Pilih operasi tiap transport. Module bisa HTTP saja, gRPC saja, atau keduanya; jangan menggandakan operasi native tanpa kebutuhan. Lihat [adding-module.md](adding-module.md).
6. Tambahkan Compose service/image dengan root build context. Gunakan nama service dan port internal di `compose.yaml`. Petakan port khusus WSL di `compose.server.yaml` untuk akses lewat tunnel. Tambahkan perintah migrasi eksplisit.
7. Tambahkan upstream gateway dari konfigurasi, satu HTTP transport/connection gRPC long-lived, dan route method/path per operasi. Register generated gateway untuk RPC; gunakan ReverseProxy untuk HTTP, bukan menulis ulang endpoint.
8. Daftarkan permission pada IAM, middleware/interceptor, serta frontend route/navigation bila diperlukan. Frontend tetap menggunakan REST gateway.
9. Siapkan database, izin dan migrasi dengan operator sebelum rilis pertama. Setelah perubahan masuk ke `main`, ikuti [deploy manual](ci-cd.md). Periksa `.\dev.ps1 status` untuk memastikan service baru sehat.

```yaml
server:
  http:
    enabled: true
    address: ":8080"
  grpc:
    enabled: true
    address: ":50051"
```

HTTP saja: APP_HTTP_ENABLED=true, APP_GRPC_ENABLED=false. gRPC saja: false/true. Keduanya: true/true. Address diubah melalui APP_HTTP_ADDRESS dan APP_GRPC_ADDRESS. Setiap enabled block harus mempunyai address valid. Dua flag false ditolak. Menonaktifkan transport tidak memindahkan operasinya ke transport lain; sesuaikan gateway/deployment dengan kebutuhan konsumen.

Kontrak lokal tetap berada di contracts, bukan module business service. Untuk repository service terpisah, publish versi contracts secara terencana dan ganti relative replace dengan versi tersebut. Tidak boleh mengimpor implementasi/persistence service lain.

## Outbound client masa depan

Interface dimiliki konsumen, mengikuti ProjectFinder pada be-starter:

```go
type ItemFinder interface {
    FindByID(ctx context.Context, id string) (*entity.ItemSummary, error)
}
```

Adapter HTTP/gRPC mengimplementasikan interface tersebut dengan DTO/entity konsumen. Composition root membuat client/connection sekali dan menginjeksikannya ke service. Adapter menangani serialization, mapping error, authorization metadata, correlation dan deadline/cancellation. HTTP memakai NewRequestWithContext; gRPC memakai context RPC. Tidak perlu pkg/client sebelum dependency bisnis benar-benar ada.
