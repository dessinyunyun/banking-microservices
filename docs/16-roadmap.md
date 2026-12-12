# 16 · Roadmap di luar fase fondasi

Topik berikut hanya rencana belajar/pengembangan ketika diminta, bukan implementasi yang sudah tersedia:

1. Customer, Account, Transaction, Notification Service dan kebutuhan bisnis nyata.
2. Komunikasi antarlayanan nyata: consumer-owned interfaces, HTTP/gRPC client adapters, service authentication, timeout policies.
3. Kafka producers/consumers, kontrak event dan event-driven architecture.
4. Transactional Outbox, idempotency, retry exponential backoff, Circuit Breaker, Dead Letter Queue.
5. Saga, distributed transaction recovery, financial ledger dan transaksi ACID lokal.
6. Distributed tracing/collector dan observability operasional.
7. Unit/integration/contract/e2e/load testing serta CI yang memang dibutuhkan.
8. Hardening deployment: TLS/mTLS, secret rotation, migration/runtime DB users, readiness, access control jaringan, production frontend serving, image digest pinning, backup/recovery dan multi-broker Kafka.

Tambahkan bertahap sesuai kebutuhan. Tidak ada tabel accounts/transactions/ledger/outbox/saga/idempotency, placeholder event handler, mock, atau testing infrastructure dalam fase sekarang.

---

← [15 · Asal source](15-source-review.md) · [Indeks](README.md)
