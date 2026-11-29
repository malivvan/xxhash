package xxhash

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"runtime"
	"testing"
)

const hash256TestKeyHex = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"

func testHash256Vectors(t *testing.T, vectors []string) {
	t.Helper()

	key, err := hex.DecodeString(hash256TestKeyHex)
	if err != nil {
		t.Fatalf("failed to decode key: %v", err)
	}
	input := make([]byte, len(vectors))

	for i, v := range vectors {
		input[i] = byte(i)
		expected, err := hex.DecodeString(v)
		if err != nil {
			t.Fatalf("failed to decode vector %d: %v", i, err)
		}
		if len(expected) != hash256Size {
			t.Fatalf("vector %d has %d bytes, want %d", i, len(expected), hash256Size)
		}

		h := NewSeed256(key)
		_, _ = h.Write(input[:i])
		if sum := h.Sum(nil); !bytes.Equal(sum, expected) {
			t.Fatalf("vector %d: got %x, want %x", i, sum, expected)
		}

		// The same input split into uneven writes must produce the same digest.
		h.Reset()
		for p := 0; p < i; p += 7 {
			_, _ = h.Write(input[p:min(p+7, i)])
		}
		if sum := h.Sum(nil); !bytes.Equal(sum, expected) {
			t.Fatalf("vector %d (chunked): got %x, want %x", i, sum, expected)
		}
	}
}

func TestHash256Vectors(t *testing.T) {
	savedSSE4, savedAVX2 := useSSE4, useAVX2
	savedNEON, savedSVE, savedSVE2, savedVMX := useNEON, useSVE, useSVE2, useVMX
	defer func() {
		useSSE4, useAVX2 = savedSSE4, savedAVX2
		useNEON, useSVE, useSVE2, useVMX = savedNEON, savedSVE, savedSVE2, savedVMX
	}()

	if useAVX2 {
		t.Run("AVX2", func(t *testing.T) {
			testHash256Vectors(t, hash256Vectors)
			useAVX2 = false
		})
	}
	if useSSE4 {
		t.Run("SSE4", func(t *testing.T) {
			testHash256Vectors(t, hash256Vectors)
			useSSE4 = false
		})
	}
	if useSVE2 {
		t.Run("SVE2", func(t *testing.T) {
			testHash256Vectors(t, hash256Vectors)
			useSVE2 = false
		})
	}
	if useSVE {
		t.Run("SVE", func(t *testing.T) {
			testHash256Vectors(t, hash256Vectors)
			useSVE = false
		})
	}
	if useNEON {
		t.Run("NEON", func(t *testing.T) {
			testHash256Vectors(t, hash256Vectors)
			useNEON = false
		})
	}
	if useVMX {
		t.Run("VMX", func(t *testing.T) {
			testHash256Vectors(t, hash256Vectors)
			useVMX = false
		})
	}
	t.Run("Generic", func(t *testing.T) {
		testHash256Vectors(t, hash256Vectors)
	})
}

func TestHash256Chunked(t *testing.T) {
	key := make([]byte, hash256Size) // zero key is valid
	buf := make([]byte, 4096)
	for i := range buf {
		buf[i] = byte(i * 131)
	}

	h := NewSeed256(key)
	_, _ = h.Write(buf)
	want := sum256Of(h)

	for _, chunk := range []int{1, 3, 7, 32, 33, 64, 1000} {
		t.Run(fmt.Sprintf("chunk-%d", chunk), func(t *testing.T) {
			d := NewSeed256(key)
			for p := 0; p < len(buf); p += chunk {
				_, _ = d.Write(buf[p:min(p+chunk, len(buf))])
			}
			if got := sum256Of(d); got != want {
				t.Fatalf("got %x, want %x", got, want)
			}
		})
	}
}

func TestHash256Seed(t *testing.T) {
	buf := []byte("highwayhash key handling")
	key := make([]byte, hash256Size)
	for i := range key {
		key[i] = byte(i + 1)
	}

	want := sum256Of(func() *Hash256 {
		h := NewSeed256(key)
		_, _ = h.Write(buf)
		return h
	}())

	h := New256()
	h.Seed(key)
	_, _ = h.Write(buf)
	if got := sum256Of(h); got != want {
		t.Fatalf("got %x, want %x", got, want)
	}

	h.Reset()
	_, _ = h.Write(buf)
	if got := sum256Of(h); got != want {
		t.Fatalf("after Reset: got %x, want %x", got, want)
	}
}

func TestHash256SeedLength(t *testing.T) {
	seeds := map[string]func([]byte){
		"Seed":       New256().Seed,
		"NewSeed256": func(b []byte) { NewSeed256(b) },
	}
	for name, seed := range seeds {
		for _, size := range []int{0, 1, 16, 31, 33, 64} {
			t.Run(fmt.Sprintf("%s/%d-bytes", name, size), func(t *testing.T) {
				defer func() {
					if recover() == nil {
						t.Fatalf("%s with %d bytes did not panic", name, size)
					}
				}()
				seed(make([]byte, size))
			})
		}
		t.Run(name+"/32-bytes", func(t *testing.T) {
			seed(make([]byte, hash256Size))
		})
	}
}

func TestHash256ZeroValue(t *testing.T) {
	buf := []byte("zero value digest")

	var zero Hash256
	if got, want := sum256Of(&zero), sum256Of(New256()); got != want {
		t.Fatalf("empty zero value: got %x, want %x", got, want)
	}

	var h Hash256
	_, _ = h.Write(buf)
	if got, want := sum256Of(&h), sum256Of(new256WithData(buf)); got != want {
		t.Fatalf("got %x, want %x", got, want)
	}

	if got := sum256Of(New256()); got != sum256Of(NewSeed256(make([]byte, hash256Size))) {
		t.Fatalf("zero key mismatch")
	}
}

func new256WithData(buf []byte) *Hash256 {
	h := New256()
	_, _ = h.Write(buf)
	return h
}

func TestHash256Sizes(t *testing.T) {
	if got, want := len(New256().Sum(nil)), hash256Size; got != want {
		t.Fatalf("Sum length = %d, want %d", got, want)
	}
	if got, want := New256().Size(), hash256Size; got != want {
		t.Fatalf("Size = %d, want %d", got, want)
	}
	if got, want := New256().BlockSize(), hash256Size; got != want {
		t.Fatalf("BlockSize = %d, want %d", got, want)
	}
}

func TestHash256SumDoesNotChangeState(t *testing.T) {
	h := New256()
	_, _ = h.Write([]byte("do not mutate"))
	first, second := sum256Of(h), sum256Of(h)
	if first != second {
		t.Fatalf("got %x then %x", first, second)
	}
}

var hash256BenchSizes = []int{
	0, 1, 4, 8, 16, 32, 64, 128, 240, 241, 1024, 8192, 64 * 1024,
}

func BenchmarkHash256Fixed(b *testing.B) {
	d := New256()
	var out [hash256Size]byte
	for _, size := range hash256BenchSizes {
		data := make([]byte, size)
		for i := range data {
			data[i] = byte(i*131 + 7)
		}
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				d.Reset()
				_, _ = d.Write(data)
				_ = d.Sum(out[:0])
			}
			runtime.KeepAlive(out)
		})
	}
}

func BenchmarkHash256Seeded(b *testing.B) {
	key := make([]byte, hash256Size)
	for i := range key {
		key[i] = byte(i + 1)
	}
	d := NewSeed256(key)
	var out [hash256Size]byte
	for _, size := range hash256BenchSizes {
		data := make([]byte, size)
		for i := range data {
			data[i] = byte(i*131 + 7)
		}
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				d.Reset()
				_, _ = d.Write(data)
				_ = d.Sum(out[:0])
			}
			runtime.KeepAlive(out)
		})
	}
}
