package engine

import (
	"math/rand/v2"
	"strconv"
	"sync"

	"github.com/s1rlon/grand/engine/construction"
)

// Phase is one step of a daily tick, run in a fixed order. The phase list is
// the engine's documented extension point: construction (Issue #12) is the
// first phase with a real body; every other phase is still a no-op stub
// (stubPhase) whose real logic lands in a later slice. The order below is
// the canonical tick order.
type Phase int

const (
	PhaseProduction Phase = iota
	PhaseConstruction
	PhaseConsumption
	PhasePopGrowth
	PhaseMarketsTrade
	PhaseMigration
	PhaseDiplomacyWar
	PhaseEvents
	numPhases
)

// phaseNames gives each phase a stable name (debugging aid), indexed by Phase.
var phaseNames = [numPhases]string{
	PhaseProduction:   "production",
	PhaseConstruction: "construction",
	PhaseConsumption:  "consumption",
	PhasePopGrowth:    "pop-growth",
	PhaseMarketsTrade: "markets/trade",
	PhaseMigration:    "migration",
	PhaseDiplomacyWar: "diplomacy/war",
	PhaseEvents:       "events",
}

func (p Phase) String() string {
	if p >= 0 && p < numPhases {
		return phaseNames[p]
	}
	return "phase(" + strconv.Itoa(int(p)) + ")"
}

// AdvanceDays runs the phase-parallel tick skeleton for n days.
//
// Each day advances the discrete Day counter by exactly 1, then runs every
// phase in the fixed order above. Within a phase, each region partition is
// processed by its own goroutine; a WaitGroup barrier synchronizes at the
// phase boundary, and per-partition results are reduced in partition-index
// order — independent of goroutine completion order. Each partition's RNG
// stream is derived from (seed, day, phase, partition) via deriveSeed, never
// from scheduling timing.
func (w *World) AdvanceDays(n int) {
	for i := 0; i < n; i++ {
		w.Day = w.Day.Advance()
		for p := Phase(0); p < numPhases; p++ {
			w.runPhase(p)
		}
	}
}

// runPhase executes one phase across all region partitions in parallel and
// reduces the results in partition-index order.
func (w *World) runPhase(p Phase) {
	var wg sync.WaitGroup
	wg.Add(w.partitions)
	for k := 0; k < w.partitions; k++ {
		// partition is passed explicitly (not captured) so each goroutine
		// writes only results[partition]. The barrier below establishes
		// happens-before, so completion order cannot affect the outcome.
		go func(partition int) {
			defer wg.Done()
			if p == PhaseConstruction {
				// Real phase body: advances this partition's construction
				// queues through partition-disjoint authoritative state.
				// Needs no RNG stream — progress is deterministic (+1/day).
				constructionPhase(w, w.partLocIdx[partition], &w.results[partition])
				return
			}
			rng := newRNG(deriveSeed(uint64(w.Seed), uint64(w.Day), uint64(p), uint64(partition)))
			stubPhase(w.partLocs[partition], rng, &w.results[partition])
		}(k)
	}
	wg.Wait() // barrier: every partition finished before we reduce.

	// Fixed reduction order: partition-index order (0..K-1), regardless of
	// which goroutine finished first.
	var phaseDigest uint64
	for k := 0; k < w.partitions; k++ {
		phaseDigest = mix(phaseDigest, w.results[k])
	}
	w.history = mix(w.history, phaseDigest)
}

// HistoryDigest returns a deterministic digest of the tick history: every
// day, phase, and partition folded in fixed order (phase order, then
// partition-index order). Same seed + same number of days -> same digest,
// across processes. It is separate from StateHash (which covers world state
// only) and exists to make the skeleton's fixed reduction order observable
// and testable.
func (w *World) HistoryDigest() uint64 { return w.history }

// stubPhase is a no-op placeholder for a real phase implementation — the
// documented extension point where each phase's actual logic will land in a
// later slice. It never mutates world state. It only exercises the
// determinism contract: it draws from the per-partition RNG stream and folds
// the partition's locations (stable-ID order) into a deterministic digest so
// the fixed partition-index reduction is real and race-checkable.
func stubPhase(locs []Location, rng *rand.Rand, out *uint64) {
	acc := rng.Uint64()        // per-partition RNG stream, deterministic
	for _, loc := range locs { // ascending by stable ID
		acc = mix(acc, uint64(loc.ID))
	}
	*out = acc
}

// constructionPhase advances every location in this partition's construction
// queue by one day and applies completions. It is the first real phase body
// (Issue #12); the other seven phases still run stubPhase.
//
// Determinism: locIdx is precomputed ascending by location ID (stable
// traversal, no map iteration); mutations touch only partition-disjoint
// indices of authoritative World state (Locations, Queues), so partitions
// cannot race, and the post-advance per-location state is folded into the
// partition digest in ascending-ID order, keeping the HistoryDigest contract
// meaningful. No RNG stream is drawn: progress is fully deterministic.
//
// A queued project advances +1 day per tick. When progress reaches the
// project's duration, the location's development gains the project's delta
// and the queue clears — the location idles (no re-queue this slice).
func constructionPhase(w *World, locIdx []int, out *uint64) {
	acc := uint64(0)
	for _, i := range locIdx { // ascending by location ID
		loc := &w.Locations[i]
		q := &w.Queues[i]
		if !q.Idle() {
			q.ProgressDays++
			def, ok := construction.Lookup(w.Defs, q.ProjectID)
			if !ok {
				// Unreachable: queues only ever hold IDs assigned from
				// w.Defs at NewWorld. If it ever happened, this
				// location's completion check and digest fold would be
				// skipped for this tick (its progress above was already
				// advanced).
				continue
			}
			if q.ProgressDays >= def.DurationDays {
				loc.Development += def.DevelopmentDelta
				q.ProjectID = construction.IdleProjectID
				q.ProgressDays = 0
			}
		}
		// Fold post-advance state in ascending-ID order.
		acc = mix(acc, uint64(loc.ID))
		acc = mix(acc, uint64(loc.Development))
		acc = mix(acc, uint64(q.ProjectID))
		acc = mix(acc, uint64(q.ProgressDays))
	}
	*out = acc
}

// mix is a deterministic 64-bit mixing step (splitmix64 finalizer applied to
// a ^ b plus the golden-ratio constant) used to fold values in a fixed order.
// Pure: same inputs -> same output, no global state.
func mix(a, b uint64) uint64 {
	z := a ^ b
	z += 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}
