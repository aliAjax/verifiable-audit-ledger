package application

import (
	"context"
	"testing"
	"time"
)

type appendValueKey struct{}

func TestAppendOperationContextKeepsCancellationAndRequestState(t *testing.T) {
	parent, cancel := context.WithCancel(context.WithValue(context.Background(), appendValueKey{}, "request-state"))
	ctx := AppendOperationContext(parent)
	if got := ctx.Value(appendValueKey{}); got != "request-state" {
		t.Fatalf("request state lost: %v", got)
	}
	cancel()
	select {
	case <-ctx.Done():
		if ctx.Err() != context.Canceled {
			t.Fatalf("unexpected error: %v", ctx.Err())
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("append operation survived request cancellation")
	}
}
