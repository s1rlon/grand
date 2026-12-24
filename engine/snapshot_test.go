package engine

import (
	"testing"
)

// Step 1 tests (plan #32): the snapshot seam — canonical encode/decode of
// full World state (incl. history) — and its determinism contract: a
// post-load continuation must be hash-identical to an uninterrupted run.

func TestSnapshotRoundTripPreservesState(t *testing.T) {
	w := NewWorld(42, testDefinitions())
	w.AdvanceDays(5)

	data, err := w.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	got, err := Restore(data)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if got.StateHash() != w.StateHash() {
		t.Fatalf("round-trip StateHash = %s, want %s", got.StateHash(), w.StateHash())
	}
	if got.HistoryDigest() != w.HistoryDigest() {
		t.Fatalf("round-trip HistoryDigest = %d, want %d", got.HistoryDigest(), w.HistoryDigest())
	}
	if got.Seed != w.Seed || got.Day != w.Day {
		t.Fatalf("round-trip seed/day = %d/%d, want %d/%d", got.Seed, got.Day, w.Seed, w.Day)
	}
}

// TestSnapshotIsCanonical: the same world state encodes to identical bytes
// across instances (canonical encoding — fixed field order, no maps).
func TestSnapshotIsCanonical(t *testing.T) {
	a, err := NewWorld(42, testDefinitions()).Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	b, err := NewWorld(42, testDefinitions()).Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if string(a) != string(b) {
		t.Fatal("same world state encoded to different snapshot bytes")
	}
}

// TestRestoreContinuationHashIdentity is the determinism contract: save
// mid-run, restore, continue — the result must equal a run that was never
// interrupted (StateHash and HistoryDigest).
func TestRestoreContinuationHashIdentity(t *testing.T) {
	defs := testDefinitions()

	// Uninterrupted run: 10 days, snapshot, 20 more days.
	uninterrupted := NewWorld(42, defs)
	uninterrupted.AdvanceDays(10)
	data, err := uninterrupted.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	uninterrupted.AdvanceDays(20)

	// Save/load continuation: same snapshot, then the same 20 days.
	restored, err := Restore(data)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	restored.AdvanceDays(20)

	if restored.StateHash() != uninterrupted.StateHash() {
		t.Fatalf("post-load StateHash = %s, want %s", restored.StateHash(), uninterrupted.StateHash())
	}
	if restored.HistoryDigest() != uninterrupted.HistoryDigest() {
		t.Fatalf("post-load HistoryDigest = %d, want %d", restored.HistoryDigest(), uninterrupted.HistoryDigest())
	}
}

func TestRestoreRejectsBadInput(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"not json", []byte("not json")},
		{"empty defs", []byte(`{"seed":1,"day":0,"locations":[],"pops":[],"defs":[],"queues":[],"history":0}`)},
		{"queue count mismatch", []byte(`{"seed":1,"day":0,"locations":[{"ID":0,"Region":0,"Development":0}],"pops":[],"defs":[{"ID":1,"Name":"a","DurationDays":1,"DevelopmentDelta":1}],"queues":[],"history":0}`)},
		{"region out of range", []byte(`{"seed":1,"day":0,"locations":[{"ID":0,"Region":99,"Development":0}],"pops":[],"defs":[{"ID":1,"Name":"a","DurationDays":1,"DevelopmentDelta":1}],"queues":[{"ProjectID":1,"ProgressDays":0}],"history":0}`)},
		{"negative region", []byte(`{"seed":1,"day":0,"locations":[{"ID":0,"Region":-1,"Development":0}],"pops":[],"defs":[{"ID":1,"Name":"a","DurationDays":1,"DevelopmentDelta":1}],"queues":[{"ProjectID":1,"ProgressDays":0}],"history":0}`)},
	}
	for _, tc := range cases {
		if _, err := Restore(tc.data); err == nil {
			t.Errorf("Restore(%s): accepted bad snapshot", tc.name)
		}
	}
}
