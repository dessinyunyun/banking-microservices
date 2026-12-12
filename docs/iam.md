# IAM, akun awal dan login

Backend dan UI IAM adalah service terpisah yang source-nya dilacak langsung di monorepo. Compose lokal menggunakan named contexts `./infrastructure/iam/be-iam` dan `./infrastructure/iam/fe-iam`. Dockerfile server memakai source yang sama dari root. Revisi upstream dan lisensi tercatat di README. Jangan memakai seed init.sql dan Compose alternatif dari upstream untuk bootstrap banking.

Untuk laptop development, lihat [mode native](remote-development.md). Login IAM server dan native memakai database, password seed, Redis, dan kunci signing yang berbeda. Gunakan jendela privat baru ketika berpindah mode.

## Pilih lingkungan IAM

| Lingkungan | Kapan seed dijalankan | Lokasi password awal `superadmin` |
| --- | --- | --- |
| Server laptop kedua | Sekali saat [bootstrap server](server.md#bootstrap-satu-kali-pada-server-baru) | `/opt/banking/source/.secrets/iam-seed-admin-password` di WSL server |
| IAM native | `.\dev.ps1 migrate-dev iam` setelah menyiapkan database A dan B | `.dev/iam-admin-password` di laptop yang pertama melakukan seed |
| Docker lokal | `make iam-seed` setelah migrasi dan registrasi client | `.secrets/iam-seed-admin-password` di root project lokal |

Menjalankan `start` atau `deploy` tidak mengulangi seed. Untuk perubahan schema IAM di server, ikuti [prosedur migrasi](ci-cd.md#migrasi-dan-kegagalan). Seed mempertahankan password pengguna yang sudah ada.

## Bootstrap Docker lokal

Setelah `make setup`, periksa `.env` untuk lokasi direktori IAM dan SSH known_hosts. File `.secrets/iam.yaml` berisi konfigurasi IAM yang dihasilkan dari template; private key ada di `.secrets/oidc-private.pem`. Jangan commit keduanya. Setup memakai random credentials dan tidak menimpa file existing. Pada POSIX direktori secret dibatasi 0700; file runtime dibuat read-only agar user non-root container dapat membacanya. Pada Windows lindungi direktori dengan ACL pengguna Anda.

```sh
make build
make infra-up
make iam-migrate
make iam-register
make iam-seed
make iam-up
```

`iam-migrate` memakai binary admin IAM dan semua migration source sampai versi 11. `iam-register` menjalankan SQL integration melalui admin IAM, bukan repository bisnis. Keduanya bekerja pada database IAM baru milik project Compose ini. Jika mengintegrasikan IAM existing yang sudah berisi data, review registration SQL dan konfigurasi environment lebih dahulu; jangan menerapkan ulang baseline migration atau mengganti volume.

Registrasi aplikasi:

| Field | Nilai |
| --- | --- |
| client_id | `banking-frontend` |
| access_token_audience | `banking-api` |
| scope | `openid` |
| redirect URI | `http://iam.localhost:5174/auth/callback` |
| post-logout redirect URI | `http://iam.localhost:5174/auth/signed-out` |
| app role contoh | `example_editor` |
| permissions | `item:read`, `item:create`, `note:read`, `note:create` |

SQL registrasi bersifat insert-only dan dapat diulang untuk row yang sudah sama. Tidak mengaktifkan kembali row soft-deleted atau menimpa audience/callback existing. Jika client dengan nama sama sudah ada dengan konfigurasi berbeda, sesuaikan secara eksplisit melalui IAM; menjalankan seed ulang bukan mekanisme rekonsiliasi.

## Seed dan role pada Docker lokal

Setelah `make setup`, build image IAM, jalankan `make infra-up`, `make iam-migrate`, dan `make iam-register`, lalu jalankan `make iam-seed`. Alternatif tanpa Make dari root project:

```sh
docker compose run --rm --no-deps iam-seed
```

Command ini membuat user `superadmin` jika belum ada, dengan password acak dari `.secrets/iam-seed-admin-password` yang dibuat oleh setup. Password di-hash dengan bcrypt; tidak ditulis ke SQL atau log. Buka file tersebut secara lokal untuk mendapatkan password pertama. User existing mempertahankan password dan profilnya; seed tetap memasang role yang diperlukan. Akun soft-deleted ditolak. Mengubah file password tidak mengubah password akun existing.

| Role | Scope | Akses |
| --- | --- | --- |
| `super_admin` | IAM | Semua permission IAM aktif saat seed dijalankan, termasuk administrasi user, role, permission, dan authorization aplikasi. |
| `example_editor` | `banking-frontend` | Membaca dan membuat Item/Note; diberikan kepada `superadmin`. |
| `example_viewer` | `banking-frontend` | Membaca Item/Note; tersedia untuk assignment user lain. |

Nama `super_admin` mengikuti source IAM. Role global tersebut tidak otomatis memberi akses business service; assignment `example_editor` dibuat terpisah. Seed tidak memberikan wildcard untuk permission yang akan ditambahkan di masa depan. Jalankan ulang secara eksplisit bila perlu menyinkronkan permission IAM aktif.

Seed memakai satu transaksi dan lock agar dua proses seed ini tidak berjalan bersamaan. Pengulangan tidak menggandakan assignment aktif. Assignment aplikasi yang dicabut tidak dipulihkan diam-diam; jika assignment editor admin sudah soft-deleted, seed gagal dan perlu diselesaikan melalui administrasi IAM. Login ulang setelah assignment agar mendapatkan token dengan permission terbaru.

Login administrasi IAM di `http://iam.localhost:5173/signin`; untuk aplikasi utama buka `http://iam.localhost:5174/items`. Lihat [login pada dua laptop](first-run.md) atau [login Docker lokal](docker-local.md#8-siapkan-user-pertama-dan-login).

Jalur register manual tetap tersedia untuk user tambahan. `make iam-assign-demo` adalah alternatif untuk memberi `example_editor` kepada user `starter` existing, bukan bagian bootstrap admin. Jangan menjalankan `db/seed/init.sql` dari repository referensi karena membawa aplikasi dan akun contoh lain.

## URL, cookie, dan trust boundary

Issuer **exact** adalah `http://iam.localhost:8081`. Browser menggunakan port 8081 melalui tunnel, IAM native atau Docker lokal sesuai sesi. Container mengakses IAM dengan alias DNS `iam.localhost` di port 8081. Nilai issuer sama pada JWT, discovery, frontend, gateway, dan service. Jangan mengganti issuer backend menjadi `http://iam:8081` hanya untuk mengatasi DNS: string tersebut berbeda dengan klaim token.

Login UI: `http://iam.localhost:5173/signin`. Frontend: `http://iam.localhost:5174`. Origin di konfigurasi IAM dan callback registry harus sesuai. Host yang sama membantu cookie SameSite=Lax dikirim pada login browser session. Untuk development HTTP, cookie secure=false mengikuti source. Production HTTPS/cookie/TLS dan domain deployment adalah pekerjaan hardening terpisah.

Endpoint source yang dipakai:

- `/.well-known/openid-configuration`, `/authorize`, `/token`, `/jwks.json`, `/oidc/logout`.
- `/api/v1/oidc/session/login` dan `/api/v1/oidc/session/logout` untuk login UI existing, dengan Origin validation dan credentials cookie.
- `/api/v1/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout` di bawah prefix API adalah fitur legacy existing. Token dari flow legacy bukan token resource server banking.

Source OIDC `/token` hanya menerima `authorization_code`. Tidak ada OIDC refresh_token grant atau client_credentials. Frontend mempertahankan validasi state, nonce, PKCE, ID-token signature/JWKS dan sessionStorage, tanpa refresh retry baru. Local logout membersihkan session aplikasi; central logout memakai end_session_endpoint dan id_token_hint. Access token yang sudah diterbitkan tetap berlaku sampai expiry; logout bukan revocation instan lintas semua aplikasi.

Gateway dan tiap service memvalidasi RS256 signature, issuer, audience, expiry/not-before, token_use=access, serta subject. JWKS di-cache lima menit seperti starter; request normal tidak melakukan introspection sinkron ke IAM. Cache miss/refresh memerlukan IAM, tetapi tidak ada user-info header yang dijadikan sumber identitas. Permission exact diperiksa di router Item dan interceptor Note.

## Telemetry

IAM membuat exporter OTLP untuk tracing dan metrics. Tanpa collector, log dapat memuat kegagalan ekspor ke port 4318. Jika login bermasalah, periksa [discovery](http://iam.localhost:8081/.well-known/openid-configuration), origin browser, redirect URI dan log request IAM. Lihat [pengujian browser](remote-verification.md#alur-browser) untuk alur yang telah diverifikasi.
