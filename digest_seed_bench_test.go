package xxh3

import (
	"fmt"
	"testing"
)

func BenchmarkDigestSeededSmall(b *testing.B) {
	for _, size := range []int{64, 240, 241, 256, 512, 1024, 1088, 1089, 4096} {
		data := make([]byte, size)
		for i := range data {
			data[i] = byte(i*131 + 17)
		}
		for _, seed := range []uint64{0, 42} {
			b.Run(fmt.Sprintf("%d/64/seed-%d", size, seed), func(b *testing.B) {
				d := newSeed64(seed)
				var out [8]byte
				b.ReportAllocs()
				b.SetBytes(int64(size))
				b.ResetTimer()
				for range b.N {
					d.Reset()
					d.Write(data)
					_ = d.Sum(out[:0])
				}
			})
			b.Run(fmt.Sprintf("%d/128/seed-%d", size, seed), func(b *testing.B) {
				d := newSeed128(seed)
				var out [16]byte
				b.ReportAllocs()
				b.SetBytes(int64(size))
				b.ResetTimer()
				for range b.N {
					d.Reset()
					d.Write(data)
					_ = d.Sum(out[:0])
				}
			})
		}
	}
}
