# Panduan banking-microservices

Gunakan nomor file sebagai urutan baca. Untuk dua laptop baru, mulai dari **[01 · Laptop utama](01-laptop-utama.md)** dan ikuti sampai **06**. Untuk melanjutkan pekerjaan setelah jeda, langsung buka **[07 · Kembali bekerja](07-remote-development.md#setelah-lama-tidak-membuka-proyek)**.

| Situasi | Urutan yang diperlukan |
| --- | --- |
| Kedua laptop baru | [01](01-laptop-utama.md) → [02](02-laptop-server.md) → [03](03-ssh.md) → [04](04-bootstrap-server.md) → [05](05-first-run.md) → [06](06-iam.md) |
| Laptop utama baru, server sudah ada | [01 · Clone](01-laptop-utama.md) → [03 · SSH](03-ssh.md) → [05 · Setup dan login](05-first-run.md) → [06 · Akun](06-iam.md) |
| Pindah server beserta data | [04 · Persiapan pemindahan](04-bootstrap-server.md#ganti-laptop-server) sebelum instalasi |
| Baru restart dan ingin membuka IAM | [07 · Setelah restart](07-remote-development.md#setelah-restart-laptop-utama) → [06 · Password awal](06-iam.md#ambil-password-awal) |
| Ingin mengedit fitur | [07 · Pilih komponen](07-remote-development.md#pilih-satu-kombinasi-per-sesi) → [11 · Modul](11-adding-module.md) atau [12 · Service](12-adding-service.md) |
| Hanya satu laptop dengan Docker | Langsung ke [13 · Docker lokal](13-docker-local.md) |

## Instalasi dan login pertama

| Urutan | Panduan | Isi |
| --- | --- | --- |
| 01 | [Siapkan laptop utama](01-laptop-utama.md) | Alat, akses GitHub, clone dan arti root proyek. |
| 02 | [Siapkan laptop server](02-laptop-server.md) | Windows, WSL 2, Docker Engine dan jaringan. |
| 03 | [Hubungkan kedua laptop](03-ssh.md) | Key, firewall, alias SSH dan uji koneksi. |
| 04 | [Pasang aplikasi di server](04-bootstrap-server.md) | Transfer source, bootstrap, seed otomatis, startup dan pemulihan. |
| 05 | [Jalankan dan login pertama kali](05-first-run.md) | Profil development, tunnel, Items, Notes dan persiapan kode native. |
| 06 | [Gunakan akun IAM](06-iam.md) | Password seed, role, login dan diagnosis OIDC. |

## Pemakaian harian dan rilis

| Urutan | Panduan | Isi |
| --- | --- | --- |
| 07 | [Kembali bekerja](07-remote-development.md) | Setelah restart atau lama tidak membuka proyek, pilih service lokal dan server. |
| 08 | [Perbarui server saat diperlukan](08-deploy-manual.md) | Bandingkan versi, deploy, migrasi dan rollback. |

Untuk membuka aplikasi server yang sudah siap, jalankan `.\dev.ps1 start` di PowerShell dari **root proyek laptop utama**. Biarkan terminal terbuka. Buka [Items](http://iam.localhost:5174/items) atau [IAM](http://iam.localhost:5173/signin). `Ctrl+C` menutup sesi. Server diperbarui hanya saat Anda meminta deploy.

## Membaca dan mengubah kode

| Urutan | Panduan | Isi |
| --- | --- | --- |
| 09 | [Pahami arsitektur](09-architecture.md) | Ikuti request dari browser melalui gateway ke HTTP atau gRPC. |
| 10 | [Cari service dan port](10-service-inventory.md) | Lokasi source, database, dependensi dan batas RAM. |
| 11 | [Tambahkan modul atau endpoint](11-adding-module.md) | Contoh Item dan Note dari database sampai menu frontend. |
| 12 | [Tambahkan service](12-adding-service.md) | Module Go, akun database, healthcheck, gateway dan rilis pertama. |

## Alternatif instalasi dan referensi

| Urutan | Panduan | Isi |
| --- | --- | --- |
| 13 | [Alternatif satu mesin](13-docker-local.md) | Setup Docker lokal dan seed pada volume lokal. |
| 14 | [Hasil verifikasi sebelumnya](14-remote-verification.md) | Catatan pengujian yang sudah dilakukan serta batasnya. |
| 15 | [Asal source](15-source-review.md) | Starter, IAM dan keputusan adaptasi. |
| 16 | [Rencana lanjutan](16-roadmap.md) | Batas implementasi sekarang dan pekerjaan berikutnya. |

[Assessment sebelum implementasi di riwayat Git](https://github.com/dessinyunyun/banking-microservices/blob/96bc11fec0768923688e5c573b9094fdd3dd00d4/docs/PROJECT_INFRASTRUCTURE_ASSESSMENT.md)
