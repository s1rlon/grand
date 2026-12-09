// Package engine is the pure, deterministic simulation library for grand.
//
// Determinism contract (enforced across this package):
//
//   - Discrete integer Day counter (+1 per tick). No wall-clock time, no
//     floating-point time, and no floats in sim state anywhere.
//   - Only explicitly seeded RNG (see newRNG). The global math/rand functions
//     are BANNED inside engine/ (they draw from a globally, randomly seeded
//     source and are not reproducible across processes).
//   - No map iteration on sim paths. Go randomizes map iteration order by
//     design, so every keyed collection here is a slice kept in stable-ID /
//     key order; traversals are ordered by construction.
//   - Per-partition RNG streams are derived from (seed, day, phase, partition)
//     via the single pure function deriveSeed — never from scheduling timing.
//   - engine/ imports no I/O packages (os, net, io, log); fmt is used for
//     errors only. All OS interaction lives in cmd/grand.
package engine

import "math/rand"

// Day is a discrete integer day counter. The simulation advances in whole
// days; there is no wall-clock time and no floating-point time in sim state.
type Day int64

// Advance returns the next day. The tick-advance rule is exactly +1 per tick.
func (d Day) Advance() Day { return d + 1 }

// newRNG returns a deterministic RNG seeded explicitly from seed.
//
// This is the only way engine/ obtains randomness. The global math/rand
// functions (rand.Int, rand.Intn, rand.Float64, ...) are banned here: they
// use a global source that is randomly seeded at startup and therefore not
// reproducible across processes. Always construct a generator from an
// explicit seed (world seed, or deriveSeed for a per-partition stream).
func newRNG(seed int64) *rand.Rand {
	return rand.New(rand.NewSource(seed))
}

// deriveSeed is the single pure function mapping (worldSeed, day, phase,
// partition) to the int64 seed for that partition's RNG stream. It is
// deterministic and side-effect free: same inputs always yield the same
// output, with no dependence on global state or scheduling timing. The
// encoding is FNV-1a (64-bit) over the big-endian bytes of the four values.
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
