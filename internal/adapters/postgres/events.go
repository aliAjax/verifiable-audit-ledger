package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/example/verifiable-audit-ledger/internal/crypto"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/jackc/pgx/v5"
	"time"
)

func (s *Store) Append(ctx context.Context, space, ledger string, events []domain.Event) ([]domain.Event, error) {
	out := make([]domain.Event, len(events))
	e := s.WithTx(ctx, func(tx pgx.Tx) error {
		var next int64
		var last []byte
		var sealed *time.Time
		var ro bool
		e := tx.QueryRow(ctx, "SELECT next_sequence,last_hash,sealed_at,readonly FROM ledgers WHERE id=$1 AND space_id=$2 FOR UPDATE", ledger, space).Scan(&next, &last, &sealed, &ro)
		if errors.Is(e, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if e != nil {
			return e
		}
		if sealed != nil {
			return domain.ErrSealed
		}
		if ro {
			return domain.ErrReadOnly
		}
		for i, v := range events {
			v.Sequence = next + int64(i)
			v.LedgerID = ledger
			v.PreviousHash = append([]byte(nil), last...)
			h, e := crypto.EventHash(v.LedgerID, v.Sequence, v.EventType, v.Subject, v.OccurredAt, v.ReceivedAt, v.Payload, v.Metadata, v.PreviousHash)
			if e != nil {
				return e
			}
			v.EventHash = h
			_, e = tx.Exec(ctx, "INSERT INTO events(id,ledger_id,sequence,event_type,subject,occurred_at,received_at,payload,metadata,previous_hash,event_hash) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)", v.ID, v.LedgerID, v.Sequence, v.EventType, v.Subject, v.OccurredAt, v.ReceivedAt, v.Payload, jsonOrNil(v.Metadata), nullable(v.PreviousHash), v.EventHash)
			if e != nil {
				return e
			}
			last = h
			out[i] = v
		}
		_, e = tx.Exec(ctx, "UPDATE ledgers SET next_sequence=$2,last_hash=$3 WHERE id=$1", ledger, next+int64(len(events)), nullable(last))
		return e
	})
	return out, e
}
func jsonOrNil(v []byte) any {
	if len(v) == 0 {
		return nil
	}
	return v
}
func nullable(v []byte) any {
	if len(v) == 0 {
		return nil
	}
	return v
}
func scanEvent(row pgx.Row) (domain.Event, error) {
	var e domain.Event
	er := row.Scan(&e.ID, &e.LedgerID, &e.Sequence, &e.EventType, &e.Subject, &e.OccurredAt, &e.ReceivedAt, &e.Payload, &e.Metadata, &e.PreviousHash, &e.EventHash)
	if errors.Is(er, pgx.ErrNoRows) {
		er = domain.ErrNotFound
	}
	return e, er
}

const eventColumns = "id,ledger_id,sequence,event_type,subject,occurred_at,received_at,payload,metadata,previous_hash,event_hash"

func (s *Store) GetEvent(ctx context.Context, space, ledger, id string) (domain.Event, error) {
	return scanEvent(s.pool.QueryRow(ctx, "SELECT "+eventColumns+" FROM events e WHERE id=$1 AND ledger_id=$2 AND EXISTS(SELECT 1 FROM ledgers l WHERE l.id=e.ledger_id AND l.space_id=$3)", id, ledger, space))
}
func (s *Store) ListEvents(ctx context.Context, space, ledger string, after int64, limit int, typ string, from, to time.Time) ([]domain.Event, error) {
	rows, e := s.pool.Query(ctx, "SELECT "+eventColumns+" FROM events e WHERE ledger_id=$1 AND sequence>$2 AND ($3='' OR event_type=$3) AND ($4::timestamptz IS NULL OR occurred_at >= $4) AND ($5::timestamptz IS NULL OR occurred_at <= $5) AND EXISTS(SELECT 1 FROM ledgers l WHERE l.id=e.ledger_id AND l.space_id=$6) ORDER BY sequence LIMIT $7", ledger, after, typ, nullTime(from), nullTime(to), space, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	return collectEvents(rows)
}
func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}
func collectEvents(rows pgx.Rows) ([]domain.Event, error) {
	out := []domain.Event{}
	for rows.Next() {
		v, e := scanEvent(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Store) EventRange(ctx context.Context, ledger string, start, end int64) ([]domain.Event, error) {
	rows, e := s.pool.Query(ctx, "SELECT "+eventColumns+" FROM events WHERE ledger_id=$1 AND sequence BETWEEN $2 AND $3 ORDER BY sequence", ledger, start, end)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	return collectEvents(rows)
}
func (s *Store) StreamEvents(ctx context.Context, ledger string, start, end int64, fn func(domain.Event) error) error {
	rows, e := s.pool.Query(ctx, "SELECT "+eventColumns+" FROM events WHERE ledger_id=$1 AND sequence BETWEEN $2 AND $3 ORDER BY sequence", ledger, start, end)
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		v, e := scanEvent(rows)
		if e != nil {
			return e
		}
		if e = fn(v); e != nil {
			return e
		}
	}
	return rows.Err()
}
func VerifyChain(events []domain.Event, initial []byte) error {
	previous := initial
	for _, e := range events {
		if !bytes.Equal(e.PreviousHash, previous) {
			return fmt.Errorf("sequence %d previous hash mismatch", e.Sequence)
		}
		got, er := crypto.EventHash(e.LedgerID, e.Sequence, e.EventType, e.Subject, e.OccurredAt, e.ReceivedAt, e.Payload, e.Metadata, e.PreviousHash)
		if er != nil {
			return er
		}
		if !bytes.Equal(got, e.EventHash) {
			return fmt.Errorf("sequence %d event hash mismatch", e.Sequence)
		}
		previous = e.EventHash
	}
	return nil
}
