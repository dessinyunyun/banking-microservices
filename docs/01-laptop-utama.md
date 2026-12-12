# 01 · Menyiapkan laptop utama

**Tujuan akhir** — buka Items dan Notes di browser laptop utama, masuk sebagai `superadmin`, lalu pilih aplikasi yang ingin diedit. Docker, MySQL dan Redis tetap berjalan di laptop server.

| Kondisi Anda | Mulai di sini |
| --- | --- |
| Kedua laptop baru | Mulai di halaman ini dan ikuti tautan berikutnya sampai [login pertama](05-first-run.md). |
| Ganti laptop utama atau baru clone | Siapkan alat dan clone di sini, lanjutkan ke [SSH](03-ssh.md) lalu [login pertama](05-first-run.md). |
| Ganti server dan perlu mempertahankan data | Baca [pemindahan server](04-bootstrap-server.md#ganti-laptop-server) sebelum instalasi. |
| Sudah pernah login dan hanya restart | Langsung ke [perintah harian](07-remote-development.md#setelah-restart-laptop-utama). |
| Hanya punya satu mesin dengan Docker | Ikuti [Docker lokal](13-docker-local.md) dari awal sampai akhir. |

## Alat dan clone

Gunakan PowerShell. Pasang Git for Windows, OpenSSH Client, Python 3.10+ dan browser. Cek dari folder mana saja.

```powershell
git --version
ssh -V
python --version
```

Siapkan akun GitHub dengan akses baca ke repository privat. Jika belum punya akses SSH GitHub, ikuti [panduan SSH GitHub](https://docs.github.com/en/authentication/connecting-to-github-with-ssh) dan [uji koneksi](https://docs.github.com/en/authentication/connecting-to-github-with-ssh/testing-your-ssh-connection). Cocokkan fingerprint sebelum menerima host baru.

```powershell
ssh -T git@github.com
git ls-remote git@github.com:dessinyunyun/banking-microservices.git HEAD
```

GitHub menyapa nama akun tanpa membuka shell. Perintah pertama dapat mengembalikan exit code 1 meskipun autentikasi berhasil. Perintah kedua harus menampilkan SHA. Dari **folder induk pilihan Anda**, clone satu kali. Lewati blok ini jika sudah punya clone penuh.

```powershell
git clone git@github.com:dessinyunyun/banking-microservices.git
Set-Location banking-microservices
Test-Path .\dev.ps1
```

`True` berarti Anda berada di **root proyek**. Semua perintah PowerShell laptop utama berikutnya dimulai dari sini. Kedua aplikasi IAM sudah ikut clone. Lindungi isi `.dev/` dan `.secrets/`. Keduanya bisa berisi kredensial dan private key. Jangan bagikan atau commit file dari sana. Jika kebijakan PowerShell memblokir script, gunakan `python scripts/dev.py start` dan ganti `start` dengan perintah serta argumen yang sama.

### Alat tambahan sesuai pekerjaan

| Pekerjaan | Kebutuhan di laptop utama |
| --- | --- |
| Membuka aplikasi yang terpasang di server | Alat di atas sudah cukup. |
| Memasang server baru, memperbarui cache Go atau mengedit backend | Go 1.26.1 dan akses baca ke `go-common`. Periksa dengan `go version` dan `git ls-remote git@github.com:dessinyunyun/go-common.git HEAD`. |
| Mengedit salah satu UI | Node.js 22 dan npm. Periksa dengan `node --version` dan `npm.cmd --version`. |
| Mengedit backend IAM | Go seperti di atas dan OpenSSL. Script mencari `openssl` di PATH lalu di instalasi standar Git for Windows. |

Jika unduhan Go melalui HTTPS gagal padahal akses SSH ke `go-common` berhasil, arahkan URL Git pemilik ini ke SSH. Pengaturan opsional berikut berlaku untuk seluruh checkout pengguna Windows tersebut.

```powershell
git config --global url."git@github.com:dessinyunyun/".insteadOf "https://github.com/dessinyunyun/"
```

Script Go mengatur `GOPRIVATE` jika belum ada. Jika sudah diatur, sertakan `github.com/dessinyunyun/*` pada daftar pola Anda.

## Lanjut sesuai kondisi server

- Server baru tanpa data → [siapkan Windows, WSL dan Docker](02-laptop-server.md).
- Server sudah terpasang → nyalakan dan login Windows dengan akun pemilik Ubuntu. Jika laptop utama baru, [siapkan SSH](03-ssh.md), lalu [jalankan aplikasi](05-first-run.md).
- Kedua laptop sudah siap → gunakan [perintah harian](07-remote-development.md).

---

[Indeks](README.md) · [02 · Siapkan laptop server](02-laptop-server.md) →
