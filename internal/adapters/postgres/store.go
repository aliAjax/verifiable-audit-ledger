package postgres

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Store struct {
	pool     *pgxpool.Pool
	lockPool *pgxpool.Pool
}

func TransactionCleanupContext(parent context.Context) (context.Context, context.CancelFunc) {
	base := context.WithoutCancel(parent)
	return context.WithTimeout(base, 5*time.Second)
}

func Open(ctx context.Context, url string) (*Store, error) {
	cfg, e := pgxpool.ParseConfig(url)
	if e != nil {
		return nil, e
	}
	cfg.MaxConns = 16
	p, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		return nil, e
	}
	lockConfig, e := pgxpool.ParseConfig(url)
	if e != nil {
		p.Close()
		return nil, e
	}
	lockConfig.MaxConns = 4
	locks, e := pgxpool.NewWithConfig(ctx, lockConfig)
	if e != nil {
		p.Close()
		return nil, e
	}
	s := &Store{pool: p, lockPool: locks}
	if e = s.Ping(ctx); e != nil {
		s.Close()
		return nil, e
	}
	return s, nil
}
func (s *Store) Close() {
	s.pool.Close()
	s.lockPool.Close()
}

func MergeTransactionErrors(primary, cleanupErr error) error {
	if primary == nil {
		return cleanupErr
	}
	if cleanupErr == nil {
		return primary
	}
	return errors.Join(primary, cleanupErr)
}

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }
func (s *Store) WithTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, e := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if e != nil {
		return e
	}
	return FinishTransaction(ctx, fn(tx), tx.Commit, tx.Rollback)
}

func FinishTransaction(ctx context.Context, workErr error, commit func(context.Context) error, rollback func(context.Context) error) error {
	if workErr != nil {
		cleanupCtx, cancel := TransactionCleanupContext(ctx)
		defer cancel()
		return MergeTransactionErrors(workErr, rollback(cleanupCtx))
	}
	commitErr := commit(ctx)
	if commitErr != nil {
		cleanupCtx, cancel := TransactionCleanupContext(ctx)
		defer cancel()
		return MergeTransactionErrors(commitErr, rollback(cleanupCtx))
	}
	return nil
}
func (s *Store) Migrate(ctx context.Context, dir string) error {
	entries, e := os.ReadDir(dir)
	if e != nil {
		return e
	}
	names := []string{}
	for _, v := range entries {
		if strings.HasSuffix(v.Name(), ".up.sql") {
			names = append(names, v.Name())
		}
	}
	sort.Strings(names)
	for _, n := range names {
		b, e := os.ReadFile(filepath.Join(dir, n))
		if e != nil {
			return e
		}
		if _, e = s.pool.Exec(ctx, string(b)); e != nil {
			return fmt.Errorf("migration %s: %w", n, e)
		}
	}
	return nil
}
