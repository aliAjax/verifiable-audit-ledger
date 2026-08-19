package postgres

import (
	"context"
	"errors"
	"fmt"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/jackc/pgx/v5"
	"time"
)

func (s *Store) CreateSpace(ctx context.Context, space domain.Space, key domain.APIKey, ledger domain.Ledger) (domain.Space, domain.APIKey, domain.Ledger, error) {
	e := s.WithTx(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, "INSERT INTO spaces(id,name,created_at) VALUES($1,$2,$3)", space.ID, space.Name, space.CreatedAt)
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, "INSERT INTO api_keys(id,space_id,name,prefix,digest,created_at) VALUES($1,$2,$3,$4,$5,$6)", key.ID, key.SpaceID, key.Name, key.Prefix, key.Digest, key.CreatedAt)
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, "INSERT INTO ledgers(id,space_id,name,created_at) VALUES($1,$2,$3,$4)", ledger.ID, ledger.SpaceID, ledger.Name, ledger.CreatedAt)
		return e
	})
	return space, key, ledger, e
}
func (s *Store) CreateKey(ctx context.Context, space string, k domain.APIKey) (domain.APIKey, error) {
	_, e := s.pool.Exec(ctx, "INSERT INTO api_keys(id,space_id,name,prefix,digest,created_at) SELECT $1,$2,$3,$4,$5,$6 WHERE EXISTS(SELECT 1 FROM spaces WHERE id=$2)", k.ID, space, k.Name, k.Prefix, k.Digest, k.CreatedAt)
	return k, e
}
func (s *Store) RevokeKey(ctx context.Context, space, id string) error {
	tag, e := s.pool.Exec(ctx, "UPDATE api_keys SET revoked_at=now() WHERE id=$1 AND space_id=$2 AND revoked_at IS NULL", id, space)
	if e == nil && tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return e
}
func (s *Store) Authenticate(ctx context.Context, digest []byte) (domain.APIKey, error) {
	var k domain.APIKey
	e := s.pool.QueryRow(ctx, "SELECT id,space_id,name,prefix,digest,revoked_at,created_at FROM api_keys WHERE digest=$1 AND revoked_at IS NULL", digest).Scan(&k.ID, &k.SpaceID, &k.Name, &k.Prefix, &k.Digest, &k.RevokedAt, &k.CreatedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		e = domain.ErrNotFound
	}
	return k, e
}
func (s *Store) CreateLedger(ctx context.Context, space string, l domain.Ledger) (domain.Ledger, error) {
	_, e := s.pool.Exec(ctx, "INSERT INTO ledgers(id,space_id,name,created_at) VALUES($1,$2,$3,$4)", l.ID, space, l.Name, l.CreatedAt)
	return l, DecorateLedgerError(e)
}

func DecorateLedgerError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("postgres ledger operation: %w", err)
}

func LedgerErrorDetails(err error) (string, int) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return "not_found", 404
	case errors.Is(err, domain.ErrConflict):
		return "conflict", 409
	default:
		return "internal_error", 500
	}
}
func (s *Store) GetLedger(ctx context.Context, space, id string) (domain.Ledger, error) {
	var l domain.Ledger
	query := "SELECT id,space_id,name,next_sequence,last_hash,sealed_at,readonly,created_at FROM ledgers WHERE id=$1"
	args := []any{id}
	if space != "" {
		query += " AND space_id=$2"
		args = append(args, space)
	}
	e := s.pool.QueryRow(ctx, query, args...).Scan(&l.ID, &l.SpaceID, &l.Name, &l.NextSequence, &l.LastHash, &l.SealedAt, &l.ReadOnly, &l.CreatedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		e = domain.ErrNotFound
	}
	return l, e
}
func (s *Store) SealLedger(ctx context.Context, space, id string) (domain.Ledger, error) {
	tag, e := s.pool.Exec(ctx, "UPDATE ledgers SET sealed_at=COALESCE(sealed_at,now()) WHERE id=$1 AND space_id=$2", id, space)
	if e != nil {
		return domain.Ledger{}, e
	}
	if tag.RowsAffected() == 0 {
		return domain.Ledger{}, domain.ErrNotFound
	}
	return s.GetLedger(ctx, space, id)
}
func (s *Store) SetReadOnly(ctx context.Context, id string, v bool) error {
	_, e := s.pool.Exec(ctx, "UPDATE ledgers SET readonly=$2 WHERE id=$1", id, v)
	return e
}

var _ = time.Now
