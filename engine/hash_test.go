package engine

import "testing"

// Step 4 tests: canonical state hash.

func TestStateHashIdenticalStateIdenticalHash(t *testing.T) {
	w := NewWorld(42, testDefinitions())
	first := w.StateHash()
	second := w.StateHash()
	if first != second {
		t.Fatalf("identical state produced different hashes: %s vs %s", first, second)
	}
	if len(first) != 64 { // SHA-256 hex is 64 chars
		t.Fatalf("hash %q is not 64 hex chars", first)
	}
}

func TestStateHashFieldPerturbationsChangeHash(t *testing.T) {
	base := NewWorld(42, testDefinitions())
	baseHash := base.StateHash()

	cases := []struct {
		name string
		mut  func(w *World)
	}{
		{"seed", func(w *World) { w.Seed++ }},
		{"day", func(w *World) { w.Day = w.Day.Advance() }},
		{"location.id", func(w *World) { w.Locations[0].ID++ }},
		{"location.region", func(w *World) { w.Locations[0].Region = (w.Locations[0].Region + 1) % numPartitions }},
		{"location.development", func(w *World) { w.Locations[0].Development++ }},
		{"queue.projectId", func(w *World) { w.Queues[0].ProjectID++ }},
		{"queue.progressDays", func(w *World) { w.Queues[0].ProgressDays++ }},
		{"pop.id", func(w *World) { w.Pops[0].ID++ }},
		{"pop.homeLocation", func(w *World) { w.Pops[0].HomeLocation++ }},
		{"pop.size", func(w *World) { w.Pops[0].Size++ }},
	}
	for _, tc := range cases {
		w := NewWorld(42, testDefinitions())
		tc.mut(w)
		if w.StateHash() == baseHash {
			t.Errorf("perturbing %s did not change the state hash", tc.name)
		}
	}
}
