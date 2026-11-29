package xxhash

import (
	"encoding/binary"
	"hash"
	"math/bits"
	"unsafe"
)

func hashAny(s str) (acc u64) {
	p, l := s.p, s.l

	switch {
	case l <= 16:
		switch {
		case l > 8: // 9-16
			inputlo := readU64(p, 0) ^ (key64_024 ^ key64_032)
			inputhi := readU64(p, ui(l)-8) ^ (key64_040 ^ key64_048)
			folded := mulFold64(inputlo, inputhi)
			return xxh3Avalanche(u64(l) + bits.ReverseBytes64(inputlo) + inputhi + folded)

		case l > 3: // 4-8
			input1 := readU32(p, 0)
			input2 := readU32(p, ui(l)-4)
			input64 := u64(input2) + u64(input1)<<32
			keyed := input64 ^ (key64_008 ^ key64_016)
			return rrmxmx(keyed, u64(l))

		case l == 3: // 3
			c12 := u64(readU16(p, 0))
			c3 := u64(readU8(p, 2))
			acc = c12<<16 + c3 + 3<<8

		case l > 1: // 2
			c12 := u64(readU16(p, 0))
			acc = c12*(1<<24+1)>>8 + 2<<8

		case l == 1: // 1
			c1 := u64(readU8(p, 0))
			acc = c1*(1<<24+1<<16+1) + 1<<8

		default: // 0
			return 0x2d06800538d394c2 // xxh_avalanche(key64_056 ^ key64_064)
		}

		acc ^= u64(key32_000 ^ key32_004)
		return xxhAvalancheSmall(acc)

	case l <= 128:
		acc = u64(l) * prime64_1

		if l > 32 {
			if l > 64 {
				if l > 96 {
					acc += mulFold64(readU64(p, 6*8)^key64_096, readU64(p, 7*8)^key64_104)
					acc += mulFold64(readU64(p, ui(l)-8*8)^key64_112, readU64(p, ui(l)-7*8)^key64_120)
				} // 96
				acc += mulFold64(readU64(p, 4*8)^key64_064, readU64(p, 5*8)^key64_072)
				acc += mulFold64(readU64(p, ui(l)-6*8)^key64_080, readU64(p, ui(l)-5*8)^key64_088)
			} // 64
			acc += mulFold64(readU64(p, 2*8)^key64_032, readU64(p, 3*8)^key64_040)
			acc += mulFold64(readU64(p, ui(l)-4*8)^key64_048, readU64(p, ui(l)-3*8)^key64_056)
		} // 32
		acc += mulFold64(readU64(p, 0*8)^key64_000, readU64(p, 1*8)^key64_008)
		acc += mulFold64(readU64(p, ui(l)-2*8)^key64_016, readU64(p, ui(l)-1*8)^key64_024)

		return xxh3Avalanche(acc)

	case l <= 240:
		acc = u64(l) * prime64_1

		acc += mulFold64(readU64(p, 0*16+0)^key64_000, readU64(p, 0*16+8)^key64_008)
		acc += mulFold64(readU64(p, 1*16+0)^key64_016, readU64(p, 1*16+8)^key64_024)
		acc += mulFold64(readU64(p, 2*16+0)^key64_032, readU64(p, 2*16+8)^key64_040)
		acc += mulFold64(readU64(p, 3*16+0)^key64_048, readU64(p, 3*16+8)^key64_056)
		acc += mulFold64(readU64(p, 4*16+0)^key64_064, readU64(p, 4*16+8)^key64_072)
		acc += mulFold64(readU64(p, 5*16+0)^key64_080, readU64(p, 5*16+8)^key64_088)
		acc += mulFold64(readU64(p, 6*16+0)^key64_096, readU64(p, 6*16+8)^key64_104)
		acc += mulFold64(readU64(p, 7*16+0)^key64_112, readU64(p, 7*16+8)^key64_120)

		// avalanche
		acc = xxh3Avalanche(acc)

		// trailing groups after 128
		top := ui(l) &^ 15
		for i := ui(8 * 16); i < top; i += 16 {
			acc += mulFold64(readU64(p, i+0)^readU64(key, i-125), readU64(p, i+8)^readU64(key, i-117))
		}

		// last 16 bytes
		acc += mulFold64(readU64(p, ui(l)-16)^key64_119, readU64(p, ui(l)-8)^key64_127)

		return xxh3Avalanche(acc)

	default:
		acc = u64(l) * prime64_1

		accs := [8]u64{
			prime32_3, prime64_1, prime64_2, prime64_3,
			prime64_4, prime32_2, prime64_5, prime32_1,
		}

		if hasAVX512 && l >= avx512Switch {
			accumAVX512(&accs, p, key, u64(l))
		} else if hasAVX2 {
			accumAVX2(&accs, p, key, u64(l))
		} else if hasSSE2 {
			accumSSE(&accs, p, key, u64(l))
		} else if hasNEON {
			accumNEON(&accs, p, key, u64(l))
		} else {
			accumScalar(&accs, p, key, u64(l))
		}

		// merge accs
		acc += mulFold64(accs[0]^key64_011, accs[1]^key64_019)
		acc += mulFold64(accs[2]^key64_027, accs[3]^key64_035)
		acc += mulFold64(accs[4]^key64_043, accs[5]^key64_051)
		acc += mulFold64(accs[6]^key64_059, accs[7]^key64_067)

		return xxh3Avalanche(acc)
	}
}

// Hash64 implements the hash.Hash interface.
type Hash64 struct {
	acc  [8]u64
	blk  u64
	len  u64
	key  ptr
	buf  [_block + _stripe]byte
	seed u64
}

var (
	_ hash.Hash = (*Hash64)(nil)
	_ Hash      = (*Hash64)(nil)
)

// New64 returns a new Hash64 that implements the hash.Hash interface.
func New64() *Hash64 {
	return new(Hash64)
}

// NewSeed64 returns a new Hash64 that implements the hash.Hash interface.
// b must hold exactly 8 bytes, the size of a uint64 seed, and is decoded as a
// big-endian value. NewSeed64 panics if len(b) != 8.
func NewSeed64(b []byte) *Hash64 {
	var h Hash64
	h.Seed(b)
	return &h
}

// Reset resets the Hash to its initial state.
func (h *Hash64) Reset() {
	h.acc = [8]u64{
		prime32_3, prime64_1, prime64_2, prime64_3,
		prime64_4, prime32_2, prime64_5, prime32_1,
	}
	h.blk = 0
	h.len = 0
}

// Seed will reset the hash and set a new seed.
// This will change the original state used by Reset.
//
// Seed expects b to hold exactly 8 bytes, the size of a uint64 seed, and
// decodes it as a big-endian value. It panics if len(b) != 8.
func (h *Hash64) Seed(b []byte) {
	if len(b) != 8 {
		panic("xxhash: Hash64.Seed requires an 8-byte seed")
	}
	seed := binary.BigEndian.Uint64(b)
	h.Reset()
	// Set key if not set before.
	if h.seed == 0 && seed != 0 {
		h.key = ptr(&[secretSize]byte{})
	}
	// Re-init seed.
	if seed == 0 {
		h.key = nil
	} else if seed != h.seed {
		initSecret(h.key, seed)
	}
	h.seed = seed
}

// BlockSize returns the hash's underlying block size.
// The Write method will accept any amount of data, but
// it may operate more efficiently if all writes are a
// multiple of the block size.
func (h *Hash64) BlockSize() int { return _stripe }

// Size returns the number of bytes Sum will return.
func (h *Hash64) Size() int { return 8 }

// Sum appends the current hash to b and returns the resulting slice.
// It does not change the underlying hash state.
func (h *Hash64) Sum(b []byte) []byte {
	var tmp [8]byte
	binary.BigEndian.PutUint64(tmp[:], h.sum64())
	return append(b, tmp[:]...)
}

// Write adds more data to the running hash.
// It never returns an error.
func (h *Hash64) Write(buf []byte) (int, error) {
	h.update(buf)
	return len(buf), nil
}

func (h *Hash64) update(buf []byte) {
	// relies on the data pointer being the first word in the string header
	h.updateString(*(*string)(ptr(&buf)))
}

func (h *Hash64) updateString(buf string) {
	if h.key == nil {
		h.key = key
		h.Reset()
	}
	if len(buf) == 0 {
		return
	}

	if h.len > 0 {
		need := len(h.buf) - int(h.len)
		if len(buf) <= need {
			h.len += u64(copy(h.buf[h.len:], buf))
			return
		}
		copy(h.buf[h.len:], buf[:need])
		buf = buf[need:]

		if hasAVX512 {
			accumBlockAVX512(&h.acc, ptr(&h.buf), h.key)
		} else if hasAVX2 {
			accumBlockAVX2(&h.acc, ptr(&h.buf), h.key)
		} else if hasSSE2 {
			accumBlockSSE(&h.acc, ptr(&h.buf), h.key)
		} else if hasNEON {
			accumBlockNEON(&h.acc, ptr(&h.buf), h.key)
		} else {
			accumBlockScalar(&h.acc, ptr(&h.buf), h.key)
		}
		h.blk++
		h.len = _stripe
		copy(h.buf[:_stripe], h.buf[_block:])

		if len(buf) <= _block {
			h.len += u64(copy(h.buf[h.len:], buf))
			return
		}

		// The retained stripe and the next input bytes straddle one block.
		// Consuming only the missing bytes leaves a complete trailing stripe
		// in buf, so subsequent blocks can be accumulated without copying.
		const bridge = _block - _stripe
		copy(h.buf[_stripe:_block], buf[:bridge])
		if hasAVX512 {
			accumBlockAVX512(&h.acc, ptr(&h.buf), h.key)
		} else if hasAVX2 {
			accumBlockAVX2(&h.acc, ptr(&h.buf), h.key)
		} else if hasSSE2 {
			accumBlockSSE(&h.acc, ptr(&h.buf), h.key)
		} else if hasNEON {
			accumBlockNEON(&h.acc, ptr(&h.buf), h.key)
		} else {
			accumBlockScalar(&h.acc, ptr(&h.buf), h.key)
		}
		h.blk++
		h.len = 0
		buf = buf[bridge:]
	}

	// Accumulate whole blocks in place, keeping at most len(h.buf) bytes for the buffer.
	if len(buf) > len(h.buf) {
		n := (len(buf) - len(h.buf) + _block - 1) / _block
		accumBlocks(&h.acc, *(*ptr)(ptr(&buf)), h.key, u64(n))
		buf = buf[n*_block:]
		h.blk += u64(n)
	}

	h.len = u64(copy(h.buf[:], buf))
}

// accumBlocks accumulates and scrambles n blocks of data, at least one.
func accumBlocks(acc *[8]u64, data, key ptr, n u64) {
	switch {
	case hasAVX512:
		accumBlocksAVX512(acc, data, key, n)
	case hasAVX2:
		accumBlocksAVX2(acc, data, key, n)
	case hasSSE2:
		accumBlocksSSE(acc, data, key, n)
	default:
		for ; n > 0; n-- {
			if hasNEON {
				accumBlockNEON(acc, data, key)
			} else {
				accumBlockScalar(acc, data, key)
			}
			data = unsafe.Add(data, _block)
		}
	}
}

// sum64 returns the 64-bit hash of the written data.
func (h *Hash64) sum64() uint64 {
	if h.key == nil {
		h.key = key
		h.Reset()
	}

	if h.blk == 0 {
		if h.seed == 0 {
			return hashAny(str{p: ptr(&h.buf[0]), l: uint(h.len)})
		}
		if h.len <= 240 {
			return hashAnySeed(str{p: ptr(&h.buf[0]), l: uint(h.len)}, h.seed)
		}
	}

	l := h.blk*_block + h.len
	acc := l * prime64_1
	accs := h.acc

	if h.len > 0 {
		if hasAVX512 && h.blk == 0 && h.len >= avx512Switch {
			accumAVX512(&accs, ptr(&h.buf[0]), h.key, h.len)
		} else if hasAVX2 {
			accumAVX2(&accs, ptr(&h.buf[0]), h.key, h.len)
		} else if hasSSE2 {
			accumSSE(&accs, ptr(&h.buf[0]), h.key, h.len)
		} else if hasNEON {
			accumNEON(&accs, ptr(&h.buf[0]), h.key, h.len)
		} else {
			accumScalar(&accs, ptr(&h.buf[0]), h.key, h.len)
		}
	}

	if h.seed == 0 {
		acc += mulFold64(accs[0]^key64_011, accs[1]^key64_019)
		acc += mulFold64(accs[2]^key64_027, accs[3]^key64_035)
		acc += mulFold64(accs[4]^key64_043, accs[5]^key64_051)
		acc += mulFold64(accs[6]^key64_059, accs[7]^key64_067)
	} else {
		secret := h.key
		acc += mulFold64(accs[0]^readU64(secret, 11), accs[1]^readU64(secret, 19))
		acc += mulFold64(accs[2]^readU64(secret, 27), accs[3]^readU64(secret, 35))
		acc += mulFold64(accs[4]^readU64(secret, 43), accs[5]^readU64(secret, 51))
		acc += mulFold64(accs[6]^readU64(secret, 59), accs[7]^readU64(secret, 67))
	}

	acc = xxh3Avalanche(acc)

	return acc
}

// sum128 returns the 128-bit hash of the written data.
func (h *Hash64) sum128() u128 {
	if h.key == nil {
		h.key = key
		h.Reset()
	}

	if h.blk == 0 {
		if h.seed == 0 {
			return hashAny128(str{p: ptr(&h.buf[0]), l: uint(h.len)})
		}
		if h.len <= 240 {
			return hashAny128Seed(str{p: ptr(&h.buf[0]), l: uint(h.len)}, h.seed)
		}
	}

	l := h.blk*_block + h.len
	acc := u128{Lo: l * prime64_1, Hi: ^(l * prime64_2)}
	accs := h.acc

	if h.len > 0 {
		if hasAVX512 && h.blk == 0 && h.len >= avx512Switch {
			accumAVX512(&accs, ptr(&h.buf[0]), h.key, h.len)
		} else if hasAVX2 {
			accumAVX2(&accs, ptr(&h.buf[0]), h.key, h.len)
		} else if hasSSE2 {
			accumSSE(&accs, ptr(&h.buf[0]), h.key, h.len)
		} else if hasNEON {
			accumNEON(&accs, ptr(&h.buf[0]), h.key, h.len)
		} else {
			accumScalar(&accs, ptr(&h.buf[0]), h.key, h.len)
		}
	}

	if h.seed == 0 {
		acc.Lo += mulFold64(accs[0]^key64_011, accs[1]^key64_019)
		acc.Hi += mulFold64(accs[0]^key64_117, accs[1]^key64_125)

		acc.Lo += mulFold64(accs[2]^key64_027, accs[3]^key64_035)
		acc.Hi += mulFold64(accs[2]^key64_133, accs[3]^key64_141)

		acc.Lo += mulFold64(accs[4]^key64_043, accs[5]^key64_051)
		acc.Hi += mulFold64(accs[4]^key64_149, accs[5]^key64_157)

		acc.Lo += mulFold64(accs[6]^key64_059, accs[7]^key64_067)
		acc.Hi += mulFold64(accs[6]^key64_165, accs[7]^key64_173)
	} else {
		secret := h.key
		const hi_off = 117 - 11

		acc.Lo += mulFold64(accs[0]^readU64(secret, 11), accs[1]^readU64(secret, 19))
		acc.Hi += mulFold64(accs[0]^readU64(secret, 11+hi_off), accs[1]^readU64(secret, 19+hi_off))

		acc.Lo += mulFold64(accs[2]^readU64(secret, 27), accs[3]^readU64(secret, 35))
		acc.Hi += mulFold64(accs[2]^readU64(secret, 27+hi_off), accs[3]^readU64(secret, 35+hi_off))

		acc.Lo += mulFold64(accs[4]^readU64(secret, 43), accs[5]^readU64(secret, 51))
		acc.Hi += mulFold64(accs[4]^readU64(secret, 43+hi_off), accs[5]^readU64(secret, 51+hi_off))

		acc.Lo += mulFold64(accs[6]^readU64(secret, 59), accs[7]^readU64(secret, 67))
		acc.Hi += mulFold64(accs[6]^readU64(secret, 59+hi_off), accs[7]^readU64(secret, 67+hi_off))
	}

	acc.Lo = xxh3Avalanche(acc.Lo)
	acc.Hi = xxh3Avalanche(acc.Hi)

	return acc
}
