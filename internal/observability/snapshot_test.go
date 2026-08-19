package observability

import (
	"sync"
	"testing"
	"time"
)

func TestMetricsSnapshotIsIsolatedDuringConcurrentAppends(t *testing.T) {
	metrics := New()
	metrics.ObserveAppend("ledger-a", 1, time.Now(), nil)
	snapshot := metrics.Snapshot()
	snapshot.Sequences["ledger-a"] = 999
	if got := metrics.Snapshot().Sequences["ledger-a"]; got != 1 {
		t.Fatalf("caller changed live metric state: %d", got)
	}
	start := make(chan struct{})
	var wait sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wait.Add(1)
		go func(worker int) {
			defer wait.Done()
			<-start
			for sequence := int64(2); sequence < 200; sequence++ {
				metrics.ObserveAppend("ledger-a", sequence+int64(worker), time.Now(), nil)
				copy := metrics.Snapshot()
				copy.Sequences["reader"] = sequence
			}
		}(worker)
	}
	close(start)
	wait.Wait()
	if _, leaked := metrics.Snapshot().Sequences["reader"]; leaked {
		t.Fatal("snapshot mutation leaked into live map")
	}
}
