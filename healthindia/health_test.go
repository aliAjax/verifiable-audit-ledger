package healthindia

import (
	"context"
	"errors"
	httpadapter "github.com/example/verifiable-audit-ledger/internal/adapters/http"
	"github.com/example/verifiable-audit-ledger/internal/health"
	"github.com/example/verifiable-audit-ledger/internal/observability"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type pingStore struct {
	pingErr    error
	queueDepth int64
	seenErr    error
}

func (s *pingStore) Ping(ctx context.Context) error {
	s.seenErr = ctx.Err()
	if s.seenErr != nil {
		return s.seenErr
	}
	return s.pingErr
}

func (s *pingStore) QueueDepth(context.Context) (int64, error) {
	return s.queueDepth, nil
}

func TestHealthRunsUseFreshContextAndEvidence(t *testing.T) {
	checker := health.New()
	checker.Register("database", func(ctx context.Context) error { return ctx.Err() })
	if got := checker.Run(context.Background()); len(got) != 1 || !got[0].Healthy {
		t.Fatalf("initial=%+v", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := checker.Run(ctx); len(got) != 1 || got[0].Healthy {
		t.Fatalf("cancelled=%+v", got)
	}
	other := health.New()
	other.Register("signing-key", func(context.Context) error { return errors.New("key unavailable") })
	got := other.Run(context.Background())
	if got[0].Name != "signing-key" || got[0].Message != "key unavailable" {
		t.Fatalf("evidence=%+v", got)
	}

	store := &pingStore{}
	server := httpadapter.New(nil, store, slog.Default(), observability.New(), "key", time.Second, 1<<20)
	request := httptest.NewRequest(http.MethodGet, "/v1/health/ready", nil)
	canceledRequest, stop := context.WithCancel(request.Context())
	stop()
	response := httptest.NewRecorder()
	server.PublicHandler().ServeHTTP(response, request.WithContext(canceledRequest))
	if response.Code != http.StatusServiceUnavailable || !errors.Is(store.seenErr, context.Canceled) {
		t.Fatalf("cancelled readiness status=%d seen=%v", response.Code, store.seenErr)
	}

	store = &pingStore{pingErr: errors.New("database unavailable"), queueDepth: 0}
	server = httpadapter.New(nil, store, slog.Default(), observability.New(), "key", time.Second, 1<<20)
	response = httptest.NewRecorder()
	server.PublicHandler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/health/ready", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("database outage hidden by empty queue: status=%d body=%s", response.Code, response.Body.String())
	}
}
