# 08 · Deploy manual dari GitHub ke laptop kedua

**Anda yang menentukan kapan server diperbarui.** Push atau merge ke [`main`](https://github.com/dessinyunyun/banking-microservices/tree/main) menyimpan perubahan di GitHub. Laptop kedua tetap menjalankan versi terpasang sampai Anda menjalankan `deploy`. Tidak ada polling berkala, timer, atau job GitHub Actions yang diperlukan.

## Menjalankan deploy

Gunakan PowerShell di **root project pada laptop utama**. Anda memerlukan clone penuh, akses Git ke repository private dan koneksi SSH `banking-server`. Ikuti [persiapan laptop utama](01-laptop-utama.md) dan [aktivasi deploy manual](04-bootstrap-server.md#aktifkan-deploy-manual) jika belum siap. Perintah ini dapat dijalankan dari terminal kedua tanpa menutup sesi native.

| Langkah | Perintah | Hasil |
| --- | --- | --- |
| 1. Tinjau perubahan, opsional | `.\dev.ps1 check` | Menampilkan SHA server dan GitHub. Jika berbeda, ada tautan perbandingan. Source tidak diunduh. |
| 2. Terapkan versi terbaru | `.\dev.ps1 deploy` | Memeriksa ulang `main`, mengirim perubahan dan menjalankan deployment selektif di laptop kedua. |
| 3. Verifikasi | `.\dev.ps1 status` | Menampilkan revisi yang tercatat, kondisi container, penggunaan memori dan disk. |

Untuk langsung memperbarui server cukup jalankan perintah ini sekali.

```powershell
.\dev.ps1 deploy
```

`deploy` selalu mengambil versi GitHub `main` pada saat perintah dijalankan. Perintah ini tidak melakukan push, berpindah branch, atau mengirim perubahan lokal yang belum masuk ke `main`. Jika ada commit baru setelah `check`, tinjau lagi perbandingan sebelum deploy.

## Membaca hasil

Contoh berikut memakai SHA pendek dari [uji deploy manual](14-remote-verification.md#deploy-manual).

```text
Server: 6248847f107d   GitHub main: 96bc11fec076
Update available: https://github.com/dessinyunyun/banking-microservices/compare/6248847f107dc5655cc9972560c07ab9c3cf349e...96bc11fec0768923688e5c573b9094fdd3dd00d4
Run dev.ps1 deploy to apply main.
```

- `Update available` berarti versi berbeda. Buka tautan untuk melihat perubahan sejak rilis server terakhir.
- `Already up to date` berarti SHA sama. Proses selesai tanpa mengunduh source, build atau restart. Gunakan `status` jika ada aplikasi yang bermasalah.
- `Affected: []` berarti tidak ada aplikasi yang perlu dibangun. Untuk perubahan Compose, konfigurasi efektif masih diperiksa. Perubahan dokumentasi saja dapat memajukan revisi tanpa mengganti container yang sehat.
- `Deployment reconciled` diikuti SHA menandakan server mencatat revisi yang berhasil. Jalankan `.\dev.ps1 check` lagi untuk memastikan apakah sudah ada commit lebih baru.

### Contoh rilis Service A

Jika hanya kode `services/example-service-a/` berubah dan semua aplikasi sehat, hanya A dibangun dan diganti. Gateway, B, IAM dan database tetap berjalan. Permintaan ke A bisa terputus sebentar. A yang berjalan native di laptop utama tidak ikut berubah.

## Jika perintah gagal

| Gejala | Tindakan |
| --- | --- |
| SSH tidak terhubung | Periksa `ssh -o BatchMode=yes banking-server hostname` lalu ikuti [pemulihan server](04-bootstrap-server.md#startup-dan-pemulihan). |
| Origin tidak sesuai atau akses GitHub ditolak | Periksa `git remote get-url origin` dan `git ls-remote origin refs/heads/main`. Pastikan origin menunjuk repository banking dan akun memiliki akses baca. |
| Main berubah saat diambil | Ulangi `check`, tinjau perubahan terbaru, lalu jalankan `deploy` kembali. |
| Deploy lain sedang berjalan | Tunggu sampai proses tersebut selesai. Periksa `status` sebelum mencoba kembali. |
| Versi `go-common` belum tersedia | Jalankan `python scripts/sync-go-cache.py` dari laptop utama dengan akses baca modul, lalu ulangi `deploy`. |
| Perubahan schema atau infrastruktur perlu ditinjau | Ikuti [prosedur operator](#migrasi-dan-kegagalan) sebelum mencoba kembali. |
| SHA sama tetapi service bermasalah | Periksa `.\dev.ps1 logs example-service-a`. Jika perlu, gunakan `.\dev.ps1 restart example-service-a` untuk memulai ulang versi yang sama. |

### Perubahan hanya pada dokumentasi

Jika `check` menunjukkan bahwa GitHub lebih baru dan perbandingan hanya berisi dokumentasi, Anda boleh menunggu rilis aplikasi berikutnya. Versi server akan tetap tertinggal di hasil `check` sampai `deploy` dijalankan. Saat Anda menjalankannya, perubahan sejak rilis terakhir ikut diperiksa sekaligus.

## Konfigurasi server

Laptop kedua memakai akun Linux `banking-runner` untuk menjalankan Docker. Akses grup Docker [memberikan kendali setara root](https://docs.docker.com/engine/install/linux-postinstall/). Ikuti [aktivasi satu kali setelah bootstrap](04-bootstrap-server.md#aktifkan-deploy-manual). Pertahankan script `infrastructure/server/receive.sh` di checkout admin tersebut. Tinjau perubahan script admin secara terpisah sebelum memasangnya.

Di laptop utama, `scripts/release.py` memeriksa origin dan SHA main, lalu mengirim Git bundle melalui SSH. Di laptop kedua, `infrastructure/server/receive.sh` menerima bundle sebagai pengguna `banking-runner`. Server memeriksa SHA bundle, hubungan riwayat Git dan revisi aktif sebelum deploy. Checkout khusus berada di `/home/banking-runner/banking-main`. Transfer pertama bisa mencakup seluruh riwayat, berikutnya cukup selisih dari revisi aktif. Jika riwayat divergen, hentikan rilis dan periksa asal perubahannya. Jangan force push atau reset checkout server.

GitHub Actions tidak diperlukan. Workflow lama dinonaktifkan di repo dan hanya mendeklarasikan pemicu manual. Penanda `/opt/banking/state/actions-paused` mencegah startup listener meski registrasi lama masih tersimpan. Status runner offline di GitHub sesuai dengan mode ini.

## Pemilihan komponen dan validasi

File lock `receive.lock` melindungi checkout selama transfer dan `deploy.lock` mencegah deployment paralel. `deploy.py` membandingkan commit kandidat dengan `state/revision` terakhir yang sehat, termasuk perubahan yang tertinggal dari rilis yang gagal atau terlewati. File yang dipindahkan dilihat sebagai penghapusan dan penambahan.

| Perubahan | Build |
| --- | --- |
| Path aplikasi di [inventaris](10-service-inventory.md) | Hanya aplikasi terkait |
| `contracts/` selain dokumentasi | Buf lint serta build aplikasi dengan `contracts: true`, saat ini A, B dan gateway |
| `infrastructure/iam/seed-admin/` | Image IAM, tanpa mengulang seed |
| `go.Dockerfile` | Empat aplikasi Go |
| `ui.Dockerfile` atau `nginx.conf` | Kedua UI |
| `services.json` | Entri aplikasi yang berubah |
| `.dockerignore` atau `infrastructure/server/build.sh` | Seluruh image yang memakai proses build bersama |
| Compose | Bandingkan hash konfigurasi efektif, terapkan perubahan aplikasi terkait tanpa wajib rebuild |
| Dokumentasi | Tidak ada build atau restart jika semua aplikasi sehat |

Saat ada revisi baru, aplikasi yang tidak sehat juga masuk daftar. Build berjalan satu per satu. Untuk backend, script menjalankan `go mod verify` dan `go build -mod=readonly`. Untuk frontend, script menjalankan `npm ci` dan `npm run build`. Image lokal `banking-<service>:<sha>` bisa dipakai kembali untuk SHA yang sama.

Untuk diagnosis operator, `python3 infrastructure/server/deploy.py --plan` di checkout penerima WSL membandingkan HEAD yang sudah diterima dengan revisi aktif. Perintah ini tidak menghubungi GitHub atau menghitung hasil akhir perbandingan Compose. Gunakan `.\dev.ps1 check` di laptop utama untuk melihat perubahan yang masih ada di GitHub.

`compose up --no-deps --no-build --wait` melakukan rollout aplikasi terpilih. Script memeriksa health sebelum menyimpan `state/revision`, `state/release-path` dan `state/images.env`. Tag tiap aplikasi dapat berasal dari SHA lama jika aplikasi itu tidak berubah. Lihat `.\dev.ps1 status` dan `ssh banking-server "wsl.exe -d Ubuntu -u root -- cat /opt/banking/state/images.env"`. Deploy tidak mengatur proses native atau tunnel. Request ke service remote yang sedang diganti dapat terputus sebentar.

## Migrasi dan kegagalan

- Bootstrap, registrasi OIDC dan seed bukan bagian dari rilis rutin. Perubahan migration, init database, SQL registrasi atau template IAM menghentikan otomatisasi untuk review operator. Gunakan perubahan kompatibel bertahap agar aplikasi lama masih dapat berjalan. Tinjau callback dan izin yang sudah ada sebelum mengubah registrasi client.
- Sebelum mengubah schema main, simpan dump database pemilik di direktori privat server, misalnya dari shell root WSL dengan `umask 077` lalu `docker exec banking-server-mysql-1 sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysqldump -uroot --single-transaction --routines --triggers example_rest_db' > /opt/banking/state/example_rest_db-$(date +%s).sql`. Periksa keberhasilan exit, ukuran dan restore di database disposable. Sesuaikan container dan nama DB untuk B atau IAM. Simpan salinan terenkripsi terpisah. Jangan unggah dump ke Git.
- Setelah review, backup, persetujuan dan penerapan migration terarah dari image kandidat, operator mencatat persetujuan dengan `touch /opt/banking/state/schema-reviewed-<sha>` di WSL dan menjalankan ulang `.\dev.ps1 deploy`. Ganti placeholder dengan SHA penuh. Untuk perubahan infra, terapkan secara manual dan verifikasi terlebih dahulu sebelum marker `infra-reviewed-<sha>`. Jika riwayat Git berbeda, periksa riwayat bersama operator. Jalur manual hanya menerima fast-forward. Marker hanya bukti review, tidak menjalankan SQL.

### Rollback aplikasi

Kegagalan build membiarkan aplikasi lama tetap aktif. Bila readiness gagal, script mencoba mengembalikan aplikasi yang terkena dampak menggunakan manifest sebelumnya. Periksa health dan log jika pemulihan juga gagal. Revisi tetap sama jika rilis gagal. Untuk rollback manual setelah rilis berhasil, periksa dahulu `state/previous-revision`, ketersediaan image dan kompatibilitas schema. Jalankan sebagai `banking-runner` di WSL dari `/home/banking-runner/banking-main` dengan perintah `python3 infrastructure/server/deploy.py --rollback` lalu periksa status. Hanya satu rilis aplikasi sebelumnya yang disimpan sebagai target manual. Tidak ada rollback database otomatis atau penghapusan volume.

---

← [07 · Kembali bekerja](07-remote-development.md) · [Indeks](README.md) · [09 · Pahami arsitektur](09-architecture.md) →
