# 03 · Menghubungkan laptop utama ke laptop server

Tujuan langkah ini adalah membuat `ssh -o BatchMode=yes banking-server hostname` berhasil tanpa prompt. `dev.ps1` memakai alias itu untuk membuka tunnel, membaca status dan mengirim deploy manual. Akses GitHub memakai koneksi SSH terpisah.

Jika alias sudah berfungsi, langsung [uji koneksi](#uji-koneksi). Saat ganti laptop utama, lakukan langkah 1, perbarui izin di server pada langkah 2, lalu lanjutkan ke langkah 3. Gunakan konsol server ketika mengatur akses pertama.

## 1. Laptop utama · PowerShell

Hubungkan kedua laptop ke jaringan tepercaya. Catat IPv4 Wi-Fi laptop utama untuk aturan firewall. Gunakan key khusus server. Jika sudah ada, pertahankan key tersebut dan lewati pembuatan.

```powershell
ipconfig
New-Item -ItemType Directory -Force -Path "$HOME\.ssh"
Test-Path "$HOME\.ssh\banking_server"
```

Hanya jika hasilnya `False`, buat pasangan key dan pilih passphrase.

```powershell
ssh-keygen -t ed25519 -f "$HOME\.ssh\banking_server"
```

Untuk key dengan passphrase, aktifkan [ssh-agent Windows](https://learn.microsoft.com/en-us/windows-server/administration/openssh/openssh_keymanagement) di PowerShell administrator jika belum berjalan.

```powershell
Set-Service -Name ssh-agent -StartupType Automatic
Start-Service ssh-agent
```

Kembali ke PowerShell pengguna biasa. Muat key dan ambil **hanya baris public key** dari file `.pub` untuk langkah berikutnya. Simpan private key di laptop utama.

```powershell
ssh-add "$HOME\.ssh\banking_server"
Get-Content -LiteralPath "$HOME\.ssh\banking_server.pub"
```

## 2. Server · PowerShell administrator

Gunakan akun Windows yang memiliki distro WSL `Ubuntu`. Catat nama komputer, akun dan IPv4 Wi-Fi.

```powershell
hostname
whoami
ipconfig
Get-Service -Name sshd -ErrorAction SilentlyContinue
```

Jika `sshd` belum terpasang, ikuti [instalasi OpenSSH Server di Windows](https://learn.microsoft.com/en-us/windows-server/administration/openssh/openssh_install_firstuse). Instalasi dapat mengaktifkan aturan firewall TCP 22. Periksa cakupannya sebelum menjalankan service.

1. Buka `wf.msc` → **Inbound Rules** → aturan OpenSSH Server TCP 22 → **Properties** → **Scope**. Pada **Remote IP address** izinkan IPv4 laptop utama yang sudah diperiksa. Pastikan aturan berlaku untuk profil jaringan yang aktif dan tinjau aturan TCP 22 lain yang lebih luas. Pertahankan akses pemulihan selama pergantian laptop.
2. Tambahkan public key langkah 1 sebagai satu baris baru tanpa mengganti key lain. Ikuti [lokasi file dan ACL dari Microsoft](https://learn.microsoft.com/en-us/windows-server/administration/openssh/openssh_keymanagement) sesuai akun tujuan. Pakai editor teks dan simpan tanpa ekstensi `.txt`.
   - Anggota Administrators pada konfigurasi bawaan memakai `$env:ProgramData\ssh\administrators_authorized_keys`. Hanya SYSTEM dan Administrators yang boleh mengakses file ini.
   - Pengguna biasa memakai `.ssh\authorized_keys` di profil Windows **akun tujuan**. Pastikan akun tersebut dapat menjalankan distro Ubuntu yang dipakai proyek.
3. Aktifkan service bila perlu, lalu lihat fingerprint kunci host dari konsol server.

```powershell
Set-Service -Name sshd -StartupType Automatic
Start-Service sshd
Get-ChildItem -Path "$env:ProgramData\ssh\ssh_host_*_key.pub" | ForEach-Object { ssh-keygen -lf $_.FullName }
```

## 3. Laptop utama · konfigurasi alias

Buka file `$HOME\.ssh\config` di editor. Tambahkan blok berikut sebelum konfigurasi umum `Host *` atau sesuaikan blok `banking-server` yang sudah ada. Ganti `NAMA_AKUN_WINDOWS` dengan nama akun server. Gunakan `banking-server.local` jika mengarah ke komputer yang benar, atau ganti `HostName` dengan IPv4 server yang sudah diverifikasi. Pertahankan nama alias `banking-server`.

```sshconfig
Host banking-server
    HostName banking-server.local
    User NAMA_AKUN_WINDOWS
    AddressFamily inet
    IdentityFile ~/.ssh/banking_server
    IdentitiesOnly yes
```

## Uji koneksi

Di PowerShell laptop utama, jalankan perintah pertama secara interaktif. Cocokkan jenis key dan fingerprint dengan keluaran konsol server sebelum menerima host. Lanjutkan jika nama komputer sesuai.

```powershell
ssh banking-server hostname
ssh -o BatchMode=yes banking-server hostname
ssh -o BatchMode=yes banking-server "wsl.exe -d Ubuntu -u root -- whoami"
```

Hasil yang diharapkan adalah nama server dua kali lalu `root`. Jika mengganti perangkat, cabut akses perangkat lama setelah akses baru teruji dan pemulihan tersedia.

| Gejala | Yang diperiksa |
| --- | --- |
| `Could not resolve hostname` atau timeout | IPv4 server pada `HostName`, Wi-Fi, `sshd` dan IPv4 laptop utama di scope firewall. |
| SSH interaktif berhasil, `BatchMode` gagal | `ssh-add -l`, `IdentityFile`, akun tujuan, public key dan izin file pada server. |
| Host key berubah | Hentikan koneksi. Verifikasi identitas dari konsol server dan telusuri alasan perubahan sebelum memperbarui entri host lokal. |
| Ubuntu tidak ditemukan | Di akun Windows tujuan, jalankan `wsl.exe --list --verbose`. Script memerlukan distro bernama persis `Ubuntu`. |

Server baru dapat melanjutkan ke [transfer source](04-bootstrap-server.md#kirim-source-dan-dependency). Server yang sudah terpasang dapat langsung [membuka aplikasi](05-first-run.md#buka-akses-ke-aplikasi-server).

---

← [02 · Siapkan laptop server](02-laptop-server.md) · [Indeks](README.md) · [04 · Pasang aplikasi di server](04-bootstrap-server.md) →
