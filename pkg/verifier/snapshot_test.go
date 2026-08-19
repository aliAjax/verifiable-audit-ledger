package verifier

import (
	"bytes"
	ledgercrypto "github.com/example/verifiable-audit-ledger/internal/crypto"
	"testing"
)

func cloneByteSlices(values [][]byte) [][]byte {
	out := make([][]byte, len(values))
	for i := range values {
		out[i] = append([]byte(nil), values[i]...)
	}
	return out
}

func assertByteSlicesEqual(t *testing.T, want, got [][]byte) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("slice length changed: want %d got %d", len(want), len(got))
	}
	for i := range want {
		if !bytes.Equal(want[i], got[i]) {
			t.Fatalf("element %d changed: want %x got %x", i, want[i], got[i])
		}
	}
}

func TestMerkleOperationsPreserveCallerSnapshots(t *testing.T) {
	t.Run("root leaves input untouched", func(t *testing.T) {
		leaves := [][]byte{[]byte("alpha"), []byte("beta"), []byte("gamma")}
		before := cloneByteSlices(leaves)
		_ = ledgercrypto.MerkleRoot(leaves)
		assertByteSlicesEqual(t, before, leaves)
	})

	t.Run("proof builder leaves input untouched", func(t *testing.T) {
		leaves := [][]byte{[]byte("alpha"), []byte("beta"), []byte("gamma"), []byte("delta")}
		before := cloneByteSlices(leaves)
		if _, _, err := ledgercrypto.BuildProof(leaves, 2); err != nil {
			t.Fatal(err)
		}
		assertByteSlicesEqual(t, before, leaves)
	})

	t.Run("verifier leaves leaf and path untouched", func(t *testing.T) {
		leaves := [][]byte{[]byte("alpha"), []byte("beta"), []byte("gamma"), []byte("delta")}
		siblings, root, err := ledgercrypto.BuildProof(cloneByteSlices(leaves), 1)
		if err != nil {
			t.Fatal(err)
		}
		proof := InclusionProof{Leaf: append(make([]byte, 0, 32), leaves[1]...), Index: 1, Siblings: cloneByteSlices(siblings), Root: append([]byte(nil), root...)}
		leafBefore := append([]byte(nil), proof.Leaf...)
		pathBefore := cloneByteSlices(proof.Siblings)
		rootBefore := append([]byte(nil), proof.Root...)
		if err = VerifyInclusion(proof); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(leafBefore, proof.Leaf) {
			t.Fatalf("leaf changed: want %x got %x", leafBefore, proof.Leaf)
		}
		assertByteSlicesEqual(t, pathBefore, proof.Siblings)
		if !bytes.Equal(rootBefore, proof.Root) {
			t.Fatalf("root changed: want %x got %x", rootBefore, proof.Root)
		}
	})
}
