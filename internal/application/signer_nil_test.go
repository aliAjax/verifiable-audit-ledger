package application

import (
	"bytes"
	ledgercrypto "github.com/example/verifiable-audit-ledger/internal/crypto"
	"testing"
)

func TestCheckpointSignerMissingDoesNotPanic(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("missing signer panicked: %v", recovered)
		}
	}()
	if _, err := SignCheckpoint(nil, []byte("checkpoint")); err == nil {
		t.Fatal("missing signer was accepted")
	}
}

func TestCheckpointSignerRejectsIncompleteKeyMaterial(t *testing.T) {
	for _, signer := range []*ledgercrypto.Signer{&ledgercrypto.Signer{}, nil} {
		if _, err := SignCheckpoint(signer, bytes.Repeat([]byte{1}, 32)); err == nil {
			t.Fatal("incomplete signer was accepted")
		}
	}
}
