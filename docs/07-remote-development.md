# 07 · Kembali bekerja dan menjalankan aplikasi sehari-hari

Gunakan PowerShell di **root proyek laptop utama**. Jika ini pertama kali memakai perangkat ini, ikuti [persiapan laptop utama](01-laptop-utama.md). Untuk satu mesin, gunakan [Docker lokal](13-docker-local.md).

## Setelah lama tidak membuka proyek

1. Nyalakan server dan login Windows dengan akun pemilik Ubuntu. Pastikan kedua laptop terhubung ke jaringan yang sama.
2. Dari laptop utama periksa `git status --short --branch`. Amankan pekerjaan lokal. Jika ingin memperbarui checkout `main` yang bersih, jalankan `git pull --ff-only origin main`. Periksa perubahan dependency dan migrasi sebelum menjalankan kode baru secara native.
3. Jalankan `.\dev.ps1 status` untuk memeriksa container. Gunakan `.\dev.ps1 check` jika ingin membandingkan revisi server dengan GitHub. Saat koneksi gagal, ikuti [diagnosis SSH](03-ssh.md#uji-koneksi) atau [pemulihan server](04-bootstrap-server.md#startup-dan-pemulihan).
4. Jika `.dev/accounts.json` hilang atau akun database berubah, jalankan `.\dev.ps1 setup`. Jika lockfile atau schema development berubah, ulangi [persiapan komponen terkait](05-first-run.md#siapkan-komponen-yang-ingin-diedit).
5. Pilih **satu** sesi di bawah. Untuk melihat aplikasi yang sudah terpasang cukup gunakan `.\dev.ps1 start`. Pertahankan seed dan volume yang ada.

## Setelah restart laptop utama

Restart menutup tunnel SSH dan proses native. Jika server siap, langsung jalankan perintah pilihan Anda. Profil `.dev` dan dependency tetap tersedia. Untuk membuka kedua UI dari server, gunakan perintah berikut.

```powershell
.\dev.ps1 start
```

Tunggu `Tunnel ready` dan biarkan PowerShell terbuka. Buka [Items](http://iam.localhost:5174/items) atau [IAM](http://iam.localhost:5173/signin). Gunakan [password sesuai backend IAM](06-iam.md#ambil-password-awal). Jika PowerShell memblokir script, gunakan `python scripts/dev.py start` dengan argumen yang sama.

Tekan `Ctrl+C` sebelum berganti kombinasi karena setiap sesi memakai port yang sama. Container server tetap berjalan. Bila laptop server juga restart, login Windows di sana dahulu agar task startup berjalan.

## Pilih satu kombinasi per sesi

| Perintah | Proses native di laptop utama |
| --- | --- |
| `.\dev.ps1 start` | Tunnel saja, seluruh aplikasi di server |
| `.\dev.ps1 start frontend` | Vite aplikasi utama dengan gateway dan IAM server |
| `.\dev.ps1 start iam-frontend` | Vite IAM dengan backend IAM server |
| `.\dev.ps1 start api-gateway` | Gateway dengan kedua upstream server |
| `.\dev.ps1 start example-service-a` | A dan gateway, Notes tetap dilayani B di server |
| `.\dev.ps1 start example-service-b` | B dan gateway, Items tetap dilayani A di server |
| `.\dev.ps1 start frontend example-service-a example-service-b` | Vite, gateway, A dan B |
| `.\dev.ps1 start iam iam-frontend` | IAM dan UI IAM, gateway, A dan B. UI utama tetap di server |

Vite memuat perubahan langsung. Ulangi sesi untuk membangun ulang kode Go. Untuk debug, buka executable di `.dev` dengan debugger Go atau pasang debugger pada proses berjalan. Gunakan `$env:BANKING_API_URL` dan `$env:IAM_API_URL` jika perlu mengubah base URL Vite beserta `/api/v1`. Nilai bawaan, port dan dependensi tercantum di [inventaris](10-service-inventory.md). Gunakan default untuk pengujian integrasi.

Tunggu hingga semua proses yang dipilih siap, termasuk pesan `ready` dari Vite. Build Go berlangsung berurutan. Pemuatan pertama frontend dapat memerlukan waktu lebih lama saat Vite menyiapkan modul. Jika halaman belum terbuka, periksa terminal dan akses [health gateway](http://localhost:8080/health) sebelum mengulang sesi.

`.\dev.ps1 start frontend` menjalankan `npm run dev` dengan port, alamat API dan konfigurasi OIDC sambil membuka tunnel. Menjalankan `npm run dev` langsung di `frontend/` hanya menjalankan Vite dan memerlukan akses backend serta konfigurasi sendiri. Untuk alur dua laptop, tetap di root proyek dan gunakan `dev.ps1`.

## Akun dan isolasi

Lihat [akun seed dan role](06-iam.md) untuk memilih password. Saat berganti mode IAM, gunakan profil browser terpisah. Untuk IAM native gunakan satu sesi development pada satu waktu karena database dan Redis development dipakai bersama, sementara kunci dibuat per perangkat.

- Saat dijalankan secara native, A dan B secara default memakai database `_dev` di server. Mode `.\dev.ps1 start example-service-a --shared` mengizinkan SELECT dan INSERT ke data main. Insert akan terlihat pengguna main. Opsi ini ditolak untuk migrasi dan IAM native. Jangan gunakan shared untuk uji destruktif, data riil, atau perubahan schema yang belum kompatibel. Hanya service native yang memakai schema dev, upstream remote selalu tetap memakai data main.
- Gunakan topic dan consumer group khusus dev jika menambahkan consumer Kafka. Pisahkan job terjadwal atau nonaktifkan pada proses native sampai isolasinya jelas. Redis dev tidak persisten. Jangan bersihkan Redis main untuk mengatasi konflik sesi.

## Setelah push atau merge

Push dan merge hanya memperbarui GitHub. Pilih kapan versi `main` dipasang di server. Buka terminal kedua di root project jika sesi `start` masih berjalan.

| Tujuan | Perintah |
| --- | --- |
| Bandingkan versi dan lihat tautan perubahan jika tersedia | `.\dev.ps1 check` |
| Perbarui server sekarang | `.\dev.ps1 deploy` |
| Periksa versi terpasang dan kesehatan container | `.\dev.ps1 status` |

Anda bisa langsung menjalankan `deploy`. Tidak ada pemeriksaan berkala. Untuk melihat hasil rilis Service A di browser, tutup sesi `start example-service-a` dan jalankan `.\dev.ps1 start` agar browser memakai versi server. Lihat [cara kerja dan pemulihan deploy](08-deploy-manual.md).

## Operasi dan pemulihan

Pilih perintah sesuai gejala. Gunakan terminal kedua di root proyek untuk memeriksa status atau log.

| Kebutuhan | Perintah | Dampak |
| --- | --- | --- |
| Periksa kondisi | `.\dev.ps1 status` | Tampilkan container, revisi, RAM dan disk. |
| Diagnosis IAM server | `.\dev.ps1 logs iam` | Baca 80 baris log terakhir. Samarkan data sensitif. |
| Restart satu service server | `.\dev.ps1 restart example-service-a` | Menginterupsi pengguna service itu pada versi terpasang. |
| Jalankan kembali startup server | `.\dev.ps1 recover` | Memanggil script startup Windows melalui SSH. SSH harus bisa diakses. |
| Pakai Kafka sementara | `.\dev.ps1 kafka-on` atau `.\dev.ps1 kafka-off` | Nyalakan atau hentikan broker opsional di server. |

Jika SSH putus, script mencoba menyambung kembali dan mencari IP WSL terbaru. Bila gagal, tutup sesi lama, cek alias dan firewall, lalu jalankan `recover`, `status` dan buka sesi lagi. Bila port sibuk, periksa sesi sebelumnya atau Compose lokal sebelum menghentikan proses apa pun.

---

← [06 · Gunakan akun IAM](06-iam.md) · [Indeks](README.md) · [08 · Perbarui server saat diperlukan](08-deploy-manual.md) →
