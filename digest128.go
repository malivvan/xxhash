package xxh3

import (
	"encoding/binary"
	"hash"
)

// Hash128 implements the hash.Hash interface.
// It will return hashes that are 128 bits.
type Hash128 struct {
	h Hash64
}

var (
	_ hash.Hash = (*Hash128)(nil)
	_ Hash      = (*Hash128)(nil)
)

// New128 returns a new 128 bit Hash128 that implements the hash.Hash interface.
func New128() *Hash128 {
	return &Hash128{}
}

// NewSeed128 returns a new Hash128 that implements the hash.Hash interface.
func NewSeed128(seed uint64) *Hash128 {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], seed)
	var h Hash128
	h.Seed(b[:])
	return &h
}

// Reset resets the Hash to its initial state.
func (h *Hash128) Reset() {
	h.h.Reset()
}

// Seed will reset the hash and set a new seed.
// This will change the original state used by Reset.
//
// Seed expects b to hold exactly 8 bytes, the size of a uint64 seed, and
// decodes it as a big-endian value. It panics if len(b) != 8.
func (h *Hash128) Seed(b []byte) {
	h.h.Seed(b)
}

// BlockSize returns the hash's underlying block size.
// The Write method will accept any amount of data, but
// it may operate more efficiently if all writes are a
// multiple of the block size.
func (h *Hash128) BlockSize() int { return _stripe }

// Size returns the number of bytes Sum will return.
func (h *Hash128) Size() int { return 16 }

// Sum appends the current hash to b and returns the resulting slice.
// It does not change the underlying hash state.
func (h *Hash128) Sum(b []byte) []byte {
	sum := h.h.sum128().bytes()
	return append(b, sum[:]...)
}

// Write adds more data to the running hash.
// It never returns an error.
func (h *Hash128) Write(buf []byte) (int, error) {
	h.h.update(buf)
	return len(buf), nil
}
