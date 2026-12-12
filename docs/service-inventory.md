# Inventaris service dan port

File `infrastructure/server/services.json` menjadi acuan `scripts/dev.py` dan pemetaan perubahan di `infrastructure/server/deploy.py`. Kolom port berurutan HTTP lalu gRPC jika keduanya ada. Port WSL adalah target SSH di jaringan NAT. Semua port tunnel mendengarkan di `127.0.0.1` laptop utama. Nilai memori merupakan batas konfigurasi per container.

| Service dan lokasi source | Container | WSL | Tunnel lokal | Native | Dependensi dan kepemilikan | RAM |
| --- | --- | --- | --- | --- | --- | --- |
| `frontend` di `frontend/` | 80 | 15174 | 5174 | 5174 | API Gateway, OIDC IAM | 48 MiB |
| `iam-frontend` di `infrastructure/iam/fe-iam/` | 80 | 15173 | 5173 | 5173 | REST IAM | 48 MiB |
| `iam` di `infrastructure/iam/be-iam/` | 8081 | 18081 | 8081 | 8081 | iam-mysql, database `iam`, Redis, RSA | 192 MiB |
| `api-gateway` di `api-gateway/` | 8080 | 18080 | 8080 | 8080 | IAM, A HTTP, B gRPC, contracts | 128 MiB |
| `example-service-a` di `services/example-service-a/` | 8080, 50051 | 18082, 51051 | 18082, 51051 | 8082, 50051 | IAM, contracts, mysql `example_rest_db` | 128 MiB |
| `example-service-b` di `services/example-service-b/` | 8080, 50051 | 18083, 51052 | 18083, 51052 | 8083, 50052 | IAM, contracts, mysql `example_grpc_db` | 128 MiB |
| `mysql` | 3306 | 13306 | 13306 | — | `mysql-data`, A dan B terpisah | 480 MiB |
| `iam-mysql` | 3306 | 13307 | 13307 | — | `iam-mysql-data` | 480 MiB |
| `redis` | 6379 | 16379 | 16379 | — | IAM main, `redis-data` | 128 MiB |
| `redis-dev`, profil `dev-iam` | 6379 | 16380 | 16380 | — | IAM native, sementara | 96 MiB |
| `kafka`, profil `kafka` | 9092, 19092 | 19092 | 19092 | — | KRaft, `kafka-data`, belum ada consumer bisnis | 640 MiB |

Konfigurasi infrastruktur berada di `compose.yaml` dan `compose.server.yaml`. Compose project `banking-server` memberi prefiks pada volume. `iam-seed` hanya dijalankan sekali saat bootstrap. Sesi native menggantikan port tunnel yang sama untuk UI, gateway dan IAM. Port remote A dan B tetap terpisah agar gateway bisa berganti upstream sesuai pilihan. Klien Kafka di dalam Compose memakai `kafka:9092` dan klien native memakai `127.0.0.1:19092`.

## OIDC

Gunakan `http://iam.localhost:8081` persis untuk issuer dan discovery. Browser mengakses `http://iam.localhost:5173/signin` dan `http://iam.localhost:5174`, API utama memakai `http://localhost:8080/api/v1`. Redirect aplikasi berakhir di `/auth/callback` dan `/auth/signed-out`. OIDC memakai Authorization Code dengan PKCE, client `banking-frontend` dan audience `banking-api`. Di Compose, alias DNS IAM mempertahankan issuer. Di Go native, `APP_IAM_LOOPBACK=true` mengarahkan koneksi issuer tersebut ke loopback karena resolver Windows bisa gagal untuk `.localhost`. URL, header Host, validasi signature, issuer, audience dan pemeriksaan permission tetap digunakan. Login IAM native membutuhkan semua validator native karena key berbeda.

## Menambah komponen

1. Ikuti [pola microservice](adding-service.md) atau buat frontend dengan lockfile dan perintah `npm run dev` serta `npm run build`. Daftarkan nama yang sama di kedua file Compose dan di `services.json`, pilih port unik, healthcheck, batas memori dan tag `IMAGE_NAMA_SERVICE`. Cocokkan path dengan `build.sh` dan Dockerfile Go atau UI. Gunakan `services/<nama>` untuk backend standar. UI baru perlu ditambahkan ke pilihan install dan konfigurasi Vite di `scripts/dev.py` serta build UI dan konfigurasi Nginx bila berbeda.
2. Untuk backend, isi `db`, `account`, `upstream`, port dan `contracts` sesuai penggunaan sebenarnya. Siapkan database dan grant sendiri pada init volume baru serta langkah admin eksplisit pada volume lama. Tambahkan akun `_dev` pada `developer.py`, migration bootstrap di `manage.sh` dan variabel environment bila diperlukan. Perbarui profil lewat `.\dev.ps1 setup`. Jangan melakukan reset volume agar init berjalan lagi.
3. Tambahkan route HTTP atau RPC di gateway dan konfigurasi transport pasangannya. Perbarui proto, jalankan lint dan generation di `contracts/` lalu commit hasilnya. Daftarkan konsumen kontrak dan sinkronkan role, permission, CORS, serta redirect terdaftar jika dibutuhkan. SQL registrasi awal bersifat insert-only. Untuk client yang sudah ada, gunakan perubahan SQL terpisah yang diaudit dan idempoten.
4. Untuk infrastruktur opsional, gunakan profil, volume terpisah dan port WSL unik. Tambahkan forwarding serta operasi on/off hanya jika diperlukan. Periksa konflik job dan anggaran memori. Perbarui tabel di atas. Setelah perubahan masuk ke `main`, jalankan `.\dev.ps1 check` untuk membandingkan revisi lalu ikuti [deploy manual](ci-cd.md).
