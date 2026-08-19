package postgres

import (
	"bytes"
	"context"
	"errors"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/jackc/pgx/v5"
	"time"
)

var ErrAdvisoryLockNotReleased = errors.New("advisory lock was not released")

func UnlockContext(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 || timeout > 2*time.Second {
		timeout = 2 * time.Second
	}
	return context.WithTimeout(context.WithoutCancel(parent), timeout)
}

func (s *Store) WithIdempotencyLock(ctx context.Context, space, scope, key string, fn func() error) error {
	conn, err := s.lockPool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	lockName := space + ":" + scope + ":" + key
	if _, err = conn.Exec(ctx, "SELECT pg_advisory_lock(hashtextextended($1, 913))", lockName); err != nil {
		return err
	}
	return RunWithUnlock(ctx, fn, func(unlockCtx context.Context) (bool, error) {
		var unlocked bool
		err := conn.QueryRow(unlockCtx, "SELECT pg_advisory_unlock(hashtextextended($1, 913))", lockName).Scan(&unlocked)
		return unlocked, err
	})
}

func RunWithUnlock(ctx context.Context, fn func() error, unlock func(context.Context) (bool, error)) error {
	workErr := fn()
	unlockCtx, cancel := UnlockContext(ctx, 2*time.Second)
	defer cancel()
	unlocked, unlockErr := unlock(unlockCtx)
	if unlockErr != nil {
		return MergeUnlockErrors(workErr, unlockErr)
	}
	if !unlocked {
		return MergeUnlockErrors(workErr, ErrAdvisoryLockNotReleased)
	}
	return workErr
}

func MergeUnlockErrors(workErr, unlockErr error) error {
	if workErr == nil {
		return unlockErr
	}
	if unlockErr == nil {
		return workErr
	}
	return errors.Join(workErr, unlockErr)
}

func (s *Store) GetIdempotency(ctx context.Context, space, scope, key string, digest []byte) (int, []byte, bool, error) {
	var stored, response []byte
	var status *int
	e := s.pool.QueryRow(ctx, "SELECT request_digest,status_code,response FROM idempotency_records WHERE space_id=$1 AND scope=$2 AND key=$3 AND expires_at>now()", space, scope, key).Scan(&stored, &status, &response)
	if errors.Is(e, pgx.ErrNoRows) {
		return 0, nil, false, nil
	}
	if e != nil {
		return 0, nil, false, e
	}
	if !bytes.Equal(stored, digest) {
		return 0, nil, false, domain.ErrConflict
	}
	if status == nil {
		return 0, nil, false, domain.ErrConflict
	}
	return *status, response, true, nil
}
func (s *Store) PutIdempotency(ctx context.Context, space, scope, key string, digest []byte, status int, response []byte, expiry time.Time) error {
	tag, e := s.pool.Exec(ctx, "INSERT INTO idempotency_records(space_id,scope,key,request_digest,status_code,response,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(space_id,scope,key) DO UPDATE SET status_code=EXCLUDED.status_code,response=EXCLUDED.response,expires_at=EXCLUDED.expires_at WHERE idempotency_records.request_digest=EXCLUDED.request_digest", space, scope, key, digest, status, response, expiry)
	if e == nil && tag.RowsAffected() == 0 {
		return domain.ErrConflict
	}
	return e
}
func (s *Store) DeleteExpiredIdempotency(ctx context.Context) error {
	_, e := s.pool.Exec(ctx, "DELETE FROM idempotency_records WHERE expires_at<=now()")
	return e
}
