package control

// Facade tests (plan #32 step 2): the shared control surface over one world —
// queries, advance, save/load — pure, thin, deterministic, mutex-guarded.

import (
	"sync"
	"testing"

	"github.com/s1rlon/grand/engine"
	"github.com/s1rlon/grand/engine/construction"
)

func testDefs() []construction.Definition {
	return []construction.Definition{
		{ID: 1, Name: "palisade", DurationDays: 20, DevelopmentDelta: 1},
		{ID: 2, Name: "stone walls", DurationDays: 40, DevelopmentDelta: 2},
		{ID: 3, Name: "granary", DurationDays: 30, DevelopmentDelta: 1},
		{ID: 4, Name: "market square", DurationDays: 60, DevelopmentDelta: 3},
	}
}

func TestGetStateReflectsWorld(t *testing.T) {
	w := engine.NewWorld(42, testDefs())
	ctl := New(w)

	st := ctl.GetState()
	if st.Seed != 42 || st.Day != 0 {
		t.Fatalf("GetState seed/day = %d/%d, want 42/0", st.Seed, st.Day)
	}
	if st.StateHash != w.StateHash() {
		t.Fatalf("GetState StateHash = %s, want %s", st.StateHash, w.StateHash())
	}
	if st.LocationCount != 32 || st.PopCount != 256 {
		t.Fatalf("GetState counts = %d/%d, want 32/256", st.LocationCount, st.PopCount)
	}
}

func TestAdvanceDaysUpdatesState(t *testing.T) {
	w := engine.NewWorld(42, testDefs())
	ctl := New(w)
	ctl.AdvanceDays(30)

	st := ctl.GetState()
	if st.Day != 30 {
		t.Fatalf("Day after AdvanceDays(30) = %d, want 30", st.Day)
	}
	// Determinism: the facade's world evolves exactly like a directly
	// advanced engine world (same seed, same days -> same hash).
	direct := engine.NewWorld(42, testDefs())
	direct.AdvanceDays(30)
	if st.StateHash != direct.StateHash() {
		t.Fatalf("StateHash after facade advance = %s, want %s", st.StateHash, direct.StateHash())
	}
}

func TestListLocationsAndPops(t *testing.T) {
	ctl := New(engine.NewWorld(42, testDefs()))

	locs := ctl.ListLocations()
	if len(locs) != 32 {
		t.Fatalf("ListLocations: got %d, want 32", len(locs))
	}
	if locs[0].ID != 0 {
		t.Fatalf("ListLocations[0].ID = %d, want 0", locs[0].ID)
	}

	pops := ctl.ListPops()
	if len(pops) != 256 {
		t.Fatalf("ListPops: got %d, want 256", len(pops))
	}
	if pops[0].ID != 0 {
		t.Fatalf("ListPops[0].ID = %d, want 0", pops[0].ID)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	ctl := New(engine.NewWorld(42, testDefs()))
	ctl.AdvanceDays(7)
	before := ctl.GetState()

	data, err := ctl.Save()
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Save returned empty bytes")
	}

	fresh := New(engine.NewWorld(7, testDefs()))
	if err := fresh.Load(data); err != nil {
		t.Fatalf("Load: %v", err)
	}
	after := fresh.GetState()
	if after != before {
		t.Fatalf("state after save/load = %+v, want %+v", after, before)
	}
}

// TestLoadContinuationHashIdentity: save mid-run -> load into a fresh
// control -> continue: the state hash must equal an uninterrupted run's.
func TestLoadContinuationHashIdentity(t *testing.T) {
	defs := testDefs()

	saver := New(engine.NewWorld(42, defs))
	saver.AdvanceDays(10)
	data, err := saver.Save()
	if err != nil {
		t.Fatalf("Save: %v", err)
	}

	uninterrupted := engine.NewWorld(42, defs)
	uninterrupted.AdvanceDays(30)

	loader := New(engine.NewWorld(7, defs))
	if err := loader.Load(data); err != nil {
		t.Fatalf("Load: %v", err)
	}
	loader.AdvanceDays(20)

	if got, want := loader.GetState().StateHash, uninterrupted.StateHash(); got != want {
		t.Fatalf("post-load StateHash = %s, want %s", got, want)
	}
}

func TestLoadRejectsBadDataKeepsState(t *testing.T) {
	ctl := New(engine.NewWorld(42, testDefs()))
	before := ctl.GetState()

	if err := ctl.Load([]byte("not json")); err == nil {
		t.Fatal("Load accepted malformed bytes")
	}
	if got := ctl.GetState(); got != before {
		t.Fatalf("state changed after failed Load: %+v, want %+v", got, before)
	}
}

// TestConcurrentUseIsSafeAndDeterministic hammers the guarded facade from
// many goroutines (run under -race): no data race, and because the mutex
// serializes ticks the final state is the same as a direct advance of the
// same total days.
func TestConcurrentUseIsSafeAndDeterministic(t *testing.T) {
	const goroutines, iterations = 8, 5
	ctl := New(engine.NewWorld(42, testDefs()))

	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				ctl.AdvanceDays(1)
				_ = ctl.GetState()
				_, _ = ctl.Save()
				_ = ctl.ListLocations()
			}
		}()
	}
	wg.Wait()

	total := goroutines * iterations
	direct := engine.NewWorld(42, testDefs())
	direct.AdvanceDays(total)
	if got, want := ctl.GetState(), (State{
		Seed: 42, Day: int64(total), StateHash: direct.StateHash(),
		LocationCount: 32, PopCount: 256,
	}); got != want {
		t.Fatalf("concurrent final state = %+v, want %+v", got, want)
	}
}
