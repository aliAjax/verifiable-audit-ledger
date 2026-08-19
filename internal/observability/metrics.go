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

func New() *Metrics { return &Metrics{sequences: map[string]int64{}} }
func (m *Metrics) ObserveAppend(ledger string, sequence int64, start time.Time, err error) {
	m.appendTotal.Add(1)
	m.appendLatency.Add(uint64(time.Since(start).Microseconds()))
	if err != nil {
		m.appendFailed.Add(1)
		return
	}
	m.mu.Lock()
	if sequence > m.sequences[ledger] {
		m.sequences[ledger] = sequence
	}
	m.mu.Unlock()
}
func (m *Metrics) SetQueue(n int64) { m.exportQueue.Store(n) }
func (m *Metrics) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	var b strings.Builder
	metric := func(name, help string, v uint64) {
		fmt.Fprintf(&b, "# HELP %s %s\n# TYPE %s counter\n%s %s\n", name, help, name, name, strconv.FormatUint(v, 10))
	}
	metric("ledger_append_requests_total", "Append requests", m.appendTotal.Load())
	metric("ledger_append_failures_total", "Append failures", m.appendFailed.Load())
	metric("ledger_append_latency_microseconds_total", "Accumulated append latency", m.appendLatency.Load())
	fmt.Fprintf(&b, "# TYPE ledger_export_queue gauge\nledger_export_queue %d\n", m.exportQueue.Load())
	m.mu.RLock()
	for id, v := range m.sequences {
		fmt.Fprintf(&b, "ledger_current_sequence{ledger=%q} %d\n", id, v)
	}
	m.mu.RUnlock()
	_, _ = w.Write([]byte(b.String()))
}
