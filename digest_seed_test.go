package xxh3

import (
	"fmt"
	"testing"
)

func TestDigestSeededSnapshots(t *testing.T) {
	data := make([]byte, 1153)
	for i := range data {
		data[i] = byte(i*131 + 17)
	}
	for _, size := range []int{240, 241, 512, 1024, 1088, 1089} {
		for _, seed := range []uint64{0, 1, 42, ^uint64(0)} {
			t.Run(fmt.Sprintf("size-%d/seed-%d", size, seed), func(t *testing.T) {
				check := func() {
					want64 := hash64OfSeed(data[:size], seed)
					d := NewSeed64(seed)
					d.Write(data[:size])
					for snapshot := 0; snapshot < 2; snapshot++ {
						if got := sum64Of(d); got != want64 {
							t.Fatalf("snapshot %d Sum: %016x != %016x", snapshot, got, want64)
						}
					}
					d.WriteString(string(data[size : size+64]))
					if got, want := sum64Of(d), hash64OfSeed(data[:size+64], seed); got != want {
						t.Fatalf("after write Sum: %016x != %016x", got, want)
					}

					want128 := hash128OfSeed(data[:size], seed)
					h := NewSeed128(seed)
					h.Write(data[:size])
					for snapshot := 0; snapshot < 2; snapshot++ {
						if got := sum128Of(h); got != want128 {
							t.Fatalf("snapshot %d Sum: %016x%016x != %016x%016x",
								snapshot, got.Hi, got.Lo, want128.Hi, want128.Lo)
						}
					}
					h.WriteString(string(data[size : size+64]))
					if got, want := sum128Of(h), hash128OfSeed(data[:size+64], seed); got != want {
						t.Fatalf("after write Sum: %016x%016x != %016x%016x",
							got.Hi, got.Lo, want.Hi, want.Lo)
					}
				}
				withGeneric(check)
				withSSE2(check)
				withAVX2(check)
				withAVX512(check)
			})
		}
	}
}
