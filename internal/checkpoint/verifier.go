package checkpoint

import (
	"bytes"
	"fmt"
	"github.com/example/verifiable-audit-ledger/internal/crypto"
	"github.com/example/verifiable-audit-ledger/internal/domain"
)

func Verify(cp domain.Checkpoint) error {
	expected := crypto.CheckpointHash(cp.LedgerID, cp.StartSequence, cp.EndSequence, cp.RootHash, cp.PreviousHash)
	if !bytes.Equal(expected, cp.CheckpointHash) {
		return fmt.Errorf("checkpoint hash mismatch")
	}
	if !crypto.VerifySignature(cp.PublicKey, cp.Signature, cp.CheckpointHash) {
		return fmt.Errorf("checkpoint signature invalid")
	}
	return nil
}
func VerifyChain(items []domain.Checkpoint) error {
	var previous []byte
	var end int64
	for i, v := range items {
		if i > 0 && v.StartSequence != end+1 {
			return fmt.Errorf("checkpoint range gap")
		}
		if !bytes.Equal(v.PreviousHash, previous) {
			return fmt.Errorf("checkpoint link mismatch")
		}
		if e := Verify(v); e != nil {
			return e
		}
		previous = v.CheckpointHash
		end = v.EndSequence
	}
	return nil
}
