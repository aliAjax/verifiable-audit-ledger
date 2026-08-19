# HTTP API v1

All JSON request bodies require `Content-Type: application/json`. Public endpoints require `Authorization: Bearer <space-api-key>`. Mutating append endpoints additionally require `Idempotency-Key`. Internal endpoints require `X-Internal-Key`. Errors use `{"error":{"code":"...","message":"..."},"request_id":"..."}`.

## Internal listener

`POST /v1/internal/spaces` accepts `space_name` and `ledger_name`; it returns the space, initial ledger, key ID, and the API key plaintext exactly once. `POST /v1/internal/spaces/{space}/keys` accepts `name` and returns a new key once. `DELETE /v1/internal/spaces/{space}/keys/{key}` revokes a key. `POST /v1/internal/spaces/{space}/ledgers` accepts `name`. `POST /v1/internal/ledgers/{ledger}/checkpoints` accepts `space_id` and `end_sequence`. `POST /v1/internal/ledgers/{ledger}/scans` accepts `space_id`, `start_sequence`, and `end_sequence` (zero means latest). `GET /metrics` is Prometheus text format.

## Public listener

`GET /v1/health/live` and `/ready` expose liveness and database readiness. `GET /v1/ledgers/{ledger}` reads state. `POST /v1/ledgers/{ledger}/seal` seals it permanently.

`POST /v1/ledgers/{ledger}/events` accepts `{"events":[...]}`. Each item has `event_type`, `subject`, RFC3339 `occurred_at`, JSON `payload`, and optional JSON `metadata`. It returns 201 with assigned IDs, contiguous sequences, received times, previous hashes and hashes. Batch size is 1-100. Responses: 409 idempotency mismatch/sealed, 422 malformed input, 423 integrity read-only, 413 body too large.

`GET /v1/ledgers/{ledger}/events?after_sequence=0&limit=50&event_type=x&from=...&to=...` is stable sequence-cursor pagination. `GET /v1/ledgers/{ledger}/events/{event}` returns a single event.

`GET /v1/ledgers/{ledger}/checkpoints` lists signed checkpoints; the item endpoint adds the checkpoint ID. `POST /v1/ledgers/{ledger}/proofs` accepts event/checkpoint IDs and returns the leaf, zero-based range index, sibling hashes, root, signature, and public key. Verify by hashing the leaf with prefix 0, combining siblings using prefix 1 according to index parity, comparing the root, recomputing checkpoint hash, then Ed25519-verifying it.

`POST /v1/ledgers/{ledger}/exports` accepts inclusive `start_sequence` and `end_sequence`, returning 202 and a job. `GET /v1/ledgers/{ledger}/exports/{job}` reports queued/running/succeeded/failed and paths. The NDJSON manifest contains format version, range, filename, generated time, and whole-file SHA-256.

## Status semantics

200 indicates reads and completed synchronous operations, 201 creation, 202 queued exports, and 204 key revocation. 401 is used for invalid operational credentials, 404 deliberately hides cross-space objects, 409 represents immutable state or idempotency conflict, 422 represents validated input errors, 423 is read-only protection, 429 may be introduced by an upstream rate limiter, 500 is redacted, and 503 indicates database readiness failure.
