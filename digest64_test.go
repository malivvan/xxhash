package xxh3

import (
	"fmt"
	"testing"
)

const (
	chunkedWriteSize      = 1 << 20
	chunkedWriteChunkSize = 32 << 10
)

var digestTestSizes = []int{
	0, 1, 2, 3, 4, 8, 9, 16, 17, 31, 32, 33, 63, 64, 65,
	96, 97, 127, 128, 129, 191, 192, 193, 239, 240, 241,
	255, 256, 257, 511, 512, 513, 1023, 1024, 1025, 1088,
	2048, 4096, 40970,
}

func fillDigestTestData(buf []byte) {
	for i := range buf {
		buf[i] = byte(uint64(i+1) * 2654435761)
	}
}

type digestMode struct {
	name string
	fn   func(func())
}

func digestModes() []digestMode {
	return []digestMode{
		{"generic", withGeneric},
		{"sse2", withSSE2},
		{"avx2", withAVX2},
		{"avx512", withAVX512},
	}
}

func digest64Once(mode func(func()), data []byte, seed uint64) uint64 {
	var out uint64
	mode(func() {
		d := NewSeed64(seed)
		d.Write(data)
		out = sum64Of(d)
	})
	return out
}

func digest64Chunked(mode func(func()), data []byte, seed uint64, chunk int) uint64 {
	var out uint64
	mode(func() {
		d := NewSeed64(seed)
		for p := 0; p < len(data); p += chunk {
			d.Write(data[p:min(p+chunk, len(data))])
		}
		out = sum64Of(d)
	})
	return out
}

func digest128Once(mode func(func()), data []byte, seed uint64) u128 {
	var out u128
	mode(func() {
		d := NewSeed128(seed)
		d.Write(data)
		out = sum128Of(d)
	})
	return out
}

func digest128Chunked(mode func(func()), data []byte, seed uint64, chunk int) u128 {
	var out u128
	mode(func() {
		d := NewSeed128(seed)
		for p := 0; p < len(data); p += chunk {
			d.Write(data[p:min(p+chunk, len(data))])
		}
		out = sum128Of(d)
	})
	return out
}

func TestDigest64(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		for _, seed := range []uint64{0, 1, 42, ^uint64(0)} {
			want := digest64Once(withGeneric, buf[:n], seed)
			for _, mode := range digestModes() {
				if got := digest64Once(mode.fn, buf[:n], seed); got != want {
					t.Fatalf("size %d seed %d %s: %016x != %016x", n, seed, mode.name, got, want)
				}
				for _, chunk := range []int{1, 7, 64, 257, 1024} {
					if got := digest64Chunked(mode.fn, buf[:n], seed, chunk); got != want {
						t.Fatalf("size %d seed %d %s chunk %d: %016x != %016x",
							n, seed, mode.name, chunk, got, want)
					}
				}
			}
		}
	}
}

func TestDigest128(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		for _, seed := range []uint64{0, 1, 42, ^uint64(0)} {
			want := digest128Once(withGeneric, buf[:n], seed)
			for _, mode := range digestModes() {
				if got := digest128Once(mode.fn, buf[:n], seed); got != want {
					t.Fatalf("size %d seed %d %s: %016x%016x != %016x%016x",
						n, seed, mode.name, got.Hi, got.Lo, want.Hi, want.Lo)
				}
				for _, chunk := range []int{1, 7, 64, 257, 1024} {
					if got := digest128Chunked(mode.fn, buf[:n], seed, chunk); got != want {
						t.Fatalf("size %d seed %d %s chunk %d: %016x%016x != %016x%016x",
							n, seed, mode.name, chunk, got.Hi, got.Lo, want.Hi, want.Lo)
					}
				}
			}
		}
	}
}

func TestDigest64ZeroValue(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		var d Digest64
		d.Write(buf[:n])
		if got, want := sum64Of(&d), digest64Once(withGeneric, buf[:n], 0); got != want {
			t.Fatalf("% -4d: %016x != %016x", n, got, want)
		}
	}
}

func TestDigest128ZeroValue(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		var d Digest128
		d.Write(buf[:n])
		if got, want := sum128Of(&d), digest128Once(withGeneric, buf[:n], 0); got != want {
			t.Fatalf("% -4d: %016x%016x != %016x%016x", n, got.Hi, got.Lo, want.Hi, want.Lo)
		}
	}
}

func TestDigest64Reset(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		d := NewSeed64(42)
		d.Write(buf[:n/2])
		d.Reset()
		d.Write(buf[:n])
		if got, want := sum64Of(d), digest64Once(withGeneric, buf[:n], 42); got != want {
			t.Fatalf("% -4d: %016x != %016x", n, got, want)
		}
	}
}

func TestDigest128Reset(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		d := NewSeed128(42)
		d.Write(buf[:n/2])
		d.Reset()
		d.Write(buf[:n])
		if got, want := sum128Of(d), digest128Once(withGeneric, buf[:n], 42); got != want {
			t.Fatalf("% -4d: %016x%016x != %016x%016x", n, got.Hi, got.Lo, want.Hi, want.Lo)
		}
	}
}

func TestDigestSeed(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		d := NewSeed64(42)
		d.Write(buf[:n])
		if got, want := sum64Of(d), digest64Once(withGeneric, buf[:n], 42); got != want {
			t.Fatalf("initial % -4d: %016x != %016x", n, got, want)
		}

		d.Seed(7)
		d.Write(buf[:n])
		if got, want := sum64Of(d), digest64Once(withGeneric, buf[:n], 7); got != want {
			t.Fatalf("after Seed % -4d: %016x != %016x", n, got, want)
		}

		d128 := NewSeed128(42)
		d128.Write(buf[:n])
		if got, want := sum128Of(d128), digest128Once(withGeneric, buf[:n], 42); got != want {
			t.Fatalf("128 initial % -4d: %016x%016x != %016x%016x", n, got.Hi, got.Lo, want.Hi, want.Lo)
		}

		d128.Seed(7)
		d128.Write(buf[:n])
		if got, want := sum128Of(d128), digest128Once(withGeneric, buf[:n], 7); got != want {
			t.Fatalf("128 after Seed % -4d: %016x%016x != %016x%016x", n, got.Hi, got.Lo, want.Hi, want.Lo)
		}
	}
}

func TestDigestSumDoesNotChangeState(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		d := NewSeed64(uint64(n))
		d.Write(buf[:n])
		first, second := sum64Of(d), sum64Of(d)
		if first != second {
			t.Fatalf("64: % -4d: %016x != %016x", n, first, second)
		}

		d128 := NewSeed128(uint64(n))
		d128.Write(buf[:n])
		first128, second128 := sum128Of(d128), sum128Of(d128)
		if first128 != second128 {
			t.Fatalf("128: % -4d: %016x%016x != %016x%016x",
				n, first128.Hi, first128.Lo, second128.Hi, second128.Lo)
		}
	}
}

func TestDigestSizes(t *testing.T) {
	if got, want := len(New64().Sum(nil)), 8; got != want {
		t.Fatalf("Digest64.Sum length = %d, want %d", got, want)
	}
	if got, want := len(New128().Sum(nil)), 16; got != want {
		t.Fatalf("Digest128.Sum length = %d, want %d", got, want)
	}
	if got, want := New64().Size(), 8; got != want {
		t.Fatalf("Digest64.Size = %d, want %d", got, want)
	}
	if got, want := New128().Size(), 16; got != want {
		t.Fatalf("Digest128.Size = %d, want %d", got, want)
	}
	if got, want := New64().BlockSize(), _stripe; got != want {
		t.Fatalf("Digest64.BlockSize = %d, want %d", got, want)
	}
	if got, want := New128().BlockSize(), _stripe; got != want {
		t.Fatalf("Digest128.BlockSize = %d, want %d", got, want)
	}
}

func TestDigestWriteStringMatchesWrite(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		if got, want := hash64OfString(string(buf[:n])), hash64Of(buf[:n]); got != want {
			t.Fatalf("64: % -4d: %016x != %016x", n, got, want)
		}
		if got, want := hash128OfString(string(buf[:n])), hash128Of(buf[:n]); got != want {
			t.Fatalf("128: % -4d: %016x%016x != %016x%016x", n, got.Hi, got.Lo, want.Hi, want.Lo)
		}
	}
}

func BenchmarkDigest64Chunked(b *testing.B) {
	buf := make([]byte, chunkedWriteSize)
	fillDigestTestData(buf)
	text := string(buf)

	for _, prefix := range []int{1, _stripe, _block + 1} {
		b.Run(fmt.Sprintf("prefix-%d", prefix), func(b *testing.B) {
			run := func(b *testing.B) {
				b.Run("bytes", func(b *testing.B) {
					benchmarkDigest64Chunked(b, buf, text, prefix, false)
				})
				b.Run("string", func(b *testing.B) {
					benchmarkDigest64Chunked(b, buf, text, prefix, true)
				})
			}

			b.Run("go", func(b *testing.B) {
				withGeneric(func() { run(b) })
			})
			if hasAVX512 {
				b.Run("avx512", func(b *testing.B) {
					withAVX512(func() { run(b) })
				})
			}
			if hasAVX2 {
				b.Run("avx2", func(b *testing.B) {
					withAVX2(func() { run(b) })
				})
			}
			if hasSSE2 {
				b.Run("sse2", func(b *testing.B) {
					withSSE2(func() { run(b) })
				})
			}
		})
	}
}

func benchmarkDigest64Chunked(
	b *testing.B,
	buf []byte,
	text string,
	prefix int,
	stringInput bool,
) {
	d := New64()

	b.ReportAllocs()
	b.SetBytes(int64(len(buf)))
	b.ResetTimer()
	for range b.N {
		d.Reset()
		if stringInput {
			d.WriteString(text[:prefix])
			for start := prefix; start < len(text); start += chunkedWriteChunkSize {
				d.WriteString(text[start:min(start+chunkedWriteChunkSize, len(text))])
			}
		} else {
			d.Write(buf[:prefix])
			for start := prefix; start < len(buf); start += chunkedWriteChunkSize {
				d.Write(buf[start:min(start+chunkedWriteChunkSize, len(buf))])
			}
		}
		_ = d.Sum(nil)
	}
}
