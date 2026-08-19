package application

import (
	"bytes"
	"context"
	"fmt"
	"github.com/example/verifiable-audit-ledger/internal/crypto"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/platform"
	"time"
)

func IntegrityLoadError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("load integrity range: %v", err)
}

func (s *Service) RunIntegrityScan(ctx context.Context, space, ledger string, start, end int64) (domain.IntegrityScan, error) {
	l, e := s.store.GetLedger(ctx, space, ledger)
	if e != nil {
		return domain.IntegrityScan{}, e
	}
	if start < 1 {
		start = 1
	}
	if end <= 0 {
		end = l.NextSequence - 1
	}
	scan := domain.IntegrityScan{ID: platform.NewID("scn"), LedgerID: ledger, StartSequence: start, EndSequence: end, Status: "running", Detail: "", CreatedAt: pointer(s.clock.Now())}
	scan, e = s.store.CreateScan(ctx, scan)
	if e != nil {
		return scan, e
	}
	events, e := LoadIntegrityRange(ctx, func(ctx context.Context) ([]domain.Event, error) {
		return s.store.EventRange(ctx, ledger, start, end)
	})
	detail := ""
	status := "passed"
	var prev []byte
	if start > 1 {
		before, e := s.store.EventRange(ctx, ledger, start-1, start-1)
		if e != nil || len(before) != 1 {
			detail = "cannot load preceding event"
		} else {
			prev = before[0].EventHash
		}
	}
	for _, v := range events {
		if !bytes.Equal(v.PreviousHash, prev) {
			detail = fmt.Sprintf("previous hash mismatch at %d", v.Sequence)
			break
		}
		h, er := crypto.EventHash(v.LedgerID, v.Sequence, v.EventType, v.Subject, v.OccurredAt, v.ReceivedAt, v.Payload, v.Metadata, v.PreviousHash)
		if er != nil || !bytes.Equal(h, v.EventHash) {
			detail = fmt.Sprintf("event hash mismatch at %d", v.Sequence)
			break
		}
		prev = v.EventHash
	}
	if detail == "" {
		checkpoints, checkpointErr := s.store.ListCheckpoints(ctx, space, ledger)
		if checkpointErr != nil {
			detail = "cannot load checkpoints: " + checkpointErr.Error()
		} else {
			var previousCheckpoint []byte
			for _, checkpoint := range checkpoints {
				checkpointEvents, rangeErr := s.store.EventRange(ctx, ledger, checkpoint.StartSequence, checkpoint.EndSequence)
				if rangeErr != nil || int64(len(checkpointEvents)) != checkpoint.EndSequence-checkpoint.StartSequence+1 {
					detail = fmt.Sprintf("checkpoint %s range unavailable", checkpoint.ID)
					break
				}
				leaves := make([][]byte, len(checkpointEvents))
				for index, event := range checkpointEvents {
					leaves[index] = event.EventHash
				}
				root := crypto.MerkleRoot(leaves)
				if !bytes.Equal(root, checkpoint.RootHash) || !bytes.Equal(previousCheckpoint, checkpoint.PreviousHash) {
					detail = fmt.Sprintf("checkpoint %s chain or root mismatch", checkpoint.ID)
					break
				}
				digest := crypto.CheckpointHash(ledger, checkpoint.StartSequence, checkpoint.EndSequence, root, checkpoint.PreviousHash)
				if !bytes.Equal(digest, checkpoint.CheckpointHash) || !crypto.VerifySignature(checkpoint.PublicKey, checkpoint.Signature, checkpoint.CheckpointHash) {
					detail = fmt.Sprintf("checkpoint %s hash or signature mismatch", checkpoint.ID)
					break
				}
				previousCheckpoint = checkpoint.CheckpointHash
			}
		}
	}
	if detail != "" {
		status = "failed"
		_ = s.store.SetReadOnly(ctx, ledger, true)
	}
	if e = s.store.CompleteScan(ctx, scan.ID, status, detail); e != nil {
		return scan, e
	}
	now := s.clock.Now()
	scan.Status = status
	scan.Detail = detail
	scan.CompletedAt = &now
	return scan, nil
}
func pointer(t time.Time) *time.Time { return &t }

func LoadIntegrityRange(ctx context.Context, load func(context.Context) ([]domain.Event, error)) ([]domain.Event, error) {
	events, err := load(ctx)
	if err != nil {
		return nil, IntegrityLoadError(err)
	}
	return events, nil
}
