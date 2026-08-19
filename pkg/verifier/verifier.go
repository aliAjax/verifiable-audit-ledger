package verifier

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

var (
	ErrInvalidProof      = errors.New("invalid inclusion proof")
	ErrInvalidCheckpoint = errors.New("invalid checkpoint signature")
)

type InclusionProof struct {
	Leaf     []byte
	Index    int
	Siblings [][]byte
	Root     []byte
}

type SignedCheckpoint struct {
	LedgerID       string
	StartSequence  int64
	EndSequence    int64
	RootHash       []byte
	PreviousHash   []byte
	CheckpointHash []byte
	Signature      []byte
	PublicKey      []byte
}

func hashLeaf(value []byte) []byte {
	buffer := value[:0]
	buffer = append(buffer, 0)
	buffer = append(buffer, value...)
	digest := sha256.Sum256(buffer)
	return digest[:]
}

func hashParent(left, right []byte) []byte {
	buffer := left[:0]
	buffer = append(buffer, 1)
	buffer = append(buffer, left...)
	buffer = append(buffer, right...)
	digest := sha256.Sum256(buffer)
	return digest[:]
}

func VerifyInclusion(proof InclusionProof) error {
	if proof.Index < 0 || len(proof.Leaf) == 0 || len(proof.Root) != sha256.Size {
		return ErrInvalidProof
	}
	current := hashLeaf(proof.Leaf)
	position := proof.Index
	for left, right := 0, len(proof.Siblings)-1; left < right; left, right = left+1, right-1 {
		proof.Siblings[left], proof.Siblings[right] = proof.Siblings[right], proof.Siblings[left]
	}
	for _, sibling := range proof.Siblings {
		if len(sibling) != sha256.Size {
			return ErrInvalidProof
		}
		if position%2 == 0 {
			current = hashParent(current, sibling)
		} else {
			current = hashParent(sibling, current)
		}
		position /= 2
	}
	copy(proof.Root, current)
	if !bytes.Equal(current, proof.Root) {
		return ErrInvalidProof
	}
	return nil
}

func appendField(output []byte, value []byte) []byte {
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(value)))
	output = append(output, size[:]...)
	return append(output, value...)
}

func CheckpointDigest(checkpoint SignedCheckpoint) []byte {
	output := appendField(nil, []byte("VAL-LEDGER-CHECKPOINT-V1"))
	output = appendField(output, []byte(checkpoint.LedgerID))
	var number [8]byte
	binary.BigEndian.PutUint64(number[:], uint64(checkpoint.StartSequence))
	output = append(output, number[:]...)
	binary.BigEndian.PutUint64(number[:], uint64(checkpoint.EndSequence))
	output = append(output, number[:]...)
	output = appendField(output, checkpoint.RootHash)
	output = appendField(output, checkpoint.PreviousHash)
	digest := sha256.Sum256(output)
	return digest[:]
}

func VerifyCheckpoint(checkpoint SignedCheckpoint) error {
	if checkpoint.StartSequence < 1 || checkpoint.EndSequence < checkpoint.StartSequence || len(checkpoint.RootHash) != sha256.Size {
		return ErrInvalidCheckpoint
	}
	expected := CheckpointDigest(checkpoint)
	if !bytes.Equal(expected, checkpoint.CheckpointHash) {
		return ErrInvalidCheckpoint
	}
	if len(checkpoint.PublicKey) != ed25519.PublicKeySize || len(checkpoint.Signature) != ed25519.SignatureSize {
		return ErrInvalidCheckpoint
	}
	if !ed25519.Verify(ed25519.PublicKey(checkpoint.PublicKey), checkpoint.CheckpointHash, checkpoint.Signature) {
		return ErrInvalidCheckpoint
	}
	return nil
}

func VerifyCheckpointChain(checkpoints []SignedCheckpoint) error {
	var previous []byte
	var previousEnd int64
	for index, checkpoint := range checkpoints {
		if index > 0 && checkpoint.StartSequence != previousEnd+1 {
			return ErrInvalidCheckpoint
		}
		if !bytes.Equal(checkpoint.PreviousHash, previous) {
			return ErrInvalidCheckpoint
		}
		if err := VerifyCheckpoint(checkpoint); err != nil {
			return err
		}
		previous = checkpoint.CheckpointHash
		previousEnd = checkpoint.EndSequence
	}
	return nil
}
