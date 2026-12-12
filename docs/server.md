# Server development

Laptop kedua adalah mesin development pribadi. Baseline yang diperiksa menggunakan Windows 10 Pro build 19043, Intel Core i3-4030U, RAM fisik 6 GB, SSD 240 GB dan HDD 320 GB. Ubuntu 22.04.5 berjalan di WSL 2 dengan kernel 5.10.16.3, init biasa, Docker Engine 29.10.2 dan Compose 5.8.1. Semua build, source aktif dan volume database ada di filesystem Linux WSL. Pantau juga ruang kosong drive Windows yang menampung virtual disk.

## Konfigurasi yang dipertahankan

- `.wslconfig` membatasi RAM 3 GB, dua prosesor dan swap 2 GB. `localhostForwarding=true` tetap aktif. Mulai daemon dengan `service docker start` sebagai root WSL.
- Pertahankan `iptables-legacy` dan `ip6tables-legacy`. Konfigurasi `/etc/docker/daemon.json` memakai `bip` sebesar `10.200.0.1/24` serta pool `10.201.0.0/16` berukuran 24 untuk menghindari bentrok subnet WSL.
- Windows memakai profil Public, Windows OpenSSH dan aturan inbound TCP 22 yang membatasi sumber ke laptop utama. Alias `banking-server` memilih IPv4 dan `banking-server.local`. Verifikasi identitas melalui host key SSH dan public key pengguna.
- Satu sesi SSH membuat local forward dari loopback laptop utama langsung ke IPv4 `eth0` WSL yang ditemukan saat tersambung. OpenSSH Windows dapat menjangkau IP itu. Tidak perlu Windows portproxy untuk setiap service. Port Docker mendengarkan pada interface WSL di jaringan NAT. Jangan aktifkan mirrored networking, IP forwarding, portproxy wildcard atau akses router tanpa meninjau ulang eksposurnya. Proses lokal tepercaya di kedua laptop dapat menjangkau port ini. Lihat [inventaris](service-inventory.md).
- Setelah gateway dapat dijangkau, container `network-test` dihentikan dan portproxy uji `0.0.0.0:8080` dilepas. Aturan firewall lama tidak diperluas. Salinan script awal, ekspor task dan portproxy tersedia di `C:\banking-server\before-banking-20261212`. Jangan pulihkan seluruh tabel portproxy tanpa meninjau entri milik aplikasi lain.

## Kapan versi server berubah

Startup sesudah login memulihkan container yang sudah terpasang. Proses ini tidak memeriksa GitHub. Perintah `.\dev.ps1 recover` mengulang startup, sedangkan `.\dev.ps1 restart example-service-a` hanya mengulang proses pada versi yang terpasang. Untuk memasang versi terbaru dari `main`, jalankan [deploy manual](ci-cd.md) dari laptop utama.

## Startup dan pemulihan

Task Windows **Banking Server Startup** menjalankan `C:\banking-server\startup.ps1` sesudah login. Salinan versi terkontrol ada di `infrastructure/server/startup.ps1`. Task menunggu Docker, menyimpan IP WSL dan Windows, melewati listener jika penanda `actions-paused` ada, lalu mencatat status container di `C:\banking-server\startup.log`. Wi-Fi terlambat tidak menghalangi daemon. Container utama menggunakan `unless-stopped`. Container yang sengaja dihentikan perlu dinyalakan kembali secara eksplisit. Tidak ada asumsi bahwa WSL akan aktif sebelum login.

| Gejala | Langkah pemulihan |
| --- | --- |
| Server bangun dari sleep atau IP WSL berubah | Tutup sesi lama. Jalankan `.\dev.ps1 recover` lalu `.\dev.ps1 status` dan `.\dev.ps1 start`. Cek `wsl-ip.txt` dan `server-ip.txt` di folder log jika perlu. |
| SSH gagal | Cek Wi-Fi, `ping -4 banking-server.local` dan `ssh -o BatchMode=yes banking-server hostname`. Jika nama gagal, konfirmasi IPv4 langsung pada server dan periksa resolusi lokal. Jangan lewati pemeriksaan host key. |
| DHCP laptop utama berubah | Periksa IPv4 Wi-Fi laptop utama dengan `ipconfig`. Dari konsol Windows server buka `wf.msc`, cari aturan inbound OpenSSH TCP 22 yang ada, catat scope lama lalu ganti Remote IP dengan satu IP klien yang sudah diverifikasi. Uji login baru sebelum menutup akses pemulihan. Jangan pilih seluruh subnet. |
| Docker gagal | Cek log startup, `wsl.exe -d Ubuntu -u root -- service docker status`, `docker info` di WSL dan ruang disk. Verifikasi subnet dan iptables legacy sebelum meninjau konfigurasi lain. |
| Health gagal | Periksa log service terkait, misalnya `.\dev.ps1 logs iam`. Periksa dependensi sebelum melakukan restart terarah. Hindari menjalankan ulang seed atau reset volume. |
| Reboot terencana | Simpan pekerjaan dan minta persetujuan dulu. Setelah login, cek log task, SSH, IP terkini, health, revisi aktif, sesi browser dan data. Uji menjalankan script manual saja tidak membuktikan startup sesudah reboot. |

## Bootstrap satu kali pada server baru

Lewati bagian ini bila `/opt/banking/state/initialized` sudah ada. Konfigurasi server produksi memerlukan desain keamanan terpisah.

1. Di Ubuntu WSL sebagai admin, siapkan Git, Python 3, OpenSSL, Bash, util-linux, tar, Docker dengan BuildKit dan Compose yang mendukung `!override` serta `!reset`. Siapkan direktori privat `install -d -m 700 /opt/banking /opt/banking/state /opt/banking/proxy`. Letakkan checkout bersih branch main di `/opt/banking/source`. Untuk instalasi offline GitHub, transfer Git bundle branch main hasil pemindaian melalui SSH dan gunakan `git clone --branch main /lokasi/banking.bundle /opt/banking/source` di server baru. Jangan salin folder kerja yang berisi secret.
2. Dari root laptop utama dengan akses ke go-common, jalankan `python scripts/sync-go-cache.py`. File modul berversi dikirim melalui SSH ke proxy file lokal. Ulangi bila versi berubah. Tidak ada key GitHub pada image atau runner.
3. Dari checkout WSL, jalankan `bash infrastructure/server/bootstrap.sh`. Script membuat environment yang belum ada, membangun image satu per satu dan memakai `manage.sh bootstrap`. Urutannya MySQL dan Redis, migrasi IAM, registrasi client, seed superadmin satu kali, migrasi A dan B, provisioning akun native, lalu health aplikasi. Marker mencegah bootstrap rutin. Jika gagal setelah inisialisasi tetapi sebelum revision pertama, periksa health dan jalankan `python3 infrastructure/server/deploy.py --initial-main` dari checkout main bersih sebagai root. Perintah khusus ini ditolak jika revision sudah tercatat.
4. Pasang script startup yang sudah ditinjau ke lokasi task di atas setelah mencadangkan versi yang ada. Pertahankan task login. Periksa `.\dev.ps1 recover` dari laptop utama. Siapkan [akun deploy manual](ci-cd.md#konfigurasi-server) lalu jalankan `.\dev.ps1 check` dari laptop utama.
5. Deployment aplikasi menggunakan `/opt/banking/releases/<sha>`, `/opt/banking/state` dan secret runtime terpisah di `/opt/banking/source`. Script admin, bootstrap dan startup di direktori tetap hanya diperbarui setelah review operator. Akun `banking-runner` menjalankan proses deploy saat diminta. Pertahankan hak tulis script startup Windows hanya untuk administrator.

## Lokasi file di WSL

| Lokasi | Fungsi |
| --- | --- |
| `/opt/banking/source` | Checkout admin, konfigurasi runtime, script `manage.sh` dan `receive.sh`. Pembaruan aplikasi tidak memperbarui script admin di sini. |
| `/home/banking-runner/banking-main` | Checkout Git khusus penerima bundle. Hindari mengedit file di sini. |
| `/opt/banking/releases/<sha>` | Salinan source per revisi untuk build dan konfigurasi Compose. |
| `/opt/banking/state` | Revisi aktif, manifest image, penanda bootstrap, file lock dan status jeda listener. Jangan bagikan direktori ini karena juga menyimpan kredensial. |

Setelah memasang server baru, `check` membaca revisi hasil bootstrap. Checkout penerima dibuat saat transfer pertama. Status GitHub runner offline memang diharapkan. Jangan mendaftarkan ulang runner untuk menjalankan deploy manual.

## Kapasitas dan keamanan

Dua instance MySQL masing-masing memakai buffer pool 96 MiB dan maksimum 48 koneksi. Redis main memakai AOF, maksimum data 64 MiB dan `noeviction`. Redis dev dibatasi 48 MiB tanpa persistensi. Kafka opsional memakai heap 128–256 MiB. Log Docker berotasi pada 5 MiB sebanyak tiga file. Gunakan `.\dev.ps1 status` untuk RAM, swap, CPU dan disk. Periksa `docker system df` serta `docker builder du` di WSL. Simpan image rollback. Tinjau cache lama dan backup sebelum menyetujui pembersihan terarah. Jangan melakukan prune volume.

Windows dan kernel WSL ini sudah lama, memakai cgroup v1 dan mempunyai risiko keamanan serta kompatibilitas. Jadwalkan upgrade terpisah setelah backup dan persetujuan. Saat ini alias memakai Administrator dan password authentication di server SSH masih aktif. Prioritas berikutnya adalah akun terbatas untuk tunnel, pembatasan tujuan forward dan penonaktifan password setelah menguji akses public key kedua serta pemulihan konsol. Perubahan ini membutuhkan persetujuan. HTTP lokal dan Redis tanpa autentikasi tersendiri mengandalkan isolasi host dan tunnel. Jangan mengeksposnya ke Wi-Fi atau memakai data perbankan nyata.
