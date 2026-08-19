package export

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/ports"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Worker struct {
	store    ports.Store
	dir      string
	log      *slog.Logger
	interval time.Duration
}

type shardResult struct {
	index int
	err   error
}

func CollectShardResults(ctx context.Context, workers []func(context.Context) error) error {
	// Buffer the channel so every worker can publish its result without blocking,
	// even if the collector is slow or a worker errors. Add is called before the
	// goroutine starts so Wait never observes a zero counter and closes the
	// channel before all senders are registered.
	results := make(chan shardResult, len(workers))
	var wait sync.WaitGroup
	for index, worker := range workers {
		wait.Add(1)
		go func(index int, worker func(context.Context) error) {
			defer wait.Done()
			results <- shardResult{index: index, err: worker(ctx)}
		}(index, worker)
	}
	go func() {
		wait.Wait()
		close(results)
	}()
	// Drain every result so no worker is left blocked on send. The first error is
	// reported, but we still wait for the remaining shards to finish.
	var firstErr error
	for result := range results {
		if result.err != nil && firstErr == nil {
			firstErr = WrapShardError(result.index, result.err)
		}
	}
	return firstErr
}

func NewWorker(store ports.Store, dir string, log *slog.Logger) *Worker {
	return &Worker{store: store, dir: dir, log: log, interval: 500 * time.Millisecond}
}

func WrapShardError(index int, err error) error {
	return fmt.Errorf("shard %d: %w", index, err)
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.processOne(ctx)
		}
	}
}

type record struct {
	ID           string          `json:"id"`
	LedgerID     string          `json:"ledger_id"`
	Sequence     int64           `json:"sequence"`
	EventType    string          `json:"event_type"`
	Subject      string          `json:"subject"`
	OccurredAt   time.Time       `json:"occurred_at"`
	ReceivedAt   time.Time       `json:"received_at"`
	Payload      json.RawMessage `json:"payload"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	PreviousHash string          `json:"previous_hash"`
	EventHash    string          `json:"event_hash"`
}
type manifest struct {
	Version             string    `json:"version"`
	LedgerID            string    `json:"ledger_id"`
	StartSequence       int64     `json:"start_sequence"`
	EndSequence         int64     `json:"end_sequence"`
	Filename            string    `json:"filename"`
	SHA256              string    `json:"sha256"`
	GeneratedAt         time.Time `json:"generated_at"`
	CheckpointID        string    `json:"checkpoint_id,omitempty"`
	CheckpointHash      string    `json:"checkpoint_hash,omitempty"`
	CheckpointSignature string    `json:"checkpoint_signature,omitempty"`
	CheckpointPublicKey string    `json:"checkpoint_public_key,omitempty"`
}

func (w *Worker) processOne(ctx context.Context) {
	job, e := w.store.ClaimExport(ctx)
	if errors.Is(e, domain.ErrNotFound) {
		return
	}
	if e != nil {
		w.log.Error("claim export", "error", e)
		return
	}
	if e = w.write(ctx, job); e != nil {
		_ = w.store.CompleteExport(ctx, job.ID, "failed", "", "", e.Error())
		w.log.Error("export failed", "job_id", job.ID, "error", e)
	}
}
func (w *Worker) write(ctx context.Context, job domain.ExportJob) error {
	if e := os.MkdirAll(w.dir, 0750); e != nil {
		return e
	}
	name := job.ID + ".ndjson"
	path := filepath.Join(w.dir, name)
	tmp := path + ".tmp"
	f, e := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0640)
	if e != nil {
		return e
	}
	hash := sha256.New()
	writer := io.MultiWriter(f, hash)
	enc := json.NewEncoder(writer)
	e = w.store.StreamEvents(ctx, job.LedgerID, job.StartSequence, job.EndSequence, func(v domain.Event) error {
		return enc.Encode(record{ID: v.ID, LedgerID: v.LedgerID, Sequence: v.Sequence, EventType: v.EventType, Subject: v.Subject, OccurredAt: v.OccurredAt, ReceivedAt: v.ReceivedAt, Payload: v.Payload, Metadata: v.Metadata, PreviousHash: hex.EncodeToString(v.PreviousHash), EventHash: hex.EncodeToString(v.EventHash)})
	})
	closeErr := f.Close()
	if e != nil {
		_ = os.Remove(tmp)
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if e = os.Rename(tmp, path); e != nil {
		return e
	}
	m := manifest{Version: "VAL-EXPORT-V1", LedgerID: job.LedgerID, StartSequence: job.StartSequence, EndSequence: job.EndSequence, Filename: name, SHA256: hex.EncodeToString(hash.Sum(nil)), GeneratedAt: time.Now().UTC()}
	if checkpoint, checkpointErr := w.store.LatestCheckpoint(ctx, job.LedgerID); checkpointErr == nil && checkpoint.EndSequence <= job.EndSequence {
		m.CheckpointID = checkpoint.ID
		m.CheckpointHash = hex.EncodeToString(checkpoint.CheckpointHash)
		m.CheckpointSignature = hex.EncodeToString(checkpoint.Signature)
		m.CheckpointPublicKey = hex.EncodeToString(checkpoint.PublicKey)
	}
	mb, _ := json.MarshalIndent(m, "", "  ")
	manifestPath := path + ".manifest.json"
	if e = os.WriteFile(manifestPath, mb, 0640); e != nil {
		return e
	}
	if e = w.store.CompleteExport(ctx, job.ID, "succeeded", path, manifestPath, ""); e != nil {
		return fmt.Errorf("complete export: %w", e)
	}
	return nil
}
