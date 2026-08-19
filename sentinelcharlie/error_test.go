package sentinelcharlie

import (
	"errors"
	"fmt"
	pgstore "github.com/example/verifiable-audit-ledger/internal/adapters/postgres"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/platform"
	"testing"
)

func TestLedgerSentinelCrossLayerMapping(t *testing.T) {
	err := pgstore.DecorateLedgerError(domain.ErrNotFound)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("sentinel lost: %v", err)
	}
	for _, testCase := range []struct {
		err    error
		code   string
		status int
	}{
		{domain.ErrNotFound, "not_found", 404},
		{domain.ErrConflict, "conflict", 409},
		{domain.ErrInvalid, "invalid_request", 422},
		{domain.ErrSealed, "ledger_sealed", 409},
		{domain.ErrReadOnly, "ledger_read_only", 423},
	} {
		wrapped := fmt.Errorf("http boundary: %w", testCase.err)
		code, status := platform.ErrorCode(wrapped)
		if code != testCase.code || status != testCase.status {
			t.Errorf("mapping for %v=%s/%d", testCase.err, code, status)
		}
	}
	code, status := pgstore.LedgerErrorDetails(fmt.Errorf("repository: %w", domain.ErrConflict))
	if code != "conflict" || status != 409 {
		t.Fatalf("conflict details=%s/%d", code, status)
	}
	code, status = pgstore.LedgerErrorDetails(fmt.Errorf("repository: %w", domain.ErrNotFound))
	if code != "not_found" || status != 404 {
		t.Fatalf("details=%s/%d", code, status)
	}
}
