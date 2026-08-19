package verifier

import (
	"crypto/ed25519"
	"crypto/rand"
	ledgercrypto "github.com/example/verifiable-audit-ledger/internal/crypto"
	"testing"
)

func TestVerifyInclusion(t *testing.T) {
	leaves := [][]byte{[]byte("a"), []byte("b"), []byte("c")}
	siblings, root, e := ledgercrypto.BuildProof(leaves, 2)
	if e != nil {
		t.Fatal(e)
	}
	proof := InclusionProof{Leaf: leaves[2], Index: 2, Siblings: siblings, Root: root}
	if e = VerifyInclusion(proof); e != nil {
		t.Fatal(e)
	}
	proof.Leaf = []byte("changed")
	if e = VerifyInclusion(proof); e == nil {
		t.Fatal("tampered leaf accepted")
	}
}
func TestVerifyCheckpoint(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	checkpoint := SignedCheckpoint{LedgerID: "ledger", StartSequence: 1, EndSequence: 3, RootHash: make([]byte, 32), PublicKey: pub}
	checkpoint.CheckpointHash = CheckpointDigest(checkpoint)
	checkpoint.Signature = ed25519.Sign(priv, checkpoint.CheckpointHash)
	if e := VerifyCheckpoint(checkpoint); e != nil {
		t.Fatal(e)
	}
	checkpoint.EndSequence = 4
	if e := VerifyCheckpoint(checkpoint); e == nil {
		t.Fatal("modified range accepted")
	}
}
