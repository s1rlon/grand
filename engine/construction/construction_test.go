package construction

import "testing"

// Step 1 tests: construction schema, pure validation, ordering, lookup.

func testDefs() []Definition {
	return []Definition{
		{ID: 3, Name: "granary", DurationDays: 30, DevelopmentDelta: 1},
		{ID: 1, Name: "palisade", DurationDays: 20, DevelopmentDelta: 1},
		{ID: 2, Name: "stone walls", DurationDays: 40, DevelopmentDelta: 2},
	}
}

func TestValidateAcceptsValidSet(t *testing.T) {
	if err := Validate(testDefs()); err != nil {
		t.Fatalf("valid set rejected: %v", err)
	}
}

func TestValidateRejectsEmptySet(t *testing.T) {
	if err := Validate(nil); err == nil {
		t.Fatal("empty definition set accepted")
	}
	if err := Validate([]Definition{}); err == nil {
		t.Fatal("empty (non-nil) definition set accepted")
	}
}

func TestValidateRejectsDuplicateIDs(t *testing.T) {
	defs := []Definition{
		{ID: 1, Name: "a", DurationDays: 10, DevelopmentDelta: 1},
		{ID: 2, Name: "b", DurationDays: 10, DevelopmentDelta: 1},
		{ID: 1, Name: "c", DurationDays: 10, DevelopmentDelta: 1},
	}
	if err := Validate(defs); err == nil {
		t.Fatal("duplicate ids accepted")
	}
}

func TestValidateRejectsNonPositiveDuration(t *testing.T) {
	zero := []Definition{{ID: 1, Name: "a", DurationDays: 0, DevelopmentDelta: 1}}
	if err := Validate(zero); err == nil {
		t.Fatal("duration_days == 0 accepted")
	}
	negative := []Definition{{ID: 1, Name: "a", DurationDays: -5, DevelopmentDelta: 1}}
	if err := Validate(negative); err == nil {
		t.Fatal("duration_days < 0 accepted")
	}
}

func TestOrderedSortsAscendingByIDWithoutMutatingInput(t *testing.T) {
	in := testDefs() // deliberately unordered: ids 3, 1, 2
	out := Ordered(in)

	wantIDs := []int64{1, 2, 3}
	for i, want := range wantIDs {
		if out[i].ID != want {
			t.Fatalf("Ordered output id at %d = %d, want %d", i, out[i].ID, want)
		}
	}
	// Purity: the input slice is untouched.
	for i, def := range in {
		if def.ID != testDefs()[i].ID {
			t.Fatalf("Ordered mutated its input at index %d", i)
		}
	}
}

func TestOrderedUnsortedInputOrderedDeterministically(t *testing.T) {
	in := testDefs()
	first := Ordered(in)
	second := Ordered(in)
	if len(first) != len(second) {
		t.Fatalf("Ordered length differs across calls: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("Ordered is not deterministic at index %d", i)
		}
	}
}

func TestOrderedEmptySet(t *testing.T) {
	out := Ordered(nil)
	if len(out) != 0 {
		t.Fatalf("Ordered(nil) returned %d definitions, want 0", len(out))
	}
}

func TestLookupFoundAndNotFound(t *testing.T) {
	defs := testDefs()
	def, ok := Lookup(defs, 2)
	if !ok {
		t.Fatal("Lookup missed an existing id")
	}
	if def.Name != "stone walls" || def.DurationDays != 40 {
		t.Fatalf("Lookup returned the wrong definition: %+v", def)
	}
	if _, ok := Lookup(defs, 99); ok {
		t.Fatal("Lookup found a non-existent id")
	}
}

func TestQueueIdleSentinel(t *testing.T) {
	idle := Queue{ProjectID: IdleProjectID, ProgressDays: 0}
	if !idle.Idle() {
		t.Fatal("sentinel queue reports not idle")
	}
	queued := Queue{ProjectID: 1, ProgressDays: 0}
	if queued.Idle() {
		t.Fatal("queued project reports idle")
	}
}
