// Package engine is the pure, deterministic simulation library for grand.
//
// Determinism contract (enforced across this package):
//
//   - Discrete integer Day counter (+1 per tick). No wall-clock time, no
//     floating-point time, and no floats in sim state anywhere.
//   - Only explicitly seeded RNG (see newRNG). The global functions of both
//     math/rand and math/rand/v2 are BANNED inside engine/ (they draw from a
//     globally, randomly seeded source and are not reproducible across
//     processes).
//   - No map iteration on sim paths. Go randomizes map iteration order by
//     design, so every keyed collection here is a slice kept in stable-ID /
//     key order; traversals are ordered by construction.
//   - Per-partition RNG streams are derived from (seed, day, phase, partition)
//     via the single pure function deriveSeed — never from scheduling timing.
//   - engine/ imports no I/O packages (os, net, io, log); fmt is used for
//     errors only. All OS interaction lives in cmd/grand.
package engine

import "math/rand/v2"

// Day is a discrete integer day counter. The simulation advances in whole
// days; there is no wall-clock time and no floating-point time in sim state.
type Day int64

// Advance returns the next day. The tick-advance rule is exactly +1 per tick.
func (d Day) Advance() Day { return d + 1 }

// newRNG returns a deterministic RNG seeded explicitly from seed, using
// math/rand/v2's PCG generator seeded from two full 64-bit words. Legacy
// math/rand.NewSource truncated its seed modulo 2^31-1, colliding seeds that
// differ only above bit 31 (Issue #19); v2's full-width seeding removes that
// truncation.
//
// This is the only way engine/ obtains randomness. The global functions of
// math/rand and math/rand/v2 (rand.Int64, rand.IntN, rand.Float64, ...) are
// banned here: they draw from a global source that is randomly seeded at
// startup and therefore not reproducible across processes. Always construct
// a generator from an explicit seed (world seed, or deriveSeed for a
// per-partition stream).
func newRNG(seed int64) *rand.Rand {
	// Expand the single int64 into the two full 64-bit words PCG wants.
	// mixSeed is a bijection on uint64, so distinct int64 seeds always map
	// to distinct (s1, s2) pairs — different streams, no collisions, no
	// entropy truncation (the legacy NewSource reduced seeds mod 2^31-1).
	s1 := mixSeed(uint64(seed))
	s2 := mixSeed(s1)
	return rand.New(rand.NewPCG(s1, s2))
}

// mixSeed is a splitmix64-style mixing step: add the golden-ratio constant,
// then apply the xor-shift-multiply finalizer. Every step is invertible on
// uint64 (adding a constant, xor with a right-shift, and multiplying by an
// odd constant are all bijections), so mixSeed itself is a bijection:
// distinct inputs always yield distinct outputs. Used only to expand a single
// 64-bit seed into PCG's two seed words (see newRNG).
func mixSeed(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// deriveSeed is the single pure function mapping (worldSeed, day, phase,
// partition) to the int64 seed for that partition's RNG stream. It is
// deterministic and side-effect free: same inputs always yield the same
// output, with no dependence on global state or scheduling timing. The
// encoding is FNV-1a (64-bit) over the big-endian bytes of the four values.
// newRNG expands the returned int64 into PCG's two 64-bit seed words via
// mixSeed (bijective), so the full 64-bit output reaches the stream.
func deriveSeed(worldSeed, day, phase, partition uint64) int64 {
	const (
		offset = 14695981039346656037 // FNV-1a 64-bit offset basis
		prime  = 1099511628211        // FNV-1a 64-bit prime
	)
	h := uint64(offset)
	for _, v := range [...]uint64{worldSeed, day, phase, partition} {
		for i := 7; i >= 0; i-- { // big-endian bytes, most significant first
			h ^= (v >> (8 * i)) & 0xff
			h *= prime
		}
	}
	return int64(h)
}
