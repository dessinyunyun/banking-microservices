# 04 · Bootstrap server dan startup setelah login

Gunakan halaman ini setelah [Docker di Ubuntu](02-laptop-server.md) dan [SSH kedua laptop](03-ssh.md#uji-koneksi) siap. Langkah instalasi hanya untuk server baru tanpa data. Untuk instalasi yang ada, pilih [pemulihan](#startup-dan-pemulihan) atau [pemindahan server](#ganti-laptop-server).

Folder `/opt/banking` di WSL dan `C:\banking-server` di Windows mengikuti path yang dipakai script. Blok Bash dijalankan di terminal Ubuntu sebagai root. Dari PowerShell laptop server, buka terminal ini dengan `wsl.exe -d Ubuntu -u root`.

## Kirim source dan dependency

**Server · Ubuntu WSL** — periksa apakah ada instalasi atau volume lama.

```bash
ls -ld /opt/banking
docker volume ls --filter name=banking-server
```

Pada mesin kosong, `ls` melaporkan direktori belum ada dan daftar volume kosong. Jika `docker volume ls` gagal, selesaikan masalah Docker dahulu. Jika ada instalasi sebelumnya, periksa statusnya dahulu. Untuk instalasi baru buat direktori privat.

```bash
install -d -m 700 /opt/banking /opt/banking/state /opt/banking/proxy
```

**Laptop utama · PowerShell di root proyek** — gunakan clone penuh pada branch `main` yang sudah ditinjau. Periksa bahwa `origin` menunjuk ke `dessinyunyun/banking-microservices`, working tree bersih dan SHA lokal sama dengan GitHub. Jika tertinggal, perbarui branch bersih dengan `git pull --ff-only origin main` lalu ulangi pemeriksaan. Hentikan jika branch berbeda atau ada commit lokal yang belum diterbitkan.

```powershell
git remote get-url origin
git status --short --branch
git rev-parse HEAD
git ls-remote origin refs/heads/main
```

Kirim riwayat `main` yang sudah diperiksa lewat SSH. Blok PowerShell berikut memakai Python untuk menjaga data biner tetap utuh. `oflag=excl` mencegah penimpaan bundle lama. Hanya file yang dilacak Git yang masuk bundle.

```powershell
@'
import subprocess as sp
bundle = sp.check_output(["git", "bundle", "create", "-", "refs/heads/main"])
target = "wsl.exe -d Ubuntu -u root -- dd of=/opt/banking/main.bundle oflag=excl status=none"
sp.run(["ssh", "-T", "-o", "BatchMode=yes", "banking-server", target], input=bundle, check=True)
'@ | python -
```

Jika berhasil, kirim cache modul privat dari laptop utama. Script ini hanya mengirim arsip dan metadata versi `go-common` yang dirujuk oleh `go.mod`. Ulangi sinkronisasi jika versi berubah.

```powershell
python scripts/sync-go-cache.py
```

**Server · Ubuntu WSL** — cocokkan SHA `refs/heads/main` dengan GitHub sebelum clone dan periksa SHA lagi sesudah clone.

```bash
git bundle list-heads /opt/banking/main.bundle
git clone --branch main /opt/banking/main.bundle /opt/banking/source
cd /opt/banking/source
git status --short --branch
git rev-parse HEAD
```

Pertahankan bundle di lokasi privat selama instalasi. Checkout ini dipakai untuk administrasi. Rilis berikutnya masuk melalui [deploy manual](08-deploy-manual.md) ke checkout terpisah.

## Bootstrap satu kali pada server baru

**Server · Ubuntu WSL sebagai root** — jika `/opt/banking/state/initialized` sudah ada, lewati bootstrap. Pada instalasi kosong jalankan satu kali dan tunggu selesai.

```bash
cd /opt/banking/source
bash infrastructure/server/bootstrap.sh
```

| Tahap | Hasil yang perlu diketahui |
| --- | --- |
| [`setup.py`](../scripts/setup.py) | Membuat `.env`, konfigurasi IAM, RSA dan password seed yang belum ada. File yang ada dipertahankan. |
| [`bootstrap.sh`](../infrastructure/server/bootstrap.sh) | Membangun enam image bertag SHA secara berurutan menggunakan cache privat. |
| [`manage.sh bootstrap`](../infrastructure/server/manage.sh) | Menyalakan kedua MySQL dan Redis, migrasi IAM, registrasi client, seed `superadmin`, migrasi A/B, penyediaan akun native dan pengecekan health. |
| [`deploy.py --initial-main`](../infrastructure/server/deploy.py) | Memeriksa Compose dan kontrak, menyiapkan release serta mencatat SHA sehat pertama. |

Verifikasi status dan penanda. Perintah ini tidak menampilkan password.

```bash
bash infrastructure/server/manage.sh status
ls -l /opt/banking/state/{admin-seeded,initialized,revision}
cat /opt/banking/state/revision
```

Sembilan container utama harus sehat dan revisi harus sama dengan `git rev-parse HEAD`. Job `iam-seed` selesai sekali. Database `_dev` disiapkan untuk penggunaan native, migrasinya dijalankan terpisah dari laptop utama.

- Jika build gagal, baca kegagalan pertama. Untuk `Missing go-common`, cocokkan versi di clone utama, ulangi sinkronisasi cache dan perbaiki penyebab sebelum melanjutkan.
- Jika migrasi gagal, periksa schema pemilik dan status migrasi sebelum mencoba lagi. Pertahankan volume, file konfigurasi dan penanda.
- Jika `initialized` sudah ada, aplikasi sehat dan `revision` belum pernah tercatat, periksa ulang branch `main` bersih dan SHA. Dari `/opt/banking/source` jalankan `python3 infrastructure/server/deploy.py --initial-main` untuk menyelesaikan tahap terakhir. Jangan gunakan ini untuk rilis harian.

## Aktifkan deploy manual

**Server · Ubuntu WSL sebagai root** — setelah bootstrap berhasil, administrator yang menyetujui [hak akses Docker setara root](https://docs.docker.com/engine/install/linux-postinstall/) untuk akun khusus `banking-runner` dapat menjalankan perintah berikut.

```bash
cd /opt/banking/source
bash infrastructure/server/install-runner.sh --approve-docker-access --manual-only
test -f /opt/banking/state/actions-paused && echo "Manual mode ready"
```

Mode ini menyiapkan akun dan izin untuk transfer Git saat diminta. Tidak perlu token atau registrasi GitHub Actions. Lihat [konfigurasi deploy](08-deploy-manual.md#konfigurasi-server).

## Pasang startup saat login

**Server · PowerShell administrator** — tinjau [`startup.ps1`](../infrastructure/server/startup.ps1) sebelum memasangnya. Buat folder di instalasi baru. Sebelum menyalin script, batasi hak tulis lewat **Properties → Security** ke administrator dan SYSTEM. Jika sudah ada script atau task, cadangkan dan bandingkan dahulu. Lewati pembuatan direktori yang sudah ada. Opsi `cp -n` mempertahankan script lama.

```powershell
New-Item -ItemType Directory -Path C:\banking-server
wsl.exe -d Ubuntu -u root -- cp -n /opt/banking/source/infrastructure/server/startup.ps1 /mnt/c/banking-server/startup.ps1
Test-Path C:\banking-server\startup.ps1
```

Setelah hasilnya `True`, buka `taskschd.msc` → **Create Task**.

| Tab | Pengaturan |
| --- | --- |
| General | Nama `Banking Server Startup`, akun Windows pemilik Ubuntu, jalankan ketika akun tersebut login. |
| Triggers | **At log on** untuk akun tersebut. |
| Actions | **Start a program** dengan `powershell.exe` dan argumen `-NoProfile -File C:\banking-server\startup.ps1`. |
| Settings | Pilih **Do not start a new instance** jika task masih berjalan. |

Jalankan task lewat **Run** dan periksa hasilnya. Jika kebijakan eksekusi memblokir script, ikuti kebijakan penandatanganan script di mesin tersebut.

```powershell
Get-ScheduledTaskInfo -TaskName 'Banking Server Startup'
Get-Content -LiteralPath C:\banking-server\startup.log -Tail 10
```

**Laptop utama · PowerShell di root proyek** — jalankan `.\dev.ps1 check`. Harus terlihat SHA server dan SHA GitHub. Perintah ini hanya membandingkan versi. Lanjutkan ke [membuka tunnel dan login pertama](05-first-run.md#buka-akses-ke-aplikasi-server).

## Ganti laptop server

Pilih instalasi kosong di atas hanya jika boleh memulai dengan data baru. Git menyimpan source. Isi database, kredensial, key IAM, volume dan status deployment berada di luar Git.

1. Catat revisi, inventaris volume dan versi runtime. Hentikan perubahan data secara terencana sebelum salinan akhir. Ikuti [backup database pemilik](08-deploy-manual.md#migrasi-dan-kegagalan) untuk kedua MySQL, termasuk schema `_dev` bila dibutuhkan.
2. Rencanakan pemulihan konfigurasi, kredensial dan kunci melalui penyimpanan terenkripsi dengan akses terbatas. Tentukan apakah sesi Redis dan data Kafka perlu dipertahankan. Uji restore pada lingkungan terisolasi yang kompatibel sebelum mengalihkan akses. Proyek belum memiliki perintah restore terpadu.
3. Pertahankan mesin lama sampai login, data, health dan revisi di mesin tujuan terverifikasi. Perbarui `HostName`, cek fingerprint dari konsol baru dan perbarui profil laptop utama dengan `.\dev.ps1 setup` jika akun database berubah. Hindari bootstrap kosong pada volume hasil restore.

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

## Lokasi file di WSL

| Lokasi | Fungsi |
| --- | --- |
| `/opt/banking/source` | Checkout admin, konfigurasi runtime, script `manage.sh` dan `receive.sh`. Pembaruan aplikasi tidak memperbarui script admin di sini. |
| `/home/banking-runner/banking-main` | Checkout Git khusus penerima bundle. Hindari mengedit file di sini. |
| `/opt/banking/releases/<sha>` | Salinan source per revisi untuk build dan konfigurasi Compose. |
| `/opt/banking/state` | Revisi aktif, manifest image, penanda bootstrap, file lock dan status jeda listener. Jangan bagikan direktori ini karena juga menyimpan kredensial. |

Setelah memasang server baru, `check` membaca revisi hasil bootstrap. Checkout penerima dibuat saat transfer pertama. Status GitHub runner offline memang diharapkan. Jangan mendaftarkan ulang runner untuk menjalankan deploy manual.

---

← [03 · Hubungkan kedua laptop](03-ssh.md) · [Indeks](README.md) · [05 · Jalankan dan login pertama kali](05-first-run.md) →
