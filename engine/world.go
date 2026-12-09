package engine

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
type Location struct {
	ID     int64
	Region int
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
// construction. The tick buffers (partLocs, results) are preallocated once
// and reused across days.
type World struct {
	Seed      int64
	Day       Day
	Locations []Location // ascending by ID
	Pops      []Pop      // ascending by ID

	partitions int

	// Preallocated tick buffers, reused across days (GC-friendly).
	partLocs [][]Location // partLocs[k] = locations in partition k, ascending ID
	results  []uint64     // per-partition phase results, indexed by partition

	// history is a deterministic fold of the whole tick history (every day,
	// phase, and partition, in fixed order). Separate from StateHash (which
	// covers world state only); it makes the skeleton's fixed reduction order
	// observable and testable.
	history uint64
}

// NewWorld builds a small placeholder world entirely from seed: numLocations
// locations and numPops aggregate pops. Construction is deterministic (same
// seed -> same world) and uses only the explicitly seeded RNG. IDs are
// assigned in ascending order, so the slices are ordered by construction.
func NewWorld(seed int64) *World {
	rng := newRNG(seed)

	locations := make([]Location, 0, numLocations)
	for i := 0; i < numLocations; i++ {
		locations = append(locations, Location{
			ID:     int64(i),
			Region: rng.Intn(numPartitions),
		})
	}

	pops := make([]Pop, 0, numPops)
	for i := 0; i < numPops; i++ {
		pops = append(pops, Pop{
			ID:           int64(i),
			HomeLocation: int64(rng.Intn(numLocations)),
			Size:         rng.Int63n(maxPopSize) + 1,
		})
	}

	w := &World{
		Seed:       seed,
		Day:        0,
		Locations:  locations,
		Pops:       pops,
		partitions: numPartitions,
	}
	w.partLocs = w.buildPartitions()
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
