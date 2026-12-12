# Dokumentasi Backend

Dokumentasi di folder ini menjelaskan kontrak dan keputusan yang perlu diketahui saat mengembangkan atau mengintegrasikan backend.

| Dokumen | Isi |
|---|---|
| [Kontrak HTTP](http-contract.md) | Lifecycle request Fiber, format success/error, validation, dan request ID |
| [Autentikasi dan RBAC](authentication-authorization.md) | Access token, refresh token, permission, dan proteksi route |
| [Pagination](https://github.com/dessinyunyun/go-common/tree/v0.5.0/gormx/pagination) | Search, structured filter, sorting, serta response table dari private shared module |
| [GORM model](https://github.com/dessinyunyun/go-common/tree/v0.5.0/gormx/model) | Shared field model/DTO/response, UUID otomatis, audit actor, dan soft delete |
| [Hierarchy](closure-hierarchy.md) | Kapan dan bagaimana memakai `gormx/closure` tanpa mengubah domain RBAC secara tidak sengaja |

Panduan pembuatan module dan tutorial relasi database yang lama sengaja tidak dipertahankan. Source code dan pola module yang sudah ada menjadi acuan implementasi agar dokumentasi tidak menduplikasi atau tertinggal dari kode.
