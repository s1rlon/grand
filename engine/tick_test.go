package engine

import (
	"testing"

	"github.com/s1rlon/grand/engine/construction"
)

// Step 5 tests: phase-parallel tick skeleton.

func TestAdvanceDaysAdvancesExactlyOneDayPerTick(t *testing.T) {
	w := NewWorld(42, testDefinitions())
	for i := 1; i <= 30; i++ {
		w.AdvanceDays(1)
		if w.Day != Day(i) {
			t.Fatalf("after %d single-day ticks, Day = %d, want %d", i, w.Day, i)
		}
	}
}

func TestAdvanceDaysZeroIsNoOp(t *testing.T) {
	w := NewWorld(42, testDefinitions())
	before := w.StateHash()
	w.AdvanceDays(0)
	if w.Day != 0 {
		t.Fatalf("Day = %d after zero ticks, want 0", w.Day)
	}
	if w.StateHash() != before {
		t.Fatal("AdvanceDays(0) changed world state")
	}
}

func TestTickSkeletonIsRaceCleanAndDeterministic(t *testing.T) {
	// Exercises the goroutine-per-partition skeleton under `go test -race`.
	// Determinism of the fixed reduction order is asserted in the smoke tests
	// below (same seed -> same state hash and history digest).
	w := NewWorld(42, testDefinitions())
	w.AdvanceDays(365)
	if w.Day != 365 {
		t.Fatalf("Day = %d after 365 ticks, want 365", w.Day)
	}
}

// Step 7 smoke tests: same seed -> same hash; different seed -> different hash.

func TestSmokeSameSeedSameHash(t *testing.T) {
	const (
		seed = 42
		days = 365
	)
	w1 := NewWorld(seed, testDefinitions())
	w1.AdvanceDays(days)
	w2 := NewWorld(seed, testDefinitions())
	w2.AdvanceDays(days)

	if w1.StateHash() != w2.StateHash() {
		t.Fatalf("same seed produced different final hashes:\n%s\n%s", w1.StateHash(), w2.StateHash())
	}
	if w1.HistoryDigest() != w2.HistoryDigest() {
		t.Fatalf("same seed produced different history digests: %d vs %d", w1.HistoryDigest(), w2.HistoryDigest())
	}
}

func TestSmokeDifferentSeedDifferentHash(t *testing.T) {
	const days = 365
	w1 := NewWorld(42, testDefinitions())
	w1.AdvanceDays(days)
	w2 := NewWorld(43, testDefinitions())
	w2.AdvanceDays(days)

	if w1.StateHash() == w2.StateHash() {
		t.Fatal("different seeds produced identical final hashes")
	}
	if w1.HistoryDigest() == w2.HistoryDigest() {
		t.Fatal("different seeds produced identical history digests")
	}
}

// Step 5 tests (Issue #12): hash sensitivity to construction definitions
// (engine-level, no file I/O). Same seed + same defs -> same hash and
// history digest is covered by TestSmokeSameSeedSameHash above.
func TestSmokeDifferentDefinitionsDifferentHash(t *testing.T) {
	const days = 365
	defsA := testDefinitions()
	defsB := []construction.Definition{
		{ID: 1, Name: "hut", DurationDays: 10, DevelopmentDelta: 5},
		{ID: 2, Name: "long wall", DurationDays: 300, DevelopmentDelta: 1},
		{ID: 3, Name: "shrine", DurationDays: 45, DevelopmentDelta: 2},
	}

	wA := NewWorld(42, defsA)
	wA.AdvanceDays(days)
	wB := NewWorld(42, defsB) // same seed, different definitions
	wB.AdvanceDays(days)

	if wA.StateHash() == wB.StateHash() {
		t.Fatal("different construction definitions produced identical final hashes")
	}
	if wA.HistoryDigest() == wB.HistoryDigest() {
		t.Fatal("different construction definitions produced identical history digests")
	}
}

// Step 3 tests (Issue #12): the construction phase.

func TestConstructionCompletesExactlyOnDurationDay(t *testing.T) {
	defs := testDefinitions()
	w := NewWorld(42, defs)

	q0 := w.Queues[0]
	def, ok := construction.Lookup(defs, q0.ProjectID)
	if !ok {
		t.Fatalf("location 0 queued unknown project %d", q0.ProjectID)
	}
	d := def.DurationDays

	// Day d-1: still in progress, no effect applied yet.
	w.AdvanceDays(int(d) - 1)
	if w.Day != Day(d-1) {
		t.Fatalf("Day = %d after %d ticks, want %d", w.Day, d-1, d-1)
	}
	if w.Queues[0].Idle() {
		t.Fatalf("location 0 queue completed before day %d", d)
	}
	if w.Queues[0].ProgressDays != d-1 {
		t.Fatalf("location 0 progress = %d, want %d", w.Queues[0].ProgressDays, d-1)
	}
	if w.Locations[0].Development != 0 {
		t.Fatalf("location 0 development = %d before completion, want 0", w.Locations[0].Development)
	}

	// Day d: completes exactly on day d — development bumped, queue cleared.
	w.AdvanceDays(1)
	if w.Day != Day(d) {
		t.Fatalf("Day = %d after %d ticks, want %d", w.Day, d, d)
	}
	if w.Locations[0].Development != def.DevelopmentDelta {
		t.Fatalf("location 0 development = %d after completion, want %d", w.Locations[0].Development, def.DevelopmentDelta)
	}
	if !w.Queues[0].Idle() {
		t.Fatal("location 0 queue not cleared after completion")
	}
	if w.Queues[0].ProgressDays != 0 {
		t.Fatalf("location 0 progress = %d after completion, want 0", w.Queues[0].ProgressDays)
	}
}

func TestConstructionIdleLocationNoOp(t *testing.T) {
	defs := testDefinitions()
	w := NewWorld(42, defs)

	// Past the longest duration (60 days): every location has completed its
	// one project and idled.
	w.AdvanceDays(100)
	for i := range w.Queues {
		if !w.Queues[i].Idle() {
			t.Fatalf("location %d still queued after 100 days", w.Locations[i].ID)
		}
		if w.Locations[i].Development <= 0 {
			t.Fatalf("location %d has development %d after completion, want > 0", w.Locations[i].ID, w.Locations[i].Development)
		}
	}

	// Idle ticks change nothing but the day counter.
	devBefore := make([]int64, numLocations)
	qBefore := make([]construction.Queue, numLocations)
	for i := range w.Locations {
		devBefore[i] = w.Locations[i].Development
		qBefore[i] = w.Queues[i]
	}
	w.AdvanceDays(10)
	for i := range w.Locations {
		if w.Locations[i].Development != devBefore[i] {
			t.Fatalf("idle location %d development changed: %d -> %d", w.Locations[i].ID, devBefore[i], w.Locations[i].Development)
		}
		if w.Queues[i] != qBefore[i] {
			t.Fatalf("idle location %d queue changed: %+v -> %+v", w.Locations[i].ID, qBefore[i], w.Queues[i])
		}
	}
}
