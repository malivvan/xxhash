package xxhash

// XXH32 is derived from github.com/harsh16coder/xxhash, which is licensed
// under the MIT License. See LICENSE.xxhash32.

import (
	"encoding/binary"
	"hash"
	"math/bits"
)

// Hash32 implements hash.Hash and computes the XXH32 checksum.
type Hash32 struct {
	v1, v2, v3, v4 uint32
	total          uint64
	mem            [16]byte
	n              int
	seed           uint32
	initialized    bool
}

var (
	_ hash.Hash = (*Hash32)(nil)
	_ Hash      = (*Hash32)(nil)
)

// New32 returns a new Hash32 that implements the hash.Hash interface with a
// zero seed.
func New32() *Hash32 {
	var h Hash32
	h.Reset()
	return &h
}

// NewSeed32 returns a new Hash32 that implements the hash.Hash interface.
// b must hold exactly 4 bytes, the size of a uint32 seed, and is decoded as a
// big-endian value. NewSeed32 panics if len(b) != 4.
func NewSeed32(b []byte) *Hash32 {
	var h Hash32
	h.Seed(b)
	return &h
}

// Reset resets the hash to its initial state, keeping the configured seed.
func (h *Hash32) Reset() {
	h.reset(h.seed)
}

func (h *Hash32) reset(seed uint32) {
	h.v1 = seed + prime32_1 + prime32_2
	h.v2 = seed + prime32_2
	h.v3 = seed
	h.v4 = seed - prime32_1
	h.total = 0
	h.n = 0
	h.seed = seed
	h.initialized = true
}

// Seed will reset the hash and set a new seed.
// This will change the original state used by Reset.
//
// Seed expects b to hold exactly 4 bytes, the size of a uint32 seed, and
// decodes it as a big-endian value. It panics if len(b) != 4.
func (h *Hash32) Seed(b []byte) {
	if len(b) != 4 {
		panic("xxhash: Hash32.Seed requires a 4-byte seed")
	}
	h.reset(binary.BigEndian.Uint32(b))
}

// Size returns the number of bytes Sum will return.
func (h *Hash32) Size() int { return 4 }

// BlockSize returns the hash's underlying block size.
func (h *Hash32) BlockSize() int { return 16 }

// Write adds more data to the running hash.
// It never returns an error.
func (h *Hash32) Write(b []byte) (n int, err error) {
	if !h.initialized {
		h.Reset()
	}

	n = len(b)
	h.total += uint64(n)

	memleft := h.mem[h.n:]
	if h.n+n < 16 {
		copy(memleft, b)
		h.n += n
		return
	}

	if h.n > 0 {
		c := copy(memleft, b)
		h.v1 = round32(h.v1, binary.LittleEndian.Uint32(h.mem[0:4]))
		h.v2 = round32(h.v2, binary.LittleEndian.Uint32(h.mem[4:8]))
		h.v3 = round32(h.v3, binary.LittleEndian.Uint32(h.mem[8:12]))
		h.v4 = round32(h.v4, binary.LittleEndian.Uint32(h.mem[12:16]))
		b = b[c:]
		h.n = 0
	}

	if len(b) >= 16 {
		nw := writeBlocks32(h, b)
		b = b[nw:]
	}

	copy(h.mem[:], b)
	h.n = len(b)

	return
}

// Sum appends the current hash to b and returns the resulting slice.
// It does not change the underlying hash state.
func (h *Hash32) Sum(b []byte) []byte {
	s := h.sum32()
	var a [4]byte
	binary.BigEndian.PutUint32(a[:], s)
	return append(b, a[:]...)
}

func (h *Hash32) sum32() uint32 {
	if !h.initialized {
		h.Reset()
	}

	var x uint32
	if h.total >= 16 {
		x = rol32_1(h.v1) + rol32_7(h.v2) + rol32_12(h.v3) + rol32_18(h.v4)
	} else {
		x = h.v3 + prime32_5
	}

	x += uint32(h.total)

	b := h.mem[:h.n]
	for ; len(b) >= 4; b = b[4:] {
		x += binary.LittleEndian.Uint32(b[:4]) * prime32_3
		x = rol32_17(x) * prime32_4
	}
	for ; len(b) > 0; b = b[1:] {
		x += uint32(b[0]) * prime32_5
		x = rol32_11(x) * prime32_1
	}

	x ^= x >> 15
	x *= prime32_2
	x ^= x >> 13
	x *= prime32_3
	x ^= x >> 16

	return x
}

func round32(acc, input uint32) uint32 {
	acc += input * prime32_2
	acc = rol32_13(acc)
	acc *= prime32_1
	return acc
}

func rol32_1(x uint32) uint32  { return bits.RotateLeft32(x, 1) }
func rol32_7(x uint32) uint32  { return bits.RotateLeft32(x, 7) }
func rol32_11(x uint32) uint32 { return bits.RotateLeft32(x, 11) }
func rol32_12(x uint32) uint32 { return bits.RotateLeft32(x, 12) }
func rol32_13(x uint32) uint32 { return bits.RotateLeft32(x, 13) }
func rol32_17(x uint32) uint32 { return bits.RotateLeft32(x, 17) }
func rol32_18(x uint32) uint32 { return bits.RotateLeft32(x, 18) }

// Sum32 returns the XXH32 digest of the concatenated values. Each value must
// be a string or []byte. It panics when no values are supplied.
func Sum32(vs ...any) []byte {
	d := New32()
	writeValues(d, vs...)
	return ensureNonZero(d.Sum(nil))
}

// SumSeed32 returns the seeded XXH32 digest of the concatenated values. The
// seed must be exactly 4 bytes and must not be all zero. It panics when no
// values are supplied or the seed is invalid.
func SumSeed32(b []byte, vs ...any) []byte {
	checkSumSeed(b, 4)
	d := NewSeed32(b)
	writeValues(d, vs...)
	return ensureNonZero(d.Sum(nil))
}
