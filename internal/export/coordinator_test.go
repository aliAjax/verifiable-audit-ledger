package export

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestExportShardCoordinatorWaitsAndReportsFailure(t *testing.T) {
	start := make(chan struct{})
	var completed atomic.Int32
	workers := []func(context.Context) error{
		func(context.Context) error { <-start; completed.Add(1); return nil },
		func(context.Context) error { <-start; completed.Add(1); return errors.New("object store unavailable") },
		func(context.Context) error { <-start; time.Sleep(5 * time.Millisecond); completed.Add(1); return nil },
	}
	close(start)
	done := make(chan error, 1)
	go func() { done <- CollectShardResults(context.Background(), workers) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("worker error was dropped")
		}
		if completed.Load() != int32(len(workers)) {
			t.Fatalf("returned before workers completed: %d", completed.Load())
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("coordinator deadlocked")
	}
}
