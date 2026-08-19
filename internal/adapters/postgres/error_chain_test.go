package postgres

import (
	"errors"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/platform"
	"github.com/jackc/pgx/v5"
	"testing"
)

func TestMissingLedgerErrorSurvivesStorageAndHTTPMapping(t *testing.T) {
	storageErr := DecorateLedgerError(domain.ErrNotFound)
	if !errors.Is(storageErr, domain.ErrNotFound) {
		t.Fatalf("storage wrapper lost sentinel: %v", storageErr)
	}
	code, status := platform.ErrorCode(storageErr)
	if code != "not_found" || status != 404 {
		t.Fatalf("HTTP mapping = %s/%d", code, status)
	}
	code, status = LedgerErrorDetails(storageErr)
	if code != "not_found" || status != 404 {
		t.Fatalf("repository mapping = %s/%d", code, status)
	}
	rowErr := DecorateLedgerError(fmtLedgerNotFound(pgx.ErrNoRows))
	if !errors.Is(rowErr, domain.ErrNotFound) {
		t.Fatalf("row conversion lost sentinel: %v", rowErr)
	}
}

func fmtLedgerNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}
