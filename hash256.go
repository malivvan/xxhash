package xxhash

// HighwayHash-256 is derived from github.com/minio/highwayhash, which is
// licensed under the Apache License 2.0. See LICENSE.highwayhash.

import (
	"encoding/binary"
	"hash"
)

const hash256Size = 32

// Hash256 implements hash.Hash and computes the HighwayHash-256 checksum.
// The key is 32 bytes; a zero-valued Hash256 uses an all-zero key.
type Hash256 struct {
	state [16]uint64 // v0 | v1 | mul0 | mul1

	key, buffer [hash256Size]byte
	offset      int

	initialized bool
}

var (
	_ hash.Hash = (*Hash256)(nil)
	_ Hash      = (*Hash256)(nil)
)

// New256 returns a new Hash256 that implements the hash.Hash interface with an
// all-zero key.
func New256() *Hash256 {
	var h Hash256
	h.Reset()
	return &h
}

// NewSeed256 returns a new Hash256 that implements the hash.Hash interface.
// b must hold exactly 32 bytes, the size of a HighwayHash key, and is used
// directly as the key. NewSeed256 panics if len(b) != 32.
func NewSeed256(b []byte) *Hash256 {
	var h Hash256
	h.Seed(b)
	return &h
}

// Reset resets the hash to its initial state, keeping the configured key.
func (h *Hash256) Reset() {
	highwayInitialize(&h.state, h.key[:])
	h.offset = 0
	h.initialized = true
}

// Seed will reset the hash and set a new key.
// This will change the original state used by Reset.
//
// Seed expects b to hold exactly 32 bytes, the size of a HighwayHash key, and
// uses them directly as the key. It panics if len(b) != 32.
func (h *Hash256) Seed(b []byte) {
	if len(b) != hash256Size {
		panic("xxhash: Hash256.Seed requires a 32-byte key")
	}
	copy(h.key[:], b)
	h.Reset()
}

// Size returns the number of bytes Sum will return.
func (h *Hash256) Size() int { return hash256Size }

// BlockSize returns the hash's underlying block size.
func (h *Hash256) BlockSize() int { return hash256Size }

// Write adds more data to the running hash.
// It never returns an error.
func (h *Hash256) Write(p []byte) (n int, err error) {
	if !h.initialized {
		h.Reset()
	}

	n = len(p)
	if h.offset > 0 {
		remaining := hash256Size - h.offset
		if n < remaining {
			h.offset += copy(h.buffer[h.offset:], p)
			return
		}
		copy(h.buffer[h.offset:], p[:remaining])
		highwayUpdate(&h.state, h.buffer[:])
		p = p[remaining:]
		h.offset = 0
	}
	if nn := len(p) & (^(hash256Size - 1)); nn > 0 {
		highwayUpdate(&h.state, p[:nn])
		p = p[nn:]
	}
	if len(p) > 0 {
		h.offset = copy(h.buffer[h.offset:], p)
	}
	return
}

// Sum appends the current hash to b and returns the resulting slice.
// It does not change the underlying hash state.
func (h *Hash256) Sum(b []byte) []byte {
	if !h.initialized {
		h.Reset()
	}

	state := h.state
	if h.offset > 0 {
		hashBuffer(&state, &h.buffer, h.offset)
	}
	var sum [hash256Size]byte
	highwayFinalize(sum[:], &state)
	return append(b, sum[:]...)
}

func hashBuffer(state *[16]uint64, buffer *[hash256Size]byte, offset int) {
	var block [hash256Size]byte
	mod32 := (uint64(offset) << 32) + uint64(offset)
	for i := range state[:4] {
		state[i] += mod32
	}
	for i := range state[4:8] {
		t0 := uint32(state[i+4])
		t0 = (t0 << uint(offset)) | (t0 >> uint(32-offset))

		t1 := uint32(state[i+4] >> 32)
		t1 = (t1 << uint(offset)) | (t1 >> uint(32-offset))

		state[i+4] = (uint64(t1) << 32) | uint64(t0)
	}

	mod4 := offset & 3
	remain := offset - mod4

	copy(block[:], buffer[:remain])
	if offset >= 16 {
		copy(block[28:], buffer[offset-4:])
	} else if mod4 != 0 {
		last := uint32(buffer[remain])
		last += uint32(buffer[remain+mod4>>1]) << 8
		last += uint32(buffer[offset-1]) << 16
		binary.LittleEndian.PutUint32(block[16:], last)
	}
	highwayUpdate(state, block[:])
}

// Sum256 returns the HighwayHash-256 digest of the concatenated values. Each
// value must be a string or []byte. It panics when no values are supplied.
func Sum256(vs ...any) []byte {
	d := New256()
	writeValues(d, vs...)
	return ensureNonZero(d.Sum(nil))
}

// SumSeed256 returns the keyed HighwayHash-256 digest of the concatenated
// values. The key must be exactly 32 bytes and must not be all zero. It panics
// when no values are supplied or the key is invalid.
func SumSeed256(b []byte, vs ...any) []byte {
	checkSumSeed(b, hash256Size)
	d := NewSeed256(b)
	writeValues(d, vs...)
	return ensureNonZero(d.Sum(nil))
}
