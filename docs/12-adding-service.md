# 12 · Menambah service dengan database sendiri

Pilih service baru ketika tanggung jawab bisnis, data dan rilisnya perlu dikelola sendiri. Untuk endpoint, halaman atau transport baru pada pemilik data yang sama, ikuti [panduan modul](11-adding-module.md).

Contoh di sini memakai nama **`example-service-c`** agar pemetaan antarfile mudah diikuti. Service C belum tersedia di repository. Ganti nama dan angka contoh sesuai kebutuhan, lalu periksa [inventaris](10-service-inventory.md) sebelum menentukan port.

## 1. Rancang identitas service

| Hal yang ditetapkan | Contoh untuk C |
| --- | --- |
| Folder, module Go dan nama Compose | `services/example-service-c`, `github.com/dessinyunyun/banking-microservices/services/example-service-c`, `example-service-c` |
| Image dan variabel tag | `banking-example-service-c` dan `IMAGE_EXAMPLE_SERVICE_C` |
| Database utama dan akun | `example_c_db` dan `c_user` |
| Database development dan akun | `example_c_db_dev` dan `native_c` |
| HTTP dan gRPC di container | `8080` dan `50051` pada jaringan Compose |
| HTTP dan gRPC di WSL serta tunnel | `18084` dan `51053` |
| HTTP dan gRPC native | `8084` dan `50053` |
| Prefix konfigurasi gateway | `C` untuk `APP_C_HTTP_URL` dan `APP_C_GRPC_ADDRESS` |

Tentukan operasi, izin IAM, kebutuhan RAM dan healthcheck. Masing-masing service dapat memakai nomor port container yang sama. Port yang didengarkan bersamaan pada host harus berbeda.

## 2. Buat aplikasi Go

1. Gunakan [Service A](../services/example-service-a/cmd/main.go) sebagai acuan untuk `cmd/`, `config/`, `pkg/`, `db/`, `go.mod`, `go.sum` dan `dockerfile.api`. Ambil hanya file source yang diperlukan. Hindari menyalin `.git`, binary, `.env`, `config/local.yaml`, key atau kredensial.
2. Ubah module path dan semua import internal. Sesuaikan `app.name`, telemetry, `WORKDIR` dan `COPY` di Dockerfile. Ganti fitur, migrasi dan SQL seed contoh dengan milik C. Pertahankan versi `go-common` dan `replace` relatif ke `../../contracts` bila dipakai.
3. Dari PowerShell di **root proyek**, sesudah folder serta `go.mod` C tersedia, daftarkan module. Jalankan `go work use` sebelum menonaktifkan workspace di sesi kompilasi.

```powershell
go -C ./services/example-service-c mod edit -module=github.com/dessinyunyun/banking-microservices/services/example-service-c
go work use ./services/example-service-c
```

4. Ikuti [panduan modul](11-adding-module.md) untuk membuat repository, service, handler dan permission. Gunakan satu pool DB dan verifier di `cmd/main.go`. Susun dependency di `cmd/server/server.go`, lalu daftarkan transport di `http.go` dan `grpc.go`. Pertahankan pembukaan semua listener sebelum menerima request dan shutdown bersama sebelum pool ditutup.
5. Pertahankan `cmd/admin` untuk migrasi SQL terpisah. Pastikan HTTP `/health` tersedia jika memakai healthcheck contoh A. Jika memakai gRPC saja, sesuaikan probe, gateway dan script native. Kedua flag transport tidak boleh sama-sama mati.

Jika C memerlukan informasi dari service lain, deklarasikan interface kecil di sisi konsumen. Gunakan adapter HTTP/gRPC dengan client jangka panjang, deadline, context, metadata otorisasi dan pemetaan error. Akses data melalui API pemilik. Model persistence dan transaksi tetap berada di service masing-masing.

## 3. Siapkan database untuk instalasi baru dan lama

| Area | File yang harus ditinjau | Perubahan |
| --- | --- | --- |
| Kredensial | [`.env.example`](../.env.example), [`scripts/setup.py`](../scripts/setup.py), [`compose.yaml`](../compose.yaml) | Tambahkan placeholder dan generator password acak, teruskan ke init MySQL dan `APP_DSN` milik C. File `.env` yang sudah ada perlu diperbarui operator secara terpisah. |
| Volume baru | [`infrastructure/mysql/init.sh`](../infrastructure/mysql/init.sh) | Tambahkan validasi password, pembuatan database, user dan grant untuk database C saja. |
| Migrasi | `services/example-service-c/db/migration/`, [`manage.sh`](../infrastructure/server/manage.sh), [`Makefile`](../Makefile) | Tambahkan C ke loop migrasi bootstrap dan target build/migrasi lokal yang relevan. Periksa daftar service yang diizinkan untuk rollback dan seed. |
| Akun native | [`developer.py`](../infrastructure/server/developer.py) | Daftarkan `c` di pembuatan kredensial dan pasangan akun/database. Provision `native_c` serta schema `_dev`. Tinjau akses `--shared` secara terpisah. |

**Pada server yang sudah berjalan**, init MySQL hanya dijalankan saat volume pertama dibuat. Operator perlu membuat database dan grant C secara terarah, menambahkan kredensial `c` ke profil server yang ada tanpa mengganti akun lama, lalu menerapkan migrasi. `developer.py` saat ini hanya membuat daftar kredensial jika `developer.json` belum ada. Menambahkan nama dalam kode saja tidak memperbarui file lama.

Sesudah provisioning di server selesai, jalankan `.\dev.ps1 setup` di laptop utama untuk memperbarui profil. Pertahankan volume, kredensial dan penanda bootstrap yang sudah ada.

## 4. Hubungkan Compose, script native dan gateway

### Inventaris

Tambahkan satu properti pada objek [`services.json`](../infrastructure/server/services.json). Letakkan sebelum `api-gateway` agar proses native dimulai dengan urutan yang sesuai. Berikut contoh objek yang berisi entri baru saja.

```json
{
  "example-service-c": {
    "path": "services/example-service-c",
    "http": 8084,
    "grpc": 50053,
    "wsl": 18084,
    "wslGrpc": 51053,
    "db": "example_c_db",
    "account": "c",
    "upstream": "C",
    "contracts": true
  }
}
```

[`scripts/dev.py`](../scripts/dev.py) memakai `account` untuk mencari kredensial dan `db` untuk membentuk nama schema. `upstream` menentukan nama environment gateway. Periksa dua perilaku khusus sebelum memilih field.

- Service bisnis mengikuti pola hybrid. Script menyiapkan kedua alamat upstream dan mengaktifkan kedua transport. Jika hanya satu yang digunakan, sesuaikan `start_tunnel` dan `configuration` serta healthcheck.
- `contracts: true` membuat [`deploy.py`](../infrastructure/server/deploy.py) memilih service saat kontrak berubah. Flag yang sama dipakai untuk memulai validator lokal bersama IAM native. Bila service memverifikasi token tanpa memakai contracts, sesuaikan pemilihan validator agar key konsisten.

### Build dan jaringan

1. Di `compose.yaml` tambahkan C dengan build context root, `dockerfile.api` milik C, DSN, dependensi MySQL sehat dan kebijakan restart. Tambahkan URL HTTP dan alamat gRPC untuk gateway dengan nama DNS Compose, misalnya `http://example-service-c:8080` dan `example-service-c:50051`.
2. Di [`compose.server.yaml`](../compose.server.yaml) ikuti blok A. Pakai `build: !reset null`, image bertag `IMAGE_EXAMPLE_SERVICE_C` dengan default `local`, pemetaan port WSL, batas RAM, log dan probe yang sesuai. Periksa isolasi NAT sebelum membuka akses melalui SSH.
3. Periksa [`build.sh`](../infrastructure/server/build.sh) dan [`go.Dockerfile`](../infrastructure/server/go.Dockerfile). Jalur standar adalah `services/<nama>`. Build server menyalin `cmd`, `pkg`, `config` dan direktori `db` jika ada. Sinkronkan cache jika versi `go-common` berubah.
4. Di [konfigurasi gateway](../api-gateway/config/config.go) tambahkan field YAML, validasi dan environment override. Lengkapi `config/example.yaml` dan [`cmd/main.go`](../api-gateway/cmd/main.go) untuk koneksi gRPC yang ditutup saat shutdown. Daftarkan proxy HTTP atau handler gRPC-Gateway, method/path, izin IAM dan halaman sesuai [panduan modul](11-adding-module.md).
5. Perbarui [inventaris port](10-service-inventory.md) dan dokumentasi endpoint. Jika menambah RPC, jalankan lint dan generation sebelum kompilasi.

## 5. Verifikasi sebelum rilis

Setelah contoh C diimplementasikan, jalankan dari PowerShell **baru** di root proyek laptop utama.

```powershell
$env:GOWORK = 'off'
go -C ./services/example-service-c mod tidy
go -C ./services/example-service-c build -mod=readonly ./...
go -C ./api-gateway build -mod=readonly ./...
git diff --check
```

Periksa perubahan `go.mod` dan `go.sum`. Di lingkungan Docker dengan konfigurasi kandidat lengkap, validasi Compose tanpa mencetak nilai konfigurasi.

```sh
docker compose -f compose.yaml -f compose.server.yaml config --quiet
```

Jika database dev dan akun C sudah tersedia serta profil laptop utama sudah diperbarui, tutup tunnel lama dan gunakan contoh berikut. Kedua perintah ini baru berlaku setelah C terdaftar.

```powershell
.\dev.ps1 migrate-dev example-service-c
.\dev.ps1 start example-service-c
```

Periksa gateway lokal, operasi C dan izin dengan data sintetis. Jika provisioning belum tersedia, selesaikan dahulu bersama operator. Jangan menguji migrasi pada database utama.

## 6. Rilis pertama ke server yang sudah ada

- Tinjau [prosedur migrasi, backup dan pemulihan](08-deploy-manual.md#migrasi-dan-kegagalan). Rencanakan urutan database, izin IAM, service dan konsumen. Siapkan cara menonaktifkan C jika rilis pertama gagal karena versi sebelumnya belum memiliki image C.
- Perubahan script administrasi di `/opt/banking/source`, profil native dan konfigurasi runtime memerlukan pemasangan terpisah oleh operator. Deploy aplikasi memakai direktori release per SHA.
- Setelah perubahan tersedia di `main` dan prasyarat operator terpenuhi, lakukan [deploy manual](08-deploy-manual.md). Periksa `.\dev.ps1 status` dan buka sesi `.\dev.ps1 start` untuk memeriksa versi server melalui gateway.

---

← [11 · Tambahkan modul atau endpoint](11-adding-module.md) · [Indeks](README.md) · [13 · Alternatif satu mesin](13-docker-local.md) →
