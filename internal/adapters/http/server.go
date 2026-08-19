package httpadapter

import (
	"context"
	"github.com/example/verifiable-audit-ledger/internal/application"
	"github.com/example/verifiable-audit-ledger/internal/observability"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	service     *application.Service
	store       pingStore
	log         *slog.Logger
	metrics     *observability.Metrics
	internalKey string
	timeout     time.Duration
	maxBody     int64
}
type pingStore interface {
	Ping(context.Context) error
	QueueDepth(context.Context) (int64, error)
}

func New(service *application.Service, store pingStore, log *slog.Logger, metrics *observability.Metrics, internalKey string, timeout time.Duration, maxBody int64) *Server {
	return &Server{service: service, store: store, log: log, metrics: metrics, internalKey: internalKey, timeout: timeout, maxBody: maxBody}
}
func (s *Server) PublicHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health/live", s.live)
	mux.HandleFunc("GET /v1/health/ready", s.ready)
	mux.Handle("/v1/", s.authenticate(http.HandlerFunc(s.publicRoutes)))
	return s.middleware(http.MaxBytesHandler(mux, s.maxBody))
}
func (s *Server) InternalHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", s.metrics)
	mux.HandleFunc("GET /v1/internal/health/live", s.live)
	mux.HandleFunc("GET /v1/internal/health/ready", s.ready)
	mux.Handle("/v1/internal/", s.internalAuth(http.HandlerFunc(s.internalRoutes)))
	return s.middleware(http.MaxBytesHandler(mux, s.maxBody))
}
func (s *Server) publicRoutes(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/v1/")
	parts := strings.Split(strings.Trim(p, "/"), "/")
	if len(parts) < 2 || parts[0] != "ledgers" {
		writeJSON(w, 404, errorEnvelope{Error: apiError{Code: "not_found", Message: "route not found"}})
		return
	}
	ledger := parts[1]
	switch {
	case len(parts) == 2 && r.Method == "GET":
		s.getLedger(w, r, ledger)
	case len(parts) == 3 && parts[2] == "seal" && r.Method == "POST":
		s.sealLedger(w, r, ledger)
	case len(parts) == 3 && parts[2] == "events" && r.Method == "POST":
		s.appendEvents(w, r, ledger)
	case len(parts) == 3 && parts[2] == "events" && r.Method == "GET":
		s.listEvents(w, r, ledger)
	case len(parts) == 4 && parts[2] == "events" && r.Method == "GET":
		s.getEvent(w, r, ledger, parts[3])
	case len(parts) == 3 && parts[2] == "checkpoints" && r.Method == "GET":
		s.listCheckpoints(w, r, ledger)
	case len(parts) == 4 && parts[2] == "checkpoints" && r.Method == "GET":
		s.getCheckpoint(w, r, ledger, parts[3])
	case len(parts) == 3 && parts[2] == "proofs" && r.Method == "POST":
		s.createProof(w, r, ledger)
	case len(parts) == 3 && parts[2] == "exports" && r.Method == "POST":
		s.createExport(w, r, ledger)
	case len(parts) == 4 && parts[2] == "exports" && r.Method == "GET":
		s.getExport(w, r, ledger, parts[3])
	default:
		writeJSON(w, 404, errorEnvelope{Error: apiError{Code: "not_found", Message: "route not found"}})
	}
}
func (s *Server) internalRoutes(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/v1/internal/")
	parts := strings.Split(strings.Trim(p, "/"), "/")
	switch {
	case len(parts) == 1 && parts[0] == "spaces" && r.Method == "POST":
		s.bootstrap(w, r)
	case len(parts) == 3 && parts[0] == "spaces" && parts[2] == "keys" && r.Method == "POST":
		s.rotateKey(w, r, parts[1])
	case len(parts) == 4 && parts[0] == "spaces" && parts[2] == "keys" && r.Method == "DELETE":
		s.revokeKey(w, r, parts[1], parts[3])
	case len(parts) == 3 && parts[0] == "spaces" && parts[2] == "ledgers" && r.Method == "POST":
		s.createLedger(w, r, parts[1])
	case len(parts) == 3 && parts[0] == "ledgers" && parts[2] == "checkpoints" && r.Method == "POST":
		s.forceCheckpoint(w, r, parts[1])
	case len(parts) == 3 && parts[0] == "ledgers" && parts[2] == "scans" && r.Method == "POST":
		s.scan(w, r, parts[1])
	default:
		writeJSON(w, 404, errorEnvelope{Error: apiError{Code: "not_found", Message: "route not found"}})
	}
}
