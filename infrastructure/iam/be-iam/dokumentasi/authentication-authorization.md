# Autentikasi dan RBAC

## Endpoint autentikasi

```text
POST /api/v1/auth/register
POST /api/v1/auth/login
POST /api/v1/auth/refresh
POST /api/v1/auth/logout
```

Login menghasilkan access token, refresh token, waktu kedaluwarsa access token, user, roles, dan permissions. Kirim access token untuk endpoint terproteksi:

```http
Authorization: Bearer <access_token>
```

Saat access token kedaluwarsa, client mengirim refresh token ke endpoint refresh:

```json
{
  "refresh_token": "<refresh_token>"
}
```

Refresh token diverifikasi dengan secret yang berbeda, dicek terhadap record hash di database, status revoke, dan expiry. Response mengembalikan access token baru serta refresh token yang masih sama. Jika refresh gagal atau token sudah tidak valid, client baru menghapus session/login ulang.

Logout merevoke refresh token yang disimpan. Token mentah tidak disimpan di database; backend menyimpan hash SHA-256-nya.

## Alur authorization

```text
Bearer access token
  -> verifikasi signature dan expiry
  -> UserID dan RoleIDs dimasukkan ke context.Context
  -> PermissionMiddleware mengambil RoleIDs
  -> repository memeriksa permission milik roles
  -> handler dilanjutkan atau mengembalikan 403
```

Format permission baku menggunakan titik dua:

```text
<resource>:<action>
```

Permission user yang saat ini dipakai:

| Aksi | Permission |
|---|---|
| Membaca daftar/detail user | `user:read` |
| Membuat user | `user:create` |
| Mengubah user | `user:update` |
| Menghapus user | `user:delete` |
| Menetapkan role user | `user:assign_role` |

Permission role dan permission master:

| Aksi | Permission |
|---|---|
| Membaca daftar/detail role | `role:read` |
| Membuat role | `role:create` |
| Mengubah role | `role:update` |
| Menghapus role | `role:delete` |
| Menetapkan permission role | `role:assign_permission` |
| Membaca daftar/detail permission | `permission:read` |
| Membuat permission | `permission:create` |
| Mengubah permission | `permission:update` |
| Menghapus permission | `permission:delete` |

Endpoint relasi menggunakan operasi replace agar assignment yang dikirim client
menjadi source of truth dan perubahan dilakukan dalam satu transaksi:

```text
GET /api/v1/users/:id/roles
PUT /api/v1/users/:id/roles
GET /api/v1/roles/:id/permissions
PUT /api/v1/roles/:id/permissions
GET /api/v1/roles/:id/users
```

Payload replace menggunakan snake case:

```json
{ "role_ids": ["<role-id>"] }
```

```json
{ "permission_ids": ["<permission-id>"] }
```

Contoh proteksi route:

```go
users.Get(
    "/:id",
    permissionMiddleware.Authorize("user:read"),
    user.GetUserByIDHandler(service),
)
```

Role bukan bypass otomatis. Akses diberikan melalui permission yang dimiliki role di tabel relasi. Dengan demikian frontend dan backend dapat memakai nama permission yang sama, sementara backend tetap menjadi sumber otoritas.

## Aturan implementasi

- Authentication memastikan identitas; authorization memastikan hak akses. Jalankan keduanya pada urutan tersebut.
- Service/repository membaca user dan role dari standard `context.Context`, bukan dari Fiber context global.
- Jangan hanya menyembunyikan menu atau tombol di frontend. Setiap operasi sensitif harus tetap diproteksi backend.
- Gunakan satu query `HasForRoles` untuk memeriksa permission seluruh role, bukan melakukan query per role.
- Permission baru harus memakai pola `resource:action` dan konsisten dengan nilai yang dikirim endpoint login/session.
