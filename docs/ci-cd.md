# Rilis ke laptop kedua

Targetnya [dessinyunyun/banking-microservices](https://github.com/dessinyunyun/banking-microservices) dengan visibilitas private. Source IAM ada di Git sebagai direktori biasa. Revisi asal dan lisensi tercantum di [README](../README.md). Dependency go-common tetap terpisah dan berversi. Gunakan feature branch untuk pengembangan. Tinjau perubahan sebelum masuk ke `main`, khususnya workflow, file build, Compose, migration dan script deployment.

## Runner khusus repository

Workflow `.github/workflows/deploy.yml` hanya menerima push ke `main`, termasuk hasil merge, dengan guard nama repo serta visibilitas private. Tidak ada event PR. Gunakan akses tulis hanya untuk pihak tepercaya. Jangan izinkan workflow lain atau PR dari sumber tak tepercaya memakai mesin ini. Orang yang dapat mengubah workflow dan menjalankan job di runner berpotensi menguasai mesin. Label runner sendiri tidak memberikan isolasi.

Runner berjalan sebagai `banking-runner` di Ubuntu WSL dengan Docker lokal, tanpa sudo atau login Windows Administrator untuk job. Akses grup Docker [memberikan kendali setara root](https://docs.docker.com/engine/install/linux-postinstall/). Akun ini harus disetujui administrator. Checkout memakai token Actions `contents: read` tanpa menyimpan kredensial Git. Tidak ada key administrasi server untuk checkout atau build. Hindari menampilkan `.env`, hasil penuh `compose config`, token dan log autentikasi di Actions.

1. Setelah bootstrap dan pembuatan repo private, periksa `gh api user --jq .login` di laptop utama. Gunakan akun admin repo. Pada server baru tempatkan [arsip Linux x64 v2.339.0](https://github.com/actions/runner/releases/tag/v2.339.0) di `/opt/banking/state/runner.tar.gz`. Installer memeriksa SHA-256. Untuk versi lain, verifikasi checksum resmi dan review installer sebelum menggantinya.
2. Setelah menyetujui akses Docker, jalankan `python scripts/register-runner.py --approve-docker-access` dari root laptop utama. Script menggunakan sesi GitHub CLI pengguna untuk meminta token registrasi repo dan mengirimkannya melalui stdin SSH. Token tidak perlu diketik ke command, dibagikan atau dijadikan secret permanen.
3. `infrastructure/server/install-runner.sh` menjalankan config unattended di `/home/banking-runner/actions-runner`. `start-runner.sh` dijalankan saat instalasi dan oleh task Windows setelah login. Proses detached menggunakan `flock`. Cek status **Online** pada Settings → Actions → Runners, label `banking-server` dan `gh api repos/dessinyunyun/banking-microservices/actions/runners --jq '.runners[] | [.name,.status,.busy]'`.
4. Jika antrean tertahan, periksa label, akses Actions repo, Wi-Fi, waktu sistem, `.\dev.ps1 recover`, `/home/banking-runner/runner.log` dan `_diag`. Jika registrasi dicabut, tinjau entri lama sebelum menggantinya. Jangan gunakan runner ini di repository publik.

## Pemilihan komponen dan validasi

Actions memakai checkout dengan riwayat penuh. Concurrency per server dan file lock `/opt/banking/state/deploy.lock` mencegah deploy paralel. `deploy.py` membandingkan commit kandidat dengan `state/revision` terakhir yang sehat, termasuk perubahan yang tertinggal dari job gagal atau terlewati. File yang dipindahkan dilihat sebagai penghapusan dan penambahan.

| Perubahan | Build |
| --- | --- |
| Path aplikasi di [inventaris](service-inventory.md) | Hanya aplikasi terkait |
| `contracts/` | Buf lint dan A, B serta gateway |
| `infrastructure/iam/seed-admin/` | Image IAM, tanpa mengulang seed |
| `go.Dockerfile` | Empat aplikasi Go |
| `ui.Dockerfile` atau `nginx.conf` | Kedua UI |
| `services.json` | Entri aplikasi yang berubah |
| `.dockerignore` atau `infrastructure/server/build.sh` | Seluruh image yang memakai proses build bersama |
| Compose | Bandingkan hash konfigurasi efektif, terapkan perubahan aplikasi terkait tanpa wajib rebuild |
| Dokumentasi | Tidak ada build atau restart jika semua aplikasi sehat |

Aplikasi yang tidak sehat juga masuk rekonsiliasi. `python3 infrastructure/server/deploy.py --plan` dari checkout Git di WSL menampilkan kandidat build, bukan hasil akhir perbandingan Compose. Initial main membangun semua aplikasi bila belum ada revision. Image lokal `banking-<service>:<sha>` dapat digunakan lagi untuk SHA yang sama. Build serial mencakup `go mod verify`, `go build -mod=readonly`, atau `npm ci` dan `npm run build`. Validasi ini tidak mengukur test coverage. Expectation migrasi IAM sudah diselaraskan ke versi 11. Integration test yang mereset schema hanya boleh memakai database disposable.

`compose up --no-deps --no-build --wait` melakukan rollout aplikasi terpilih. Script memeriksa health sebelum menyimpan `state/revision`, `state/release-path` dan `state/images.env`. Tag tiap aplikasi dapat berasal dari SHA lama jika aplikasi itu tidak berubah. Lihat `.\dev.ps1 status` dan `ssh banking-server "wsl.exe -d Ubuntu -u root -- cat /opt/banking/state/images.env"`. Deploy tidak mengatur proses native atau tunnel. Request ke service remote yang sedang diganti dapat terputus sebentar.

## Migrasi dan kegagalan

- Bootstrap, registrasi OIDC dan seed bukan bagian dari rilis rutin. Perubahan migration, init database, SQL registrasi atau template IAM menghentikan otomatisasi untuk review operator. Gunakan perubahan kompatibel bertahap agar aplikasi lama masih dapat berjalan. Tinjau callback dan izin yang sudah ada sebelum mengubah registrasi client.
- Sebelum mengubah schema main, simpan dump database pemilik di direktori privat server, misalnya dari shell root WSL dengan `umask 077` lalu `docker exec banking-server-mysql-1 sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysqldump -uroot --single-transaction --routines --triggers example_rest_db' > /opt/banking/state/example_rest_db-$(date +%s).sql`. Periksa keberhasilan exit, ukuran dan restore di database disposable. Sesuaikan container dan nama DB untuk B atau IAM. Simpan salinan terenkripsi terpisah. Jangan unggah dump ke Git.
- Setelah review, backup, persetujuan dan penerapan migration terarah dari image kandidat, operator mencatat persetujuan dengan `touch /opt/banking/state/schema-reviewed-<sha>` di WSL dan mengulang job. Ganti placeholder dengan SHA penuh. Untuk perubahan infra, terapkan secara manual dan verifikasi terlebih dahulu sebelum marker `infra-reviewed-<sha>`. Jika riwayat Git berbeda, rekonsiliasi baseline secara manual sebelum `baseline-<sha>`. Marker hanya bukti review, tidak menjalankan SQL.
- Kegagalan build membiarkan aplikasi lama tetap aktif. Bila readiness gagal, script mencoba mengembalikan aplikasi yang terkena dampak menggunakan manifest sebelumnya. Periksa health dan log jika pemulihan juga gagal. Revision tidak dimajukan untuk job yang gagal. Untuk rollback manual setelah rilis berhasil, periksa dahulu `state/previous-revision`, ketersediaan image dan kompatibilitas schema. Dari checkout WSL jalankan `python3 infrastructure/server/deploy.py --rollback` lalu periksa status. Hanya satu rilis aplikasi sebelumnya yang disimpan sebagai target manual. Tidak ada rollback database otomatis atau penghapusan volume.
- Jika dependency privat baru belum ada, sinkronkan dari laptop utama dengan `python scripts/sync-go-cache.py` lalu ulangi job. Jika swap terus bertambah saat build, periksa pemakaian aktual sebelum mempertimbangkan build di GitHub-hosted runner dan pull dari registry. Alternatif tersebut memerlukan akses paket, kredensial baca/tulis terbatas dan evaluasi kuota menit, storage serta transfer.
