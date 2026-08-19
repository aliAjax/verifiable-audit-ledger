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
	if path == "" {
		return nil, nil
	}
	b, e := os.ReadFile(path)
	if e == nil && len(b) == ed25519.PrivateKeySize {
		return &Signer{ed25519.PrivateKey(b), ed25519.PrivateKey(b).Public().(ed25519.PublicKey)}, nil
	}
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		return nil, e
	}
	if e = os.MkdirAll(dir(path), 0700); e != nil {
		return nil, e
	}
	if e = os.WriteFile(path, priv, 0600); e != nil {
		return nil, e
	}
	return &Signer{priv, pub}, nil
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
func (s *Signer) Sign(payload []byte) []byte { return ed25519.Sign(s.private, payload) }
func VerifySignature(public, sig, payload []byte) bool {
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
