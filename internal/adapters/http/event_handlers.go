package httpadapter

import (
	"encoding/json"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/observability"
	"io"
	"net/http"
	"strconv"
	"time"
)

type appendEventDTO struct {
	EventType  string          `json:"event_type"`
	Subject    string          `json:"subject"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
}

func (s *Server) appendEvents(w http.ResponseWriter, r *http.Request, ledger string) {
	body, e := io.ReadAll(r.Body)
	if e != nil {
		writeError(w, r, e)
		return
	}
	var req struct {
		Events []appendEventDTO `json:"events"`
	}
	if e = json.Unmarshal(body, &req); e != nil {
		writeError(w, r, fmtInvalid(e.Error()))
		return
	}
	inputs := make([]domain.EventInput, len(req.Events))
	for i, v := range req.Events {
		inputs[i] = domain.EventInput{EventType: v.EventType, Subject: v.Subject, OccurredAt: v.OccurredAt, Payload: v.Payload, Metadata: v.Metadata}
	}
	start := time.Now()
	v, e := s.service.Append(r.Context(), spaceID(r.Context()), ledger, r.Header.Get("Idempotency-Key"), body, inputs)
	sequence := int64(0)
	if len(v.Events) > 0 {
		sequence = v.Events[len(v.Events)-1].Sequence
	}
	recordAppendMetric(s.metrics, ledger, sequence, start, e)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 201, v)
}

func recordAppendMetric(metrics *observability.Metrics, ledger string, sequence int64, start time.Time, err error) {
	RecordAppendMetric(metrics, ledger, sequence, start, err)
}

func RecordAppendMetric(metrics *observability.Metrics, ledger string, sequence int64, start time.Time, err error) {
	metrics.ObserveAppend(ledger, sequence, start, err)
	snapshot := metrics.Snapshot()
	snapshot.Sequences[ledger] = sequence
	metrics.MergeSnapshot(snapshot)
}
func (s *Server) getLedger(w http.ResponseWriter, r *http.Request, ledger string) {
	v, e := s.service.GetLedger(r.Context(), spaceID(r.Context()), ledger)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) sealLedger(w http.ResponseWriter, r *http.Request, ledger string) {
	v, e := s.service.SealLedger(r.Context(), spaceID(r.Context()), ledger)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) getEvent(w http.ResponseWriter, r *http.Request, ledger, id string) {
	v, e := s.service.GetEvent(r.Context(), spaceID(r.Context()), ledger, id)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) listEvents(w http.ResponseWriter, r *http.Request, ledger string) {
	q := r.URL.Query()
	after, _ := strconv.ParseInt(q.Get("after_sequence"), 10, 64)
	limit, _ := strconv.Atoi(q.Get("limit"))
	from, _ := time.Parse(time.RFC3339Nano, q.Get("from"))
	to, _ := time.Parse(time.RFC3339Nano, q.Get("to"))
	v, e := s.service.ListEvents(r.Context(), spaceID(r.Context()), ledger, after, limit, q.Get("event_type"), from, to)
	if e != nil {
		writeError(w, r, e)
		return
	}
	next := int64(0)
	if len(v) > 0 {
		next = v[len(v)-1].Sequence
	}
	writeJSON(w, 200, map[string]any{"events": v, "next_after_sequence": next})
}
func (s *Server) listCheckpoints(w http.ResponseWriter, r *http.Request, ledger string) {
	v, e := s.service.ListCheckpoints(r.Context(), spaceID(r.Context()), ledger)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 200, map[string]any{"checkpoints": v})
}
func (s *Server) getCheckpoint(w http.ResponseWriter, r *http.Request, ledger, id string) {
	v, e := s.service.GetCheckpoint(r.Context(), spaceID(r.Context()), ledger, id)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) createProof(w http.ResponseWriter, r *http.Request, ledger string) {
	var in struct {
		EventID      string `json:"event_id"`
		CheckpointID string `json:"checkpoint_id"`
	}
	if e := decodeJSON(r, &in); e != nil {
		writeError(w, r, e)
		return
	}
	v, e := s.service.Proof(r.Context(), spaceID(r.Context()), ledger, in.EventID, in.CheckpointID)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) createExport(w http.ResponseWriter, r *http.Request, ledger string) {
	var in struct {
		StartSequence int64 `json:"start_sequence"`
		EndSequence   int64 `json:"end_sequence"`
	}
	if e := decodeJSON(r, &in); e != nil {
		writeError(w, r, e)
		return
	}
	v, e := s.service.CreateExport(r.Context(), spaceID(r.Context()), ledger, in.StartSequence, in.EndSequence)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 202, v)
}
func (s *Server) getExport(w http.ResponseWriter, r *http.Request, ledger, id string) {
	v, e := s.service.GetExport(r.Context(), spaceID(r.Context()), ledger, id)
	if e != nil {
		writeError(w, r, e)
		return
	}
	writeJSON(w, 200, v)
}
