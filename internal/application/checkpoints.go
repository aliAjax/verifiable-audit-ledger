package application

import (
	"context"
	"errors"
	"fmt"
	"github.com/example/verifiable-audit-ledger/internal/crypto"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/platform"
)

var errSignerUnavailable = errors.New("checkpoint signer unavailable")

func SignCheckpoint(signer *crypto.Signer, hash []byte) ([]byte, error) {
	if len(hash) == 0 {
		return nil, fmt.Errorf("%w: checkpoint hash is empty", domain.ErrInvalid)
	}
	if signer != nil && signer.Ready() {
		return signer.Sign(hash), nil
	}
	return nil, errSignerUnavailable
}

func (s *Service) CreateCheckpoint(ctx context.Context, space, ledger string, end int64) (domain.Checkpoint, error) {
	if _, e := s.store.GetLedger(ctx, space, ledger); e != nil {
		return domain.Checkpoint{}, e
	}
	start := int64(1)
	var previous []byte
	if latest, e := s.store.LatestCheckpoint(ctx, ledger); e == nil {
		start = latest.EndSequence + 1
		previous = latest.CheckpointHash
	} else if e != domain.ErrNotFound {
		return domain.Checkpoint{}, e
	}
	if end < start {
		return domain.Checkpoint{}, fmt.Errorf("%w: checkpoint range is empty", domain.ErrInvalid)
	}
	events, e := s.store.EventRange(ctx, ledger, start, end)
	if e != nil {
		return domain.Checkpoint{}, e
	}
	if int64(len(events)) != end-start+1 {
		return domain.Checkpoint{}, fmt.Errorf("%w: incomplete event range", domain.ErrInvalid)
	}
	leaves := make([][]byte, len(events))
	for i, v := range events {
		leaves[i] = v.EventHash
	}
	root := crypto.MerkleRoot(leaves)
	hash := crypto.CheckpointHash(ledger, start, end, root, previous)
	signature, signErr := SignCheckpoint(s.signer, hash)
	if signErr != nil {
		return domain.Checkpoint{}, signErr
	}
	cp := domain.Checkpoint{ID: platform.NewID("chk"), LedgerID: ledger, StartSequence: start, EndSequence: end, RootHash: root, PreviousHash: previous, CheckpointHash: hash, Signature: signature, PublicKey: append([]byte(nil), s.signer.Public...), CreatedAt: s.clock.Now()}
	return s.store.CreateCheckpoint(ctx, cp)
}
func (s *Service) GetCheckpoint(ctx context.Context, space, ledger, id string) (domain.Checkpoint, error) {
	return s.store.GetCheckpoint(ctx, space, ledger, id)
}
func (s *Service) ListCheckpoints(ctx context.Context, space, ledger string) ([]domain.Checkpoint, error) {
	return s.store.ListCheckpoints(ctx, space, ledger)
}

type ProofResult struct {
	EventID      string   `json:"event_id"`
	Sequence     int64    `json:"sequence"`
	CheckpointID string   `json:"checkpoint_id"`
	Leaf         []byte   `json:"leaf"`
	Index        int      `json:"index"`
	Siblings     [][]byte `json:"siblings"`
	Root         []byte   `json:"root"`
	Signature    []byte   `json:"signature"`
	PublicKey    []byte   `json:"public_key"`
}

func (s *Service) Proof(ctx context.Context, space, ledger, eventID, checkpointID string) (ProofResult, error) {
	evt, e := s.store.GetEvent(ctx, space, ledger, eventID)
	if e != nil {
		return ProofResult{}, e
	}
	cp, e := s.store.GetCheckpoint(ctx, space, ledger, checkpointID)
	if e != nil {
		return ProofResult{}, e
	}
	if evt.Sequence < cp.StartSequence || evt.Sequence > cp.EndSequence {
		return ProofResult{}, fmt.Errorf("%w: event outside checkpoint", domain.ErrInvalid)
	}
	events, e := s.store.EventRange(ctx, ledger, cp.StartSequence, cp.EndSequence)
	if e != nil {
		return ProofResult{}, e
	}
	leaves := make([][]byte, len(events))
	for i, v := range events {
		leaves[i] = v.EventHash
	}
	index := int(evt.Sequence - cp.StartSequence)
	siblings, root, e := crypto.BuildProof(leaves, index)
	if e != nil {
		return ProofResult{}, e
	}
	return ProofResult{EventID: evt.ID, Sequence: evt.Sequence, CheckpointID: cp.ID, Leaf: evt.EventHash, Index: index, Siblings: siblings, Root: root, Signature: cp.Signature, PublicKey: cp.PublicKey}, nil
}
func VerifyProof(p ProofResult) bool { return crypto.VerifyProof(p.Leaf, p.Index, p.Siblings, p.Root) }
func VerifyCheckpoint(c domain.Checkpoint) bool {
	return crypto.VerifySignature(c.PublicKey, c.Signature, c.CheckpointHash)
}
