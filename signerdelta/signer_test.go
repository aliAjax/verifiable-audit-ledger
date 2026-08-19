package signerdelta

import (
	"bytes"
	"github.com/example/verifiable-audit-ledger/internal/application"
	ledgercrypto "github.com/example/verifiable-audit-ledger/internal/crypto"
	"os"
	"path/filepath"
	"testing"
)

func TestSignerAbsenceAndInvalidMaterialAreSafe(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("panic: %v", recovered)
		}
	}()
	payload := bytes.Repeat([]byte{1}, 32)
	for _, signer := range []*ledgercrypto.Signer{nil, &ledgercrypto.Signer{}} {
		if _, err := application.SignCheckpoint(signer, payload); err == nil {
			t.Fatal("invalid signer accepted")
		}
	}
	if signature := (&ledgercrypto.Signer{}).Sign(payload); signature != nil {
		t.Fatal("empty signer returned a signature")
	}
	if ledgercrypto.VerifySignature(nil, nil, payload) {
		t.Fatal("invalid public material verified")
	}
	signer, err := ledgercrypto.LoadSigner("")
	if err != nil || signer == nil || !signer.Ready() {
		t.Fatalf("default signer not ready: signer=%v err=%v", signer, err)
	}
	signature, err := application.SignCheckpoint(signer, payload)
	if err != nil || !ledgercrypto.VerifySignature(signer.Public, signature, payload) {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if signature, err := application.SignCheckpoint(signer, nil); err == nil || signature != nil {
		t.Fatalf("empty checkpoint hash accepted: signature=%x err=%v", signature, err)
	}
	corruptPath := filepath.Join(t.TempDir(), "signing.key")
	if err := os.WriteFile(corruptPath, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if signer, err := ledgercrypto.LoadSigner(corruptPath); err == nil || signer != nil {
		t.Fatalf("corrupt key replaced: signer=%v err=%v", signer, err)
	}
}
