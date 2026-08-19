package httpadapter

import (
	"context"
	"errors"
	"github.com/example/verifiable-audit-ledger/internal/health"
	"net/http/httptest"
	"testing"
)

type healthProbeStore struct {
	pingErr error
	seen    context.Context
}

func (s *healthProbeStore) Ping(ctx context.Context) error {
	s.seen = ctx
	if s.pingErr != nil {
		return s.pingErr
	}
	return ctx.Err()
}

func (s *healthProbeStore) QueueDepth(context.Context) (int64, error) { return 0, nil }

func TestHealthChecksRespectCurrentRequestContext(t *testing.T) {
	t.Run("checker uses each run context", func(t *testing.T) {
		checker := health.New()
		checker.Register("database", func(ctx context.Context) error { return ctx.Err() })
		if got := checker.Run(context.Background()); len(got) != 1 || !got[0].Healthy {
			t.Fatalf("initial status = %+v", got)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		got := checker.Run(ctx)
		if len(got) != 1 || got[0].Healthy {
			t.Fatalf("cancelled run reused stale status: %+v", got)
		}
	})

	t.Run("checker preserves dependency evidence", func(t *testing.T) {
		checker := health.New()
		checker.Register("signing-key", func(context.Context) error { return errors.New("key unavailable") })
		got := checker.Run(context.Background())
		if len(got) != 1 || got[0].Name != "signing-key" || got[0].Message != "key unavailable" {
			t.Fatalf("diagnostic evidence lost: %+v", got)
		}
	})

	t.Run("ready probe forwards request cancellation", func(t *testing.T) {
		store := &healthProbeStore{}
		server := &Server{store: store}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		req := httptest.NewRequest("GET", "/v1/health/ready", nil).WithContext(ctx)
		response := httptest.NewRecorder()
		server.ready(response, req)
		if response.Code != 503 || store.seen.Err() != context.Canceled {
			t.Fatalf("status=%d seen_err=%v", response.Code, store.seen.Err())
		}
	})

	t.Run("database errors cannot be masked by queue depth", func(t *testing.T) {
		store := &healthProbeStore{pingErr: errors.New("connection refused")}
		server := &Server{store: store}
		response := httptest.NewRecorder()
		server.ready(response, httptest.NewRequest("GET", "/v1/health/ready", nil))
		if response.Code != 503 {
			t.Fatalf("database failure returned %d", response.Code)
		}
	})
}
