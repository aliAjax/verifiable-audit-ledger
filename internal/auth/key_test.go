package auth

import "testing"

func TestGenerateAndMatch(t *testing.T) {
	raw, digest, prefix, e := GenerateKey()
	if e != nil {
		t.Fatal(e)
	}
	if raw == "" || prefix == "" {
		t.Fatal("missing key material")
	}
	if !Match(raw, digest) {
		t.Fatal("generated key does not match")
	}
	if Match(raw+"x", digest) {
		t.Fatal("changed key matched")
	}
}
func TestBearer(t *testing.T) {
	v, e := ParseBearer("Bearer token")
	if e != nil || v != "token" {
		t.Fatalf("parse failed: %v", e)
	}
	if _, e = ParseBearer("Basic token"); e == nil {
		t.Fatal("accepted wrong scheme")
	}
}
