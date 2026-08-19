package postgres

import (
	"context"
	"errors"
	"testing"
)

func TestFailedTransactionRollsBackAndPreservesBusinessError(t *testing.T) {
	businessErr := errors.New("hash mismatch")
	commits, rollbacks := 0, 0
	err := FinishTransaction(context.Background(), businessErr,
		func(context.Context) error { commits++; return nil },
		func(context.Context) error { rollbacks++; return nil },
	)
	if !errors.Is(err, businessErr) || commits != 0 || rollbacks != 1 {
		t.Fatalf("err=%v commits=%d rollbacks=%d", err, commits, rollbacks)
	}
}
