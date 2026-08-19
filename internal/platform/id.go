package platform

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

func NewID(prefix string) string {
	b := make([]byte, 10)
	_, _ = rand.Read(b)
	return prefix + "_" + time.Now().UTC().Format("20060102150405") + hex.EncodeToString(b)
}
