package crypto

import (
	"bytes"
	"testing"
	"time"
)

func TestCanonicalJSONStable(t *testing.T) {
	a := []byte(`{"b":2,"a":{"d":4,"c":3}}`)
	b := []byte(`{ "a": {"c":3,"d":4}, "b":2}`)
	ca, e := CanonicalJSON(a)
	if e != nil {
		t.Fatal(e)
	}
	cb, e := CanonicalJSON(b)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(ca, cb) {
		t.Fatalf("canonical representations differ: %s %s", ca, cb)
	}
}
func TestEventHashStable(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 6, time.FixedZone("x", 3600))
	received := at.Add(time.Second)
	a, e := EventHash("ledger", 1, "login", "user-1", at, received, []byte(`{"b":2,"a":1}`), nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	b, e := EventHash("ledger", 1, "login", "user-1", at.UTC(), received.UTC(), []byte(`{"a":1,"b":2}`), nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("event hash is not stable")
	}
}
func TestMerkleProofAllLeaves(t *testing.T) {
	for n := 1; n <= 17; n++ {
		leaves := make([][]byte, n)
		for i := range leaves {
			leaves[i] = []byte{byte(i)}
		}
		root := MerkleRoot(leaves)
		for i := range leaves {
			siblings, proofRoot, e := BuildProof(leaves, i)
			if e != nil {
				t.Fatal(e)
			}
			if !bytes.Equal(root, proofRoot) || !VerifyProof(leaves[i], i, siblings, root) {
				t.Fatalf("proof failed n=%d i=%d", n, i)
			}
		}
	}
}
func TestMerkleEmptyAndBounds(t *testing.T) {
	if MerkleRoot(nil) != nil {
		t.Fatal("empty root must be nil")
	}
	if _, _, e := BuildProof(nil, 0); e == nil {
		t.Fatal("expected bounds error")
	}
	if VerifyProof(nil, 0, nil, nil) {
		t.Fatal("nil proof verified")
	}
}
func TestSigning(t *testing.T) {
	s, e := LoadSigner("")
	if e != nil {
		t.Fatal(e)
	}
	payload := []byte("checkpoint")
	signature := s.Sign(payload)
	if !VerifySignature(s.Public, signature, payload) {
		t.Fatal("valid signature rejected")
	}
	payload[0] ^= 1
	if VerifySignature(s.Public, signature, payload) {
		t.Fatal("tampered payload accepted")
	}
}
