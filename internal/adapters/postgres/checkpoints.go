package postgres

import (
	"context"
	"errors"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/ports"
	"github.com/jackc/pgx/v5"
	"time"
)

const checkpointColumns = "id,ledger_id,start_sequence,end_sequence,root_hash,previous_hash,checkpoint_hash,signature,public_key,created_at"

func scanCheckpoint(row pgx.Row) (domain.Checkpoint, error) {
	var c domain.Checkpoint
	e := row.Scan(&c.ID, &c.LedgerID, &c.StartSequence, &c.EndSequence, &c.RootHash, &c.PreviousHash, &c.CheckpointHash, &c.Signature, &c.PublicKey, &c.CreatedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		e = domain.ErrNotFound
	}
	return c, e
}

func (s *Store) CheckpointCandidates(ctx context.Context, interval time.Duration) ([]ports.CheckpointCandidate, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT l.id, l.next_sequence - 1
		FROM ledgers l
		LEFT JOIN LATERAL (
			SELECT end_sequence, created_at FROM checkpoints
			WHERE ledger_id=l.id ORDER BY end_sequence DESC LIMIT 1
		) cp ON true
		WHERE l.next_sequence > 1
		  AND l.next_sequence - 1 > COALESCE(cp.end_sequence, 0)
		  AND COALESCE(cp.created_at, l.created_at) <= now() - $1::interval
		  AND l.readonly=false`, interval.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ports.CheckpointCandidate{}
	for rows.Next() {
		var candidate ports.CheckpointCandidate
		if err = rows.Scan(&candidate.LedgerID, &candidate.EndSequence); err != nil {
			return nil, err
		}
		out = append(out, candidate)
	}
	return out, rows.Err()
}
func (s *Store) CreateCheckpoint(ctx context.Context, c domain.Checkpoint) (domain.Checkpoint, error) {
	_, e := s.pool.Exec(ctx, "INSERT INTO checkpoints(id,ledger_id,start_sequence,end_sequence,root_hash,previous_hash,checkpoint_hash,signature,public_key,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT(ledger_id,end_sequence) DO NOTHING", c.ID, c.LedgerID, c.StartSequence, c.EndSequence, c.RootHash, nullable(c.PreviousHash), c.CheckpointHash, c.Signature, c.PublicKey, c.CreatedAt)
	if e != nil {
		return c, e
	}
	return s.GetCheckpoint(ctx, "", c.LedgerID, c.ID)
}
func (s *Store) GetCheckpoint(ctx context.Context, space, ledger, id string) (domain.Checkpoint, error) {
	q := "SELECT " + checkpointColumns + " FROM checkpoints c WHERE ledger_id=$1 AND id=$2"
	args := []any{ledger, id}
	if space != "" {
		q += " AND EXISTS(SELECT 1 FROM ledgers l WHERE l.id=c.ledger_id AND l.space_id=$3)"
		args = append(args, space)
	}
	return scanCheckpoint(s.pool.QueryRow(ctx, q, args...))
}
func (s *Store) LatestCheckpoint(ctx context.Context, ledger string) (domain.Checkpoint, error) {
	return scanCheckpoint(s.pool.QueryRow(ctx, "SELECT "+checkpointColumns+" FROM checkpoints WHERE ledger_id=$1 ORDER BY end_sequence DESC LIMIT 1", ledger))
}
func (s *Store) ListCheckpoints(ctx context.Context, space, ledger string) ([]domain.Checkpoint, error) {
	rows, e := s.pool.Query(ctx, "SELECT "+checkpointColumns+" FROM checkpoints c WHERE ledger_id=$1 AND EXISTS(SELECT 1 FROM ledgers l WHERE l.id=c.ledger_id AND l.space_id=$2) ORDER BY end_sequence", ledger, space)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.Checkpoint{}
	for rows.Next() {
		v, e := scanCheckpoint(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
