package engine

import "testing"

// Step 3 tests: world model + deterministic construction.

func TestNewWorldIsSeedDeterministic(t *testing.T) {
	w1 := NewWorld(42)
	w2 := NewWorld(42)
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
	w := NewWorld(42)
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
	w1 := NewWorld(1)
	w2 := NewWorld(2)
	if w1.StateHash() == w2.StateHash() {
		t.Fatal("different seeds produced identical worlds")
	}
}

func TestPartitionsAreCompleteAndOrdered(t *testing.T) {
	w := NewWorld(42)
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
