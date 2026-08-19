package rollbackfoxtrot

import (
	"context"
	"errors"
	pgstore "github.com/example/verifiable-audit-ledger/internal/adapters/postgres"
	"github.com/example/verifiable-audit-ledger/internal/application"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"testing"
)

func TestRollbackKeepsScanFailure(t *testing.T) {
	want := errors.New("hash mismatch")
	cleanupFailure := errors.New("rollback failed")
	joined := pgstore.MergeTransactionErrors(want, cleanupFailure)
	if !errors.Is(joined, want) || !errors.Is(joined, cleanupFailure) {
		t.Errorf("transaction errors not joined: %v", joined)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	cleanupCtx, stopCleanup := pgstore.TransactionCleanupContext(canceled)
	defer stopCleanup()
	if cleanupCtx.Err() != nil {
		t.Errorf("cleanup inherited cancellation: %v", cleanupCtx.Err())
	}
	if _, ok := cleanupCtx.Deadline(); !ok {
		t.Error("cleanup context is unbounded")
	}
	commits, rollbacks := 0, 0
	err := pgstore.FinishTransaction(canceled, want, func(context.Context) error { commits++; return nil }, func(ctx context.Context) error {
		rollbacks++
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return cleanupFailure
	})
	if !errors.Is(err, want) || !errors.Is(err, cleanupFailure) || commits != 0 || rollbacks != 1 {
		t.Fatalf("err=%v c=%d r=%d", err, commits, rollbacks)
	}
	commitFailure := errors.New("commit failed")
	commits, rollbacks = 0, 0
	err = pgstore.FinishTransaction(context.Background(), nil, func(context.Context) error { commits++; return commitFailure }, func(context.Context) error { rollbacks++; return cleanupFailure })
	if !errors.Is(err, commitFailure) || !errors.Is(err, cleanupFailure) || commits != 1 || rollbacks != 1 {
		t.Errorf("commit cleanup err=%v c=%d r=%d", err, commits, rollbacks)
	}
	if !errors.Is(application.IntegrityLoadError(want), want) {
		t.Error("integrity wrapper broke the repository error chain")
	}
	_, err = application.LoadIntegrityRange(context.Background(), func(context.Context) ([]domain.Event, error) { return nil, want })
	if !errors.Is(err, want) {
		t.Fatalf("scan error lost: %v", err)
	}
}
