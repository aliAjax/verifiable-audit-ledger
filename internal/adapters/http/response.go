package httpadapter

import (
	"encoding/json"
	"errors"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/platform"
	"net/http"
)

type errorEnvelope struct {
	Error     apiError `json:"error"`
	RequestID string   `json:"request_id,omitempty"`
}
type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	code, status := platform.ErrorCode(err)
	message := err.Error()
	if status == 500 {
		message = "internal server error"
	}
	writeJSON(w, status, errorEnvelope{Error: apiError{Code: code, Message: message}, RequestID: requestID(r.Context())})
}
func decodeJSON(r *http.Request, v any) error {
	if r.Header.Get("Content-Type") != "application/json" {
		return fmtInvalid("Content-Type must be application/json")
	}
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return fmtInvalid(e.Error())
	}
	return nil
}
func fmtInvalid(message string) error { return errors.Join(domain.ErrInvalid, errors.New(message)) }
