package httpadapter

import (
	"context"
	"crypto/subtle"
	"fmt"
	"github.com/example/verifiable-audit-ledger/internal/auth"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/platform"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

type contextKey string

const (
	requestIDKey contextKey = "request_id"
	spaceKey     contextKey = "space_id"
)

func requestID(ctx context.Context) string { v, _ := ctx.Value(requestIDKey).(string); return v }
func spaceID(ctx context.Context) string   { v, _ := ctx.Value(spaceKey).(string); return v }

// RequestContext derives the request context from the incoming parent so that
// parent values (tenant/space), the parent deadline, and parent cancellation
// are all preserved. The timeout is applied via context.WithTimeout, which
// honors any earlier parent deadline rather than overriding it — so a short
// parent deadline is never silently replaced by a longer configured timeout.
func RequestContext(parent context.Context, id string, timeout time.Duration) (context.Context, context.CancelFunc) {
	base := context.WithValue(parent, requestIDKey, id)
	return context.WithTimeout(base, timeout)
}

// RequestID reads the request id stamped onto the context by RequestContext.
func RequestID(ctx context.Context) string { return requestID(ctx) }

func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
			contentType := r.Header.Get("Content-Type")
			if contentType != "application/json" && !strings.HasPrefix(contentType, "application/json;") {
				writeJSON(w, http.StatusUnsupportedMediaType, errorEnvelope{Error: apiError{Code: "unsupported_media_type", Message: "Content-Type must be application/json"}})
				return
			}
		}
		start := time.Now()
		id := strings.TrimSpace(r.Header.Get("X-Request-ID"))
		if id == "" {
			id = platform.NewID("req")
		}
		w.Header().Set("X-Request-ID", id)
		ctx, cancel := RequestContext(r.Context(), id, s.timeout)
		defer cancel()
		r = r.WithContext(ctx)
		defer func() {
			if v := recover(); v != nil {
				s.log.Error("panic recovered", "request_id", id, "panic", fmt.Sprint(v), "stack", string(debug.Stack()))
				writeError(w, r, fmt.Errorf("panic"))
			}
			s.log.Info("request", "request_id", id, "method", r.Method, "path", r.URL.Path, "duration", time.Since(start))
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, e := auth.ParseBearer(r.Header.Get("Authorization"))
		if e != nil {
			writeError(w, r, domain.ErrNotFound)
			return
		}
		key, e := s.service.Authenticate(r.Context(), raw)
		if e != nil {
			writeError(w, r, domain.ErrNotFound)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), spaceKey, key.SpaceID)))
	})
}
func (s *Server) internalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		provided := []byte(r.Header.Get("X-Internal-Key"))
		expected := []byte(s.internalKey)
		if len(provided) != len(expected) || subtle.ConstantTimeCompare(provided, expected) != 1 {
			writeJSON(w, http.StatusUnauthorized, errorEnvelope{Error: apiError{Code: "unauthorized", Message: "invalid internal key"}})
			return
		}
		next.ServeHTTP(w, r)
	})
}

var _ = *slog.Default()
