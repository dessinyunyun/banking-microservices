# Development dengan dua laptop

Jalankan perintah PowerShell dari **root project** yang berisi `dev.ps1`. Laptop utama cukup menjalankan editor, satu proses SSH dan aplikasi yang sedang diubah. Server harus sudah melalui [bootstrap server](server.md).

## Memperbarui laptop kedua

Setelah push atau merge ke `main`, jalankan `.\dev.ps1 check` dari root untuk membandingkan versi. Saat siap, jalankan `.\dev.ps1 deploy`. Perintah bekerja satu kali dan hanya membangun aplikasi terdampak. Lihat [panduan deploy manual](ci-cd.md).

## Mulai bekerja

Jika laptop sudah disiapkan, jalankan satu sesi dan biarkan terminal terbuka.

```powershell
.\dev.ps1 start
```

Buka [aplikasi utama](http://iam.localhost:5174/items) atau [administrasi IAM](http://iam.localhost:5173/signin). Untuk menguji OIDC, mulai dari aplikasi utama. Jangan simpan URL dengan parameter transaksi. Gunakan `Ctrl+C` untuk menutup sesi sebelum berganti kombinasi. Server tetap berjalan. Bila PowerShell memblokir file lokal, gunakan `python scripts/dev.py start` dan ganti kata `start` sesuai perintah yang dibutuhkan.

## Laptop baru

1. Siapkan Git, Windows OpenSSH Client, Python 3.10+, Go 1.26.1 dan Node.js 22 dengan npm. OpenSSL dibutuhkan saat menyiapkan IAM native. Script juga mencari OpenSSL bawaan Git for Windows. Docker, WSL dan Make tidak diperlukan di sini.
2. Autentikasi ke GitHub dengan akun yang dapat membaca repo banking dan `dessinyunyun/go-common`. Gunakan kredensial GitHub tersendiri. Contoh berikut memakai SSH untuk Git, termasuk download Go. Baris `git config` hanya diperlukan jika Git belum mengarahkan HTTPS milik akun tersebut ke SSH. Ini berlaku untuk seluruh checkout akun itu pada profil pengguna.
3. Dari folder induk pilihan Anda, setelah repo private tersedia, lakukan satu clone.

```powershell
git clone git@github.com:dessinyunyun/banking-microservices.git
Set-Location banking-microservices
git config --global url."git@github.com:dessinyunyun/".insteadOf "https://github.com/dessinyunyun/"
git ls-remote git@github.com:dessinyunyun/go-common.git HEAD
```

4. Pastikan alias `banking-server` di konfigurasi SSH pengguna mengarah ke `banking-server.local` dengan `AddressFamily inet`, user Windows yang diizinkan dan autentikasi public key. Pada perangkat baru, daftarkan public key perangkat dan verifikasi fingerprint host di server. Periksa pembatasan IP klien di [panduan pemulihan](server.md). Jangan salin private key atau file environment dari laptop lama.
5. Dari root, verifikasi akses dan ambil akun database development ke `.dev/accounts.json` dengan ACL pengguna Windows. File ini diabaikan Git. Tidak perlu menjalankan `scripts/setup.py` untuk mode native.

```powershell
ssh -o BatchMode=yes banking-server hostname
.\dev.ps1 setup
.\dev.ps1 status
```

6. Siapkan komponen yang ingin dikerjakan. Untuk frontend saja, cukup baris pertama. Untuk backend, jalankan migrasi yang sesuai sebelum start pertama dan saat migration berubah. Tutup sesi aktif sebelum migrasi. Script mengatur `GOWORK=off` dan default `GOPRIVATE=github.com/dessinyunyun/*` untuk proses Go. Jika sudah ada aturan GOPRIVATE lain, tambahkan pola ini ke daftar Anda.

```powershell
.\dev.ps1 install frontend
.\dev.ps1 install iam-frontend
.\dev.ps1 migrate-dev example-service-a example-service-b
.\dev.ps1 migrate-dev iam
```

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

Vite memuat perubahan langsung. Ulangi sesi untuk membangun ulang kode Go. Untuk debug, buka executable di `.dev` dengan debugger Go atau pasang debugger pada proses berjalan. Gunakan `$env:BANKING_API_URL` dan `$env:IAM_API_URL` jika perlu mengubah base URL Vite beserta `/api/v1`. Nilai bawaan, port dan dependensi tercantum di [inventaris](service-inventory.md). Gunakan default untuk pengujian integrasi.

Tunggu hingga semua proses yang dipilih siap, termasuk pesan `ready` dari Vite. Build Go berlangsung berurutan. Pemuatan pertama frontend dapat memerlukan waktu lebih lama saat Vite menyiapkan modul. Jika halaman belum terbuka, periksa terminal dan akses [health gateway](http://localhost:8080/health) sebelum mengulang sesi.

### Akun dan isolasi

- IAM server mempunyai `superadmin` hasil seed awal. Password awal di laptop kedua berada di `/opt/banking/source/.secrets/iam-seed-admin-password`. Ambil melalui sesi admin pribadi. Jangan gunakan password Docker lokal, tempel ke chat, atau simpan pada repo. Seed mempertahankan password akun yang sudah ada.
- IAM native memerlukan migrasi A, B dan IAM. Perintah migrasi IAM mendaftarkan client dan melakukan seed di `iam_dev`. Password awal berada di `.dev/iam-admin-password` pada perangkat yang pertama menjalankan seed. Laptop baru yang mengakses schema lama perlu password yang tersimpan di pengelola password Anda. Key tanda tangan native dibuat per perangkat. Redis development dan database tetap di server. Gunakan satu sesi IAM development pada satu waktu dan profil browser terpisah saat berganti issuer dengan key berbeda.
- A dan B memakai database `_dev` di server. Mode `.\dev.ps1 start example-service-a --shared` mengizinkan SELECT dan INSERT ke data main. Insert akan terlihat pengguna main. Opsi ini ditolak untuk migrasi dan IAM native. Jangan gunakan shared untuk uji destruktif, data riil, atau perubahan schema yang belum kompatibel. Hanya service native yang memakai schema dev, upstream remote selalu tetap memakai data main.
- Gunakan topic dan consumer group khusus dev jika menambahkan consumer Kafka. Pisahkan job terjadwal atau nonaktifkan pada proses native sampai isolasinya jelas. Redis dev tidak persisten. Jangan bersihkan Redis main untuk mengatasi konflik sesi.

### Operasi dan pemulihan

```powershell
.\dev.ps1 status
.\dev.ps1 logs iam
.\dev.ps1 restart example-service-a
.\dev.ps1 kafka-on
.\dev.ps1 kafka-off
.\dev.ps1 recover
```

`restart` berdampak pada pengguna server. Jangan bagikan log tanpa menyamarkan data sensitif. Kafka hanya perlu diaktifkan jika akan dipakai. Jika sesi SSH putus, script mencoba menyambung kembali dan mencari IP WSL terbaru. Jika gagal, pastikan Wi-Fi dan alias dapat dijangkau lalu gunakan `recover` dan mulai ulang sesi. Jika port terpakai, hentikan sesi lama milik Anda terlebih dahulu. Lihat [aturan penambahan aplikasi](service-inventory.md) dan [alur rilis](ci-cd.md).
