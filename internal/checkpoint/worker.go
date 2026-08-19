package checkpoint

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/ports"
)

type Creator interface {
	CreateCheckpoint(context.Context, string, string, int64) (domain.Checkpoint, error)
}

type Worker struct {
	store              ports.Store
	creator            Creator
	log                *slog.Logger
	checkpointInterval time.Duration
	pollInterval       time.Duration
}

func NewWorker(store ports.Store, creator Creator, log *slog.Logger, checkpointInterval time.Duration) *Worker {
	poll := checkpointInterval / 4
	if poll < time.Second {
		poll = time.Second
	}
	if poll > time.Minute {
		poll = time.Minute
	}
	return &Worker{store: store, creator: creator, log: log, checkpointInterval: checkpointInterval, pollInterval: poll}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.runOnce(ctx)
		}
	}
}

func (w *Worker) runOnce(ctx context.Context) {
	candidates, err := w.store.CheckpointCandidates(ctx, w.checkpointInterval)
	if err != nil {
		w.log.Error("checkpoint candidates failed", "error", err)
		return
	}
	for _, candidate := range candidates {
		_, err = w.creator.CreateCheckpoint(ctx, "", candidate.LedgerID, candidate.EndSequence)
		if err != nil && !errors.Is(err, domain.ErrConflict) {
			w.log.Error("timed checkpoint failed", "ledger_id", candidate.LedgerID, "error", err)
		}
	}
}
