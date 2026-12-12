# 13 · Docker lokal di satu mesin

Untuk dua laptop, ikuti [setup laptop utama](01-laptop-utama.md). Jika belum punya clone, gunakan [langkah clone](01-laptop-utama.md#alat-dan-clone) kemudian lanjutkan di sini. Di jalur satu mesin ini, hentikan sesi `dev.ps1 start` sebelum menjalankan Compose agar port loopback tidak bertabrakan. `dev.ps1 deploy` hanya menargetkan laptop kedua.

Panduan ini menjalankan seluruh aplikasi melalui Docker Compose untuk development lokal, dengan database baru milik project. **Jalankan semua perintah dari root project**, yaitu folder yang berisi `compose.yaml`, `Makefile`, dan direktori `frontend/`, `services/`, serta `infrastructure/`. Lokasi checkout di laptop bebas; tidak harus mengikuti path tertentu. Jalankan setiap tahap secara berurutan dan lanjutkan hanya setelah tahap sebelumnya berhasil.

## 1. Siapkan environment

Siapkan Docker Desktop dengan Linux engine aktif, Docker Compose yang mendukung `additional_contexts`, Git dengan akses SSH ke `go-common`, Python 3, serta OpenSSL yang tersedia di `PATH`. Build membutuhkan koneksi internet untuk mengambil image dan dependency.

Periksa dari terminal yang akan dipakai:

```sh
docker info
docker compose version
git --version
python --version
openssl version
```

Jika `openssl` tidak dikenali di PowerShell, buka Git Bash bawaan Git for Windows dan periksa `openssl version` dari terminal itu. Pastikan Python, Docker dan SSH juga tersedia di terminal yang menjalankan perintah terkait.

Di Windows, buka terminal PowerShell atau Git Bash pada root project. Jika terminal sudah berada di folder tersebut, tidak perlu berpindah direktori. Seluruh langkah Compose di panduan ini tetap dijalankan dari root, termasuk build frontend dan migrasi service; tidak perlu masuk ke folder `frontend/` atau `services/`.

Perintah utama panduan ini tidak membutuhkan GNU Make, Go, atau Node di host. Go dan Node tersedia dalam image build. Jika ingin memakai shortcut `make`, siapkan GNU Make dan jalankan melalui Git Bash/WSL karena Makefile memakai `sh`. Pada Linux yang hanya menyediakan `python3`, ganti `python` dengan `python3`.

## 2. Periksa source IAM

Kedua aplikasi sudah menjadi direktori biasa di monorepo. Pastikan ada `infrastructure/iam/be-iam/go.mod` dan `infrastructure/iam/fe-iam/package-lock.json`. Tidak perlu clone tambahan. Root Compose memakai kedua direktori sebagai named build contexts.

## 3. Siapkan SSH untuk build

Build Go memakai SSH agent untuk mengambil module privat, serta file `known_hosts` untuk memverifikasi GitHub. Pastikan key GitHub yang berhak mengakses repository sudah dimuat ke agent:

```sh
ssh-add -l
ssh -T git@github.com
```

Pesan GitHub bahwa autentikasi berhasil tetapi shell tidak tersedia adalah hasil yang diharapkan; perintah `ssh -T` dapat mengembalikan exit code nonzero meskipun autentikasi berhasil. Jika host belum dikenal, verifikasi fingerprint melalui dokumentasi resmi GitHub sebelum menerima host key.

Jika belum ada agent, contoh berikut khusus **Git Bash/WSL**, dengan path key disesuaikan ke key Anda:

```sh
eval "$(ssh-agent -s)"
ssh-add ~/.ssh/id_ed25519
```

Jalankan build dari terminal yang sama agar `SSH_AUTH_SOCK` tersedia. Agent Windows native belum tentu dapat diteruskan oleh BuildKit; jika muncul error SSH socket, gunakan terminal Git Bash/WSL dengan agent yang kompatibel. BuildKit memakai socket SSH agent. Private key tetap berada di host.

## 4. Buat konfigurasi lokal

```sh
python scripts/setup.py
```

Script membuat `.env`, `.secrets/iam.yaml`, RSA signing key `.secrets/oidc-private.pem`, `frontend/.env`, password awal admin di `.secrets/iam-seed-admin-password`, serta `config/local.yaml` untuk kedua contoh service. Password database dan secret IAM dihasilkan secara acak. Script tidak menjalankan container, migrasi, atau membuat user login; file yang sudah ada tidak ditimpa.

Periksa nilai berikut di `.env`:

```dotenv
IAM_SOURCE=./infrastructure/iam/be-iam
IAM_FRONTEND_SOURCE=./infrastructure/iam/fe-iam
```

Pastikan `SSH_KNOWN_HOSTS` menunjuk file `known_hosts` yang benar-benar ada. Setup mengisinya berdasarkan home pengguna yang menjalankan Python, sehingga path mengikuti pengguna dan laptop tempat setup dijalankan. Jika lokasinya berbeda, sesuaikan nilai tersebut dengan lokasi file Anda; gunakan tanda kutip ganda bila path mengandung spasi atau apostrof.

Jika memakai WSL, gunakan path yang bisa dibaca dari environment WSL. Simpan `.env` dan `.secrets/` secara lokal; keduanya diabaikan oleh Git. Untuk setup yang sudah pernah dijalankan, perbaiki nilai path secara manual bila masih menunjuk lokasi lama.

Pastikan `iam.localhost` dapat diakses sebagai loopback di host. Jika resolver tidak mengenalinya, tambahkan baris berikut ke hosts file dengan hak administrator:

```text
127.0.0.1 iam.localhost
```

Lokasi hosts: `C:/Windows/System32/drivers/etc/hosts` pada Windows atau `/etc/hosts` pada Linux/macOS. Container memperoleh alias `iam.localhost` melalui jaringan Compose.

## 5. Validasi konfigurasi dan build image

```sh
docker compose --profile kafka config --quiet
docker compose build
```

Validasi yang berhasil tidak mencetak output. Build pertama dapat memerlukan waktu untuk mengunduh dependency. Profil Kafka hanya diperiksa pada perintah pertama; Kafka tidak ikut dijalankan secara default.

## 6. Jalankan database dan migrasi

Mulai MySQL bisnis, MySQL IAM, dan Redis, lalu tunggu healthcheck berhasil:

```sh
docker compose up -d --wait mysql iam-mysql redis
```

Jalankan migrasi IAM, lalu daftarkan client OIDC dan permission aplikasi:

```sh
docker compose run --rm --no-deps --entrypoint /app/bin/admin iam migrate /run/secrets/iam_config up
docker compose run --rm --no-deps --entrypoint /app/bin/admin iam seed /run/secrets/iam_config /app/integration/banking-client.sql
```

Jalankan migrasi database milik kedua business service:

```sh
docker compose run --rm --no-deps --entrypoint /app/bin/admin example-service-a migrate /app/config/example.yaml up
docker compose run --rm --no-deps --entrypoint /app/bin/admin example-service-b migrate /app/config/example.yaml up
```

Setelah migrasi dan registrasi IAM berhasil, buat user admin serta role:

```sh
docker compose run --rm --no-deps iam-seed
```

Seed membuat username `superadmin`, role IAM `super_admin`, serta assignment aplikasi `example_editor`. Role `example_viewer` juga disiapkan untuk akses baca saja. Password awal dibaca dari `.secrets/iam-seed-admin-password`, lalu disimpan sebagai hash bcrypt di database. Ikuti [cara mengambil password lokal](06-iam.md#iam-docker-lokal). Jangan commit atau membagikannya. Seed tidak mencetak password.

Seed dijalankan **setelah `iam-migrate` dan `iam-register`, sebelum login pertama**; server IAM tidak perlu berjalan. Semua perubahan seed dilakukan dalam satu transaksi. Jika user sudah ada, password dan profilnya dipertahankan, sedangkan role yang diperlukan dipasang. Akun yang soft-deleted tidak dipulihkan otomatis. File password hanya berlaku untuk akun yang baru dibuat oleh seed, bukan untuk akun existing.

Registrasi memakai client ID `banking-frontend`, audience `banking-api`, dan callback `http://iam.localhost:5174/auth/callback`. SQL registrasi tidak membuat akun pengguna. Jangan menjalankan seed akun bawaan dari repository referensi IAM untuk mengikuti panduan ini.

Langkah ini ditujukan untuk database development project. Jika memakai database IAM yang sudah berisi data, tinjau migrasi dan registrasinya lebih dahulu sesuai [panduan IAM](06-iam.md).

## 7. Jalankan aplikasi

```sh
docker compose up -d
docker compose ps
docker compose logs --tail=100 iam api-gateway example-service-a example-service-b
```

Frontend memakai Vite dev server, sehingga tunggu sampai prosesnya siap. Buka URL berikut:

| Fungsi | URL |
| --- | --- |
| Aplikasi utama | http://iam.localhost:5174/items |
| IAM login UI | http://iam.localhost:5173/signin |
| OIDC discovery | http://iam.localhost:8081/.well-known/openid-configuration |
| Gateway health | http://localhost:8080/health |

Gateway health hanya memeriksa liveness; login dan operasi data tetap perlu diperiksa. Gunakan hostname `iam.localhost` untuk aplikasi utama dan IAM, karena redirect URI OIDC harus cocok persis dengan registrasi.

## 8. Siapkan user pertama dan login

User `superadmin` sudah dibuat pada tahap 6, sehingga tidak perlu register manual. Gunakan password dari file lokal `.secrets/iam-seed-admin-password` jika akun baru dibuat oleh seed. Jika akun sudah ada sebelumnya, gunakan password akun yang lama.

Untuk administrasi IAM, login di `http://iam.localhost:5173/signin`. Role IAM bernama `super_admin`, mengikuti konvensi source IAM; akses Item/Note berasal dari role aplikasi `example_editor` yang terpisah. Role `example_viewer` tersedia tetapi tidak diberikan kepada admin karena akses baca sudah tercakup oleh editor.

Buka `http://iam.localhost:5174/items`, ikuti redirect ke login IAM, lalu masuk menggunakan akun tersebut. Setelah callback, halaman Items seharusnya bisa dibuka. Coba membuat Item dan Note dari aplikasi, lalu muat ulang halaman untuk memeriksa penyimpanan data. Role contoh menyediakan `item:read`, `item:create`, `note:read`, dan `note:create`.

Jika login dilakukan sebelum role diberikan, logout lalu login kembali agar mendapatkan access token baru. Token dari endpoint register/login legacy tidak dipakai langsung sebagai access token business service; aplikasi memperoleh token melalui alur OIDC.

## 9. Pemakaian berikutnya

Untuk menghentikan semua container project, termasuk Kafka jika pernah dijalankan, tanpa menghapus volume:

```sh
docker compose --profile kafka down
```

Untuk menjalankan kembali setelah setup awal selesai:

```sh
docker compose up -d
```

Tidak perlu membuat ulang secret, user, atau registrasi client setiap kali start. Seed boleh diulang dengan perintah yang sama; password existing tidak direset. Mengubah file password tidak merotasi password akun existing. Jalankan migrasi lagi ketika ada migration baru. Source aplikasi disalin ke image saat build; setelah mengubah source, jalankan `docker compose build` lalu `docker compose up -d`.

Perintah operasional tambahan:

```sh
docker compose logs -f --tail=100
docker compose --profile kafka ps
docker compose --profile kafka up -d kafka
```

`Ctrl+C` saat mengikuti log hanya menghentikan tampilan log. Kafka opsional dan belum dipakai oleh alur Item/Note.

## Troubleshooting

| Gejala | Pemeriksaan dan tindakan |
| --- | --- |
| `dockerDesktopLinuxEngine` tidak ditemukan atau daemon tidak terhubung | Jalankan Docker Desktop dengan Linux engine, lalu ulangi `docker info`. |
| `python` atau `openssl` tidak ditemukan | Pastikan executable ada di `PATH` terminal tersebut; gunakan `python3` jika itu nama interpreter yang tersedia. |
| Build gagal dengan SSH socket, `Permission denied (publickey)`, atau host verification | Periksa agent dengan `ssh-add -l`, akses GitHub, dan path `SSH_KNOWN_HOSTS`; jalankan build dari terminal dengan agent yang kompatibel. |
| Build context IAM tidak ditemukan | Periksa keberadaan kedua direktori IAM di monorepo dan nilai `IAM_SOURCE`/`IAM_FRONTEND_SOURCE` di `.env`; setup tidak memperbarui `.env` existing. |
| Port 5173, 5174, 8080, atau 8081 sudah digunakan | Hentikan aplikasi lokal yang memakai port tersebut. Jika port perlu diganti, sinkronkan Compose, CORS, issuer, dan registrasi callback sesuai panduan IAM. |
| MySQL menolak password | Periksa apakah volume dibuat dengan password berbeda. Init user hanya berlaku pada volume baru; perubahan `.env` tidak merotasi password database. Jangan menghapus volume untuk memperbaiki config. |
| Tabel tidak ditemukan | Periksa keberhasilan migrasi IAM dan kedua business service pada tahap 6. |
| Login gagal, callback tidak cocok, atau cookie tidak terbaca | Akses aplikasi melalui `http://iam.localhost:5174`, periksa discovery dan log IAM, lalu cocokkan URL dengan registrasi client. |
| Request bisnis menghasilkan 403 | Pastikan user mendapat role aplikasi dan lakukan login ulang setelah assignment. |
| Log IAM berisi error exporter ke port 4318 | Revision IAM ini selalu mengaktifkan telemetry, sedangkan Compose belum menyertakan collector. Periksa log startup lain dan discovery untuk menentukan status aplikasi. |

Jangan gunakan `docker compose down -v` untuk restart biasa karena menghapus volume database. Detail konfigurasi, cookie, dan permission tersedia di [06-iam.md](06-iam.md); struktur aplikasi dijelaskan di [09-architecture.md](09-architecture.md).

## Jika project sudah pernah dijalankan sebelum seed admin tersedia

Jalankan dari root project:

```sh
python scripts/setup.py
docker compose build iam
docker compose up -d --wait iam-mysql redis
```

Kemudian jalankan migrasi IAM dan registrasi client dari tahap 6, disusul `docker compose run --rm --no-deps iam-seed`. Setup menambahkan file password yang belum ada dan mempertahankan konfigurasi lama. Tidak perlu menghapus volume atau mendaftar user melalui endpoint register.

## Verifikasi

Validasi Compose, build image IAM dan pengulangan seed admin pada database lokal berhasil. Seed mempertahankan akun yang sudah ada. Untuk pengujian browser dan deployment dua laptop, lihat [hasil verifikasi server](14-remote-verification.md).

---

← [12 · Tambahkan service](12-adding-service.md) · [Indeks](README.md) · [14 · Hasil verifikasi sebelumnya](14-remote-verification.md) →
