CREATE TABLE IF NOT EXISTS spaces (
  id text PRIMARY KEY, name text NOT NULL, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS api_keys (
  id text PRIMARY KEY, space_id text NOT NULL REFERENCES spaces(id), name text NOT NULL,
  prefix text NOT NULL UNIQUE, digest bytea NOT NULL UNIQUE, revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS api_keys_space_idx ON api_keys(space_id);
CREATE TABLE IF NOT EXISTS ledgers (
  id text PRIMARY KEY, space_id text NOT NULL REFERENCES spaces(id), name text NOT NULL,
  next_sequence bigint NOT NULL DEFAULT 1 CHECK(next_sequence > 0), last_hash bytea,
  sealed_at timestamptz, readonly boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(), UNIQUE(space_id, name)
);
CREATE INDEX IF NOT EXISTS ledgers_space_idx ON ledgers(space_id);
CREATE TABLE IF NOT EXISTS events (
  id text PRIMARY KEY, ledger_id text NOT NULL REFERENCES ledgers(id), sequence bigint NOT NULL CHECK(sequence > 0),
  event_type text NOT NULL, subject text NOT NULL, occurred_at timestamptz NOT NULL,
  received_at timestamptz NOT NULL, payload jsonb NOT NULL, metadata jsonb,
  previous_hash bytea, event_hash bytea NOT NULL,
  UNIQUE(ledger_id, sequence)
);
CREATE INDEX IF NOT EXISTS events_query_idx ON events(ledger_id, event_type, occurred_at, sequence);
CREATE TABLE IF NOT EXISTS checkpoints (
  id text PRIMARY KEY, ledger_id text NOT NULL REFERENCES ledgers(id), start_sequence bigint NOT NULL,
  end_sequence bigint NOT NULL, root_hash bytea NOT NULL, previous_hash bytea,
  checkpoint_hash bytea NOT NULL, signature bytea NOT NULL, public_key bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(), UNIQUE(ledger_id, end_sequence)
);
CREATE TABLE IF NOT EXISTS idempotency_records (
  space_id text NOT NULL REFERENCES spaces(id), scope text NOT NULL, key text NOT NULL,
  request_digest bytea NOT NULL, status_code integer, response jsonb,
  expires_at timestamptz NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY(space_id, scope, key)
);
CREATE INDEX IF NOT EXISTS idempotency_expiry_idx ON idempotency_records(expires_at);
CREATE TABLE IF NOT EXISTS integrity_scans (
  id text PRIMARY KEY, ledger_id text NOT NULL REFERENCES ledgers(id), start_sequence bigint NOT NULL,
  end_sequence bigint NOT NULL, status text NOT NULL, detail text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(), completed_at timestamptz
);
CREATE INDEX IF NOT EXISTS scans_ledger_idx ON integrity_scans(ledger_id, created_at DESC);
CREATE TABLE IF NOT EXISTS export_jobs (
  id text PRIMARY KEY, ledger_id text NOT NULL REFERENCES ledgers(id), start_sequence bigint NOT NULL,
  end_sequence bigint NOT NULL, status text NOT NULL, output_path text, manifest_path text,
  error text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS export_queue_idx ON export_jobs(status, created_at);
CREATE OR REPLACE FUNCTION reject_event_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'audit events are immutable'; END $$;
DROP TRIGGER IF EXISTS events_no_update ON events;
CREATE TRIGGER events_no_update BEFORE UPDATE OR DELETE ON events FOR EACH ROW EXECUTE FUNCTION reject_event_mutation();
