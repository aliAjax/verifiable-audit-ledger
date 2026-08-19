package ports

import (
	"context"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/jackc/pgx/v5"
	"io"
	"time"
)

type Store interface {
	Ping(context.Context) error
	Migrate(context.Context, string) error
	WithTx(context.Context, func(pgx.Tx) error) error
	WithIdempotencyLock(context.Context, string, string, string, func() error) error
	CreateSpace(context.Context, domain.Space, domain.APIKey, domain.Ledger) (domain.Space, domain.APIKey, domain.Ledger, error)
	CreateKey(context.Context, string, domain.APIKey) (domain.APIKey, error)
	RevokeKey(context.Context, string, string) error
	Authenticate(context.Context, []byte) (domain.APIKey, error)
	CreateLedger(context.Context, string, domain.Ledger) (domain.Ledger, error)
	GetLedger(context.Context, string, string) (domain.Ledger, error)
	SealLedger(context.Context, string, string) (domain.Ledger, error)
	Append(context.Context, string, string, []domain.Event) ([]domain.Event, error)
	GetEvent(context.Context, string, string, string) (domain.Event, error)
	ListEvents(context.Context, string, string, int64, int, string, time.Time, time.Time) ([]domain.Event, error)
	EventRange(context.Context, string, int64, int64) ([]domain.Event, error)
	GetIdempotency(context.Context, string, string, string, []byte) (int, []byte, bool, error)
	PutIdempotency(context.Context, string, string, string, []byte, int, []byte, time.Time) error
	DeleteExpiredIdempotency(context.Context) error
	CreateCheckpoint(context.Context, domain.Checkpoint) (domain.Checkpoint, error)
	GetCheckpoint(context.Context, string, string, string) (domain.Checkpoint, error)
	LatestCheckpoint(context.Context, string) (domain.Checkpoint, error)
	ListCheckpoints(context.Context, string, string) ([]domain.Checkpoint, error)
	CheckpointCandidates(context.Context, time.Duration) ([]CheckpointCandidate, error)
	CreateScan(context.Context, domain.IntegrityScan) (domain.IntegrityScan, error)
	CompleteScan(context.Context, string, string, string) error
	SetReadOnly(context.Context, string, bool) error
	CreateExport(context.Context, string, domain.ExportJob) (domain.ExportJob, error)
	GetExport(context.Context, string, string, string) (domain.ExportJob, error)
	ClaimExport(context.Context) (domain.ExportJob, error)
	CompleteExport(context.Context, string, string, string, string, string) error
	StreamEvents(context.Context, string, int64, int64, func(domain.Event) error) error
	QueueDepth(context.Context) (int64, error)
}

type CheckpointCandidate struct {
	LedgerID    string
	EndSequence int64
}
type Clock interface{ Now() time.Time }
type Signer interface {
	Sign([]byte) []byte
	PublicKey() []byte
}
type ExportWriter interface {
	Create(string) (io.WriteCloser, error)
}
