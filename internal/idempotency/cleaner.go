package idempotency

import (
	"context"
	"log/slog"
	"time"
)

type Store interface{ DeleteExpiredIdempotency(context.Context) error }
type Cleaner struct {
	store    Store
	log      *slog.Logger
	interval time.Duration
}

func New(store Store, log *slog.Logger, interval time.Duration) *Cleaner {
	return &Cleaner{store: store, log: log, interval: interval}
}
func (c *Cleaner) Run(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if e := c.store.DeleteExpiredIdempotency(ctx); e != nil {
				c.log.Error("idempotency cleanup failed", "error", e)
			}
		}
	}
}
