# Dokumentasi banking-microservices

## Alur kerja dua laptop

| Saya ingin… | Panduan |
| --- | --- |
| Menyiapkan laptop utama, clone dan login pertama | [Mulai dari sini](first-run.md) |
| Menjalankan frontend, IAM atau beberapa service secara native | [Development sehari-hari](remote-development.md) |
| Memasang pembaruan dari GitHub `main` saat diperlukan | [Deploy manual dan rollback](ci-cd.md) |
| Menyiapkan laptop kedua atau memulihkan koneksi SSH | [Server dan jaringan](server.md) |
| Mencari port, dependensi dan pemilik database | [Inventaris service](service-inventory.md) |
| Memeriksa seed, role, redirect URI dan sesi login | [Integrasi IAM](iam.md) |
| Menjalankan seluruh stack di satu mesin | [Docker lokal](docker-local.md) |

**Perintah harian** dijalankan di PowerShell dari root project yang berisi `dev.ps1`. Gunakan `.\dev.ps1 start` untuk membuka akses ke versi terpasang. Gunakan `.\dev.ps1 deploy` saat ingin memperbaruinya. Tidak ada polling berkala.

## Pengembangan dan referensi

- [Arsitektur HTTP, gRPC dan jaringan](architecture.md)
- [Menambah microservice](adding-service.md) dan [menambah module atau transport](adding-module.md)
- [Roadmap](roadmap.md)
- [Hasil verifikasi dua laptop](remote-verification.md)
- [Asal source dan keputusan adaptasi](source-review.md)
- [Assessment sebelum implementasi di riwayat Git](https://github.com/dessinyunyun/banking-microservices/blob/96bc11fec0768923688e5c573b9094fdd3dd00d4/docs/PROJECT_INFRASTRUCTURE_ASSESSMENT.md)
