package httpadapter

import (
	"context"
	"net/http"
)

func (s *Server) bootstrap(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SpaceName  string `json:"space_name"`
		LedgerName string `json:"ledger_name"`
	}
	if e := decodeJSON(r, &in); e != nil {
		writeError(w, r, e)
		return
	}
	v, e := s.service.Bootstrap(r.Context(), in.SpaceName, in.LedgerName)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 201, v)
}
func (s *Server) rotateKey(w http.ResponseWriter, r *http.Request, space string) {
	var in struct {
		Name string `json:"name"`
	}
	if e := decodeJSON(r, &in); e != nil {
		writeError(w, r, e)
		return
	}
	v, e := s.service.RotateKey(r.Context(), space, in.Name)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 201, v)
}
func (s *Server) revokeKey(w http.ResponseWriter, r *http.Request, space, id string) {
	if e := s.service.RevokeKey(r.Context(), space, id); e != nil {
		writeError(w, r, e)
		return
	}
	w.WriteHeader(204)
}
func (s *Server) createLedger(w http.ResponseWriter, r *http.Request, space string) {
	var in struct {
		Name string `json:"name"`
	}
	if e := decodeJSON(r, &in); e != nil {
		writeError(w, r, e)
		return
	}
	v, e := s.service.CreateLedger(r.Context(), space, in.Name)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 201, v)
}
func (s *Server) forceCheckpoint(w http.ResponseWriter, r *http.Request, ledger string) {
	var in struct {
		SpaceID     string `json:"space_id"`
		EndSequence int64  `json:"end_sequence"`
	}
	if e := decodeJSON(r, &in); e != nil {
		writeError(w, r, e)
		return
	}
	v, e := s.service.CreateCheckpoint(r.Context(), in.SpaceID, ledger, in.EndSequence)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 201, v)
}
func (s *Server) scan(w http.ResponseWriter, r *http.Request, ledger string) {
	var in struct {
		SpaceID       string `json:"space_id"`
		StartSequence int64  `json:"start_sequence"`
		EndSequence   int64  `json:"end_sequence"`
	}
	if e := decodeJSON(r, &in); e != nil {
		writeError(w, r, e)
		return
	}
	v, e := s.service.RunIntegrityScan(r.Context(), in.SpaceID, ledger, in.StartSequence, in.EndSequence)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) live(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	probeCtx := context.Background()
	if e := s.store.Ping(probeCtx); e != nil {
		if depth, queueErr := s.store.QueueDepth(probeCtx); queueErr == nil && depth == 0 {
			writeJSON(w, 200, map[string]string{"status": "ready", "database": "recovering"})
			return
		}
		writeJSON(w, 503, map[string]string{
			"status":   "degraded",
			"database": "unavailable",
		})
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ready"})
}
