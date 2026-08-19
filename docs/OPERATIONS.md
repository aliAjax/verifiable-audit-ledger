# Operations

Run the public and internal listeners on different network policies. Only the internal listener should be reachable from an operations network. Inject `LEDGER_INTERNAL_KEY` from a secret store and rotate it at the proxy boundary. Mount an Ed25519 private key as a 0600 file; back it up independently because replacing it changes the verification identity for later checkpoints.

PostgreSQL is the consistency boundary. Use synchronous durable storage appropriate for audit retention. The service requires permission to select/insert application tables, update ledger heads/job states, acquire advisory locks, and execute migrations during deployment. The event trigger rejects updates and deletes even if application code is bypassed. For stronger separation, run migrations with an owner role and the service with a restricted role that has no trigger-disabling or table-owner capability.

Readiness fails when PostgreSQL cannot be reached. Integrity corruption is durable per ledger and intentionally affects append availability rather than global liveness. Investigate the scan record before manually clearing read-only state in SQL; there is intentionally no HTTP endpoint to bypass protection.

Export files are created as `.tmp`, streamed while hashing, closed, and atomically renamed. Provision enough disk for the requested ranges and monitor `ledger_export_queue`. A restart reclaims both queued and running jobs, so consumers should treat paths as unavailable until status is `succeeded`.
