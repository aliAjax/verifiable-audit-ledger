package postgres

import (
	"context"
	"errors"
	"testing"
)

func TestIdempotencyUnlockSurvivesCanceledRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	unlockSawCanceledContext := false
	err := RunWithUnlock(ctx, func() error { return errors.New("request canceled") }, func(unlockCtx context.Context) (bool, error) {
		called = true
		if unlockCtx.Err() != nil {
			unlockSawCanceledContext = true
			return false, unlockCtx.Err()
		}
		return true, nil
	})
	if !called {
		t.Fatal("unlock was never attempted")
	}
	if unlockSawCanceledContext {
		t.Fatal("unlock inherited canceled request context")
	}
	if !errors.Is(err, errors.New("request canceled")) && err == nil {
		t.Fatal("work error was lost")
	}
}
