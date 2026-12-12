# Menjalankan project untuk pertama kali

Panduan utama memakai **dua laptop**. Kode dan browser ada di laptop utama. Laptop kedua menjalankan container. Jika Anda ingin menjalankan semuanya di satu mesin dengan Docker, gunakan [Docker lokal](docker-local.md).

## 1. Pastikan server siap

Jika laptop kedua sudah dipasang, nyalakan dan login Windows agar task startup berjalan. Jangan ulangi bootstrap atau seed setiap kali menyalakan laptop. Untuk server baru, ikuti [setup server](server.md) terlebih dahulu.

Di laptop utama, siapkan Git, Windows OpenSSH Client dan Python 3.10 atau lebih baru. Gunakan akun GitHub yang dapat membaca repository private. Untuk akses ke Windows server, siapkan alias SSH `banking-server` dengan hostname `banking-server.local`, IPv4 dan public key yang diizinkan. Verifikasi fingerprint saat koneksi pertama. Pada perangkat baru, daftarkan public key perangkat tersebut dan periksa [scope firewall](server.md#startup-dan-pemulihan).

## 2. Clone satu repository

Jalankan dari folder induk pilihan Anda. Jika sudah punya clone, langsung buka root project yang berisi `dev.ps1`.

```powershell
git clone git@github.com:dessinyunyun/banking-microservices.git
Set-Location banking-microservices
```

Source IAM backend dan frontend sudah termasuk. Gunakan clone penuh agar tersedia riwayat yang diperlukan untuk deployment. Semua perintah berikut dijalankan di root project.

## 3. Siapkan akses dan coba aplikasi

```powershell
ssh -o BatchMode=yes banking-server hostname
.\dev.ps1 setup
.\dev.ps1 status
.\dev.ps1 start
```

Pastikan perintah SSH menampilkan nama server. `setup` mengambil profil database development melalui SSH dan menyimpannya di `.dev/accounts.json` dengan akses terbatas untuk pengguna Windows. Jangan bagikan atau commit folder `.dev`. Jika PowerShell memblokir script, gunakan `python scripts/dev.py setup` dan ganti `setup` sesuai perintah yang diinginkan.

Biarkan terminal `start` terbuka. Buka [Items](http://iam.localhost:5174/items), ikuti login IAM, lalu coba buka Notes. Akun awal server adalah `superadmin`. Lihat [lokasi password dan pemisahan akun](remote-development.md#akun-dan-isolasi). Gunakan [halaman IAM](http://iam.localhost:5173/signin) untuk administrasi.

Tekan Ctrl+C untuk mengakhiri sesi. Container tetap berjalan di server. Menjalankan aplikasi yang sudah terpasang tidak memerlukan build, migrasi, atau deploy dari laptop utama.

## 4. Siapkan hanya komponen yang akan dikerjakan

- **Frontend** memerlukan Node.js 22 dan npm. Jalankan `.\dev.ps1 install frontend` atau `.\dev.ps1 install iam-frontend`.
- **Backend** memerlukan Go 1.26.1 dan akses baca `go-common`. Untuk A dan B, jalankan `.\dev.ps1 migrate-dev example-service-a example-service-b`. Gateway sendiri tidak memiliki database.
- **IAM native** memerlukan persiapan A dan B di atas, lalu `.\dev.ps1 migrate-dev iam`. Script mencari OpenSSL di PATH atau lokasi bawaan Git for Windows. Migrasi IAM native mendaftarkan client dan melakukan seed di `iam_dev`.

Tutup sesi aktif sebelum migrasi. Jalankan migrasi development kembali jika ada perubahan schema untuk komponen tersebut. Script mengatur `GOWORK=off` dan nilai awal `GOPRIVATE=github.com/dessinyunyun/*` untuk proses Go. Jika sudah mengatur GOPRIVATE sendiri, sertakan pola tersebut.

Untuk memeriksa akses dependency privat, jalankan `git ls-remote git@github.com:dessinyunyun/go-common.git HEAD`. Bila Git perlu memakai SSH untuk URL HTTPS akun ini, pengaturan opsional berikut berlaku pada semua checkout pengguna di laptop tersebut.

```powershell
git config --global url."git@github.com:dessinyunyun/".insteadOf "https://github.com/dessinyunyun/"
```

Selanjutnya pilih [kombinasi aplikasi native](remote-development.md#pilih-satu-kombinasi-per-sesi). Jika ada perubahan di GitHub `main` yang ingin diterapkan ke laptop kedua, ikuti [deploy manual](ci-cd.md).
