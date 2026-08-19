package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
)

func GenerateKey() (string, []byte, string, error) {
	buf := make([]byte, 32)
	if _, e := rand.Read(buf); e != nil {
		return "", nil, "", e
	}
	raw := "val_" + base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	prefix := raw[:12]
	return raw, sum[:], prefix, nil
}
func Digest(raw string) []byte { sum := sha256.Sum256([]byte(raw)); return sum[:] }
func Match(raw string, digest []byte) bool {
	got := Digest(raw)
	return subtle.ConstantTimeCompare(got, digest) == 1
}
func ParseBearer(v string) (string, error) {
	parts := strings.Fields(v)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return "", fmt.Errorf("invalid bearer token")
	}
	return parts[1], nil
}
