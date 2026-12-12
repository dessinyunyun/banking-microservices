# 06 · IAM, password seed dan akses aplikasi

Buka [Items](http://iam.localhost:5174/items) untuk masuk ke aplikasi utama atau [IAM](http://iam.localhost:5173/signin) untuk administrasi. Gunakan username **`superadmin`** jika akun baru dibuat oleh seed. Pilih password berdasarkan **backend IAM** yang menangani login.

## Ambil password awal

Buka PowerShell pribadi di **root proyek laptop utama**. Pilih **satu** perintah sesuai sesi. Perintah ini menampilkan password. Hindari terminal yang direkam, berbagi layar dan menempelkan hasil ke chat atau Git. Simpan password di pengelola password Anda.

### IAM server

Gunakan untuk `.\dev.ps1 start`, `.\dev.ps1 start frontend`, `.\dev.ps1 start iam-frontend` atau kombinasi lain tanpa backend `iam`. Seed berjalan di database `iam` saat [bootstrap server](04-bootstrap-server.md#bootstrap-satu-kali-pada-server-baru). Perintah berikut memakai SSH dan dapat dijalankan di terminal kedua.

```powershell
ssh banking-server "wsl.exe -d Ubuntu -u root -- cat /opt/banking/source/.secrets/iam-seed-admin-password"
```

### IAM native

Gunakan untuk `.\dev.ps1 start iam iam-frontend` atau sesi yang menyertakan backend `iam`. Seed berjalan di `iam_dev` saat `.\dev.ps1 migrate-dev iam`. Baca file pada laptop yang melakukan seed pertama.

```powershell
Get-Content -LiteralPath .\.dev\iam-admin-password
```

### IAM Docker lokal

Pada [instalasi satu mesin](13-docker-local.md#6-jalankan-database-dan-migrasi), seed berjalan di volume lokal saat `docker compose run --rm --no-deps iam-seed`.

```powershell
Get-Content -LiteralPath .\.secrets\iam-seed-admin-password
```

### Jika password awal sudah berubah

**File hanya menyimpan password awal.** Mengubah file atau mengulang seed mempertahankan password akun yang sudah ada. Saat berganti laptop, file native yang baru dibuat dapat berbeda dengan password yang tersimpan di `iam_dev`. Gunakan password terakhir atau mekanisme pemulihan akun yang dikelola admin IAM.

## Apa yang dibuat oleh seed

1. Migrasi IAM membuat tabel. [`banking-client.sql`](../infrastructure/iam/banking-client.sql) mendaftarkan client, URI, scope, permission dan role editor sebelum pembuatan user. SQL ini hanya menambah data yang belum ada. Perubahan pada client yang sudah terdaftar perlu ditinjau dan diterapkan secara eksplisit.
2. [`seed-admin/main.go`](../infrastructure/iam/seed-admin/main.go) membuat `superadmin` bila belum ada, menyimpan hash bcrypt dan menjalankan [`seed.sql`](../infrastructure/iam/seed-admin/seed.sql) dalam transaksi dengan lock. Profil dan password user lama dipertahankan.
3. `start`, restart dan deploy rutin tidak menjalankan seed. Jika akun atau assignment editor sudah dihapus secara soft delete, selesaikan melalui administrasi IAM. Login ulang setelah mengubah izin agar token memuat hak akses terbaru.

| Role | Berlaku di | Akses awal |
| --- | --- | --- |
| `super_admin` | Administrasi IAM | Diberikan kepada `superadmin`. Mencakup permission IAM aktif saat seed, termasuk user, role dan permission. |
| `example_editor` | `banking-frontend` | Diberikan terpisah kepada `superadmin` untuk membaca dan membuat Item serta Note. |
| `example_viewer` | `banking-frontend` | Disediakan untuk user lain yang hanya perlu membaca Item dan Note. |

Role aplikasi menentukan akses ke endpoint bisnis. Saat menambah fitur, daftarkan permission baru secara eksplisit dan tentukan role yang menerimanya. [Panduan modul](11-adding-module.md) menjelaskan titik pemeriksaan di tiap transport.

## Jika login bermasalah

| Gejala | Langkah pertama |
| --- | --- |
| Halaman tidak terbuka atau styling hilang | Pastikan sesi `start` aktif. Untuk Vite tunggu `ready`. Buka URL di atas dan periksa permintaan CSS/JS yang gagal di tab Network. |
| Login dari `127.0.0.1:5173` gagal atau hanya terlihat `OPTIONS 204` | Pakai `http://iam.localhost:5173/signin`. Periksa origin dan apakah browser mengirim POST setelah preflight. |
| Transaksi login lama gagal | Buka Items dari awal. Hindari URL dengan `authorization_transaction` dari sesi sebelumnya. |
| Password ditolak | Periksa backend yang aktif di [panduan password](#ambil-password-awal), perangkat seed pertama dan apakah password sudah berubah. |
| API mengembalikan 401 setelah berganti mode | Gunakan profil browser terpisah. IAM native memakai kunci dan Redis berbeda. Jalankan [kombinasi IAM native](05-first-run.md#backend-iam-beserta-ui) agar semua validator memakai kunci yang sesuai. |
| Login berhasil tetapi API mengembalikan 403 | Periksa assignment role pada client `banking-frontend` dan permission operasi. Logout lalu login kembali. |
| Log memuat `connection refused` ke port 4318 | Periksa [discovery](http://iam.localhost:8081/.well-known/openid-configuration) dan status request login. Port 4318 dipakai exporter telemetry. |

Gunakan `.\dev.ps1 logs iam` untuk IAM server. Untuk IAM native, baca terminal proses Go. Samarkan data sensitif sebelum membagikan log.

## Referensi integrasi OIDC

Source backend dan UI berada di `infrastructure/iam/be-iam` dan `infrastructure/iam/fe-iam`. Keduanya dilacak di monorepo. Gunakan prosedur seed proyek ini dan hindari `db/seed/init.sql` dari upstream yang membawa akun contoh lain.

| Field | Nilai |
| --- | --- |
| client_id | `banking-frontend` |
| access_token_audience | `banking-api` |
| scope | `openid` |
| redirect URI | `http://iam.localhost:5174/auth/callback` |
| post-logout redirect URI | `http://iam.localhost:5174/auth/signed-out` |
| app role contoh | `example_editor` |
| permissions | `item:read`, `item:create`, `note:read`, `note:create` |

## URL, cookie dan validasi token

Nilai issuer harus persis `http://iam.localhost:8081`. Browser menggunakan port 8081 melalui tunnel, IAM native atau Docker lokal sesuai sesi. Container mengakses IAM dengan alias DNS `iam.localhost` di port 8081. Nilai issuer sama pada JWT, discovery, frontend, gateway, dan service. Jangan mengganti issuer backend menjadi `http://iam:8081` karena nilainya akan berbeda dengan klaim token.

Login UI tersedia di `http://iam.localhost:5173/signin`. Frontend tersedia di `http://iam.localhost:5174`. Origin di konfigurasi IAM dan callback registry harus sesuai. Host yang sama membantu cookie SameSite=Lax dikirim pada login browser session. Untuk development HTTP, cookie secure=false mengikuti source. Production HTTPS/cookie/TLS dan domain deployment adalah pekerjaan hardening terpisah.

Endpoint yang digunakan oleh kedua alur login tercantum di bawah ini.

- `/.well-known/openid-configuration`, `/authorize`, `/token`, `/jwks.json`, `/oidc/logout`.
- `/api/v1/oidc/session/login` dan `/api/v1/oidc/session/logout` untuk login UI existing, dengan Origin validation dan credentials cookie.
- `/api/v1/auth/register`, `/api/v1/auth/login`, `/api/v1/auth/refresh` dan `/api/v1/auth/logout` dipakai untuk alur legacy. Endpoint bisnis membutuhkan access token OIDC.

Endpoint `/token` hanya menerima `authorization_code`. Frontend memvalidasi state, nonce, PKCE dan signature ID token melalui JWKS. Logout lokal membersihkan sesi aplikasi. Logout terpusat memakai `end_session_endpoint` dan `id_token_hint`. Access token yang sudah diterbitkan tetap berlaku sampai kedaluwarsa.

Gateway dan setiap service memvalidasi signature RS256, issuer, audience, masa berlaku, `token_use=access` serta subject. JWKS disimpan di cache selama lima menit. Pengambilan key baru memerlukan koneksi IAM. Kedua service memeriksa permission setiap operasi di router HTTP dan interceptor gRPC.

Lihat [catatan pengujian browser](14-remote-verification.md#alur-browser) untuk alur yang sudah diperiksa.

---

← [05 · Jalankan dan login pertama kali](05-first-run.md) · [Indeks](README.md) · [07 · Kembali bekerja](07-remote-development.md) →
