# 14 · Hasil verifikasi dua laptop

Catatan ini merangkum pengujian pada 12 Desember 2026. Lihat [panduan kerja](07-remote-development.md) untuk menjalankan sesi baru dan `.\dev.ps1 status` untuk keadaan terkini.

## Deploy manual

- Saat server masih memakai `6248847`, `.\dev.ps1 check` mendeteksi [commit implementasi `96bc11f`](https://github.com/dessinyunyun/banking-microservices/commit/96bc11fec0768923688e5c573b9094fdd3dd00d4) di GitHub dan menampilkan tautan perbandingan.
- `.\dev.ps1 deploy` mengirim selisih riwayat Git lewat SSH. Perubahan tersebut hanya menyentuh tooling dan dokumentasi. Proses melaporkan `Affected: []` dan mencatat revisi baru. Kesepuluh container tetap sehat dengan ID yang sama.
- Menjalankan `deploy` lagi pada SHA yang sama menghasilkan `Already up to date` tanpa transfer source, build atau restart. Workflow GitHub dinonaktifkan, listener berhenti dan tidak ada run Actions untuk commit ini.
- Uji penggantian satu aplikasi dilakukan secara manual sebelum perintah ini tersedia. Pada `6248847` hanya container Service A yang berganti ID. Sembilan container lain tetap berjalan. Login, Items, Notes dan logout berhasil diuji lagi.

Untuk mengulang pemeriksaan versi, lihat [deploy manual](08-deploy-manual.md). SHA di atas adalah contoh historis.

## Git dan server

- Kedua checkout IAM awal bersih. Source dan metadata Git asal dicadangkan di folder privat `banking-iam-backup-20261212` sejajar dengan root project. Source aplikasi menjadi direktori biasa pada commit `bbec675`. Tidak ada gitlink. Upstream IAM tetap utuh.
- Gitleaks tidak melaporkan temuan pada staging maupun riwayat awal. Pemeriksaan nama file tidak menemukan environment aktif, kredensial lokal, executable atau dump dalam commit. Hasil ini tidak menggantikan review perubahan berikutnya.
- Clone Git lokal baru berisi kedua aplikasi IAM tanpa `.git` tambahan. Setup profil melalui SSH dan instalasi 302 paket frontend selesai. Pengujian kedua menggunakan clone langsung dari [repo private di GitHub](https://github.com/dessinyunyun/banking-microservices) pada `59cec33`. Kedua source IAM tersedia, file `.env` dan `.secrets` tidak terbawa, serta `.\dev.ps1 setup` berhasil tanpa mengubah file yang dilacak Git.
- Deployment awal di WSL menggunakan Git bundle main melalui SSH. Enam image aplikasi bertag SHA `bbec675` lulus health check. Perubahan selanjutnya `7691e3c` hanya memperbaiki retry SSH di laptop utama dan tidak mengubah image aplikasi.
- Sembilan container utama dan Redis development sehat. Kedua MySQL dan Redis mempertahankan ID saat pergantian enam aplikasi. Tabel IAM mencatat migration versi 11 dengan dirty=0. Bootstrap ulang berhenti tanpa seed atau migrasi ulang.
- Handshake ke dua MySQL dan Redis PING berhasil dari laptop utama. Migrasi tiap schema dev berhasil. Kafka diuji dari WSL dan metadata broker dari laptop utama mengembalikan listener `127.0.0.1:19092`. Kafka kemudian dihentikan dengan volume tetap ada.
- Server menyediakan 2.988 MiB RAM untuk WSL. Dalam 58 sampel selama build serial, penggunaan tertinggi yang teramati 1.361 MiB, minimum available 1.454 MiB dan penggunaan swap tertinggi 143 MiB. Satu sampel CPU saat build mencatat 64% user dan 17% system. Setelah deploy, penggunaan sekitar 976 MiB dengan 116 MiB swap. Disk Linux melaporkan sekitar 230 GiB tersedia dan cache build Docker 2,8 GB. Kapasitas virtual WSL tidak menjamin ruang fisik Windows sebesar itu.

Drive C Windows pada laptop kedua memiliki sekitar 77 GiB ruang kosong saat pemeriksaan. Pantau kapasitas drive host dan virtual disk WSL secara terpisah.

## Alur browser

Browser Edge di laptop utama menggunakan OIDC, menukar authorization code, memanggil Items dan Notes melalui gateway dan melakukan logout terpusat. Hasil request masing-masing HTTP 200, dengan Notes diteruskan lewat gRPC. Logout mengembalikan redirect 302 dan login kembali diminta. Pengujian berhasil untuk semua aplikasi remote, Vite utama native, A native dengan B remote, B native dengan A remote, dan IAM native bersama gateway serta kedua service native. Alur remote diulang setelah deployment commit awal. Akun contoh `starter` di IAM server menggunakan data sintetis.

Saat Vite, gateway, A dan B dijalankan native bersamaan, pemeriksaan pertama melewati timeout browser di halaman Items. Pengujian ulang dengan waktu tunggu lebih panjang berhasil sampai login ulang setelah logout. Kedua UI dan health gateway, A serta B mengembalikan HTTP 200.

## Batas pengujian

- Akun Linux `banking-runner` berhasil memakai Docker, Compose, proxy go-common dan checkout verifikasi tersendiri. Perubahan dokumentasi menghasilkan daftar build kosong. Komentar di A hanya memilih A. Build A sebagai pengguna runner berhasil, deployment feature branch ditolak dan seluruh ID container tetap sama.
- Delapan kasus pemetaan dependensi lolos. Kegagalan readiness disimulasikan dengan state terisolasi dan operasi aktivasi tiruan. Pemulihan hanya memilih A dan revision lama dipertahankan. Tidak ada eksperimen merusak database atau rollback paksa di server.
- Setelah restart Windows dan login, task startup selesai dengan hasil 0 tanpa perintah pemulihan manual. IPv4 internal WSL berubah, SSH dan tunnel tersambung kembali, sepuluh container sehat dan runner yang saat itu masih aktif kembali online. ID container dan volume tetap sama. Kedua MySQL, Redis, login OIDC, Items, Notes dan logout berhasil diuji ulang. Perubahan lease DHCP laptop utama belum diuji dan masih dapat membutuhkan pembaruan scope firewall dari konsol server.
- Build tidak mengukur cakupan test. Integration test IAM yang mereset database belum dijalankan. Collector telemetry tidak dipasang di server kecil ini.

## Riwayat GitHub Actions

[Run awal](https://github.com/dessinyunyun/banking-microservices/actions/runs/48967839036), [perubahan dokumentasi](https://github.com/dessinyunyun/banking-microservices/actions/runs/48968149632) dan [perubahan Service A](https://github.com/dessinyunyun/banking-microservices/actions/runs/48968867898) berhenti sebelum GitHub membuat job. GitHub menampilkan peringatan billing. Ketiga run ini mendahului peralihan ke deployment manual. Untuk memeriksa versi server sekarang, gunakan `.\dev.ps1 check` dan `.\dev.ps1 status`.

---

← [13 · Alternatif satu mesin](13-docker-local.md) · [Indeks](README.md) · [15 · Asal source](15-source-review.md) →
