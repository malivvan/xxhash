# xxhash

[![CI](https://github.com/malivvan/xxhash/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/malivvan/xxhash/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/malivvan/xxhash/branch/master/graph/badge.svg)](https://codecov.io/gh/malivvan/xxhash)
[![Go Reference](https://pkg.go.dev/badge/github.com/malivvan/xxhash.svg)](https://pkg.go.dev/github.com/malivvan/xxhash)
[![Go Version](https://img.shields.io/github/go-mod/go-version/malivvan/xxhash)](https://github.com/malivvan/xxhash/blob/master/go.mod)
[![Release](https://img.shields.io/github/v/release/malivvan/xxhash?display_name=tag)](https://github.com/malivvan/xxhash/releases)

A dependency-free Go implementation of the XXH32, XXH3-64, XXH3-128 and
HighwayHash-256 digests behind one consistent `hash.Hash`-style API.

The package is deliberately small: every digest is used by writing bytes and
reading the result with `Sum`, while the `Sum32`/`Sum64`/`Sum128`/`Sum256`
helpers hash a list of `string`/`[]byte` values in one call.

## Supported digests

| Type | Algorithm | `Sum` size | Block size | Seed/key |
| --- | --- | ---: | ---: | --- |
| `Hash32` | XXH32 | 4 bytes | 16 bytes | 4-byte big-endian seed |
| `Hash64` | XXH3-64 | 8 bytes | 64 bytes | 8-byte big-endian seed |
| `Hash128` | XXH3-128 | 16 bytes | 64 bytes | 8-byte big-endian seed |
| `Hash256` | HighwayHash-256 | 32 bytes | 32 bytes | 32-byte key, used as-is |

All four implement `hash.Hash` and the shared `xxhash.Hash` interface, which
adds `Seed([]byte)` to `hash.Hash`.

## Install

```sh
go get github.com/malivvan/xxhash@latest
```

Requires Go 1.26 or newer.

## Usage

### 64-bit and 128-bit

```go
package main

import (
	"encoding/hex"
	"fmt"

	"github.com/malivvan/xxhash"
)

func main() {
	d := xxhash.New64()
	d.Write([]byte("hello "))
	d.Write([]byte("world"))
	fmt.Println(hex.EncodeToString(d.Sum(nil))) // 8 bytes

	h := xxhash.New128()
	h.Write([]byte("hello world"))
	fmt.Println(hex.EncodeToString(h.Sum(nil))) // 16 bytes
}
```

### Seeded digests

`Seed` and the `NewSeed*` constructors take byte slices, not integers.
`Hash32` expects a 4-byte big-endian `uint32`; `Hash64` and `Hash128` expect an
8-byte big-endian `uint64`. Wrong lengths panic. `Hash256` instead expects a
32-byte HighwayHash key, copied as-is (there is no integer or byte-order
conversion).

```go
seed := make([]byte, 8)
binary.BigEndian.PutUint64(seed, 42)

d := xxhash.NewSeed64(seed)
d.Write([]byte("payload"))
sum := d.Sum(nil)

// Re-seed an existing digest. Reset keeps the configured seed.
d.Seed(seed)
```

### 32-bit

```go
d := xxhash.New32()
d.Write([]byte("abc"))
sum := d.Sum(nil) // 4 bytes
```

### HighwayHash-256

HighwayHash requires a 32-byte key. `New256` uses an all-zero key; use
`NewSeed256` to provide a key.

```go
key := make([]byte, 32)
copy(key, []byte("0123456789abcdef0123456789abcdef"))

d := xxhash.NewSeed256(key)
d.Write([]byte("message"))
sum := d.Sum(nil) // 32 bytes
```

HighwayHash is a fast pseudo-random function for hash-flooding protection and
message authentication. Like the XXH family, it is not a general-purpose
cryptographic hash and does not provide strong collision resistance.

### One-shot helpers

`Sum32`, `Sum64`, `Sum128` and `Sum256` hash one or more `string` or `[]byte`
values without constructing a digest explicitly:

```go
sum := xxhash.Sum64("hello ", []byte("world"))
```

`SumSeed32`, `SumSeed64`, `SumSeed128` and `SumSeed256` take the seed or key as
their first argument:

```go
sum := xxhash.SumSeed64(seed, "hello ", []byte("world"))
```

The helpers panic when no values are supplied, when a value is not a `string`
or `[]byte`, when the seed length is wrong, or when a seed/key is all zero.
Output is always `Size` bytes for that digest and is guaranteed not to be all
zero.

### Streaming

Because the digests implement `hash.Hash`, they work with any code that accepts
that interface:

```go
d := xxhash.New64()
io.WriteString(d, "one ")
io.WriteString(d, "two")
sum := d.Sum(nil)
```

The same pattern works with `Hash32`, `Hash128` and `Hash256`.

## Behaviour and API notes

- `Sum` returns the digest bytes without changing the hash state. XXH32,
  XXH3-64 and XXH3-128 emit big-endian bytes; HighwayHash-256 emits its
  canonical 32-byte output.
- `Size` returns the number of bytes `Sum` appends (4, 8, 16 or 32).
- `Reset` resets the running state but keeps the configured seed/key.
- A zero-value digest is ready to use. The first `Write`/`Sum` initialises it.
- `Seed` sizes are validated by implementation:
  - `Hash32.Seed`: exactly 4 bytes
  - `Hash64.Seed` / `Hash128.Seed`: exactly 8 bytes
  - `Hash256.Seed`: exactly 32 bytes, copied directly as the key
- `NewSeed32`, `NewSeed64`, `NewSeed128` and `NewSeed256` take byte slices and
  share the same length checks.
- `Sum32`/`Sum64`/`Sum128`/`Sum256` and their `SumSeed*` variants require at
  least one value. Values must be `string` or `[]byte`; other types panic.
- `SumSeed*` reject all-zero seeds/keys and wrong lengths with a panic.
- `Sum*` output always has the digest's `Size` and is never all zero.
- Digests are stateful and not safe for concurrent use without external
  synchronisation. Separate digests can be used concurrently.
- The package has no third-party dependencies.

## Performance

The long-input XXH3 paths select an implementation at runtime:

| Platform | Implementations |
| --- | --- |
| amd64 | AVX512, AVX2, SSE2, scalar |
| arm64 | SVE (when available), NEON/ASIMD, scalar |
| ppc64le | VMX, scalar |
| other | scalar |

Feature detection happens at package initialisation. The benchmarks include
fixed sizes, seeded digests, chunked writes and all four algorithms:

```sh
go test -run '^$' -bench . -benchmem -benchtime=100ms
```

The release workflow attaches a formatted benchmark table to each GitHub
release.

## Correctness

The test suite checks XXH3-64/128 against generated XXH3 reference vectors and
HighwayHash against its frozen golden vectors, across every available SIMD
implementation. Streaming writes are compared with one-shot writes, and
`go test -cover` reports 100% statement coverage for the package on amd64.

## Development

See [AGENTS.md](AGENTS.md) for the repository layout, build matrix, testing and
release process.

## Attribution

The XXH32 implementation is derived from
[github.com/harsh16coder/xxhash](https://github.com/harsh16coder/xxhash) (MIT).
The HighwayHash implementation is derived from
[github.com/minio/highwayhash](https://github.com/minio/highwayhash)
(Apache-2.0). See the source file headers for the original notices.
