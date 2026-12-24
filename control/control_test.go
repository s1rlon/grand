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
	}
}

func TestQueriesReflectWorld(t *testing.T) {
	w := engine.NewWorld(42, testDefs())
	ctl := New(w)

	st := ctl.GetState()
	if st.Seed != 42 || st.Day != 0 || st.StateHash != w.StateHash() ||
		st.LocationCount != 32 || st.PopCount != 256 {
		t.Fatalf("GetState = %+v, want seed 42 day 0 hash %s counts 32/256", st, w.StateHash())
	}
	locs := ctl.ListLocations()
	if len(locs) != 32 || locs[0].ID != 0 {
		t.Fatalf("ListLocations = %d entries (first id %d), want 32 (first id 0)", len(locs), locs[0].ID)
	}
	pops := ctl.ListPops()
	if len(pops) != 256 || pops[0].ID != 0 {
		t.Fatalf("ListPops = %d entries (first id %d), want 256 (first id 0)", len(pops), pops[0].ID)
	}
}

func TestAdvanceDaysUpdatesState(t *testing.T) {
	ctl := New(engine.NewWorld(42, testDefs()))
	ctl.AdvanceDays(30)
	direct := engine.NewWorld(42, testDefs())
	direct.AdvanceDays(30)
	// Determinism: the facade's world evolves exactly like a directly
	// advanced engine world (same seed, same days -> same hash).
	if st := ctl.GetState(); st.Day != 30 || st.StateHash != direct.StateHash() {
		t.Fatalf("after AdvanceDays(30) = %+v, want day 30 hash %s", st, direct.StateHash())
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	ctl := New(engine.NewWorld(42, testDefs()))
	ctl.AdvanceDays(7)
	before := ctl.GetState()

	data, err := ctl.Save()
	if err != nil || len(data) == 0 {
		t.Fatalf("Save: %v (len %d)", err, len(data))
	}
	fresh := New(engine.NewWorld(7, testDefs()))
	if err := fresh.Load(data); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if after := fresh.GetState(); after != before {
		t.Fatalf("state after save/load = %+v, want %+v", after, before)
	}
}

// TestLoadContinuationHashIdentity: save mid-run -> load -> continue must
// equal an uninterrupted run's state hash.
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
// many goroutines (under -race): no race, and the mutex-serialized ticks make
// the final state equal a direct advance of the same total days.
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
	want := State{Seed: 42, Day: int64(total), StateHash: direct.StateHash(), LocationCount: 32, PopCount: 256}
	if got := ctl.GetState(); got != want {
		t.Fatalf("concurrent final state = %+v, want %+v", got, want)
	}
}
