package xxhash

import "unsafe"

var x86cpu = detectX86Features()

var (
	hasAVX2   = x86cpu.avx2
	hasSSE2   = true // Always true on amd64
	hasAVX512 = x86cpu.avx512
	hasSSE41  = x86cpu.sse41
)

//go:noescape
func cpuid(eaxArg, ecxArg uint32) (eax, ebx, ecx, edx uint32)

//go:noescape
func xgetbv() (eax, edx uint32)

//go:noescape
func accumAVX2(acc *[8]u64, data, key unsafe.Pointer, len u64)

//go:noescape
func accumAVX512(acc *[8]u64, data, key unsafe.Pointer, len u64)

//go:noescape
func accumSSE(acc *[8]u64, data, key unsafe.Pointer, len u64)

//go:noescape
func accumBlockAVX2(acc *[8]u64, data, key unsafe.Pointer)

//go:noescape
func accumBlockAVX512(acc *[8]u64, data, key unsafe.Pointer)

//go:noescape
func accumBlockSSE(acc *[8]u64, data, key unsafe.Pointer)

//go:noescape
func accumBlocksAVX2(acc *[8]u64, data, key unsafe.Pointer, blocks u64)

//go:noescape
func accumBlocksAVX512(acc *[8]u64, data, key unsafe.Pointer, blocks u64)

//go:noescape
func accumBlocksSSE(acc *[8]u64, data, key unsafe.Pointer, blocks u64)

func accumulate(acc *[8]u64, data, key ptr, l u64) {
	switch {
	case hasAVX512 && l >= avx512Switch:
		accumAVX512(acc, data, key, l)
	case hasAVX2:
		accumAVX2(acc, data, key, l)
	case hasSSE2:
		accumSSE(acc, data, key, l)
	default:
		accumScalar(acc, data, key, l)
	}
}

// accumulateTail accumulates the final partial buffer after at least one full
// block has already been processed. The AVX512 kernel is only used for
// one-shot inputs, matching the original dispatch.
func accumulateTail(acc *[8]u64, data, key ptr, l u64) {
	switch {
	case hasAVX2:
		accumAVX2(acc, data, key, l)
	case hasSSE2:
		accumSSE(acc, data, key, l)
	default:
		accumScalar(acc, data, key, l)
	}
}

func accumulateBlock(acc *[8]u64, data, key ptr) {
	switch {
	case hasAVX512:
		accumBlockAVX512(acc, data, key)
	case hasAVX2:
		accumBlockAVX2(acc, data, key)
	case hasSSE2:
		accumBlockSSE(acc, data, key)
	default:
		accumBlockScalar(acc, data, key)
	}
}

func accumulateBlocks(acc *[8]u64, data, key ptr, n u64) {
	switch {
	case hasAVX512:
		accumBlocksAVX512(acc, data, key, n)
	case hasAVX2:
		accumBlocksAVX2(acc, data, key, n)
	case hasSSE2:
		accumBlocksSSE(acc, data, key, n)
	default:
		for ; n > 0; n-- {
			accumBlockScalar(acc, data, key)
			data = unsafe.Add(data, _block)
		}
	}
}

func withOverrides(avx512, avx2, sse2 bool, cb func()) {
	avx512Orig, avx2Orig, sse2Orig := hasAVX512, hasAVX2, hasSSE2
	hasAVX512, hasAVX2, hasSSE2 = avx512, avx2, sse2
	defer func() { hasAVX512, hasAVX2, hasSSE2 = avx512Orig, avx2Orig, sse2Orig }()
	cb()
}

func withAVX512(cb func())  { withOverrides(hasAVX512, false, false, cb) }
func withAVX2(cb func())    { withOverrides(false, hasAVX2, false, cb) }
func withSSE2(cb func())    { withOverrides(false, false, hasSSE2, cb) }
func withGeneric(cb func()) { withOverrides(false, false, false, cb) }
