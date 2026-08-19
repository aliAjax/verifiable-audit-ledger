package requestbravo

import (
	"context"
	"errors"
	httpadapter "github.com/example/verifiable-audit-ledger/internal/adapters/http"
	"github.com/example/verifiable-audit-ledger/internal/application"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/platform"
	"github.com/example/verifiable-audit-ledger/internal/ports"
	"testing"
	"time"
)

type valueKey struct{}

type cancellationStore struct {
	ports.Store
	cancel   context.CancelFunc
	cancelAt string
	put      bool
}

func (s *cancellationStore) WithIdempotencyLock(_ context.Context, _, _, _ string, fn func() error) error {
	if s.cancelAt == "lock" {
		s.cancel()
	}
	return fn()
}

func (s *cancellationStore) GetIdempotency(context.Context, string, string, string, []byte) (int, []byte, bool, error) {
	if s.cancelAt == "lookup" {
		s.cancel()
	}
	return 0, nil, false, nil
}

func (s *cancellationStore) Append(_ context.Context, _, _ string, events []domain.Event) ([]domain.Event, error) {
	if s.cancelAt == "append" {
		s.cancel()
	}
	return events, nil
}

func (s *cancellationStore) PutIdempotency(context.Context, string, string, string, []byte, int, []byte, time.Time) error {
	s.put = true
	return nil
}

func TestRequestAndAppendContextLifecycle(t *testing.T) {
	deadlineParent, cancelDeadline := context.WithTimeout(context.WithValue(context.Background(), valueKey{}, "tenant"), time.Second)
	defer cancelDeadline()
	parent, cancelParent := context.WithCancel(deadlineParent)
	requestCtx, cancel := httpadapter.RequestContext(parent, "req", time.Minute)
	defer cancel()
	if got := httpadapter.RequestID(requestCtx); got != "req" {
		t.Fatalf("request id lost: %q", got)
	}
	parentDeadline, ok := parent.Deadline()
	requestDeadline, requestHasDeadline := requestCtx.Deadline()
	if !ok || !requestHasDeadline || !requestDeadline.Equal(parentDeadline) {
		t.Fatalf("deadline changed: parent=%v request=%v", parentDeadline, requestDeadline)
	}
	appendCtx := application.AppendOperationContext(requestCtx)
	if appendCtx.Value(valueKey{}) != "tenant" {
		t.Fatal("request value lost")
	}
	cancelParent()
	select {
	case <-appendCtx.Done():
		if appendCtx.Err() != context.Canceled {
			t.Fatal(appendCtx.Err())
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("cancellation did not reach append")
	}

	for _, cancelAt := range []string{"lock", "lookup", "append"} {
		t.Run(cancelAt, func(t *testing.T) {
			ctx, stop := context.WithCancel(context.Background())
			store := &cancellationStore{cancel: stop, cancelAt: cancelAt}
			service := application.New(store, platform.Clock{}, nil, time.Minute, 0)
			input := domain.EventInput{EventType: "audit", Subject: "asset", OccurredAt: time.Now(), Payload: []byte(`{}`)}
			_, err := service.Append(ctx, "space", "ledger", "key", []byte(`{}`), []domain.EventInput{input})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("cancel at %s returned %v", cancelAt, err)
			}
			if store.put {
				t.Fatalf("cancel at %s still persisted idempotency", cancelAt)
			}
		})
	}
}
