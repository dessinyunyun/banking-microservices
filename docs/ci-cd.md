# Rilis ke laptop kedua

Targetnya [dessinyunyun/banking-microservices](https://github.com/dessinyunyun/banking-microservices) dengan visibilitas private. Source IAM ada di Git sebagai direktori biasa. Revisi asal dan lisensi tercantum di [README](../README.md). Dependency go-common tetap terpisah dan berversi. Gunakan feature branch untuk pengembangan. Tinjau perubahan sebelum masuk ke `main`, khususnya workflow, file build, Compose, migration dan script deployment.

## Deploy jika diperlukan

Dari root project di laptop utama, jalankan satu perintah sesuai kebutuhan. Terminal development boleh tetap terbuka.

```powershell
.\dev.ps1 check
.\dev.ps1 deploy
.\dev.ps1 status
```

- `check` membandingkan SHA GitHub `main` dengan revisi terakhir yang berhasil di laptop kedua. Jika berbeda, buka tautan perbandingan untuk meninjau perubahan. Perintah ini tidak mengunduh source atau mengubah server.
- `deploy` melakukan pengecekan yang sama. Bila revisi sudah cocok, perintah langsung selesai. Jika ada pembaruan, laptop utama mengambil riwayat main dari origin, menyiapkan Git bundle dan mengirimkannya ke laptop kedua lewat SSH. Tidak perlu menjalankan check terlebih dahulu. Tidak ada scheduler atau proses polling di latar belakang.
- Gunakan clone penuh dengan akses baca GitHub dan alias SSH `banking-server`. Push atau merge seperti biasa. Server tetap pada versi sebelumnya sampai Anda menjalankan deploy. Branch lokal dan file kerja tidak dipindahkan. Perubahan yang belum masuk ke main tidak terkirim.
- `status` memeriksa kesehatan container. Jika versi sama tetapi aplikasi bermasalah, gunakan logs dan restart terarah. Menjalankan deploy tanpa perubahan tidak memperbaiki container yang berhenti.

## Konfigurasi server

Laptop kedua memakai akun Linux `banking-runner` untuk menjalankan Docker. Akses grup Docker [memberikan kendali setara root](https://docs.docker.com/engine/install/linux-postinstall/). Pada instalasi baru setelah bootstrap, administrator yang menyetujui akses tersebut menjalankan `bash infrastructure/server/install-runner.sh --approve-docker-access --manual-only` dari `/opt/banking/source` di WSL. Mode ini tidak membutuhkan paket runner atau token GitHub. Pertahankan script `infrastructure/server/receive.sh` di checkout admin tersebut. Tinjau perubahan script admin secara terpisah sebelum memasangnya.

Laptop utama memverifikasi origin dan SHA main. Server memeriksa SHA bundle, hubungan riwayat Git dan revisi aktif sebelum deploy. Checkout khusus berada di `/home/banking-runner/banking-main`. Transfer pertama bisa mencakup seluruh riwayat, berikutnya cukup selisih dari revisi aktif. Jika riwayat divergen, hentikan rilis dan periksa asal perubahannya. Jangan force push atau reset checkout server.

GitHub Actions tidak diperlukan. Workflow lama dinonaktifkan di repo dan hanya mendeklarasikan pemicu manual. Penanda `/opt/banking/state/actions-paused` mencegah startup listener meski registrasi lama masih tersimpan. Status runner offline di GitHub sesuai dengan mode ini.

## Pemilihan komponen dan validasi

File lock `receive.lock` melindungi checkout selama transfer dan `deploy.lock` mencegah deployment paralel. `deploy.py` membandingkan commit kandidat dengan `state/revision` terakhir yang sehat, termasuk perubahan yang tertinggal dari job gagal atau terlewati. File yang dipindahkan dilihat sebagai penghapusan dan penambahan.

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
- Setelah review, backup, persetujuan dan penerapan migration terarah dari image kandidat, operator mencatat persetujuan dengan `touch /opt/banking/state/schema-reviewed-<sha>` di WSL dan menjalankan ulang `.\dev.ps1 deploy`. Ganti placeholder dengan SHA penuh. Untuk perubahan infra, terapkan secara manual dan verifikasi terlebih dahulu sebelum marker `infra-reviewed-<sha>`. Jika riwayat Git berbeda, rekonsiliasi baseline secara manual sebelum `baseline-<sha>`. Marker hanya bukti review, tidak menjalankan SQL.
- Kegagalan build membiarkan aplikasi lama tetap aktif. Bila readiness gagal, script mencoba mengembalikan aplikasi yang terkena dampak menggunakan manifest sebelumnya. Periksa health dan log jika pemulihan juga gagal. Revision tidak dimajukan untuk job yang gagal. Untuk rollback manual setelah rilis berhasil, periksa dahulu `state/previous-revision`, ketersediaan image dan kompatibilitas schema. Dari checkout WSL jalankan `python3 infrastructure/server/deploy.py --rollback` lalu periksa status. Hanya satu rilis aplikasi sebelumnya yang disimpan sebagai target manual. Tidak ada rollback database otomatis atau penghapusan volume.
- Jika dependency privat baru belum ada, sinkronkan dari laptop utama dengan `python scripts/sync-go-cache.py` lalu ulangi `.\dev.ps1 deploy`. Jika swap terus bertambah saat build, periksa pemakaian aktual sebelum mempertimbangkan build di GitHub-hosted runner dan pull dari registry. Alternatif tersebut memerlukan akses paket, kredensial baca/tulis terbatas dan evaluasi kuota menit, storage serta transfer.
