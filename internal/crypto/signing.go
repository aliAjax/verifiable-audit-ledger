package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
)

type Signer struct {
	private ed25519.PrivateKey
	Public  ed25519.PublicKey
}

func LoadSigner(path string) (*Signer, error) {
	// No path configured: hand back a freshly generated in-memory signer so
	// the service can still operate without persistent key material.
	if path == "" {
		pub, priv, e := ed25519.GenerateKey(rand.Reader)
		if e != nil {
			return nil, e
		}
		return &Signer{priv, pub}, nil
	}
	b, e := os.ReadFile(path)
	switch {
	case e == nil:
		// Existing file: must hold a valid key. Never silently overwrite a
		// corrupt or truncated key — that would both hide a real misconfig
		// and rotate signing identity without operator action.
		if len(b) != ed25519.PrivateKeySize {
			return nil, fmt.Errorf("load signer: %s: want %d bytes, got %d", path, ed25519.PrivateKeySize, len(b))
		}
		return &Signer{ed25519.PrivateKey(b), ed25519.PrivateKey(b).Public().(ed25519.PublicKey)}, nil
	case os.IsNotExist(e):
		// First run: generate and persist a new key so subsequent boots reuse it.
		pub, priv, ge := ed25519.GenerateKey(rand.Reader)
		if ge != nil {
			return nil, ge
		}
		if ge = os.MkdirAll(dir(path), 0700); ge != nil {
			return nil, ge
		}
		if ge = os.WriteFile(path, priv, 0600); ge != nil {
			return nil, ge
		}
		return &Signer{priv, pub}, nil
	default:
		return nil, e
	}
}
func (s *Signer) Ready() bool {
	return s != nil && len(s.private) == ed25519.PrivateKeySize && len(s.Public) == ed25519.PublicKeySize
}
func dir(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			if i == 0 {
				return "/"
			}
			return path[:i]
		}
	}
	return "."
}
// Sign returns the Ed25519 signature of payload. A nil or uninitialized
// signer, or an empty payload, yields nil instead of dereferencing the
// (nil) private key — callers must treat a nil result as "not signed".
func (s *Signer) Sign(payload []byte) []byte {
	if s == nil || len(payload) == 0 {
		return nil
	}
	if !s.Ready() {
		return nil
	}
	return ed25519.Sign(s.private, payload)
}
func VerifySignature(public, sig, payload []byte) bool {
	if len(public) != ed25519.PublicKeySize || len(sig) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(public), payload, sig)
}
func Encode(b []byte) string { return base64.RawStdEncoding.EncodeToString(b) }
func Decode(s string) ([]byte, error) {
	b, e := base64.RawStdEncoding.DecodeString(s)
	if e != nil {
		return nil, fmt.Errorf("decode: %w", e)
	}
	return b, nil
}
