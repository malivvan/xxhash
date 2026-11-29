package xxh3

import "testing"

func TestVectorCompat(t *testing.T) {
	check := func(b []byte) {
		t.Helper()

		for i := range b {
			b[i] = byte(i)
		}

		var sums64 [4]uint64
		var sums128 [4]u128

		withAVX512(func() { sums64[0], sums128[0] = hash64Of(b), hash128Of(b) })
		withAVX2(func() { sums64[1], sums128[1] = hash64Of(b), hash128Of(b) })
		withSSE2(func() { sums64[2], sums128[2] = hash64Of(b), hash128Of(b) })
		withGeneric(func() { sums64[3], sums128[3] = hash64Of(b), hash128Of(b) })

		for i := 1; i < len(sums64); i++ {
			if sums64[i] != sums64[0] {
				t.Errorf("data  : %d", len(b))
				t.Errorf("64 bit: %016x != %016x", sums64[i], sums64[0])
				t.FailNow()
			}
			if sums128[i] != sums128[0] {
				t.Errorf("data  : %d", len(b))
				t.Errorf("128 bit: %016x%016x != %016x%016x",
					sums128[i].Hi, sums128[i].Lo, sums128[0].Hi, sums128[0].Lo)
				t.FailNow()
			}
		}
	}

	t.Logf("avx512: %v", hasAVX512)
	t.Logf("avx2: %v", hasAVX2)
	t.Logf("sse2: %v", hasSSE2)

	for _, n := range []int{
		0, 1,
		63, 64, 65,
		127, 128, 129,
		191, 192, 193,
		239, 240, 241,
		255, 256, 257,
		319, 320, 321,
		383, 384, 385,
		447, 448, 449,
		511, 512, 513,
		575, 576, 577,
		639, 640, 641,
		703, 704, 705,
		767, 768, 769,
		831, 832, 833,
		895, 896, 897,
		959, 960, 961,
		1023, 1024, 1025,
		4932, 10233, 19238,
		30000, 32 << 10, 1 + 32<<10,
		100 * 1024,
		1e6, 1e7, 1e8,
	} {
		check(make([]byte, n))
	}
	// Test more extensively around avx512Switch.
	for n := avx512Switch; n < avx512Switch+(_block*5); n++ {
		check(make([]byte, n))
	}
}
