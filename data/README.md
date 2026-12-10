# data/

Declarative game content — the **content layer** the engine reads at runtime.
Everything here is plain text, versioned, and moddable/diff-able (the Paradox
content-layer pattern). This README fixes the convention before the first
content file lands (git cannot track empty directories).

## What belongs here

Declarative game **data**: definitions the engine loads and interprets — world
setup, map geography, good / pop / strata definitions, event lists, and similar
text content. Rule of thumb: if it is *what the game is made of* (as opposed to
*the code that runs it* or *media that decorates it*), it belongs in `data/`.

## Layout

- `map/` — locations, terrain, resources (present now; placeholder until
  map-data sourcing — see `map/README.md`).
- `construction/` — construction project definitions (present now;
  placeholder definitions for the construction slice — Issue #12; JSON,
  read at the I/O boundary by `cmd/grand`).
- `goods/` — good definitions (future slice).
- `pops/` — pop-type definitions (future slice).
- `strata/` — strata definitions (future slice).
- `events/` — event definitions (future slice).
- `world/` — world / genesis setup (future slice).

Subdirectories appear as the slices that need them land; the planned set is
listed here so the convention is fixed up front.

## The engine-reads-it rule

Content here is **read by the engine** and kept deterministic (the engine loads
it, then simulates it). Definitions and logic come in mirrored pairs — e.g.
`data/goods/` holds the declarative definitions while `engine/goods/` holds the
logic that interprets them.

## What does NOT belong here

- **Code** → `engine/` (sim logic) or `cmd/` (binaries).
- **Binary / large media** (music, sfx, fonts, graphics) → `assets/` (see
  `assets/README.md`).
- **Runtime artifacts** (save games, caches) → `saves/` / `.cache/`
  (gitignored), never committed.
