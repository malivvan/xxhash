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
	d := NewSeed64(seed)
	d.Write(b)
	return sum64Of(d)
}

func hash64OfSeedString(s string, seed uint64) uint64 {
	d := NewSeed64(seed)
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
	d := NewSeed128(seed)
	d.Write(b)
	return sum128Of(d)
}

func hash128OfSeedString(s string, seed uint64) u128 {
	d := NewSeed128(seed)
	d.Write([]byte(s))
	return sum128Of(d)
}
