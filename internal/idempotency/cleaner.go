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
			cleanupCtx, cancel := cleanupContext(ctx, c.interval)
			if e := c.store.DeleteExpiredIdempotency(cleanupCtx); e != nil {
				c.log.Error("idempotency cleanup failed", "error", e)
			}
			cancel()
		}
	}
}

func cleanupContext(ctx context.Context, interval time.Duration) (context.Context, context.CancelFunc) {
	return CleanupContext(ctx, interval)
}

func CleanupContext(ctx context.Context, interval time.Duration) (context.Context, context.CancelFunc) {
	timeout := interval / 2
	if timeout <= 0 || timeout > 5*time.Second {
		timeout = 5 * time.Second
	}
	return context.WithTimeout(context.WithoutCancel(ctx), timeout)
}
