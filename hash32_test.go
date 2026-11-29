package xxhash

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
)

func TestHash32KnownValues(t *testing.T) {
	tests := []struct {
		input    string
		expected uint32
	}{
		{"", 0x02cc5d05},
		{"a", 0x550d7456},
		{"abc", 0x32d153ff},
		{"message digest", 0x7c948494},
		{"abcdefghijklmnopqrstuvwxyz", 0x63a14d5f},
		{"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789", 0x9c285e64},
		{"12345678901234567890123456789012345678901234567890123456789012345678901234567890", 0x9c05f475},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := hash32Of([]byte(tt.input)); got != tt.expected {
				t.Errorf("Hash32(%q) = 0x%08x, want 0x%08x", tt.input, got, tt.expected)
			}
		})
	}
}

func TestHash32Streaming(t *testing.T) {
	buf := make([]byte, 4096)
	for i := range buf {
		buf[i] = byte(i)
	}

	for _, seed := range []uint32{0, 1, 42, ^uint32(0)} {
		want := hash32OfSeed(buf, seed)
		for _, split := range []int{1, 2, 3, 4, 7, 8, 15, 16, 17, 32, 64, 128, 1000} {
			t.Run(fmt.Sprintf("seed-%d/split-%d", seed, split), func(t *testing.T) {
				d := newSeed32(seed)
				for i := 0; i < len(buf); i += split {
					_, _ = d.Write(buf[i:min(i+split, len(buf))])
				}
				if got := sum32Of(d); got != want {
					t.Fatalf("got 0x%08x, want 0x%08x", got, want)
				}
			})
		}
	}
}

func TestHash32ResetKeepsSeed(t *testing.T) {
	buf := []byte("reset keeps the configured seed")
	want := hash32OfSeed(buf, 42)

	d := newSeed32(42)
	_, _ = d.Write([]byte("some other data"))
	d.Reset()
	_, _ = d.Write(buf)
	if got := sum32Of(d); got != want {
		t.Fatalf("got 0x%08x, want 0x%08x", got, want)
	}
}

func TestHash32Seed(t *testing.T) {
	buf := []byte("seeding the digest")
	want := hash32OfSeed(buf, 7)

	d := newSeed32(42)
	d.Seed(seedBytes32(7))
	_, _ = d.Write(buf)
	if got := sum32Of(d); got != want {
		t.Fatalf("got 0x%08x, want 0x%08x", got, want)
	}
}

func TestHash32ZeroValue(t *testing.T) {
	buf := bytes.Repeat([]byte{0xAA}, 1024)

	var zero Hash32
	if got, want := sum32Of(&zero), hash32Of(nil); got != want {
		t.Fatalf("empty zero value: 0x%08x != 0x%08x", got, want)
	}

	var d Hash32
	_, _ = d.Write(buf)
	if got, want := sum32Of(&d), hash32Of(buf); got != want {
		t.Fatalf("got 0x%08x, want 0x%08x", got, want)
	}
}

func TestHash32SeedLength(t *testing.T) {
	seeds := map[string]func([]byte){
		"Seed":      New32().Seed,
		"NewSeed32": func(b []byte) { NewSeed32(b) },
	}
	for name, seed := range seeds {
		for _, size := range []int{0, 1, 3, 5, 8} {
			t.Run(fmt.Sprintf("%s/%d-bytes", name, size), func(t *testing.T) {
				defer func() {
					if recover() == nil {
						t.Fatalf("%s with %d bytes did not panic", name, size)
					}
				}()
				seed(make([]byte, size))
			})
		}
		t.Run(name+"/4-bytes", func(t *testing.T) {
			seed(make([]byte, 4))
		})
	}
}

func TestHash32SumLength(t *testing.T) {
	if got, want := len(New32().Sum(nil)), 4; got != want {
		t.Fatalf("Sum length = %d, want %d", got, want)
	}
	if got, want := New32().Size(), 4; got != want {
		t.Fatalf("Size = %d, want %d", got, want)
	}
	if got, want := New32().BlockSize(), 16; got != want {
		t.Fatalf("BlockSize = %d, want %d", got, want)
	}
}

var hash32BenchSizes = []int{
	0, 1, 4, 8, 16, 32, 64, 128, 240, 241, 1024, 8192, 64 * 1024,
}

func BenchmarkHash32Fixed(b *testing.B) {
	d := New32()
	var out [4]byte
	for _, size := range hash32BenchSizes {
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

func BenchmarkHash32Seeded(b *testing.B) {
	d := NewSeed32(seedBytes32(42))
	var out [4]byte
	for _, size := range hash32BenchSizes {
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
