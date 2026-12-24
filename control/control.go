// Package control is the shared, frontend-agnostic control surface over one
// world (consultant directive, 2026-12-14): every UI — MCP today, TUI and
// grand-server later — binds to this facade; no frontend grows private
// engine access.
//
// Purity: the facade is pure — bytes only, no file I/O (that stays in
// cmd/grand-mcp, the only place save paths are touched). It reaches World
// state through the engine's public API and the engine's snapshot seam
// (Snapshot/Restore); World internals (history, partition buffers) stay
// encapsulated in engine/. Thin and deterministic: every method maps 1:1
// onto an engine operation over the one guarded world.
package control

import (
	"sync"

	"github.com/s1rlon/grand/engine"
)

// State is a read-only view of the world's identity and position in time.
type State struct {
	Seed          int64  `json:"seed"`
	Day           int64  `json:"day"`
	StateHash     string `json:"state_hash"`
	LocationCount int    `json:"location_count"`
	PopCount      int    `json:"pop_count"`
}

// LocationView is a read-only view of one location.
type LocationView struct {
	ID          int64 `json:"id"`
	Region      int   `json:"region"`
	Development int64 `json:"development"`
}

// PopView is a read-only view of one pop.
type PopView struct {
	ID           int64 `json:"id"`
	HomeLocation int64 `json:"home_location"`
	Size         int64 `json:"size"`
}

// Control is the shared control surface over one world. One Control owns one
// *engine.World; a mutex guards it so concurrent frontends (MCP sessions,
// future UIs) cannot race the sim. The zero value is not usable — use New.
type Control struct {
	mu sync.Mutex
	w  *engine.World
}

// New returns a Control over w. The caller owns w until New; from then on the
// Control is the only seam to it.
func New(w *engine.World) *Control { return &Control{w: w} }

// GetState returns the world's identity, position in time, and state hash.
func (c *Control) GetState() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return State{
		Seed:          c.w.Seed,
		Day:           int64(c.w.Day),
		StateHash:     c.w.StateHash(),
		LocationCount: len(c.w.Locations),
		PopCount:      len(c.w.Pops),
	}
}

// ListLocations returns a read-only view of every location, ascending by ID.
func (c *Control) ListLocations() []LocationView {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]LocationView, len(c.w.Locations))
	for i, loc := range c.w.Locations { // ascending by ID
		out[i] = LocationView{ID: loc.ID, Region: loc.Region, Development: loc.Development}
	}
	return out
}

// ListPops returns a read-only view of every pop, ascending by ID.
func (c *Control) ListPops() []PopView {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]PopView, len(c.w.Pops))
	for i, pop := range c.w.Pops { // ascending by ID
		out[i] = PopView{ID: pop.ID, HomeLocation: pop.HomeLocation, Size: pop.Size}
	}
	return out
}

// AdvanceDays runs the simulation n days. Deterministic: same world + same n
// -> same resulting state hash.
func (c *Control) AdvanceDays(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.w.AdvanceDays(n)
}

// Save returns the canonical encoding of the full world state (the engine
// snapshot seam — bytes only; writing them to a file is the caller's job).
func (c *Control) Save() ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.w.Snapshot()
}

// Load replaces the world with the one encoded in data (the engine snapshot
// seam). On error the current world is untouched.
func (c *Control) Load(data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	w, err := engine.Restore(data)
	if err != nil {
		return err
	}
	c.w = w
	return nil
}
