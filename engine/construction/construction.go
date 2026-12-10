// Package construction holds the construction pillar's pure data schema,
// validation, and queue state.
//
// Purity: no I/O and no wire decoding live here. File reading and JSON
// decoding belong to cmd/grand (the project's single I/O boundary); this
// package owns the schema the decoded content is checked against and the
// pure helpers (Validate, Ordered, Lookup) the boundary runs before handing
// parsed content to the engine. The engine's own files import no I/O
// packages, matching the determinism contract in engine/determinism.go.
package construction

import "fmt"

// Definition is one construction project definition. Sim-relevant fields are
// integers only (no floats anywhere in sim state); Name is a human-readable
// label carried through for display and debugging only. Content IDs are
// expected to be non-negative: the idle-queue sentinel below is negative, so
// the two can never collide.
type Definition struct {
	ID               int64
	Name             string
	DurationDays     int64
	DevelopmentDelta int64
}

// IdleProjectID is the Queue.ProjectID sentinel meaning "no project queued".
const IdleProjectID int64 = -1

// Queue is one location's construction state: the project currently queued
// (or IdleProjectID) and the integer number of days that project has been in
// progress. Queues are held as value slices parallel to the world's
// locations (GC-friendly; no maps, no pointers).
type Queue struct {
	ProjectID    int64
	ProgressDays int64
}

// Idle reports whether the queue holds no project.
func (q Queue) Idle() bool { return q.ProjectID == IdleProjectID }

// Validate checks a definition set: it must be non-empty, every ID must be
// unique, and every DurationDays must be > 0. Pure and order-agnostic (the
// duplicate scan is a pairwise comparison, so no set data structure is
// needed). Definition sets are small, so the pairwise scan is cheap and
// keeps engine/ free of maps.
func Validate(defs []Definition) error {
	if len(defs) == 0 {
		return fmt.Errorf("construction: definition set is empty")
	}
	for i := range defs {
		if defs[i].DurationDays <= 0 {
			return fmt.Errorf("construction: definition %d has duration_days %d, want > 0", defs[i].ID, defs[i].DurationDays)
		}
		for j := i + 1; j < len(defs); j++ {
			if defs[j].ID == defs[i].ID {
				return fmt.Errorf("construction: duplicate definition id %d", defs[i].ID)
			}
		}
	}
	return nil
}

// Ordered returns a copy of defs sorted by ID ascending. Pure: the input is
// never mutated. Insertion sort suits small definition sets and keeps the
// helper trivially side-effect free. Stable (equal IDs keep input order —
// unreachable in practice, since Validate rejects duplicates).
func Ordered(defs []Definition) []Definition {
	out := make([]Definition, len(defs))
	copy(out, defs)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].ID < out[j-1].ID; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// Lookup returns the definition with the given ID, or ok=false when no
// definition has it. Linear scan: definition sets are small, and the scan is
// correct for any input order (no ordering precondition).
func Lookup(defs []Definition, id int64) (Definition, bool) {
	for _, d := range defs {
		if d.ID == id {
			return d, true
		}
	}
	return Definition{}, false
}
