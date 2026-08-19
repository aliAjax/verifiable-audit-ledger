package application

import (
	"context"
	"errors"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"testing"
)

func TestIntegrityRangeLoadPreservesRepositoryFailure(t *testing.T) {
	want := errors.New("connection reset")
	_, err := LoadIntegrityRange(context.Background(), func(context.Context) ([]domain.Event, error) { return nil, want })
	if !errors.Is(err, want) {
		t.Fatalf("repository error was lost: %v", err)
	}
}
