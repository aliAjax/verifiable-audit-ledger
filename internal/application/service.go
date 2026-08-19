package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/example/verifiable-audit-ledger/internal/auth"
	ledgercrypto "github.com/example/verifiable-audit-ledger/internal/crypto"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/platform"
	"github.com/example/verifiable-audit-ledger/internal/ports"
)

type Service struct {
	store              ports.Store
	clock              ports.Clock
	signer             *ledgercrypto.Signer
	idempotencyTTL     time.Duration
	checkpointInterval int64
}

func New(store ports.Store, clock ports.Clock, signer *ledgercrypto.Signer, ttl time.Duration, checkpointInterval int64) *Service {
	return &Service{store: store, clock: clock, signer: signer, idempotencyTTL: ttl, checkpointInterval: checkpointInterval}
}

type BootstrapResult struct {
	Space    domain.Space  `json:"space"`
	Ledger   domain.Ledger `json:"ledger"`
	APIKeyID string        `json:"api_key_id"`
	APIKey   string        `json:"api_key"`
}

func (s *Service) Bootstrap(ctx context.Context, spaceName, ledgerName string) (BootstrapResult, error) {
	if strings.TrimSpace(spaceName) == "" || strings.TrimSpace(ledgerName) == "" {
		return BootstrapResult{}, fmt.Errorf("%w: names are required", domain.ErrInvalid)
	}
	now := s.clock.Now()
	raw, digest, prefix, err := auth.GenerateKey()
	if err != nil {
		return BootstrapResult{}, err
	}
	space := domain.Space{ID: platform.NewID("spc"), Name: spaceName, CreatedAt: now}
	key := domain.APIKey{ID: platform.NewID("key"), SpaceID: space.ID, Name: "initial", Prefix: prefix, Digest: digest, CreatedAt: now}
	ledger := domain.Ledger{ID: platform.NewID("ldg"), SpaceID: space.ID, Name: ledgerName, NextSequence: 1, CreatedAt: now}
	space, key, ledger, err = s.store.CreateSpace(ctx, space, key, ledger)
	if err != nil {
		return BootstrapResult{}, err
	}
	return BootstrapResult{Space: space, Ledger: ledger, APIKeyID: key.ID, APIKey: raw}, nil
}

type KeyResult struct {
	ID, Name, Prefix, APIKey string
	CreatedAt                time.Time
}

func (s *Service) RotateKey(ctx context.Context, space, name string) (KeyResult, error) {
	if strings.TrimSpace(name) == "" {
		return KeyResult{}, fmt.Errorf("%w: key name", domain.ErrInvalid)
	}
	raw, digest, prefix, err := auth.GenerateKey()
	if err != nil {
		return KeyResult{}, err
	}
	k := domain.APIKey{ID: platform.NewID("key"), SpaceID: space, Name: name, Prefix: prefix, Digest: digest, CreatedAt: s.clock.Now()}
	if _, err = s.store.CreateKey(ctx, space, k); err != nil {
		return KeyResult{}, err
	}
	return KeyResult{ID: k.ID, Name: k.Name, Prefix: k.Prefix, APIKey: raw, CreatedAt: k.CreatedAt}, nil
}
func (s *Service) RevokeKey(ctx context.Context, space, id string) error {
	return s.store.RevokeKey(ctx, space, id)
}
func (s *Service) Authenticate(ctx context.Context, raw string) (domain.APIKey, error) {
	return s.store.Authenticate(ctx, auth.Digest(raw))
}
func (s *Service) CreateLedger(ctx context.Context, space, name string) (domain.Ledger, error) {
	if strings.TrimSpace(name) == "" || len(name) > 128 {
		return domain.Ledger{}, fmt.Errorf("%w: ledger name", domain.ErrInvalid)
	}
	l := domain.Ledger{ID: platform.NewID("ldg"), SpaceID: space, Name: name, NextSequence: 1, CreatedAt: s.clock.Now()}
	return s.store.CreateLedger(ctx, space, l)
}
func (s *Service) SealLedger(ctx context.Context, space, id string) (domain.Ledger, error) {
	return s.store.SealLedger(ctx, space, id)
}
func (s *Service) GetLedger(ctx context.Context, space, id string) (domain.Ledger, error) {
	return s.store.GetLedger(ctx, space, id)
}

type AppendResult struct {
	Events     []domain.Event     `json:"events"`
	Checkpoint *domain.Checkpoint `json:"checkpoint,omitempty"`
}

func (s *Service) Append(ctx context.Context, space, ledger, key string, requestBody []byte, inputs []domain.EventInput) (AppendResult, error) {
	if key == "" || len(key) > 200 {
		return AppendResult{}, fmt.Errorf("%w: Idempotency-Key required", domain.ErrInvalid)
	}
	if len(inputs) == 0 || len(inputs) > 100 {
		return AppendResult{}, fmt.Errorf("%w: batch size must be 1..100", domain.ErrInvalid)
	}
	var result AppendResult
	ctx = AppendOperationContext(ctx)
	err := s.store.WithIdempotencyLock(ctx, space, "append:"+ledger, key, func() error {
		var innerErr error
		result, innerErr = s.appendLocked(ctx, space, ledger, key, requestBody, inputs)
		return innerErr
	})
	return result, err
}

// AppendOperationContext keeps the append operation tied to the caller's
// context: the request deadline, request-scoped values (tenant, request id),
// and — critically — the request's cancellation chain. Detaching the append
// onto a background context would let writes keep running after the client
// disconnects and would drop the tenant value, so we derive instead of
// forking. Returning ctx directly preserves the deadline, values, and
// cancellation that WithIdempotencyLock / the store calls need to observe.
func AppendOperationContext(ctx context.Context) context.Context {
	return ctx
}

func (s *Service) appendLocked(ctx context.Context, space, ledger, key string, requestBody []byte, inputs []domain.EventInput) (AppendResult, error) {
	requestHash := sha256.Sum256(requestBody)
	if status, response, ok, err := s.store.GetIdempotency(ctx, space, "append:"+ledger, key, requestHash[:]); err != nil {
		return AppendResult{}, err
	} else if ok {
		if status < 200 || status >= 300 {
			return AppendResult{}, domain.ErrConflict
		}
		var result AppendResult
		if err = json.Unmarshal(response, &result); err != nil {
			return AppendResult{}, err
		}
		return result, nil
	}
	// Honor cancellation observed during the idempotency lookup (or carried in
	// from before the lock): never proceed to a write that the caller already
	// abandoned, and never persist an idempotency record for a cancelled request.
	if err := ctx.Err(); err != nil {
		return AppendResult{}, err
	}
	now := s.clock.Now()
	events := make([]domain.Event, len(inputs))
	for i, in := range inputs {
		if err := domain.ValidateEventInput(in); err != nil {
			return AppendResult{}, err
		}
		events[i] = domain.Event{ID: platform.NewID("evt"), LedgerID: ledger, EventType: in.EventType, Subject: in.Subject, OccurredAt: in.OccurredAt.UTC(), ReceivedAt: now, Payload: in.Payload, Metadata: in.Metadata}
	}
	written, err := s.store.Append(ctx, space, ledger, events)
	if err != nil {
		return AppendResult{}, err
	}
	// If the request was cancelled (by the client disconnecting or otherwise)
	// at or during the write, do not record an idempotency hit — a retried
	// request with the same key must be allowed to run again rather than being
	// served a stale result for a write the caller never saw acknowledged.
	if err := ctx.Err(); err != nil {
		return AppendResult{}, err
	}
	result := AppendResult{Events: written}
	last := written[len(written)-1]
	if s.checkpointInterval > 0 && last.Sequence%s.checkpointInterval == 0 {
		cp, e := s.CreateCheckpoint(ctx, space, ledger, last.Sequence)
		if e == nil {
			result.Checkpoint = &cp
		}
	}
	encoded, _ := json.Marshal(result)
	if err = s.store.PutIdempotency(ctx, space, "append:"+ledger, key, requestHash[:], 201, encoded, now.Add(s.idempotencyTTL)); err != nil {
		return AppendResult{}, err
	}
	return result, nil
}
func (s *Service) GetEvent(ctx context.Context, space, ledger, id string) (domain.Event, error) {
	return s.store.GetEvent(ctx, space, ledger, id)
}
func (s *Service) ListEvents(ctx context.Context, space, ledger string, after int64, limit int, typ string, from, to time.Time) ([]domain.Event, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	return s.store.ListEvents(ctx, space, ledger, after, limit, typ, from, to)
}
