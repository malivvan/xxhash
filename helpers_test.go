package xxh3

import "encoding/binary"

// sum64Of returns the big-endian 64-bit digest produced by d.Sum.
func sum64Of(d *Hash64) uint64 {
	return binary.BigEndian.Uint64(d.Sum(nil))
}

// sum128Of returns the big-endian 128-bit digest produced by d.Sum.
func sum128Of(d *Hash128) u128 {
	var b [16]byte
	copy(b[:], d.Sum(nil))
	return u128{
		Hi: binary.BigEndian.Uint64(b[:8]),
		Lo: binary.BigEndian.Uint64(b[8:]),
	}
}

// seedBytes encodes seed the way Hash64.Seed and Hash128.Seed expect it.
func seedBytes(seed uint64) []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], seed)
	return b[:]
}

// seedBytes32 encodes seed the way Hash32.Seed expects it.
func seedBytes32(seed uint32) []byte {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], seed)
	return b[:]
}

// sum32Of returns the big-endian 32-bit digest produced by d.Sum.
func sum32Of(d *Hash32) uint32 {
	return binary.BigEndian.Uint32(d.Sum(nil))
}

// sum256Of returns the 32-byte digest produced by d.Sum.
func sum256Of(d *Hash256) [hash256Size]byte {
	var out [hash256Size]byte
	copy(out[:], d.Sum(nil))
	return out
}

func newSeed32(seed uint32) *Hash32 { return NewSeed32(seedBytes32(seed)) }

func newSeed64(seed uint64) *Hash64 { return NewSeed64(seedBytes(seed)) }

func newSeed128(seed uint64) *Hash128 { return NewSeed128(seedBytes(seed)) }

func hash32Of(b []byte) uint32 {
	d := New32()
	d.Write(b)
	return sum32Of(d)
}

func hash32OfSeed(b []byte, seed uint32) uint32 {
	d := NewSeed32(seedBytes32(seed))
	d.Write(b)
	return sum32Of(d)
}

func hash64Of(b []byte) uint64 {
	d := New64()
	d.Write(b)
	return sum64Of(d)
}

func hash64OfString(s string) uint64 {
	d := New64()
	d.Write([]byte(s))
	return sum64Of(d)
}

func hash64OfSeed(b []byte, seed uint64) uint64 {
	d := NewSeed64(seedBytes(seed))
	d.Write(b)
	return sum64Of(d)
}

func hash64OfSeedString(s string, seed uint64) uint64 {
	d := NewSeed64(seedBytes(seed))
	d.Write([]byte(s))
	return sum64Of(d)
}

func hash128Of(b []byte) u128 {
	d := New128()
	d.Write(b)
	return sum128Of(d)
}

func hash128OfString(s string) u128 {
	d := New128()
	d.Write([]byte(s))
	return sum128Of(d)
}

func hash128OfSeed(b []byte, seed uint64) u128 {
	d := NewSeed128(seedBytes(seed))
	d.Write(b)
	return sum128Of(d)
}

func hash128OfSeedString(s string, seed uint64) u128 {
	d := NewSeed128(seedBytes(seed))
	d.Write([]byte(s))
	return sum128Of(d)
}
