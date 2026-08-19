package crypto

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

func appendBytes(dst []byte, v []byte) []byte {
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(v)))
	dst = append(dst, n[:]...)
	return append(dst, v...)
}
func appendString(dst []byte, v string) []byte { return appendBytes(dst, []byte(v)) }
func appendTime(dst []byte, v time.Time) []byte {
	return appendString(dst, v.UTC().Format(time.RFC3339Nano))
}
func CanonicalJSON(raw []byte) ([]byte, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("invalid json: %w", err)
	}
	return marshalCanonical(v)
}
func marshalCanonical(v any) ([]byte, error) {
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var b bytes.Buffer
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			kb, _ := json.Marshal(k)
			b.Write(kb)
			b.WriteByte(':')
			vb, e := marshalCanonical(x[k])
			if e != nil {
				return nil, e
			}
			b.Write(vb)
		}
		b.WriteByte('}')
		return b.Bytes(), nil
	case []any:
		var b bytes.Buffer
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			eb, er := marshalCanonical(e)
			if er != nil {
				return nil, er
			}
			b.Write(eb)
		}
		b.WriteByte(']')
		return b.Bytes(), nil
	default:
		return json.Marshal(x)
	}
}
func EventHash(ledgerID string, sequence int64, eventType, subject string, occurred, received time.Time, payload, metadata, previous []byte) ([]byte, error) {
	canon, err := CanonicalJSON(payload)
	if err != nil {
		return nil, err
	}
	var b []byte
	b = appendString(b, "VAL-LEDGER-EVENT-V1")
	b = appendString(b, ledgerID)
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(sequence))
	b = append(b, n[:]...)
	b = appendString(b, eventType)
	b = appendString(b, subject)
	b = appendTime(b, occurred)
	b = appendTime(b, received)
	b = appendBytes(b, canon)
	b = appendBytes(b, metadata)
	b = appendBytes(b, previous)
	h := sha256.Sum256(b)
	return h[:], nil
}
func CheckpointHash(ledgerID string, start, end int64, root, previous []byte) []byte {
	var b []byte
	b = appendString(b, "VAL-LEDGER-CHECKPOINT-V1")
	b = appendString(b, ledgerID)
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(start))
	b = append(b, n[:]...)
	binary.BigEndian.PutUint64(n[:], uint64(end))
	b = append(b, n[:]...)
	b = appendBytes(b, root)
	b = appendBytes(b, previous)
	h := sha256.Sum256(b)
	return h[:]
}
