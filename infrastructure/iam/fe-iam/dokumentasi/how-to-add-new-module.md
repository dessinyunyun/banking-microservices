# How to Add a New Frontend Module

Gunakan module User sebagai reference implementation. Pertahankan alur sederhana:

```text
backend contract -> types -> service -> hooks/state -> components -> pages -> routes/sidebar
```

## 1. Verifikasi backend contract

Baca handler, request DTO, presenter, dan pagination backend. Jangan menebak nama
field atau bentuk response. Frontend saat ini mengikuti:

- envelope `ApiResponse<T>`;
- list `PaginatedResponse<T>`;
- validation detail `ApiValidationError`;
- query list `page`, `size`, `query`, `sortBy`, dan `sortDir` ditambah filter module.

## 2. Tambahkan types dan service

Tambahkan domain entity serta request yang eksplisit, misalnya
`Product`, `CreateProductRequest`, `UpdateProductRequest`, dan
`ProductListRequest`. Service hanya menangani endpoint dan mengembalikan domain
data; page tidak boleh memanggil Axios langsung.

Ikuti penamaan service User:

```text
getUsers
getUserById
createUser
updateUser
deleteUser
```

Gunakan `normalizeApiError` untuk error dan field validation backend.

## 3. Pisahkan generic dan domain component

Gunakan kembali generic component berikut:

- form: `Form`, `Label`, `Input`, `Select`, `DatePicker`;
- UI: `Button`, `Modal`, `Alert`, `ConfirmDialog`, `DataState`;
- table: `DataTable`, `TablePagination`, `TableActionButton`.

Column, filter fields, form, dan domain action tetap berada di component module,
seperti `UserTable`, `UserTableToolbar`, dan `UserForm`.

## 4. Buat CRUD pages

Gunakan suffix yang konsisten:

```text
ProductListPage
ProductDetailPage
ProductCreatePage
ProductEditPage
```

Create dan Edit tetap page terpisah. Share field melalui form module jika memang
sama. Gunakan `DataState` untuk loading/error/empty dan `ConfirmDialog` untuk
delete.

### Pertahankan context asal Edit Page

Jika Edit Page dapat dibuka dari list maupun detail, kirim origin melalui query
parameter agar tombol Back dan Cancel kembali ke page yang benar, termasuk
setelah browser di-refresh:

```tsx
navigate(buildEntityEditPath("/products", product.id, "list"));
navigate(buildEntityEditPath("/products", product.id, "detail"));
```

Di Edit Page gunakan `readEntityFormOrigin` dan
`resolveEntityFormReturnPath` dari `src/utils/formNavigation.ts`. Nilai origin
yang didukung sengaja dibatasi menjadi `list` atau `detail`; jangan menerima
URL tujuan bebas dari query parameter.

## 5. List, filter, sorting, dan pagination

- Gunakan `usePagination` untuk state page/page size.
- Buat hook domain seperti `useProductList` bila fetch lifecycle cukup kompleks.
- Kirim query sesuai DTO backend; jangan membuat query builder generik jika tidak
  diperlukan.
- Generic table hanya merender column/data/sort. Business logic tetap di module.

## 6. Tambahkan permission

Permission wajib mengikuti backend secara exact dengan format `module:action`.
Tambahkan constant ke `PERMISSIONS` dan policy yang dipakai bersama ke
`ACCESS_POLICIES`.

Gunakan:

- `PermissionRoute` untuk page;
- metadata `access` pada sidebar;
- `can(PERMISSIONS.PRODUCT_UPDATE)` untuk konfigurasi action;
- `<Can permission={...}>` untuk satu elemen sederhana.

Backend wajib memasang permission middleware yang sama. Menyembunyikan UI bukan
security boundary.

## 7. Register route dan sidebar

Gunakan pola berikut:

```text
/products
/products/create
/products/:id
/products/:id/edit
```

Daftarkan route di `src/config/appRoutes.tsx` dan menu di
`src/layout/AppSidebar.tsx` dengan `ACCESS_POLICIES` yang sesuai.

## 8. Checklist verifikasi

1. Uji list, filter, sort, dan semua kondisi pagination.
2. Uji loading, empty, validation, conflict, not found, forbidden, dan network error.
3. Uji setiap CRUD permission menggunakan session berbeda.
4. Jalankan `npm run lint`, `npm run build`, dan test backend yang relevan.
