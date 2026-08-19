package observability

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Metrics struct {
	appendTotal     atomic.Uint64
	appendFailed    atomic.Uint64
	appendLatency   atomic.Uint64
	mu              sync.RWMutex
	sequences       map[string]int64
	checkpointTotal atomic.Uint64
	scanFailed      atomic.Uint64
	exportQueue     atomic.Int64
}

type Snapshot struct {
	AppendTotal   uint64
	AppendFailed  uint64
	AppendLatency uint64
	Sequences     map[string]int64
}

func (m *Metrics) Snapshot() Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	// Copy the sequences map so callers cannot mutate live state and concurrent
	// readers never race with writers iterating the same map.
	sequences := make(map[string]int64, len(m.sequences))
	for ledger, sequence := range m.sequences {
		sequences[ledger] = sequence
	}
	return Snapshot{
		AppendTotal:   m.appendTotal.Load(),
		AppendFailed:  m.appendFailed.Load(),
		AppendLatency: m.appendLatency.Load(),
		Sequences:     sequences,
	}
}

func (m *Metrics) mergeSnapshot(snapshot Snapshot) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for ledger, sequence := range snapshot.Sequences {
		if sequence > m.sequences[ledger] {
			m.sequences[ledger] = sequence
		}
	}
}

func (m *Metrics) MergeSnapshot(snapshot Snapshot) {
	m.mergeSnapshot(snapshot)
}

func (m *Metrics) AdvanceSequence(ledger string, sequence int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if sequence > m.sequences[ledger] {
		m.sequences[ledger] = sequence
	}
}

func New() *Metrics { return &Metrics{sequences: map[string]int64{}} }
func (m *Metrics) ObserveAppend(ledger string, sequence int64, start time.Time, err error) {
	m.appendTotal.Add(1)
	m.appendLatency.Add(uint64(time.Since(start).Microseconds()))
	if err != nil {
		m.appendFailed.Add(1)
		return
	}
	m.AdvanceSequence(ledger, sequence)
}
func (m *Metrics) SetQueue(n int64) { m.exportQueue.Store(n) }
func (m *Metrics) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	var b strings.Builder
	metric := func(name, help string, v uint64) {
		fmt.Fprintf(&b, "# HELP %s %s\n# TYPE %s counter\n%s %s\n", name, help, name, name, strconv.FormatUint(v, 10))
	}
	snapshot := m.Snapshot()
	metric("ledger_append_requests_total", "Append requests", snapshot.AppendTotal)
	metric("ledger_append_failures_total", "Append failures", snapshot.AppendFailed)
	metric("ledger_append_latency_microseconds_total", "Accumulated append latency", snapshot.AppendLatency)
	fmt.Fprintf(&b, "# TYPE ledger_export_queue gauge\nledger_export_queue %d\n", m.exportQueue.Load())
	for id, v := range snapshot.Sequences {
		fmt.Fprintf(&b, "ledger_current_sequence{ledger=%q} %d\n", id, v)
	}
	_, _ = w.Write([]byte(b.String()))
}
