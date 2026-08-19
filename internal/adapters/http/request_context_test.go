package httpadapter

import (
	"context"
	"testing"
	"time"
)

type tenantContextKey struct{}

func TestRequestContextPreservesParentCancellationAndValues(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.WithValue(context.Background(), tenantContextKey{}, "space-17"))
	ctx, cancel := RequestContext(parent, "req-17", time.Minute)
	defer cancel()
	if got := ctx.Value(tenantContextKey{}); got != "space-17" {
		t.Fatalf("tenant value lost: %v", got)
	}
	if got := requestID(ctx); got != "req-17" {
		t.Fatalf("request id lost: %q", got)
	}
	cancelParent()
	select {
	case <-ctx.Done():
		if ctx.Err() != context.Canceled {
			t.Fatalf("unexpected context error: %v", ctx.Err())
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("request context ignored parent cancellation")
	}
}
