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

func (j ExportJob) Terminal() bool {
	return j.Status == ExportSucceeded || j.Status == ExportFailed
}

func (j ExportJob) Active() bool {
	return j.Status == ExportQueued || j.Status == ExportRunning || j.Status == ExportRetrying
}

func (j ExportJob) Recoverable() bool {
	return j.Status == ExportRunning || j.Status == ExportRetrying
}

func (j ExportJob) CanTransitionTo(next string) bool {
	switch j.Status {
	case ExportQueued:
		return next == ExportRunning || next == ExportFailed
	case ExportRunning:
		return next == ExportRetrying || next == ExportSucceeded || next == ExportFailed
	case ExportRetrying:
		return next == ExportRunning || next == ExportFailed
	case ExportSucceeded, ExportFailed:
		return false
	default:
		return next == ExportQueued
	}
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
