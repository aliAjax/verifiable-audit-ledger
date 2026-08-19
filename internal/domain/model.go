package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrInvalid  = errors.New("invalid input")
	ErrSealed   = errors.New("ledger is sealed")
	ErrReadOnly = errors.New("ledger is read-only")
)

type Space struct {
	ID, Name  string
	CreatedAt time.Time
}
type APIKey struct {
	ID, SpaceID, Name, Prefix string
	Digest                    []byte
	RevokedAt                 *time.Time
	CreatedAt                 time.Time
}
type Ledger struct {
	ID, SpaceID, Name string
	NextSequence      int64
	LastHash          []byte
	SealedAt          *time.Time
	ReadOnly          bool
	CreatedAt         time.Time
}
type Event struct {
	ID, LedgerID            string
	Sequence                int64
	EventType, Subject      string
	OccurredAt, ReceivedAt  time.Time
	Payload, Metadata       []byte
	PreviousHash, EventHash []byte
}
type EventInput struct {
	EventType, Subject string
	OccurredAt         time.Time
	Payload, Metadata  []byte
}
type Checkpoint struct {
	ID, LedgerID                                                 string
	StartSequence, EndSequence                                   int64
	RootHash, PreviousHash, CheckpointHash, Signature, PublicKey []byte
	CreatedAt                                                    time.Time
}
type Proof struct {
	Leaf     []byte
	Index    int
	Siblings [][]byte
	Root     []byte
}
type IntegrityScan struct {
	ID, LedgerID               string
	StartSequence, EndSequence int64
	Status, Detail             string
	CreatedAt, CompletedAt     *time.Time
}
type ExportJob struct {
	ID, LedgerID                            string
	StartSequence, EndSequence              int64
	Status, OutputPath, ManifestPath, Error string
	CreatedAt, UpdatedAt                    time.Time
}

const (
	ExportQueued    = "queued"
	ExportRunning   = "running"
	ExportRetrying  = "retrying"
	ExportSucceeded = "succeeded"
	ExportFailed    = "failed"
)

// Terminal reports whether the export has reached a final state from which no
// further reclaim work is possible. Both succeeded and failed jobs are done.
func (j ExportJob) Terminal() bool {
	return j.Status == ExportSucceeded || j.Status == ExportFailed
}

// Active reports whether the job still has pending work in the queue, including
// jobs that were reclaimed after a restart and are waiting to retry.
func (j ExportJob) Active() bool {
	return j.Status == ExportQueued || j.Status == ExportRunning || j.Status == ExportRetrying
}

// Recoverable reports whether a crashed/restarted worker can reclaim the job:
// a running worker that vanished on restart, or a retrying job that is parked
// for the next reclaim attempt.
func (j ExportJob) Recoverable() bool {
	return j.Status == ExportRunning || j.Status == ExportRetrying
}

// CanTransitionTo encodes the reclaim state machine:
//   queued    -> running     (picked up by a worker)
//   running   -> succeeded   (worker finished)
//   retrying  -> running     (reclaimed and retried after a restart)
//
// Terminal states (succeeded/failed) never transition again, so a finished job
// cannot regress back into the queue.
func (j ExportJob) CanTransitionTo(next string) bool {
	if j.Terminal() {
		return false
	}
	switch j.Status {
	case ExportQueued:
		return next == ExportRunning
	case ExportRunning:
		return next == ExportSucceeded
	case ExportRetrying:
		return next == ExportRunning
	}
	return false
}

func ValidateEventInput(in EventInput) error {
	if strings.TrimSpace(in.EventType) == "" || len(in.EventType) > 128 {
		return fmt.Errorf("%w: event_type", ErrInvalid)
	}
	if strings.TrimSpace(in.Subject) == "" || len(in.Subject) > 256 {
		return fmt.Errorf("%w: subject", ErrInvalid)
	}
	if in.OccurredAt.IsZero() || in.Payload == nil || len(in.Payload) > 256*1024 {
		return fmt.Errorf("%w: occurred_at or payload", ErrInvalid)
	}
	return nil
}
func (e Event) HashBytes() []byte { return append([]byte(nil), e.EventHash...) }
func Hex(b []byte) string         { return hex.EncodeToString(b) }
func Hash(b []byte) []byte        { h := sha256.Sum256(b); return h[:] }
