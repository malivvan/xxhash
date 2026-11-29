package xxhash

import (
	"fmt"
	"runtime"
	"testing"
)

const (
	chunkedWriteSize      = 256 << 10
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
		d := newSeed64(seed)
		_, _ = d.Write(data)
		out = sum64Of(d)
	})
	return out
}

func digest64Chunked(mode func(func()), data []byte, seed uint64, chunk int) uint64 {
	var out uint64
	mode(func() {
		d := newSeed64(seed)
		for p := 0; p < len(data); p += chunk {
			_, _ = d.Write(data[p:min(p+chunk, len(data))])
		}
		out = sum64Of(d)
	})
	return out
}

func digest128Once(mode func(func()), data []byte, seed uint64) u128 {
	var out u128
	mode(func() {
		d := newSeed128(seed)
		_, _ = d.Write(data)
		out = sum128Of(d)
	})
	return out
}

func digest128Chunked(mode func(func()), data []byte, seed uint64, chunk int) u128 {
	var out u128
	mode(func() {
		d := newSeed128(seed)
		for p := 0; p < len(data); p += chunk {
			_, _ = d.Write(data[p:min(p+chunk, len(data))])
		}
		out = sum128Of(d)
	})
	return out
}

func TestHash64(t *testing.T) {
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

func TestHash128(t *testing.T) {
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

func TestHash64ZeroValue(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		var d Hash64
		_, _ = d.Write(buf[:n])
		if got, want := sum64Of(&d), digest64Once(withGeneric, buf[:n], 0); got != want {
			t.Fatalf("% -4d: %016x != %016x", n, got, want)
		}
	}
}

func TestHash128ZeroValue(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		var d Hash128
		_, _ = d.Write(buf[:n])
		if got, want := sum128Of(&d), digest128Once(withGeneric, buf[:n], 0); got != want {
			t.Fatalf("% -4d: %016x%016x != %016x%016x", n, got.Hi, got.Lo, want.Hi, want.Lo)
		}
	}
}

func TestHash64Reset(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		d := newSeed64(42)
		_, _ = d.Write(buf[:n/2])
		d.Reset()
		_, _ = d.Write(buf[:n])
		if got, want := sum64Of(d), digest64Once(withGeneric, buf[:n], 42); got != want {
			t.Fatalf("% -4d: %016x != %016x", n, got, want)
		}
	}
}

func TestHash128Reset(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		d := newSeed128(42)
		_, _ = d.Write(buf[:n/2])
		d.Reset()
		_, _ = d.Write(buf[:n])
		if got, want := sum128Of(d), digest128Once(withGeneric, buf[:n], 42); got != want {
			t.Fatalf("% -4d: %016x%016x != %016x%016x", n, got.Hi, got.Lo, want.Hi, want.Lo)
		}
	}
}

func TestDigestSeed(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		d := newSeed64(42)
		_, _ = d.Write(buf[:n])
		if got, want := sum64Of(d), digest64Once(withGeneric, buf[:n], 42); got != want {
			t.Fatalf("initial % -4d: %016x != %016x", n, got, want)
		}

		d.Seed(seedBytes(7))
		_, _ = d.Write(buf[:n])
		if got, want := sum64Of(d), digest64Once(withGeneric, buf[:n], 7); got != want {
			t.Fatalf("after Seed % -4d: %016x != %016x", n, got, want)
		}

		d128 := newSeed128(42)
		_, _ = d128.Write(buf[:n])
		if got, want := sum128Of(d128), digest128Once(withGeneric, buf[:n], 42); got != want {
			t.Fatalf("128 initial % -4d: %016x%016x != %016x%016x", n, got.Hi, got.Lo, want.Hi, want.Lo)
		}

		d128.Seed(seedBytes(7))
		_, _ = d128.Write(buf[:n])
		if got, want := sum128Of(d128), digest128Once(withGeneric, buf[:n], 7); got != want {
			t.Fatalf("128 after Seed % -4d: %016x%016x != %016x%016x", n, got.Hi, got.Lo, want.Hi, want.Lo)
		}
	}
}

func TestHashSeedLength(t *testing.T) {
	seeds := map[string]func([]byte){
		"Hash64.Seed":  New64().Seed,
		"Hash128.Seed": New128().Seed,
		"NewSeed64":    func(b []byte) { NewSeed64(b) },
		"NewSeed128":   func(b []byte) { NewSeed128(b) },
	}
	for name, seed := range seeds {
		t.Run(name+"/8-bytes", func(t *testing.T) {
			seed(make([]byte, 8))
		})
		for _, size := range []int{0, 1, 7, 9, 16} {
			t.Run(fmt.Sprintf("%s/%d-bytes", name, size), func(t *testing.T) {
				defer func() {
					if recover() == nil {
						t.Fatalf("%s with %d bytes did not panic", name, size)
					}
				}()
				seed(make([]byte, size))
			})
		}
	}
}

func TestDigestSumDoesNotChangeState(t *testing.T) {
	buf := make([]byte, 40970)
	fillDigestTestData(buf)

	for _, n := range digestTestSizes {
		d := newSeed64(uint64(n))
		_, _ = d.Write(buf[:n])
		first, second := sum64Of(d), sum64Of(d)
		if first != second {
			t.Fatalf("64: % -4d: %016x != %016x", n, first, second)
		}

		d128 := newSeed128(uint64(n))
		_, _ = d128.Write(buf[:n])
		first128, second128 := sum128Of(d128), sum128Of(d128)
		if first128 != second128 {
			t.Fatalf("128: % -4d: %016x%016x != %016x%016x",
				n, first128.Hi, first128.Lo, second128.Hi, second128.Lo)
		}
	}
}

func TestDigestSizes(t *testing.T) {
	if got, want := len(New64().Sum(nil)), 8; got != want {
		t.Fatalf("Hash64.Sum length = %d, want %d", got, want)
	}
	if got, want := len(New128().Sum(nil)), 16; got != want {
		t.Fatalf("Hash128.Sum length = %d, want %d", got, want)
	}
	if got, want := New64().Size(), 8; got != want {
		t.Fatalf("Hash64.Size = %d, want %d", got, want)
	}
	if got, want := New128().Size(), 16; got != want {
		t.Fatalf("Hash128.Size = %d, want %d", got, want)
	}
	if got, want := New64().BlockSize(), _stripe; got != want {
		t.Fatalf("Hash64.BlockSize = %d, want %d", got, want)
	}
	if got, want := New128().BlockSize(), _stripe; got != want {
		t.Fatalf("Hash128.BlockSize = %d, want %d", got, want)
	}
}

func BenchmarkHash64Chunked(b *testing.B) {
	buf := make([]byte, chunkedWriteSize)
	fillDigestTestData(buf)

	for _, prefix := range []int{1, _stripe, _block + 1} {
		b.Run(fmt.Sprintf("prefix-%d", prefix), func(b *testing.B) {
			run := func(b *testing.B) {
				benchmarkHash64Chunked(b, buf, prefix)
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

func benchmarkHash64Chunked(
	b *testing.B,
	buf []byte,
	prefix int,
) {
	d := New64()

	b.ReportAllocs()
	b.SetBytes(int64(len(buf)))
	b.ResetTimer()
	for range b.N {
		d.Reset()
		_, _ = d.Write(buf[:prefix])
		for start := prefix; start < len(buf); start += chunkedWriteChunkSize {
			_, _ = d.Write(buf[start:min(start+chunkedWriteChunkSize, len(buf))])
		}
		_ = d.Sum(nil)
	}
}
func BenchmarkHash64Fixed(b *testing.B) {
	r := func(i int) {
		bench := func(b *testing.B) {
			data := make([]byte, i)
			b.Run("default", func(b *testing.B) {
				d := New64()
				var out [8]byte
				b.SetBytes(int64(i))
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					d.Reset()
					_, _ = d.Write(data)
					_ = d.Sum(out[:0])
				}
				runtime.KeepAlive(out)
			})
			b.Run("seed", func(b *testing.B) {
				d := newSeed64(42)
				var out [8]byte
				b.SetBytes(int64(i))
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					d.Reset()
					_, _ = d.Write(data)
					_ = d.Sum(out[:0])
				}
				runtime.KeepAlive(out)
			})
		}

		if i > 240 {
			if i >= avx512Switch && hasAVX512 {
				withAVX512(func() { b.Run(fmt.Sprintf("%d-AVX512", i), bench) })
			}
			if hasAVX2 {
				withAVX2(func() { b.Run(fmt.Sprintf("%d-AVX2", i), bench) })
			}
			if hasSSE2 {
				withSSE2(func() { b.Run(fmt.Sprintf("%d-SSE2", i), bench) })
			}
		}

		withGeneric(func() { b.Run(fmt.Sprintf("%d", i), bench) })
	}

	r(0)
	r(1)
	r(4)
	r(8)
	r(16)
	r(32)
	r(64)
	r(128)
	r(240)
	r(241)
	r(512)
	r(1024)
	r(8192)
	r(64 * 1024)
}
