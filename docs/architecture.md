# Architecture

Status: **pre-alpha — engine: Go** (daily discrete ticks, phase-parallel deterministic core; TUI-first). Decided 2026-12-09 (Issue #2); this page gains real content as further technical decisions land.

## North star

One continuous world simulation from the Stone Age to modern times — essentially **CK3 + EU5 + Vic3 throughout the ages**. Pillars:

- **Pops** — population as the fundamental simulated unit (Vic3 lineage)
- **Strata** — social strata within pops
- **Rulers** — characters, dynasties, personal rule (CK3 lineage)
- **Locations** — the persistent world map: places with resources and development
- **Goods & trade** — production, markets, trade flows (EU5/Vic3 lineage)

Every feature must ladder up to simulating this world (design test in root `AGENTS.md`). Plans name the pillar(s) they advance.

## Engine decision (2026-12-09 — Issue #2)

The engine is **Go**: deterministic, phase-parallel, discrete **daily ticks**, TUI-first (bubbletea/Charm; no graphical UI work initially). Full reasoning and the decision record live in ai-memory `decisions/engine-language-go.md`; Issue #2 is self-contained for git-only readers.

**Rejected alternatives (summary):** Rust (best raw ceiling, but daily-tick aggregate scale doesn't need the headroom and the compile-time iteration tax hurts agent loops), TypeScript (single-threaded isolates; hand-rolled scheduler + determinism tax; permanent perf ceiling), Godot (its free-UI value is explicitly deferred; engine coupling + determinism risk), C++ (slowest dev loop; wrong fit for agent-driven work).

**Determinism contract** (enforced in `engine/`):

- Discrete integer `Day` (+1 per tick); no wall-clock, no floats in sim state.
- Only explicitly seeded RNG (`engine/determinism.go`); global `math/rand` functions are banned inside `engine/`.
- No map iteration on sim paths — sorted / stable-ID traversal only (Go randomizes map order).
- Per-partition RNG derived from `(seed, day, phase, partition)` via a single pure function; results merged in partition-index order regardless of goroutine completion (WaitGroup per phase boundary).
- Canonical fixed-order encoding (fixed-width big-endian integers) → SHA-256 state hash; same seed → same hash across processes/runs.
- Pure library boundary: `engine/` imports no I/O packages (`os`/`net`/`io`/`log`; `fmt` for errors only); all I/O lives in `cmd/grand`.

## Layout

- `engine/` — pure deterministic simulation library (no I/O). Domain modules: `determinism.go` (Day, seeded RNG, seed derivation), `world.go` (locations + aggregate pops), `hash.go` (canonical state hash), `tick.go` (phase-parallel tick skeleton).
- `cmd/grand/` — the `grand` binary. Headless now (`run --seed <n> --days <n>`); TUI later. All OS interaction lives here.
- `map/` — world map data (placeholder until map-data sourcing).

## Shape (provisional conventions)

- **One tool/subsystem per top-level directory** (house convention): engine, sim modules, tools, map data, etc. each live in their own dir; nothing shared or miscellaneous at the root beyond `AGENTS.md`, `docs/`, role dirs, `scripts/`, and scoped config.
- **Domain modules over megafiles**: extract helpers; no catch-all files. A PR that only fattens a hard-to-edit module violates shape.
- **Deterministic, testable simulation where possible**: sim behavior changes ship with the smoke/tests their plan names.
- **Public repo hygiene**: no PII, no secrets, no infra details (hostnames, LAN topology, personal domains) in the tree.

## Open technical decisions

- **Map data source** — undecided. Lands as an ai-memory `decisions/` page (with rejected alternatives) + a GitHub Issue.