package proofecho

import (
	"bytes"
	ledgercrypto "github.com/example/verifiable-audit-ledger/internal/crypto"
	"github.com/example/verifiable-audit-ledger/pkg/verifier"
	"testing"
)

func clone(values [][]byte) [][]byte {
	out := make([][]byte, len(values))
	for i := range values {
		out[i] = append([]byte(nil), values[i]...)
	}
	return out
}

func TestProofBytesHoldStill(t *testing.T) {
	leaves := [][]byte{[]byte("a"), []byte("b"), []byte("c"), []byte("d")}
	before := clone(leaves)
	siblings, root, err := ledgercrypto.BuildProof(leaves, 1)
	if err != nil {
		t.Fatal(err)
	}
	for i := range leaves {
		if !bytes.Equal(leaves[i], before[i]) {
			t.Fatalf("leaf %d changed", i)
		}
	}
	proof := verifier.InclusionProof{Leaf: append(make([]byte, 0, 32), before[1]...), Index: 1, Siblings: clone(siblings), Root: append([]byte(nil), root...)}
	pathBefore, rootBefore := clone(proof.Siblings), append([]byte(nil), proof.Root...)
	if err = verifier.VerifyInclusion(proof); err != nil {
		t.Fatal(err)
	}
	for i := range proof.Siblings {
		if !bytes.Equal(proof.Siblings[i], pathBefore[i]) {
			t.Fatalf("path %d changed", i)
		}
	}
	if !bytes.Equal(proof.Root, rootBefore) {
		t.Fatal("root changed")
	}
}
