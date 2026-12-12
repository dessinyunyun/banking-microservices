# Hierarchy dengan closure table

Backend menggunakan `github.com/dessinyunyun/go-common/gormx/closure` sebagai
implementasi bersama untuk tree atau directed acyclic graph (DAG).

Saat ini Users, Roles, dan Permissions tidak memiliki hubungan parent-child.
Karena itu backend belum membuat table closure atau endpoint hierarchy. Jangan
menambahkan hierarchy pada Roles hanya karena adapter tersedia; role inheritance
akan mengubah cara permission dihitung dan memerlukan keputusan bisnis terpisah.

## Kapan digunakan

Gunakan closure table untuk module yang memang memiliki hierarchy, misalnya:

- categories;
- organization units;
- locations;
- nested menus; atau
- folders.

## Contoh konfigurasi

Untuk tree dengan maksimal satu parent:

```go
hierarchy, err := closure.New(db, closure.Config{
    TableName:  "category_closure",
    MaxParents: 1,
})
```

Gunakan `MaxParents: 0` jika domain secara eksplisit membutuhkan multiple
parents. Node table tetap dimiliki module backend; hanya path hierarchy yang
dikelola package bersama.

Create, update parent, dan delete node harus menggunakan mutation callback agar
perubahan node dan closure berada dalam transaksi yang sama:

```go
err = hierarchy.CreateNode(ctx, category.ID, parentIDs, func(tx *gorm.DB) error {
    return tx.Create(&category).Error
})
```

Schema, aturan rebuild, query ancestor/descendant, dan batasan concurrency
dijelaskan pada dokumentasi `gormx/closure` di repository `go-common`.
