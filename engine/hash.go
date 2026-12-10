package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

// StateHash returns the SHA-256 hash (hex-encoded) of the world's canonical
// state encoding: a fixed field order, ascending IDs, and fixed-width
// big-endian integers. Same state -> same hash, across processes and runs.
//
// Canonical layout (all integers uint64, big-endian, 8 bytes each):
//
//	seed, day, len(locations),
//	[location.id, location.region, location.development,
//	 queue.projectId, queue.progressDays]...   (ascending by location ID)
//	len(pops),
//	[pop.id, pop.homeLocation, pop.size]...  (ascending by pop ID)
//
// The seed and day are included so the hash pins the world's identity and its
// position in time; field order and integer widths are fixed so the encoding
// is reproducible. Locations and Pops are iterated in stable-ID order (an
// invariant of construction), never via maps. The queue fields come from
// Queues[i], parallel to Locations[i] (same length, same index order), so
// the per-location encoding stays in ascending location-ID order.
func (w *World) StateHash() string {
	h := sha256.New()
	var buf [8]byte
	u64 := func(v uint64) {
		binary.BigEndian.PutUint64(buf[:], v)
		h.Write(buf[:])
	}

	u64(uint64(w.Seed))
	u64(uint64(w.Day))
	u64(uint64(len(w.Locations)))
	for i, loc := range w.Locations { // ascending by ID
		u64(uint64(loc.ID))
		u64(uint64(loc.Region))
		u64(uint64(loc.Development))
		u64(uint64(w.Queues[i].ProjectID))
		u64(uint64(w.Queues[i].ProgressDays))
	}
	u64(uint64(len(w.Pops)))
	for _, pop := range w.Pops { // ascending by ID
		u64(uint64(pop.ID))
		u64(uint64(pop.HomeLocation))
		u64(uint64(pop.Size))
	}
	return hex.EncodeToString(h.Sum(nil))
}
