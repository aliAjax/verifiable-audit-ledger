# Verifiable Audit Ledger

A production-oriented, append-only audit ledger written entirely in Go. Tenants authenticate with space-scoped API keys. Operations use a separately bound internal listener. PostgreSQL transactions and row locks serialize ledger appends across service instances; unique constraints and an immutable-events trigger provide defense in depth.

## Architecture

`internal/domain` contains storage-independent models and invariants. `internal/application` orchestrates workflows through `internal/ports`. HTTP and PostgreSQL implementations live under `internal/adapters`. `internal/crypto` defines the stable event/checkpoint encodings, SHA-256 chain, Merkle tree, and Ed25519 operations. Background workers stream exports and expire idempotency records.

Event hash input is `VAL-LEDGER-EVENT-V1`, ledger ID, big-endian sequence, event type, subject, UTC RFC3339Nano occurred/received times, RFC 8785-style recursively key-sorted JSON payload, metadata bytes, and previous hash. Variable fields have an eight-byte big-endian length prefix. Merkle leaves are `SHA256(0x00 || event_hash)` and parents are `SHA256(0x01 || left || right)`; an odd node is duplicated. Checkpoint hash input is similarly domain-separated with its range, root, and predecessor.

## Start

Requirements: Go 1.22+ and Docker.

```sh
docker compose -f deployments/docker-compose.yaml up -d postgres
go run ./cmd/server -config configs/config.yaml
```

Public API listens on `127.0.0.1:8080`; internal API listens on `127.0.0.1:8081`. Change the sample internal key before deployment. The signing key is generated on first start at the configured path with mode 0600; production should inject a managed key file. Environment variables prefixed `LEDGER_` override listener, database, key, signing path, export directory, and checkpoint event interval.

Migrations are ordered `*.up.sql` files applied idempotently at startup. Before rolling back, stop writers and take a database backup; the down migration intentionally drops all ledger data and must only be invoked by a database administrator.

## End-to-end

```sh
curl -sS -X POST http://127.0.0.1:8081/v1/internal/spaces \
  -H 'X-Internal-Key: change-this-in-production' -H 'Content-Type: application/json' \
  -d '{"space_name":"payments","ledger_name":"production"}'

curl -sS -X POST http://127.0.0.1:8080/v1/ledgers/LEDGER_ID/events \
  -H 'Authorization: Bearer API_KEY' -H 'Idempotency-Key: ingest-001' \
  -H 'Content-Type: application/json' \
  -d '{"events":[{"event_type":"payment.authorized","subject":"payment-42","occurred_at":"2026-08-19T00:00:00Z","payload":{"amount":1200,"currency":"JPY"}}]}'
```

Append three events with the sample checkpoint interval, list checkpoints, post event/checkpoint IDs to `/v1/ledgers/{ledger}/proofs`, create an export, poll its status, and finally post `/v1/ledgers/{ledger}/seal`. Complete endpoint contracts are in [docs/API.md](docs/API.md).

## Development

```sh
make fmt
make vet
make test
CGO_ENABLED=0 TEST_DATABASE_URL='postgres://ledger:ledger@127.0.0.1:54329/ledger?sslmode=disable' go test -tags=integration ./internal/adapters/postgres -count=1
make lines
```

The line command excludes tests, blank lines, pure comment lines, generated code, and vendor. Never log API keys, event payloads, subjects, or event IDs as metric labels. Stop local resources with `docker compose -f deployments/docker-compose.yaml down -v`.

## Operational behavior

Bulk appends contain 1-100 events and commit atomically. Each idempotency key is serialized across instances through PostgreSQL advisory locks; replaying the same body returns the original response, while a changed body returns 409. Failed requests do not create records. Integrity failures set a durable read-only flag: appends return 423, while reads and proof verification remain available. Sealed ledgers reject appends with 409. Export jobs are reclaimed after restart and write NDJSON incrementally through a SHA-256 hashing writer before atomically renaming the file.
