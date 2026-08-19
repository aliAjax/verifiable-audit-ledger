package platform

import (
	"errors"
	"github.com/example/verifiable-audit-ledger/internal/domain"
)

func ErrorCode(err error) (string, int) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return "not_found", 404
	case errors.Is(err, domain.ErrConflict):
		return "conflict", 409
	case errors.Is(err, domain.ErrInvalid):
		return "invalid_request", 422
	case errors.Is(err, domain.ErrSealed):
		return "ledger_sealed", 409
	case errors.Is(err, domain.ErrReadOnly):
		return "ledger_read_only", 423
	default:
		return "internal_error", 500
	}
}
