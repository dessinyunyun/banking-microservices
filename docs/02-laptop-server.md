# 02 · Menyiapkan laptop server

Panduan ini untuk **server development baru dengan data kosong**. Siapkan dulu [clone dan Go di laptop utama](01-laptop-utama.md#alat-dan-clone). Server menjalankan Windows, Ubuntu di WSL 2 dengan jaringan NAT, dan Docker Engine di Ubuntu. Gunakan data sintetis.

| Situasi | Tindakan |
| --- | --- |
| Server sudah digunakan | Login Windows lalu buka [aplikasi dari laptop utama](07-remote-development.md#setelah-restart-laptop-utama). |
| Server mati atau tunnel putus | Ikuti [startup dan pemulihan](04-bootstrap-server.md#startup-dan-pemulihan). |
| Hanya laptop utama yang diganti | [Daftarkan akses SSH](03-ssh.md) lalu jalankan [setup profil](05-first-run.md#buka-akses-ke-aplikasi-server). |
| Pindah server beserta data lama | Baca [ganti laptop server](04-bootstrap-server.md#ganti-laptop-server) lebih dahulu. |

Lokasi `/opt/banking` dan `C:\banking-server` di panduan server dipakai langsung oleh script. Folder clone di laptop utama bebas.

## Siapkan Windows dan Ubuntu

**Server · PowerShell administrator** — gunakan akun Windows yang sama untuk instalasi Ubuntu, akses SSH dan task login. Periksa distro dengan `wsl.exe --list --verbose`. Jika belum terpasang, ikuti [instalasi WSL dari Microsoft](https://learn.microsoft.com/en-us/windows/wsl/install).

```powershell
wsl.exe --install -d Ubuntu
```

Selesaikan restart bila diminta, login kembali dan buka Ubuntu untuk membuat akun Linux pertama. Pastikan hasil berikut memuat `Ubuntu` dengan `VERSION 2`. Nama seperti `Ubuntu-22.04` tidak cocok dengan argumen dalam script.

```powershell
wsl.exe --list --verbose
wsl.exe -d Ubuntu -u root
```

**Server · Ubuntu WSL sebagai root** — gunakan terminal ini untuk seluruh blok Bash di halaman ini.

```bash
apt-get update
apt-get install -y git python3 openssl bash util-linux tar iproute2 ca-certificates curl
```

Pasang [Docker Engine dari repository resmi Docker untuk Ubuntu](https://docs.docker.com/engine/install/ubuntu/) termasuk plugin Buildx dan Compose. Ikuti langkah pemasangan repository dan paket Docker. Di WSL dengan init biasa, gunakan `service docker start` untuk menjalankan daemon. Gunakan Compose yang mendukung `!override` dan `!reset`. Periksa hasilnya.

```bash
service docker start
docker version
docker buildx version
docker compose version
ip -4 -o addr show dev eth0
df -h /
```

Pastikan bagian **Server** pada `docker version` tersedia, `eth0` memiliki IPv4 privat dan ruang disk cukup di WSL serta drive Windows. Build pertama memerlukan internet untuk image dan dependency publik. Jika Docker gagal start, periksa [catatan mesin lama](#konfigurasi-yang-dipertahankan).

Selanjutnya [siapkan koneksi SSH](03-ssh.md). Setelah SSH berhasil, lanjutkan ke [bootstrap server](04-bootstrap-server.md).

## Konfigurasi yang dipertahankan

Catatan ini menggambarkan server yang pernah diverifikasi. Sesuaikan batas resource dan jaringan dengan mesin baru. Pertahankan isolasi NAT yang dipakai Compose server.

Laptop kedua adalah mesin development pribadi. Baseline yang diperiksa menggunakan Windows 10 Pro build 19043, Intel Core i3-4030U, RAM fisik 6 GB, SSD 240 GB dan HDD 320 GB. Ubuntu 22.04.5 berjalan di WSL 2 dengan kernel 5.10.16.3, init biasa, Docker Engine 29.10.2 dan Compose 5.8.1. Semua build, source aktif dan volume database ada di filesystem Linux WSL. Pantau juga ruang kosong drive Windows yang menampung virtual disk.

- `.wslconfig` membatasi RAM 3 GB, dua prosesor dan swap 2 GB. `localhostForwarding=true` tetap aktif. Mulai daemon dengan `service docker start` sebagai root WSL.
- Pertahankan `iptables-legacy` dan `ip6tables-legacy`. Konfigurasi `/etc/docker/daemon.json` memakai `bip` sebesar `10.200.0.1/24` serta pool `10.201.0.0/16` berukuran 24 untuk menghindari bentrok subnet WSL.
- Windows memakai profil Public, Windows OpenSSH dan aturan inbound TCP 22 yang membatasi sumber ke laptop utama. Alias `banking-server` memilih IPv4 dan `banking-server.local`. Verifikasi identitas melalui host key SSH dan public key pengguna.
- Satu sesi SSH membuat local forward dari loopback laptop utama langsung ke IPv4 `eth0` WSL yang ditemukan saat tersambung. OpenSSH Windows dapat menjangkau IP itu. Tidak perlu Windows portproxy untuk setiap service. Port Docker mendengarkan pada interface WSL di jaringan NAT. Jangan aktifkan mirrored networking, IP forwarding, portproxy wildcard atau akses router tanpa meninjau ulang eksposurnya. Proses lokal tepercaya di kedua laptop dapat menjangkau port ini. Lihat [inventaris](10-service-inventory.md).

## Kapasitas dan keamanan

Dua instance MySQL masing-masing memakai buffer pool 96 MiB dan maksimum 48 koneksi. Redis main memakai AOF, maksimum data 64 MiB dan `noeviction`. Redis dev dibatasi 48 MiB tanpa persistensi. Kafka opsional memakai heap 128–256 MiB. Log Docker berotasi pada 5 MiB sebanyak tiga file. Gunakan `.\dev.ps1 status` untuk RAM, swap, CPU dan disk. Periksa `docker system df` serta `docker builder du` di WSL. Simpan image rollback. Tinjau cache lama dan backup sebelum menyetujui pembersihan terarah. Jangan melakukan prune volume.

Windows dan kernel WSL ini sudah lama, memakai cgroup v1 dan mempunyai risiko keamanan serta kompatibilitas. Jadwalkan upgrade terpisah setelah backup dan persetujuan. Saat ini alias memakai Administrator dan password authentication di server SSH masih aktif. Prioritas berikutnya adalah akun terbatas untuk tunnel, pembatasan tujuan forward dan penonaktifan password setelah menguji akses public key kedua serta pemulihan konsol. Perubahan ini membutuhkan persetujuan. HTTP lokal dan Redis tanpa autentikasi tersendiri mengandalkan isolasi host dan tunnel. Jangan mengeksposnya ke Wi-Fi atau memakai data perbankan nyata.

---

← [01 · Siapkan laptop utama](01-laptop-utama.md) · [Indeks](README.md) · [03 · Hubungkan kedua laptop](03-ssh.md) →
