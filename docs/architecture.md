# Architecture

Status: **pre-alpha — engine: Go, project layout locked** (daily discrete ticks, phase-parallel deterministic core; TUI-first). Decided 2026-12-09 (Issue #2); this page gains real content as further technical decisions land.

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
- Only explicitly seeded RNG (`engine/determinism.go`); the global functions of `math/rand` and `math/rand/v2` are banned inside `engine/`.
- No map iteration on sim paths — sorted / stable-ID traversal only (Go randomizes map order).
- Per-partition RNG derived from `(seed, day, phase, partition)` via a single pure function; results merged in partition-index order regardless of goroutine completion (WaitGroup per phase boundary).
- Canonical fixed-order encoding (fixed-width big-endian integers) → SHA-256 state hash; same seed → same hash across processes/runs.
- Pure library boundary: `engine/` imports no I/O packages (`os`/`net`/`io`/`log`; `fmt` for errors only); all I/O lives in `cmd/grand`. Enforced by `engine/purity_test.go` (import-scanning guard).

## Control plane (2026-12-24 — Issue #32)

Today the only entry point is headless `cmd/grand`. The control plane adds a **shared control surface**: root package **`control/`** — a pure facade (queries, time advance, save/load; bytes only, no file I/O) over one world. **All UIs bind to this one surface** (consultant directive, 2026-12-14): `mcp/` (thin MCP adapter — tool schemas + stdio transport only, served in-process by `cmd/grand-mcp`, one world per process) today; `tui/` and `grand-server` later. No frontend grows private engine access: `control/` reaches World state through a minimal pure snapshot seam inside `engine/` (`Snapshot()`/`Restore()`, canonical encoding of full state incl. history — post-load continuation is hash-identical to an uninterrupted run); file I/O stays in `cmd/` binaries.

## Project layout (locked 2026-12-09 — Issue #2)

The directory structure is **locked** (consultant, 2026-12-09), separating
**code** from **content** from **media**. Decision record: ai-memory
`decisions/project-layout.md`; the consultant veto and locked structure are
summarized in the Issue #2 comment.

```text
/code/grand/
├── go.mod / go.sum        Go module root (fixed — tooling assumes it)
├── engine/                deterministic sim library (pure Go, no I/O);
│                          pillar subpackages per slice: pops/, trade/, construction/, events/…
├── control/               shared control surface — pure facade every UI binds to
├── mcp/                   thin MCP adapter over control/ (tool schemas + stdio)
├── cmd/                   all Go binaries
│   ├── grand/             game binary — headless now; TUI wiring later; cmd/grand-server later
│   └── grand-mcp/         MCP control service binary (in-process stdio server)
├── data/                  ALL declarative game data (text, versioned, engine reads it)
│   ├── map/               locations, terrain, resources
│   ├── goods/             good definitions            (later)
│   ├── pops/              pop-type definitions        (later)
│   └── strata/ events/ world/                         (later, as slices need)
├── assets/                non-code media (binary/large — Git-LFS candidates);
│                          music/, sfx/, fonts/, graphics/ appear with the first asset
├── saves/  .cache/        runtime artifacts — gitignored
├── scripts/               repo-infra helpers (gh-app-token, env examples)
├── docs/  pm/ plan/ implement/ review/ qa/ audit/  .opencode/  .github/  AGENTS.md
```

**Principles:**

1. **Code vs content vs media** — `engine/` holds sim *logic* (pure Go, no I/O); `data/` holds *declarative* content (text, versioned, moddable/diff-able — the Paradox content-layer pattern) that the engine reads; `assets/` holds *binary media*. Goods/pops get mirrored pairs: `data/goods/` definitions ↔ `engine/goods/` logic. See `data/README.md` and `assets/README.md`.
2. **Binaries under `cmd/`** — Go idiom: `cmd/grand` today (headless now; TUI wiring later), a server binary (`cmd/grand-server`) later. All Go binaries live under `cmd/`.
3. **Engine pillar subpackages** — `engine/` is the pure deterministic sim library (foundation modules today: `determinism.go`, `world.go`, `hash.go`, `tick.go`); as slices land, logic grows as `engine/<pillar>/` (e.g. `engine/pops/`, `engine/trade/`), mirroring the `data/` content dirs.
4. **`scripts/` = repo infra only** — helpers for the repo itself (GH App token, env examples). Go dev-tools (map converters, save inspectors) go in `cmd/`, not `scripts/`; there is no `tools/` root dir.
5. **Runtime artifacts gitignored** — `saves/` (save games) and `.cache/` are never committed. (The `saves/` `.gitignore` entry lands in a follow-up docs PR.)
6. **Future root subsystem dirs** — frontend subsystem *libraries* land as root dirs when their slices come: `tui/` (bubbletea), `server/` (Go), `web/` (TS, own package.json). Convention placeholders (`data/README.md`, `assets/README.md`) exist now because git cannot track empty dirs.

## Code & process conventions

- **Domain modules over megafiles**: extract helpers; no catch-all files. A PR that only fattens a hard-to-edit module violates shape.
- **Deterministic, testable simulation where possible**: sim behavior changes ship with the smoke/tests their plan names.
- **Public repo hygiene**: no PII, no secrets, no infra details (hostnames, LAN topology, personal domains) in the tree.

## Open technical decisions

- **Map data source** — undecided. Lands as an ai-memory `decisions/` page (with rejected alternatives) + a GitHub Issue.