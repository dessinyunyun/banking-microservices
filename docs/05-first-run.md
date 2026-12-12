# 05 · Menjalankan aplikasi dan login pertama

Mulai saat [laptop utama](01-laptop-utama.md) sudah memiliki clone, [SSH](03-ssh.md#uji-koneksi) berfungsi dan [bootstrap server](04-bootstrap-server.md#bootstrap-satu-kali-pada-server-baru) berhasil. Untuk server yang pernah dipakai, cukup nyalakan dan login Windows. Jika laptop utama juga sudah pernah disiapkan, langsung gunakan [panduan setelah restart](07-remote-development.md#setelah-restart-laptop-utama). Gunakan PowerShell dari **root proyek** yang berisi `dev.ps1`.

## Buka akses ke aplikasi server

Di laptop utama, jalankan satu per satu. Hentikan di langkah yang gagal.

```powershell
ssh -o BatchMode=yes banking-server hostname
.\dev.ps1 status
.\dev.ps1 setup
.\dev.ps1 start
```

1. SSH menampilkan nama laptop server tanpa meminta password. Jika gagal, [periksa koneksi](03-ssh.md#uji-koneksi).
2. `status` menampilkan container, revisi aktif dan pemakaian resource. Pastikan IAM, kedua UI, gateway, A, B, kedua MySQL dan Redis utama sehat. Kafka dan `redis-dev` opsional.
3. `setup` mengambil profil akun database development ke `.dev/accounts.json` dan membatasi akses folder di Windows. Jalankan saat clone baru atau profil berubah. [`scripts/setup.py`](../scripts/setup.py) membuat konfigurasi Docker dan sudah dipanggil saat bootstrap server.
4. `start` membuka tunnel SSH. Tunggu `Tunnel ready`. **Biarkan terminal ini terbuka** selama Anda memakai aplikasi. Gunakan PowerShell kedua untuk perintah lain.

## Login pertama dengan akun seed

Saat bootstrap server, script menjalankan migrasi IAM, mendaftarkan client `banking-frontend` lalu membuat akun **`superadmin`**. Anda bisa langsung masuk tanpa registrasi. Tidak perlu menjalankan perintah seed lagi di laptop utama.

1. Ambil [password awal IAM server](06-iam.md#iam-server) di terminal kedua yang privat. Jika password sudah diganti, gunakan password terbaru.
2. Buka [Items](http://iam.localhost:5174/items) dan ikuti halaman login IAM. Gunakan username `superadmin`. Setelah login, browser kembali ke aplikasi. Buka juga menu **Notes**. Daftar kosong wajar pada database baru.
3. Untuk mengelola user dan role, buka [IAM](http://iam.localhost:5173/signin) secara langsung. Awali login aplikasi dari Items setiap kali perlu transaksi OIDC baru.

Jika gagal, cek [health gateway](http://localhost:8080/health) dan [discovery IAM](http://iam.localhost:8081/.well-known/openid-configuration). Jika keduanya bisa dibuka, lanjutkan ke [diagnosis login](06-iam.md#jika-login-bermasalah).

Sampai di sini aplikasi server sudah bisa dipakai. `Ctrl+C` menutup tunnel di laptop utama. Container di server tetap berjalan.

## Siapkan komponen yang ingin diedit

Bagian ini hanya untuk menjalankan kode dari checkout laptop utama. Tutup sesi `start` sebelum migrasi atau berganti kombinasi. Jalankan **hanya baris yang Anda butuhkan**, dari kiri ke kanan.

| Yang diedit | Persiapan pertama | Jalankan setelah persiapan |
| --- | --- | --- |
| UI utama | `.\dev.ps1 install frontend` | `.\dev.ps1 start frontend` |
| UI IAM saja | `.\dev.ps1 install iam-frontend` | `.\dev.ps1 start iam-frontend` |
| Gateway | Tanpa database sendiri | `.\dev.ps1 start api-gateway` |
| Service A | `.\dev.ps1 migrate-dev example-service-a` | `.\dev.ps1 start example-service-a` |
| Service B | `.\dev.ps1 migrate-dev example-service-b` | `.\dev.ps1 start example-service-b` |
| Backend IAM beserta UI | Ikuti blok di bawah | Gunakan akun [IAM native](06-iam.md#iam-native). |

### Backend IAM beserta UI

```powershell
.\dev.ps1 install iam-frontend
.\dev.ps1 migrate-dev example-service-a example-service-b
.\dev.ps1 migrate-dev iam
.\dev.ps1 start iam iam-frontend
```

Migrasi IAM mendaftarkan client dan menjalankan seed di `iam_dev`. IAM native memakai kunci sendiri sehingga gateway, A dan B juga dijalankan secara lokal. Semua database `_dev` tetap di server. Buka jendela privat baru dan ulangi [login pertama](#login-pertama-dengan-akun-seed) dengan [password native](06-iam.md#iam-native). Jika hanya mengedit UI IAM, backend dan password tetap milik server.

Ulangi `install` saat lockfile berubah dan `migrate-dev` saat ada migrasi baru untuk database development terkait. Setelah itu gunakan [panduan harian](07-remote-development.md). Pembaruan aplikasi di server dilakukan lewat [deploy manual](08-deploy-manual.md).

---

← [04 · Pasang aplikasi di server](04-bootstrap-server.md) · [Indeks](README.md) · [06 · Gunakan akun IAM](06-iam.md) →
