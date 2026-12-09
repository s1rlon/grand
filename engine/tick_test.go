package engine

import "testing"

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
