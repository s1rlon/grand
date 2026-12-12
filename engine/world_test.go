package engine

import (
	"slices"
	"testing"

	"github.com/s1rlon/grand/engine/construction"
)

// testDefinitions is the shared in-memory definition set for engine tests.
// Engine tests never touch the file system (content loading is cmd/grand's
// job); this mirrors data/construction/definitions.json and is valid per
// construction.Validate, ascending by ID.
func testDefinitions() []construction.Definition {
	return []construction.Definition{
		{ID: 1, Name: "palisade", DurationDays: 20, DevelopmentDelta: 1},
		{ID: 2, Name: "stone walls", DurationDays: 40, DevelopmentDelta: 2},
		{ID: 3, Name: "granary", DurationDays: 30, DevelopmentDelta: 1},
		{ID: 4, Name: "market square", DurationDays: 60, DevelopmentDelta: 3},
	}
}

// hasDefinitionID reports whether defs holds an entry with id (linear scan —
// no maps anywhere in the engine tree, tests included).
func hasDefinitionID(defs []construction.Definition, id int64) bool {
	for _, d := range defs {
		if d.ID == id {
			return true
		}
	}
	return false
}

// Step 3 tests: world model + deterministic construction.

func TestNewWorldIsSeedDeterministic(t *testing.T) {
	w1 := NewWorld(42, testDefinitions())
	w2 := NewWorld(42, testDefinitions())
	if w1.StateHash() != w2.StateHash() {
		t.Fatal("same seed produced different worlds")
	}
	if len(w1.Locations) != numLocations {
		t.Fatalf("got %d locations, want %d", len(w1.Locations), numLocations)
	}
	if len(w1.Pops) != numPops {
		t.Fatalf("got %d pops, want %d", len(w1.Pops), numPops)
	}
}

func TestNewWorldIDsAreAscendingAndContiguous(t *testing.T) {
	w := NewWorld(42, testDefinitions())
	for i, loc := range w.Locations {
		if loc.ID != int64(i) {
			t.Fatalf("location at index %d has ID %d", i, loc.ID)
		}
		if loc.Region < 0 || loc.Region >= numPartitions {
			t.Fatalf("location %d has out-of-range region %d", loc.ID, loc.Region)
		}
	}
	for i, pop := range w.Pops {
		if pop.ID != int64(i) {
			t.Fatalf("pop at index %d has ID %d", i, pop.ID)
		}
		if pop.HomeLocation < 0 || pop.HomeLocation >= numLocations {
			t.Fatalf("pop %d has home location %d out of range", pop.ID, pop.HomeLocation)
		}
		if pop.Size <= 0 {
			t.Fatalf("pop %d has non-positive size %d", pop.ID, pop.Size)
		}
	}
}

func TestNewWorldDifferentSeedsDiverge(t *testing.T) {
	w1 := NewWorld(1, testDefinitions())
	w2 := NewWorld(2, testDefinitions())
	if w1.StateHash() == w2.StateHash() {
		t.Fatal("different seeds produced identical worlds")
	}
}

// TestNewWorldSeedsOffsetByLegacyModulusProduceDistinctWorlds is the Issue
// #19 regression: seeds offset by the legacy math/rand.NewSource modulus
// (2^31-1) used to generate identical worlds because the seed was truncated
// modulo 2^31-1 before seeding. Compare the actual sim state (Locations and
// Pops), NOT StateHash — StateHash only differed pre-fix because it hashes
// w.Seed itself. The negative-seed pair (-1 vs -1+(2^31-1)) is the audit's
// verified collision; both pairs must differ post-fix.
func TestNewWorldSeedsOffsetByLegacyModulusProduceDistinctWorlds(t *testing.T) {
	const offset = int64(1)<<31 - 1
	for _, seed := range []int64{1, 42, -1} {
		w1 := NewWorld(seed, testDefinitions())
		w2 := NewWorld(seed+offset, testDefinitions())
		if slices.Equal(w1.Locations, w2.Locations) {
			t.Fatalf("seeds %d and %d produced identical Locations", seed, seed+offset)
		}
		if slices.Equal(w1.Pops, w2.Pops) {
			t.Fatalf("seeds %d and %d produced identical Pops", seed, seed+offset)
		}
	}
}

func TestPartitionsAreCompleteAndOrdered(t *testing.T) {
	w := NewWorld(42, testDefinitions())
	total := 0
	for k, part := range w.partLocs {
		if k >= numPartitions {
			t.Fatalf("unexpected partition %d", k)
		}
		for _, loc := range part {
			if loc.Region != k {
				t.Fatalf("location %d in partition %d has region %d", loc.ID, k, loc.Region)
			}
			total++
		}
		// Each partition's slice must be ascending by ID (sorted-ID bucketing).
		for i := 1; i < len(part); i++ {
			if part[i].ID <= part[i-1].ID {
				t.Fatalf("partition %d is not ascending by ID", k)
			}
		}
	}
	if total != numLocations {
		t.Fatalf("partitions hold %d locations, want %d", total, numLocations)
	}
}

// Step 2 tests (Issue #12): construction state + seeded placeholder assignment.

func TestNewWorldAssignsOneProjectPerLocation(t *testing.T) {
	defs := testDefinitions()
	w := NewWorld(42, defs)

	if len(w.Queues) != len(w.Locations) {
		t.Fatalf("Queues has %d entries, want %d (parallel to Locations)", len(w.Queues), len(w.Locations))
	}
	if len(w.Defs) != len(defs) {
		t.Fatalf("World.Defs has %d definitions, want %d", len(w.Defs), len(defs))
	}
	for i, q := range w.Queues {
		if q.Idle() {
			t.Fatalf("location %d starts idle; every location must get exactly one project", w.Locations[i].ID)
		}
		if !hasDefinitionID(defs, q.ProjectID) {
			t.Fatalf("location %d queued unknown project id %d", w.Locations[i].ID, q.ProjectID)
		}
		if q.ProgressDays != 0 {
			t.Fatalf("location %d queue starts with progress %d, want 0", w.Locations[i].ID, q.ProgressDays)
		}
		if w.Locations[i].Development != 0 {
			t.Fatalf("location %d starts with development %d, want 0", w.Locations[i].ID, w.Locations[i].Development)
		}
	}
}

func TestNewWorldAssignmentIsSeedAndDefsDeterministic(t *testing.T) {
	defs := testDefinitions()
	w1 := NewWorld(42, defs)
	w2 := NewWorld(42, defs)
	for i := range w1.Queues {
		if w1.Queues[i] != w2.Queues[i] {
			t.Fatalf("same seed + same defs produced different queues at index %d", i)
		}
	}
	if w1.StateHash() != w2.StateHash() {
		t.Fatal("same seed + same defs produced different worlds")
	}

	// A different seed redraws the seeded-chance assignment (fixed seeds:
	// this comparison is itself deterministic).
	w3 := NewWorld(43, defs)
	same := true
	for i := range w1.Queues {
		if w1.Queues[i] != w3.Queues[i] {
			same = false
			break
		}
	}
	if same {
		t.Fatal("different seeds produced an identical placeholder assignment")
	}
}

func TestPartIdxAreCompleteDisjointAndOrdered(t *testing.T) {
	w := NewWorld(42, testDefinitions())

	seen := make([]bool, numLocations)
	total := 0
	for k, idxs := range w.partLocIdx {
		if k >= numPartitions {
			t.Fatalf("unexpected partition %d", k)
		}
		for _, i := range idxs {
			if i < 0 || i >= numLocations {
				t.Fatalf("partition %d holds out-of-range location index %d", k, i)
			}
			if w.Locations[i].Region != k {
				t.Fatalf("location index %d in partition %d has region %d", i, k, w.Locations[i].Region)
			}
			if seen[i] {
				t.Fatalf("location index %d appears in two partitions", i)
			}
			seen[i] = true
			total++
		}
		// Indices must be ascending (locations are ascending by ID, so the
		// index order is a stable-ID order too).
		for j := 1; j < len(idxs); j++ {
			if idxs[j] <= idxs[j-1] {
				t.Fatalf("partition %d indices are not ascending", k)
			}
		}
	}
	if total != numLocations {
		t.Fatalf("partition index slices hold %d locations, want %d", total, numLocations)
	}
}
