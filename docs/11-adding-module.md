# 11 · Menambah modul, endpoint atau halaman

Gunakan panduan ini jika fitur berada di bawah tanggung jawab service yang sudah ada. Contoh di bawah mengikuti **Item di Service A** dan **Note di Service B**. Keduanya sudah berjalan di proyek.

| Perubahan | Mulai dari |
| --- | --- |
| Tambah field atau operasi pada Item | Ubah modul `item`, cek kebutuhan migrasi dan kontrak respons. |
| Tambah fitur dengan pemilik data yang sama | Buat modul baru di service pemilik mengikuti langkah 1–4. |
| Tambah endpoint REST atau RPC untuk logika yang sudah ada | Langkah 2, lanjutkan ke izin dan gateway. |
| Tambah halaman untuk API yang sudah tersedia | Langkah 4. |
| Fitur perlu database dan siklus rilis tersendiri | [Menambah service](12-adding-service.md). |

## 1. Tentukan pemilik data dan bentuk operasi

Tuliskan method, path publik, input, hasil, kemungkinan error, permission dan transport di service. Satu operasi cukup punya satu implementasi bisnis dan satu transport native. Frontend selalu menggunakan REST gateway.

| Contoh publik | Pemilik dan transport | Permission | Hasil |
| --- | --- | --- | --- |
| `GET /api/v1/items` | A · HTTP | `item:read` | Daftar berpaginasi |
| `POST /api/v1/items` | A · HTTP | `item:create` | Item baru, HTTP 201 |
| `GET /api/v1/items/{id}` | A · `ItemService.GetItem` | `item:read` | Detail item |
| `GET /api/v1/notes` | B · `NoteService.ListNotes` | `note:read` | Daftar berpaginasi |

Untuk melihat contoh utuh, mulai dari [`services/example-service-a`](../services/example-service-a/cmd/server/server.go). Semua path di tabel berikut relatif terhadap folder service.

| Urutan | File contoh | Pekerjaan |
| --- | --- | --- |
| 1 | [`db/migration/000001_item.up.sql`](../services/example-service-a/db/migration/000001_item.up.sql) dan pasangan `.down.sql` | Jika schema berubah, buat pasangan versi berikutnya. Tinjau constraint, indeks, kompatibilitas data lama dan dampak rollback. Pertahankan migrasi yang sudah diterapkan. |
| 2 | [`pkg/model/item.go`](../services/example-service-a/pkg/model/item.go) dan [`pkg/entity/item.go`](../services/example-service-a/pkg/entity/item.go) | Petakan tabel di model GORM. Simpan input, filter dan data aplikasi di entity. Pisahkan representasi publik dari model persistence. |
| 3 | [`pkg/module/item/repository.go`](../services/example-service-a/pkg/module/item/repository.go) | Buat interface kecil dan `NewRepository(db)`. Teruskan `ctx` lewat `db.WithContext(ctx)` dan batasi transaksi pada database pemilik. |
| 4 | [`pkg/module/item/service.go`](../services/example-service-a/pkg/module/item/service.go) | Deklarasikan operasi di `Service` dengan `context.Context` sebagai parameter pertama. Implementasikan aturan bisnis dan error semantik dengan `go-common`. |
| 5 | [`cmd/server/server.go`](../services/example-service-a/cmd/server/server.go) | Di `Routing` susun `item.NewService(item.NewRepository(db))` satu kali. Teruskan instance yang sama ke transport yang membutuhkannya. |

Misalnya, `Create` menolak nama kosong setelah spasi dibuang. Aturan itu berada di service. Handler memeriksa format request, repository menjalankan query. Jaga interface service bebas dari Fiber, protobuf, status gRPC dan handle transaksi GORM.

## 2. Pilih transport dan sambungkan gateway

### HTTP melalui Fiber

Ikuti alur `POST /api/v1/items` dari dalam service ke luar.

1. Buat fungsi seperti `CreateHandler` di [`http_handler.go`](../services/example-service-a/pkg/module/item/http_handler.go). Bind dan validasi lewat `fiberx/request`. Panggil `service.Create(c.Context(), input)`, petakan hasil dengan [presenter](../services/example-service-a/pkg/adapter/presenter/item.go) lalu kirim lewat `fiberx/response`. Kembalikan error ke handler pusat.
2. Tambahkan route dan permission di [`pkg/adapter/router/items.go`](../services/example-service-a/pkg/adapter/router/items.go). Daftarkan grup baru di [`cmd/server/http.go`](../services/example-service-a/cmd/server/http.go) di bawah grup `/api/v1` yang dilindungi middleware IAM.
3. Di [`gateway.go`](../api-gateway/pkg/adapter/gateway/gateway.go) pasangkan method dan path ke proxy service pemilik lewat `authenticate`. Pertahankan method, query, body, status dan respons kosong 204. Jika menambah method, periksa pula daftar CORS yang saat ini hanya mencakup GET, POST dan OPTIONS.

Dua baris berikut berada di file berbeda. Router service sudah memiliki prefix `/api/v1/items`.

```go
// services/example-service-a/pkg/adapter/router/items.go
group.Post("", iamtoken.RequirePermission("item:create"), item.CreateHandler(service))

// api-gateway/pkg/adapter/gateway/gateway.go
routes.Handle("POST /api/v1/items", authenticate(itemProxy, verifier))
```

### gRPC melalui gRPC-Gateway

1. Ubah source [`item.proto`](../contracts/proto/example/v1/item.proto) atau [`note.proto`](../contracts/proto/example/v1/note.proto). Tetapkan request, response dan RPC. Sertakan anotasi HTTP bila RPC dipublikasikan ke browser. Pertahankan kompatibilitas nomor field.
2. Dari **root proyek**, gunakan shell yang mendukung `sh` dan GNU Make. `make tools` memasang generator versi proyek. Ulangi jika tool berubah. Tinjau perubahan `contracts/buf.lock` hanya saat dependency sengaja diperbarui.

```sh
make tools
make proto-lint
make proto-generate
git diff -- contracts
```

3. Implementasikan interface hasil generator di [`grpc_handler.go`](../services/example-service-a/pkg/module/item/grpc_handler.go). Konversi protobuf ke input aplikasi, panggil service dengan context RPC, lalu petakan hasil ke protobuf. Untuk service protobuf baru, daftarkan server di [`cmd/server/grpc.go`](../services/example-service-a/cmd/server/grpc.go).
4. Di [`pkg/iamtoken/interceptor.go`](../services/example-service-a/pkg/iamtoken/interceptor.go) petakan konstanta lengkap seperti `pb.ItemService_GetItem_FullMethodName` ke `item:read`. Method yang belum terdaftar ditolak.
5. Di gateway, gunakan koneksi upstream yang sesuai. Daftarkan handler hasil generator sekali per service protobuf, lalu arahkan method/path publik ke `authenticate(mux, verifier)`. Tinjau [`forwardResponse`](../api-gateway/pkg/adapter/gateway/response.go) jika wrapper perlu dibuka seperti `GetItemResponse.Item`. Periksa juga status sukses dan mapping error.
6. Sertakan hasil generator Go, gRPC-Gateway dan OpenAPI di commit. Edit hanya source `.proto`. OpenAPI generator mencakup operasi protobuf dan belum menggambarkan envelope tambahan gateway.

## 3. Daftarkan permission aplikasi

Gunakan nama yang identik di IAM, router atau interceptor, dan frontend.

- Untuk instalasi baru, sesuaikan [`banking-client.sql`](../infrastructure/iam/banking-client.sql) pada daftar permission dan relasi role editor. Jika role viewer perlu membaca fitur baru, tinjau juga [`seed.sql`](../infrastructure/iam/seed-admin/seed.sql).
- Untuk client yang sudah aktif, terapkan perubahan izin secara eksplisit melalui administrasi IAM atau perubahan SQL IAM yang ditinjau. Deploy rutin tidak mengulang seed. Cek assignment di lingkungan IAM yang dipakai dan login ulang.
- Gateway dan service memverifikasi access token. Service memeriksa izin operasi. Ambil identitas dari context yang telah diverifikasi dan abaikan header identitas buatan pemanggil.

## 4. Tambahkan halaman frontend bila diperlukan

Semua path berikut relatif terhadap `frontend/src/`. Ikuti pola **Page → Hook opsional → Module Service → API Client**.

1. Di `modules/<fitur>/` buat `types.ts` dan `permissions.ts`. Ikuti [permission Item](../frontend/src/modules/items/permissions.ts).
2. Gunakan [`api/client.ts`](../frontend/src/api/client.ts) dari [`service.ts`](../frontend/src/modules/items/service.ts). Path relatif seperti `/items` mendapat prefix API dari client. Ambil `response.data.data` dan normalisasi tipe di sini. [Note](../frontend/src/modules/notes/service.ts) mengubah `totalElements` dari string protobuf JSON ke angka.
3. Buat page dan bila perlu hook seperti [`useItemList.ts`](../frontend/src/modules/items/hooks/useItemList.ts) untuk loading, error, refresh dan pembatalan request. Gunakan komponen dan layout yang ada.
4. Ekspor [`routes.tsx`](../frontend/src/modules/items/routes.tsx) dengan ID unik, path, elemen dan permission. Gabungkan di [`app/router.tsx`](../frontend/src/app/router.tsx) dan `navigationRoutes` di [`app/navigation.ts`](../frontend/src/app/navigation.ts). Tambahkan menu melalui `appNavigation` jika perlu. Gunakan `RequirePermission` dan `Can` untuk tampilan. Backend tetap memeriksa akses.

## 5. Periksa hasil dari laptop utama

Untuk perubahan Item, gunakan PowerShell baru di **root proyek**. Sesuaikan nama service dan jalankan hanya bagian terkait. Pastikan [persiapan development](05-first-run.md#siapkan-komponen-yang-ingin-diedit) sudah selesai.

```powershell
$env:GOWORK = 'off'
go -C ./services/example-service-a build -mod=readonly ./...
go -C ./api-gateway build -mod=readonly ./...
npm.cmd --prefix frontend run build
git diff --check
```

Jika ada migrasi baru, tutup tunnel lalu jalankan `.\dev.ps1 migrate-dev example-service-a`. Untuk mencoba UI, gateway dan A dari checkout, jalankan `.\dev.ps1 start frontend example-service-a`. Buka [Items](http://iam.localhost:5174/items) dan cek operasi yang berubah. Gunakan data sintetis di schema `_dev`. Service B masih mengakses data server.

Sebelum rilis, periksa tampilan untuk role yang sesuai, respons tanpa izin, status HTTP dan bentuk data. Catat perubahan SQL atau izin yang memerlukan [tindakan operator](08-deploy-manual.md#migrasi-dan-kegagalan).

---

← [10 · Cari service dan port](10-service-inventory.md) · [Indeks](README.md) · [12 · Tambahkan service](12-adding-service.md) →
