package shardalpha

import (
	"context"
	"errors"
	pgstore "github.com/example/verifiable-audit-ledger/internal/adapters/postgres"
	exportworker "github.com/example/verifiable-audit-ledger/internal/export"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkerBarrierCompletion(t *testing.T) {
	start := make(chan struct{})
	var completed atomic.Int32
	storageErr := errors.New("storage")
	workers := []func(context.Context) error{
		func(context.Context) error { <-start; completed.Add(1); return nil },
		func(context.Context) error { <-start; completed.Add(1); return storageErr },
		func(context.Context) error { <-start; time.Sleep(time.Millisecond); completed.Add(1); return nil },
	}
	close(start)
	done := make(chan error, 2)
	go func() { done <- exportworker.CollectShardResults(context.Background(), workers) }()
	go func() { done <- exportworker.CollectShardResults(context.Background(), workers) }()
	for range 2 {
		select {
		case err := <-done:
			if !errors.Is(err, storageErr) {
				t.Fatalf("shard error chain lost: %v", err)
			}
		case <-time.After(500 * time.Millisecond):
			t.Fatal("coordinator deadlocked")
		}
	}
	if completed.Load() != 6 {
		t.Fatalf("completed=%d", completed.Load())
	}
	if !pgstore.ClaimableExportStatus("running", true) || pgstore.ClaimableExportStatus("running", false) {
		t.Fatal("interrupted export eligibility is wrong")
	}
	statuses := pgstore.ClaimableExportStatuses(true)
	if !reflect.DeepEqual(statuses, []string{"queued", "running"}) {
		t.Fatalf("claimable statuses=%v", statuses)
	}
	statuses[0] = "corrupted"
	if again := pgstore.ClaimableExportStatuses(true); !reflect.DeepEqual(again, []string{"queued", "running"}) {
		t.Fatalf("claimable status state escaped: %v", again)
	}
}
