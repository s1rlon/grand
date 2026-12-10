package engine

import "github.com/s1rlon/grand/engine/construction"

// Placeholder world sizes for this foundation slice. The plan suggests
// ~32 locations / ~256 pops / K=4 partitions; these are the chosen values
// (noted in the PR). Later slices replace the placeholder construction with
// real map-driven worlds.
const (
	numLocations  = 32
	numPops       = 256
	numPartitions = 4
	maxPopSize    = 1000
)

// Location is a place on the world map. ID is stable and unique; Region is
// the index of the region partition this location belongs to
// (0..numPartitions-1). Locations are stored in ascending ID order.
// Development is the location's development level, bumped by completed
// construction projects (the smallest durable effect construction has; it is
// observable in the canonical state hash). Starts at 0.
type Location struct {
	ID          int64
	Region      int
	Development int64
}

// Pop is an aggregate population group (Vic3 lineage). ID is stable and
// unique; HomeLocation is the ID of the location this pop lives in; Size is
// the integer population size. Pops are aggregate records held as value
// slices (no per-pop pointers) for GC friendliness.
type Pop struct {
	ID           int64
	HomeLocation int64
	Size         int64
}

// World is the full deterministic simulation state. Locations and Pops are
// slices in ascending ID order; there are no maps (Go randomizes map
// iteration, which would break determinism), so every traversal is ordered by
// construction. The tick buffers (partLocs, partLocIdx, results) are
// preallocated once and reused across days.
type World struct {
	Seed      int64
	Day       Day
	Locations []Location // ascending by ID
	Pops      []Pop      // ascending by ID

	// Defs are the construction definitions the world was built from — a
	// defensive copy of the caller's slice (callers pass canonical
	// ascending-ID order; cmd/grand orders decoded content before calling),
	// so later caller mutations of their own slice cannot alter world state.
	// The world never mutates them. Queues is the per-location construction
	// state, parallel to Locations: same length, same index order.
	Defs   []construction.Definition
	Queues []construction.Queue

	partitions int

	// Preallocated tick buffers, reused across days (GC-friendly).
	partLocs   [][]Location // partLocs[k] = locations in partition k, ascending ID
	partLocIdx [][]int      // partLocIdx[k] = ascending location INDICES in partition k, for phases that mutate authoritative state
	results    []uint64     // per-partition phase results, indexed by partition

	// history is a deterministic fold of the whole tick history (every day,
	// phase, and partition, in fixed order). Separate from StateHash (which
	// covers world state only); it makes the skeleton's fixed reduction order
	// observable and testable.
	history uint64
}

// NewWorld builds a small placeholder world entirely from seed: numLocations
// locations, numPops aggregate pops, and one placeholder construction project
// per location. Construction is deterministic (same seed + same definitions
// -> same world) and uses only the explicitly seeded RNG. IDs are assigned in
// ascending order, so the slices are ordered by construction.
//
// defs must be non-empty and is used in the order given (callers pass
// canonical ascending-ID order — cmd/grand orders decoded content before
// calling; an empty set is a content error the I/O boundary rejects before
// reaching here).
//
// The per-location project assignment is a SEEDED PLACEHOLDER: each location
// draws exactly one project uniformly from defs via the world's seeded RNG.
// It is seeded chance, not intelligence — no AI decisions and no player
// commands exist yet; real assignment arrives with the command-seam/AI
// slices.
func NewWorld(seed int64, defs []construction.Definition) *World {
	rng := newRNG(seed)

	locations := make([]Location, 0, numLocations)
	for i := 0; i < numLocations; i++ {
		locations = append(locations, Location{
			ID:     int64(i),
			Region: rng.IntN(numPartitions),
		})
	}

	pops := make([]Pop, 0, numPops)
	for i := 0; i < numPops; i++ {
		pops = append(pops, Pop{
			ID:           int64(i),
			HomeLocation: int64(rng.IntN(numLocations)),
			Size:         rng.Int64N(maxPopSize) + 1,
		})
	}

	// Placeholder project assignment (seeded chance, NOT AI): every location
	// starts with exactly one queued project, drawn from the same seeded
	// stream after locations and pops. Same seed + same defs -> identical
	// assignment.
	queues := make([]construction.Queue, 0, numLocations)
	for i := 0; i < numLocations; i++ {
		queues = append(queues, construction.Queue{
			ProjectID:    defs[rng.IntN(len(defs))].ID,
			ProgressDays: 0,
		})
	}

	// Defensive copy: the world owns its Defs slice, so caller mutations of
	// the slice it passed in cannot alias into world state (Issue #17).
	defsCopy := make([]construction.Definition, len(defs))
	copy(defsCopy, defs)

	w := &World{
		Seed:       seed,
		Day:        0,
		Locations:  locations,
		Pops:       pops,
		Defs:       defsCopy,
		Queues:     queues,
		partitions: numPartitions,
	}
	w.partLocs = w.buildPartitions()
	w.partLocIdx = w.buildPartIdx()
	w.results = make([]uint64, numPartitions)
	return w
}

// buildPartitions buckets locations into region partitions. Locations are
// already ascending by ID, so each partition's slice is ascending by ID.
// Deterministic: slice traversal only, no map iteration.
func (w *World) buildPartitions() [][]Location {
	parts := make([][]Location, w.partitions)
	for k := 0; k < w.partitions; k++ {
		parts[k] = make([]Location, 0, numLocations/w.partitions+1)
	}
	for _, loc := range w.Locations { // ascending by ID
		parts[loc.Region] = append(parts[loc.Region], loc)
	}
	return parts
}

// buildPartIdx buckets location INDICES into region partitions, mirroring
// buildPartitions. Locations are ascending by ID, so each partition's index
// slice is ascending by location ID. Phase bodies that mutate authoritative
// World state (Locations, Queues) use these indices so every partition
// touches only partition-disjoint slice elements. Deterministic: slice
// traversal only, no map iteration.
func (w *World) buildPartIdx() [][]int {
	parts := make([][]int, w.partitions)
	for k := 0; k < w.partitions; k++ {
		parts[k] = make([]int, 0, numLocations/w.partitions+1)
	}
	for i, loc := range w.Locations { // ascending by ID
		parts[loc.Region] = append(parts[loc.Region], i)
	}
	return parts
}
