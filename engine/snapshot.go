package engine

// The snapshot seam (plan #32): canonical encode/decode of the full World
// state — seed, day, locations, pops, defs, queues, and the history digest —
// so the control plane (control/) can save/load a world without engine
// exposing determinism-critical internals (history, partition buffers).
//
// Purity: encoding/json is not on the banned-import list (no I/O); the
// encoding is canonical (struct field order is fixed by declaration; no
// maps), so the same state always encodes to the same bytes. The seam carries
// `history` so a post-load continuation is hash-identical to an
// uninterrupted run.

import (
	"encoding/json"
	"fmt"

	"github.com/s1rlon/grand/engine/construction"
)

// snapshot is the canonical wire form of full World state. v1 is
// engine-internal: no cross-version compatibility guarantee (plan #32).
type snapshot struct {
	Seed      int64                     `json:"seed"`
	Day       int64                     `json:"day"`
	Locations []Location                `json:"locations"`
	Pops      []Pop                     `json:"pops"`
	Defs      []construction.Definition `json:"defs"`
	Queues    []construction.Queue      `json:"queues"`
	History   uint64                    `json:"history"`
}

// Snapshot returns the canonical encoding of the full World state, including
// the history digest. Pure: same state -> same bytes, across processes.
func (w *World) Snapshot() ([]byte, error) {
	s := snapshot{
		Seed:      w.Seed,
		Day:       int64(w.Day),
		Locations: w.Locations,
		Pops:      w.Pops,
		Defs:      w.Defs,
		Queues:    w.Queues,
		History:   w.history,
	}
	return json.Marshal(s)
}

// Restore rebuilds a World from Snapshot bytes: the decoded state (including
// history) becomes a world whose post-load continuation is hash-identical to
// an uninterrupted run. Bad input is rejected with an error (fail closed):
// malformed JSON, an empty definition set, queues not parallel to locations,
// or region indexes outside [0, numPartitions) — the latter would panic the
// partition rebuild, so it is checked here instead.
func Restore(data []byte) (*World, error) {
	var s snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("engine: decoding snapshot: %w", err)
	}
	if len(s.Defs) == 0 {
		return nil, fmt.Errorf("engine: snapshot has an empty definition set")
	}
	if len(s.Queues) != len(s.Locations) {
		return nil, fmt.Errorf("engine: snapshot has %d queues for %d locations", len(s.Queues), len(s.Locations))
	}
	for i, loc := range s.Locations {
		if loc.Region < 0 || loc.Region >= numPartitions {
			return nil, fmt.Errorf("engine: snapshot location %d has region %d, want 0..%d", i, loc.Region, numPartitions-1)
		}
	}

	w := &World{
		Seed:       s.Seed,
		Day:        Day(s.Day),
		Locations:  s.Locations,
		Pops:       s.Pops,
		Defs:       s.Defs,
		Queues:     s.Queues,
		partitions: numPartitions,
		history:    s.History,
	}
	w.partLocs = w.buildPartitions()
	w.partLocIdx = w.buildPartIdx()
	w.results = make([]uint64, numPartitions)
	return w, nil
}
