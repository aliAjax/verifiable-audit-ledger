package unlockjuliet

import (
	"context"
	"errors"
	pgstore "github.com/example/verifiable-audit-ledger/internal/adapters/postgres"
	cleaner "github.com/example/verifiable-audit-ledger/internal/idempotency"
	"testing"
	"time"
)

func TestUnlockUsesCleanupContextAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	unlockCtx, stopUnlock := pgstore.UnlockContext(ctx, 10*time.Second)
	defer stopUnlock()
	if unlockCtx.Err() != nil {
		t.Fatalf("unlock context inherited cancellation: %v", unlockCtx.Err())
	}
	if deadline, ok := unlockCtx.Deadline(); !ok || time.Until(deadline) > 3*time.Second {
		t.Fatalf("unlock context not bounded: deadline=%v ok=%v", deadline, ok)
	}
	cleanupCtx, stopCleanup := cleaner.CleanupContext(ctx, 20*time.Second)
	defer stopCleanup()
	if cleanupCtx.Err() != nil {
		t.Fatalf("cleaner inherited cancellation: %v", cleanupCtx.Err())
	}
	if deadline, ok := cleanupCtx.Deadline(); !ok || time.Until(deadline) > 6*time.Second {
		t.Fatalf("cleaner context not bounded: deadline=%v ok=%v", deadline, ok)
	}
	workFailure := errors.New("request canceled")
	unlockFailure := errors.New("unlock failed")
	joined := pgstore.MergeUnlockErrors(workFailure, unlockFailure)
	if !errors.Is(joined, workFailure) || !errors.Is(joined, unlockFailure) {
		t.Fatalf("unlock errors not joined: %v", joined)
	}
	sawCanceled := false
	err := pgstore.RunWithUnlock(ctx, func() error { return workFailure }, func(unlockCtx context.Context) (bool, error) {
		if unlockCtx.Err() != nil {
			sawCanceled = true
			return false, unlockCtx.Err()
		}
		return false, unlockFailure
	})
	if sawCanceled {
		t.Fatal("unlock inherited cancellation")
	}
	if !errors.Is(err, workFailure) || !errors.Is(err, unlockFailure) {
		t.Fatalf("work or unlock error lost: %v", err)
	}
	err = pgstore.RunWithUnlock(context.Background(), func() error { return workFailure }, func(context.Context) (bool, error) { return false, nil })
	if !errors.Is(err, workFailure) || !errors.Is(err, pgstore.ErrAdvisoryLockNotReleased) {
		t.Fatalf("negative unlock result lost context: %v", err)
	}
}
