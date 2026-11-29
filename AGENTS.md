# AGENTS.md

Developer guide for the `xxhash` package. Keep the package dependency-free and
the public API stable once v1.0.0 is tagged.

## What this repository is

A single Go package (`github.com/malivvan/xxhash`, package name `xxhash`) that
implements four digests with one API shape:

- XXH32 (`Hash32`)
- XXH3-64 (`Hash64`)
- XXH3-128 (`Hash128`)
- HighwayHash-256 (`Hash256`)

Every digest implements `hash.Hash` plus `Seed([]byte)`, collected in the
`Hash` interface in `hash.go`.

## Layout

| Path | Purpose |
| --- | --- |
| `hash.go` | Constants, XXH3 secret key, `Hash` interface, shared unsafe helpers, XXH3 avalanche helpers, CPU/HWCAP detection helpers |
| `hash32.go`, `hash32_asm.go` | XXH32 digest |
| `hash64.go`, `hash64_seed.go` | XXH3-64 digest and seeded one-shot core |
| `hash128.go`, `hash128_seed.go` | XXH3-128 digest and seeded one-shot core |
| `hash256.go`, `hash256_generic.go` | HighwayHash-256 digest and generic implementation |
| `hash256_{amd64,arm64,ppc64le}.go` | HighwayHash architecture selection |
| `hash256_*.s` | HighwayHash assembly kernels |
| `simd_generic.go` | Scalar XXH3 accumulation and scrambling |
| `simd_amd64.go` | amd64 cpu feature detection and SIMD dispatch |
| `simd_arm64.go`, `simd_other.go` | Other architecture dispatch |
| `simd_*_amd64.s`, `simd_neon_arm64.s` | XXH3 SIMD kernels |
| `hash_test.go` | Cross-implementation vectors, streaming tests, shared test helpers |
| `hash32_test.go`, `hash64_test.go`, `hash128_test.go`, `hash256_test.go` | Per-algorithm tests and benchmarks |
| `hash256_vectors_test.go` | Frozen HighwayHash golden vectors |

## Build and test

```sh
go build ./...
go test ./...
go test -race ./...
go vet ./...
gofmt -l .
```

Coverage is required to stay at 100% of statements on the amd64 test build:

```sh
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

Run the scalar/no-assembly path and cross-builds before changing dispatch:

```sh
go test -tags noasm ./...
GOOS=linux   GOARCH=386     GO386=softfloat go build ./...
GOOS=linux   GOARCH=arm64   go build ./...
GOOS=linux   GOARCH=arm     go build ./...
GOOS=darwin  GOARCH=amd64   go build ./...
GOOS=darwin  GOARCH=arm64   go build ./...
GOOS=windows GOARCH=amd64   go build ./...
```

## API invariants

- `Sum` appends the digest bytes (big-endian for the XXH digests, canonical
  HighwayHash bytes for `Hash256`) and must not mutate hash state.
- `Size` is 4, 8, 16 or 32 bytes; `BlockSize` is 16, 64, 64 or 32.
- `Reset` keeps the configured seed/key. `Seed` resets and replaces it.
- A zero-value digest must be usable; initialise lazily on the first
  `Write`/`Sum`.
- Seed/key lengths are strict and panic on mismatch:
  - `Hash32`: 4 bytes (`uint32`, big-endian)
  - `Hash64`, `Hash128`: 8 bytes (`uint64`, big-endian)
  - `Hash256`: 32 bytes, copied directly as the HighwayHash key (not decoded
    as an integer)
- Constructors: `New32`, `New64`, `New128`, `New256` use zero seeds/keys;
  `NewSeed32`, `NewSeed64`, `NewSeed128`, `NewSeed256` take byte slices.
- One-shot helpers `Sum32`, `Sum64`, `Sum128`, `Sum256` and their `SumSeed*`
  variants hash `string`/`[]byte` values. They panic on zero values,
  unsupported types, invalid seed lengths, and all-zero seeds/keys. Outputs
  are `Size` bytes and guaranteed not to be all zero.
- `Write` and `Sum` on the XXH3 digests must stay allocation-free; `TestEscapes`
  enforces this.

## SIMD dispatch

`hash64.go`, `hash64_seed.go`, `hash128.go`, `hash128_seed.go` call only:

- `accumulate` for one-shot inputs,
- `accumulateTail` for the final partial buffer after full blocks,
- `accumulateBlock` for a full block during streaming,
- `accumulateBlocks` for bulk blocks.

Each architecture file supplies these functions; do not reintroduce
`hasAVX2`/`hasNEON` branches in shared hash code. `hasAVX2`, `hasSSE2`,
`hasAVX512` are variables only on amd64 so tests can force a path.

The AVX512 assembly kernels check `avx512Disabled` at entry. Tests set it to
exercise AVX512 dispatch without executing AVX512 instructions on unsupported
CPUs. Keep that guard in place when changing the AVX512 kernels.

CPU feature detection lives in `hash.go` (`detectX86Features`,
`parseX86Features`, `hasHWCAP`, `auxvHasHWCAP`) and is unit tested with fakes.
The amd64 `cpuid`/`xgetbv` assembly is at the end of
`simd_sse_amd64.s`. Non-amd64 builds provide Go stubs.

## Tests and coverage

- Golden XXH3-64/128 vectors live in `hash_test.go`; HighwayHash vectors in
  `hash256_vectors_test.go`. Do not regenerate them casually.
- The compatibility vectors run every length in generic mode, but sample the
  SIMD modes (and the `avx512Switch` size sweep) to keep the suite fast. Keep
  the sampling thresholds unless you are chasing an architecture-specific bug.
- Cover all dispatch modes with `withGeneric`, `withSSE2`, `withAVX2` and
  `withAVX512` where applicable. On non-amd64 platforms these are pass-through
  helpers.
- Test streaming against one-shot output across uneven chunk sizes, including
  the `updateString` bridge path.
- Test zero-value digests and panic paths.
- Keep `go test -cover` at 100.0%. Hardware-gated AVX512 dispatch is made
  testable through the `avx512Disabled` guard.

## Benchmarks

Benchmarks must not allocate inside the measured loop and should write into a
preallocated output buffer:

```sh
go test -run '^$' -bench . -benchmem -benchtime=100ms
```

The release workflow runs the same suite with `-benchtime=200ms` and formats
the output into the release body. If you add a new algorithm, add a
`Benchmark<Type>Fixed` and a seeded benchmark so it appears in releases.

## CI and releases

- `.github/workflows/ci.yml` runs unit tests on Linux/macOS/Windows, the race
  detector with coverage on Linux, `go vet`, and cross-builds.
- Coverage is uploaded to Codecov with the repository secret
  `CODECOV_TOKEN`.
- `.github/workflows/release.yml` is triggered by pushed semver tags
  (`v*.*.*`). It waits for the test job (`needs: test`), validates the tag,
  runs the benchmark suite, formats it, and creates the GitHub release with
  the benchmark table in the body.

To cut a release, push a semver tag:

```sh
git tag v1.0.0
git push origin v1.0.0
```

## Conventions

- Keep the package dependency-free; `go.mod` must contain only the module and
  Go directive.
- Run `gofmt` on Go files. Assembly files keep their existing formatting.
- Do not add vendor directories or committed IDE metadata. `.idea/` is ignored.
- Keep copyright/license notices required by derived sources intact where they
  exist in the source files.
- Prefer table-driven tests and explicit size lists over random-only coverage.
