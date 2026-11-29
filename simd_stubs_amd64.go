package xxhash

import (
	"runtime"
	"unsafe"
)

type x86Features struct {
	sse41  bool
	avx2   bool
	avx512 bool
}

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

// detectX86Features is derived from golang.org/x/sys/cpu
// (Copyright 2018 The Go Authors, BSD-style license).
func detectX86Features() (f x86Features) {
	maxID, _, _, _ := cpuid(0, 0)
	if maxID < 1 {
		return
	}

	_, _, ecx1, _ := cpuid(1, 0)
	f.sse41 = bitSet32(ecx1, 19)

	// AVX state must be enabled by the OS, otherwise using the YMM/ZMM
	// registers faults. XGETBV is valid when OSXSAVE is set.
	osxsave := bitSet32(ecx1, 27)
	avx := bitSet32(ecx1, 28)
	if !osxsave || !avx {
		return
	}
	xcr0, _ := xgetbv()
	osAVX := xcr0&0x6 == 0x6      // XMM and YMM state
	osAVX512 := xcr0&0xE6 == 0xE6 // XMM, YMM, opmask and ZMM state

	if maxID < 7 {
		return
	}
	_, ebx7, _, _ := cpuid(7, 0)
	f.avx2 = bitSet32(ebx7, 5) && osAVX
	f.avx512 = bitSet32(ebx7, 16) && osAVX512

	if runtime.GOOS == "darwin" {
		// Darwin requires an additional kernel version and sysctl check for
		// AVX512. Stay conservative and use AVX2 there.
		f.avx512 = false
	}
	return
}

const hasNEON = false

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

func accumNEON(acc *[8]u64, data, key unsafe.Pointer, len u64) { panic("unreachable") }
func accumBlockNEON(acc *[8]u64, data, key unsafe.Pointer)     { panic("unreachable") }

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
