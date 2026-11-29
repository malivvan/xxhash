//go:build arm64

package xxhash

import "unsafe"

const (
	hasAVX2   = false
	hasSSE2   = false
	hasAVX512 = false
)

func cpuid(eaxArg, ecxArg uint32) (eax, ebx, ecx, edx uint32) { return }
func xgetbv() (eax, edx uint32)                               { return }

//go:noescape
func accumNEON(acc *[8]u64, data, key unsafe.Pointer, len u64)

//go:noescape
func accumBlockNEON(acc *[8]u64, data, key unsafe.Pointer)

func accumulate(acc *[8]u64, data, key ptr, l u64) {
	accumNEON(acc, data, key, l)
}

func accumulateTail(acc *[8]u64, data, key ptr, l u64) {
	accumNEON(acc, data, key, l)
}

func accumulateBlock(acc *[8]u64, data, key ptr) {
	accumBlockNEON(acc, data, key)
}

func accumulateBlocks(acc *[8]u64, data, key ptr, n u64) {
	for ; n > 0; n-- {
		accumBlockNEON(acc, data, key)
		data = unsafe.Add(data, _block)
	}
}

func withAVX512(cb func())  { cb() }
func withAVX2(cb func())    { cb() }
func withSSE2(cb func())    { cb() }
func withGeneric(cb func()) { cb() }

func withOverrides(avx512, avx2, sse2 bool, cb func()) { cb() }
