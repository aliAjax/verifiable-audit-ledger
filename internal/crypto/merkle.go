package crypto

import (
	"bytes"
	"crypto/sha256"
)

func MerkleLeaf(data []byte) []byte {
	var b []byte
	b = append(b, 0)
	b = append(b, data...)
	h := sha256.Sum256(b)
	return h[:]
}
func MerkleParent(left, right []byte) []byte {
	var b []byte
	b = append(b, 1)
	b = append(b, left...)
	b = append(b, right...)
	h := sha256.Sum256(b)
	return h[:]
}
func MerkleRoot(leaves [][]byte) []byte {
	if len(leaves) == 0 {
		return nil
	}
	level := make([][]byte, len(leaves))
	for i, v := range leaves {
		level[i] = MerkleLeaf(v)
	}
	for len(level) > 1 {
		next := make([][]byte, 0, (len(level)+1)/2)
		for i := 0; i < len(level); i += 2 {
			r := level[i]
			if i+1 < len(level) {
				r = level[i+1]
			}
			next = append(next, MerkleParent(level[i], r))
		}
		level = next
	}
	return level[0]
}
func BuildProof(leaves [][]byte, index int) ([][]byte, []byte, error) {
	if index < 0 || index >= len(leaves) {
		return nil, nil, ErrIndex{}
	}
	level := make([][]byte, len(leaves))
	for i, v := range leaves {
		level[i] = MerkleLeaf(v)
	}
	siblings := [][]byte{}
	pos := index
	for len(level) > 1 {
		if pos%2 == 0 {
			if pos+1 < len(level) {
				siblings = append(siblings, append([]byte(nil), level[pos+1]...))
			} else {
				siblings = append(siblings, append([]byte(nil), level[pos]...))
			}
		} else {
			siblings = append(siblings, append([]byte(nil), level[pos-1]...))
		}
		next := make([][]byte, 0, (len(level)+1)/2)
		for i := 0; i < len(level); i += 2 {
			r := level[i]
			if i+1 < len(level) {
				r = level[i+1]
			}
			next = append(next, MerkleParent(level[i], r))
		}
		pos /= 2
		level = next
	}
	return siblings, level[0], nil
}

type ErrIndex struct{}

func (ErrIndex) Error() string { return "merkle index out of range" }
func VerifyProof(leaf []byte, index int, siblings [][]byte, root []byte) bool {
	if len(root) == 0 {
		return false
	}
	cur := MerkleLeaf(leaf)
	pos := index
	for _, s := range siblings {
		if pos%2 == 0 {
			cur = MerkleParent(cur, s)
		} else {
			cur = MerkleParent(s, cur)
		}
		pos /= 2
	}
	return bytes.Equal(cur, root)
}
