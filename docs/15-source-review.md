# 15 · Temuan source dan adaptasi

Catatan ini merekam tinjauan sebelum implementasi. [README](../README.md#asal-source) menyimpan revisi asal. Kedua aplikasi IAM kini berada di monorepo. Lihat [panduan rilis](08-deploy-manual.md) untuk cara mengirim perubahan ke server.

| Area | Temuan aktual | Keputusan |
| --- | --- | --- |
| Backend | Feature modules; handler/service/repository; constructor DI; `Task` memakai consumer-owned `ProjectFinder` | Pola yang sama untuk Item/Note; belum perlu outbound business client |
| Errors | Versi ini memakai `go-common/status` dan `apperror`; tidak ada `pkg/appfailure` | Tidak membuat package appfailure kosong; mapping gRPC hanya pada boundary |
| Config | YAML wajib, environment override, normalize DSN UTC | Dipakai ulang; gateway tidak membawa kebutuhan database; kedua service kini memiliki `server.http` dan `server.grpc` setelah refactor hybrid |
| Module compatibility | golang-migrate v4.10.0 dari backend membawa genproto root lama yang berbenturan dengan submodule api/rpc modern ketika Go workspace aktif | Kedua contoh memakai migrate v4.19.1 yang sudah dipakai IAM; lifecycle/admin API tetap sama |
| Lifecycle | Signal context, bounded DB startup, shutdown server/provider | Dipakai ulang; bounded gRPC GracefulStop dengan Stop fallback |
| Persistence | GORM WithContext, SQL migration, entity/model/presenter terpisah | Dipertahankan; schema contoh lima kolom tidak membutuhkan audit/soft-delete Fields lengkap |
| HTTP | Fiber v3; fiberx/request, response; code/message/data/timestamp | Tetap dipakai untuk Item |
| Fiber adapter | v3.4.0 menyediakan HTTPHandler dan HTTPHandlerWithContext; context Fiber ada pada helper LocalContextFromHTTPRequest | Gateway memakai net/http agar tidak membutuhkan bridge context/fasthttp dan buffer tambahan |
| IAM verifier | RS256 signature, iss/aud/exp/nbf/token_use, discovery/JWKS dengan cache lima menit | Source verifier disalin ke aplikasi hasil adaptasi; algoritma tidak ditulis ulang; adapter HTTP/gRPC lokal |
| IAM protocol | Hanya grant authorization_code, S256 PKCE, openid scope, ID/access audience berbeda | banking-frontend untuk client, banking-api untuk access audience; tidak ada client_credentials/refresh grant baru |
| IAM session | Redis menyimpan transaksi/code/browser session; login UI terpisah; origin validation pada `/api/v1/oidc/session/*` | Source UI ada di `infrastructure/iam/fe-iam` dengan origin dan redirect terdaftar |
| IAM authorization | Roles/permissions scoped per oidc_client; kolom final `is_active` setelah migration 11 | Registrasi SQL mengikuti schema final, bukan field enabled yang lama |
| Frontend | Page → optional Hook → Service → Axios; OIDC/sessionStorage; Can/RequirePermission; router/navigation eksplisit | Struktur dipakai ulang, Project/Tag/Task tidak dibawa sebagai module bisnis; hanya Items/Notes |
| go-common | logging/zaplog, requestctx, status/apperror, httpx, validation, pagination, gormx, fiberx | Dipakai sebagai dependency normal pada versi starter |

`requestctx`, `logging`, `apperror`, `validation`, `pagination` bersifat transport-independent. `httpx` merupakan kontrak HTTP tanpa Fiber. `fiberx/*` khusus Fiber dan hanya dipakai pada boundary HTTP. `gormx/*` khusus persistence; helper database dipakai mengikuti starter, bukan menjadi kontrak service. Tidak ada Fiber/protobuf object dalam service interface.

Source verifier yang sama berada pada tiga aplikasi untuk mempertahankan deploy/build mandiri tanpa menciptakan utility module baru atau mengubah go-common. Ini duplikasi fondasi hasil adaptasi, bukan duplikasi business logic. Saat ada perbaikan keamanan verifier upstream, update salinan secara terkoordinasi berdasarkan revision; jangan diam-diam mengganti algoritmanya.

Referensi teknis tambahan: [gRPC-Gateway customization](https://grpc-ecosystem.github.io/grpc-gateway/docs/mapping/customizing_your_gateway/), [Buf generation](https://buf.build/docs/generate/), [BuildKit secrets](https://docs.docker.com/build/building/secrets/), dan [Apache Kafka image](https://hub.docker.com/r/apache/kafka). API yang dipakai juga diperiksa pada source dependency versi yang dipin.

---

← [14 · Hasil verifikasi sebelumnya](14-remote-verification.md) · [Indeks](README.md) · [16 · Rencana lanjutan](16-roadmap.md) →
