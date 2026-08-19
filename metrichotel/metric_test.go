package metrichotel

import (
	"errors"
	httpadapter "github.com/example/verifiable-audit-ledger/internal/adapters/http"
	"github.com/example/verifiable-audit-ledger/internal/observability"
	"sync"
	"testing"
	"time"
)

func TestConcurrentMetricSnapshotsAreDetached(t *testing.T) {
	metrics := observability.New()
	metrics.ObserveAppend("ledger", 1, time.Now(), nil)
	copy := metrics.Snapshot()
	copy.Sequences["ledger"] = 999
	if metrics.Snapshot().Sequences["ledger"] != 1 {
		t.Fatal("snapshot escaped")
	}
	metrics.MergeSnapshot(observability.Snapshot{Sequences: map[string]int64{"ledger": 0}})
	if metrics.Snapshot().Sequences["ledger"] != 1 {
		t.Fatal("stale snapshot regressed sequence")
	}
	start := make(chan struct{})
	var wait sync.WaitGroup
	for n := 0; n < 4; n++ {
		wait.Add(1)
		go func(n int) {
			defer wait.Done()
			<-start
			for sequence := int64(2); sequence < 100; sequence++ {
				httpadapter.RecordAppendMetric(metrics, "ledger", sequence+int64(n), time.Now(), nil)
				snapshot := metrics.Snapshot()
				snapshot.Sequences["reader"] = sequence
			}
		}(n)
	}
	close(start)
	wait.Wait()
	if _, ok := metrics.Snapshot().Sequences["reader"]; ok {
		t.Fatal("reader key leaked")
	}
	beforeFailure := metrics.Snapshot().Sequences["ledger"]
	httpadapter.RecordAppendMetric(metrics, "ledger", 10_000, time.Now(), errors.New("append failed"))
	afterFailure := metrics.Snapshot()
	if afterFailure.Sequences["ledger"] != beforeFailure {
		t.Fatalf("failed append advanced sequence: before=%d after=%d", beforeFailure, afterFailure.Sequences["ledger"])
	}
	if afterFailure.AppendFailed != 1 {
		t.Fatalf("failed append count=%d", afterFailure.AppendFailed)
	}
}
