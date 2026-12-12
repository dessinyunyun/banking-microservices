# Panduan RBAC untuk Akses Page Frontend

Dokumen ini menjelaskan cara menentukan role yang dapat mengakses page tertentu
pada aplikasi frontend, sekaligus cara membatasi aksi di dalam page tersebut.

## Prinsip Utama

Gunakan alur berikut:

```text
User -> Role -> Permission -> Page atau Action
```

Page sebaiknya tidak memeriksa nama role secara langsung. Page memeriksa
permission, sedangkan backend menentukan permission apa saja yang dimiliki
setiap role.

Contoh:

| Role | Permission | Hasil |
|---|---|---|
| `admin` | `user:read`, `user:create`, `user:update` | Dapat membuka page Users, membuat, dan mengubah user |
| `staff` | `user:read` | Hanya dapat membuka dan membaca page Users |
| `viewer` | Tidak memiliki `user:read` | Tidak dapat melihat menu atau membuka page Users |

Pendekatan ini lebih fleksibel daripada menulis `role === "admin"` pada setiap
page. Perubahan hak akses cukup dilakukan pada relasi role-permission.

## Format Permission

Format resmi permission adalah:

```text
module:action
```

Contoh:

```text
user:read
user:create
user:update
user:delete
user:assign_role
```

Pencocokan permission bersifat exact. Jangan mencampur `user:read` dengan
`user.read`.

## Pemetaan Permission Page Users

Konfigurasi yang digunakan untuk page Users:

| Area | Permission |
|---|---|
| Membuka page dan melihat daftar user | `user:read` |
| Menampilkan tombol Create | `user:create` |
| Menampilkan tombol Edit | `user:update` |
| Menampilkan tombol Delete | `user:delete` |
| Menampilkan tombol Assign Role | `user:assign_role` |

## Pemetaan Permission Page Roles dan Permissions

| Area | Permission |
|---|---|
| Membuka daftar/detail Roles | `role:read` |
| Menampilkan tombol Create Role | `role:create` |
| Menampilkan tombol Edit Role | `role:update` |
| Menampilkan tombol Delete Role | `role:delete` |
| Menampilkan tombol Assign Permission | `role:assign_permission` |
| Membuka daftar/detail Permissions | `permission:read` |
| Menampilkan tombol Create Permission | `permission:create` |
| Menampilkan tombol Edit Permission | `permission:update` |
| Menampilkan tombol Delete Permission | `permission:delete` |

## Langkah 1: Definisikan Permission Frontend

Konstanta permission berada di:

```text
iam-frontend/src/config/access.ts
```

Contoh:

```ts
export const PERMISSIONS = {
  USER_CREATE: "user:create",
  USER_READ: "user:read",
  USER_UPDATE: "user:update",
  USER_DELETE: "user:delete",
  USER_ASSIGN_ROLE: "user:assign_role",
} as const;
```

Gunakan konstanta tersebut dan hindari menulis string permission berulang kali
di komponen.

## Langkah 2: Lindungi Route Page

Konfigurasi route terpusat berada di:

```text
iam-frontend/src/config/appRoutes.tsx
```

Page Users dilindungi dengan `user:read`:

```tsx
{
  id: "users",
  path: "/users",
  element: <UserListPage />,
  access: ACCESS_POLICIES.USER_READ,
}
```

Hasilnya:

- User dengan `user:read` dapat membuka `/users`.
- User tanpa `user:read` diarahkan ke `/403`.
- Sidebar menggunakan metadata `access: ACCESS_POLICIES.USER_READ` yang sama
  dan menyembunyikan menu yang tidak dapat diakses.

Gunakan object `ACCESS_POLICIES` yang sama pada route dan metadata sidebar agar
string permission tidak diduplikasi.

## Langkah 3: Lindungi Action di Dalam Page

Di page, baca permission melalui hook `usePermission`:

```tsx
const { can } = usePermission();

const canCreate = can(PERMISSIONS.USER_CREATE);
const canEdit = can(PERMISSIONS.USER_UPDATE);
const canDelete = can(PERMISSIONS.USER_DELETE);
const canAssignRole = can(PERMISSIONS.USER_ASSIGN_ROLE);
```

Gunakan hasilnya ketika merender tombol:

```tsx
{canCreate && (
  <Button onClick={handleCreate}>Create user</Button>
)}
```

Untuk tabel, nilai tersebut dapat diteruskan sebagai props:

```tsx
<UserTable
  data={users}
  canEdit={canEdit}
  canDelete={canDelete}
  canAssignRole={canAssignRole}
  onEdit={handleEdit}
  onDelete={handleDelete}
  onAssignRole={handleAssignRole}
/>
```

Dengan pola ini, permission diperiksa satu kali di level page dan tidak perlu
dihitung ulang untuk setiap baris tabel.

Untuk satu action sederhana, gunakan component deklaratif:

```tsx
<Can permission={PERMISSIONS.USER_UPDATE}>
  <Button>Edit user</Button>
</Can>
```

## Langkah 4: Tentukan Permission untuk Setiap Role

Role mendapatkan akses page melalui permission yang diberikan kepadanya.

Contoh rancangan:

```text
admin
  - user:read
  - user:create
  - user:update
  - user:assign_role

staff
  - user:read

viewer
  - tidak memiliki permission user
```

Jika `staff` perlu mengubah user, tambahkan `user:update` pada role `staff`.
Kode page tidak perlu diubah.

Setelah assignment role-permission berubah, lakukan login ulang agar session
frontend menerima daftar permission terbaru. Pengembangan selanjutnya dapat
menambahkan endpoint refresh session agar login ulang tidak diperlukan.

## Akses Berdasarkan Role Secara Langsung

Pengecekan role langsung tersedia, tetapi hanya disarankan untuk pengecualian
khusus seperti page yang benar-benar eksklusif untuk super admin:

```tsx
{
  id: "system-settings",
  path: "/system-settings",
  element: <SystemSettings />,
  access: requireRole(ROLES.SUPER_ADMIN),
}
```

Untuk mengizinkan role tertentu atau permission tertentu, gunakan `anyOf`:

```tsx
access: {
  anyOf: [
    { type: "role", value: ROLES.SUPER_ADMIN },
    { type: "permission", value: PERMISSIONS.USER_READ },
  ],
},
```

Untuk mewajibkan beberapa permission sekaligus, gunakan `allOf`:

```tsx
access: {
  allOf: [
    { type: "permission", value: PERMISSIONS.USER_READ },
    { type: "permission", value: PERMISSIONS.USER_UPDATE },
  ],
},
```

## Bentuk Session yang Diharapkan

Frontend membaca role dan permission dari response login:

```json
{
  "roles": ["admin"],
  "permissions": [
    "user:read",
    "user:update"
  ]
}
```

Dengan session tersebut:

- Menu Users tampil.
- `/users` dapat dibuka.
- Tombol Edit tampil.
- Tombol Create, Delete, dan Assign Role tidak tampil.

## Keamanan Backend

Menyembunyikan menu atau tombol bukan pengamanan API. User masih dapat mencoba
memanggil endpoint secara manual menggunakan Postman atau browser developer
tools.

Setiap endpoint mutasi harus memeriksa permission yang sama:

```text
GET    /users              -> user:read
POST   /users              -> user:create
PUT    /users/{id}         -> user:update
DELETE /users/{id}         -> user:delete
GET    /users/{id}/roles   -> user:read
PUT    /users/{id}/roles   -> user:assign_role
GET    /roles              -> role:read atau user:assign_role
POST   /roles              -> role:create
GET    /roles/{id}         -> role:read
PUT    /roles/{id}         -> role:update
DELETE /roles/{id}         -> role:delete
PUT    /roles/{id}/permissions -> role:assign_permission
GET    /permissions        -> permission:read atau role:assign_permission
POST   /permissions        -> permission:create
PUT    /permissions/{id}   -> permission:update
DELETE /permissions/{id}   -> permission:delete
```

CRUD User, Role, dan Permission sudah memakai middleware autentikasi dan
authorization per endpoint. Akses alternatif pada endpoint list hanya dipakai
agar modal assignment dapat memuat pilihan tanpa memberikan akses ke page
manajemen yang tetap dijaga route frontend.

## Checklist Menambahkan Page Baru

1. Buat permission dengan format `module:action`.
2. Tambahkan konstanta permission ke `src/config/access.ts`.
3. Berikan permission kepada role yang sesuai di backend/database.
4. Tambahkan route dan policy ke `src/config/appRoutes.tsx`.
5. Tambahkan item navigasi ke sidebar dengan metadata `access` yang sama.
6. Batasi tombol/action di dalam page menggunakan `usePermission`.
7. Terapkan permission yang sama pada endpoint backend.
8. Login ulang dan uji user yang diizinkan maupun ditolak.

## Troubleshooting

### Menu tidak tampil

- Pastikan session memiliki permission yang sama persis.
- Pastikan menggunakan `:`, misalnya `user:read`.
- Pastikan item sidebar memiliki metadata `access` yang benar.
- Logout dan login ulang setelah permission role berubah.

### Menu tersembunyi tetapi URL masih dapat dibuka

Pastikan route memiliki property `access` di `appRoutes.tsx`. Sidebar dan route
harus membaca policy terpusat tersebut.

### Tombol tidak tampil

Pastikan permission action terdapat dalam session dan nama konstanta cocok
dengan permission backend.

### API masih dapat dipanggil tanpa permission

Route guard frontend bukan pengganti middleware backend. Tambahkan pemeriksaan
permission pada endpoint terkait.
