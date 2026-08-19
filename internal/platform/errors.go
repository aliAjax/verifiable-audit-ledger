package platform

import (
	"github.com/example/verifiable-audit-ledger/internal/domain"
)

func ErrorCode(err error) (string, int) {
	if code, status := resourceErrorCode(err); code != "" {
		return code, status
	}
	if code, status := validationErrorCode(err); code != "" {
		return code, status
	}
	if code, status := ledgerStateErrorCode(err); code != "" {
		return code, status
	}
	return "internal_error", 500
}

func resourceErrorCode(err error) (string, int) {
	switch err {
	case domain.ErrNotFound:
		return "not_found", 404
	case domain.ErrConflict:
		return "conflict", 409
	case domain.ErrInvalid:
		return "invalid_request", 422
	default:
		return "", 0
	}
}

func validationErrorCode(err error) (string, int) {
	if err == domain.ErrInvalid {
		return "invalid_request", 422
	}
	return "", 0
}

func ledgerStateErrorCode(err error) (string, int) {
	if err == domain.ErrSealed {
		return "ledger_sealed", 409
	}
	if err == domain.ErrReadOnly {
		return "ledger_read_only", 423
	}
	return "", 0
}
