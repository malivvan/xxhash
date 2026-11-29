package xxh3

import (
	"hash"
)

// Digest128 implements the hash.Hash interface.
// It will return hashes that are 128 bits.
type Digest128 struct {
	h Digest64
}

var (
	_ hash.Hash = (*Digest128)(nil)
)

// New128 returns a new 128 bit Digest128 that implements the hash.Hash interface.
func New128() *Digest128 {
	return &Digest128{}
}

// NewSeed128 returns a new Digest128 that implements the hash.Hash interface.
func NewSeed128(seed uint64) *Digest128 {
	var h Digest128
	h.Seed(seed)
	return &h
}

// Reset resets the Hash to its initial state.
func (h *Digest128) Reset() {
	h.h.Reset()
}

// Seed will reset the hash and set a new seed.
// This will change the original state used by Reset.
func (h *Digest128) Seed(seed uint64) {
	h.h.Seed(seed)
}

// BlockSize returns the hash's underlying block size.
// The Write method will accept any amount of data, but
// it may operate more efficiently if all writes are a
// multiple of the block size.
func (h *Digest128) BlockSize() int { return _stripe }

// Size returns the number of bytes Sum will return.
func (h *Digest128) Size() int { return 16 }

// Sum appends the current hash to b and returns the resulting slice.
// It does not change the underlying hash state.
func (h *Digest128) Sum(b []byte) []byte {
	sum := h.h.Sum128().Bytes()
	return append(b, sum[:]...)
}

// Write adds more data to the running hash.
// It never returns an error.
func (h *Digest128) Write(buf []byte) (int, error) {
	h.h.update(buf)
	return len(buf), nil
}

// WriteString adds more data to the running hash.
// It never returns an error.
func (h *Digest128) WriteString(buf string) (int, error) {
	h.h.updateString(buf)
	return len(buf), nil
}

// Sum128 returns the 128-bit hash of the written data.
func (h *Digest128) Sum128() Uint128 {
	return h.h.Sum128()
}
