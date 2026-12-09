# Plan: Engine foundation — deterministic daily-tick core (Go)

**GitHub issue:** #2
**After merge:** #1 @ 13c9be699fa7d00d8abd7b949febffa81beace7f
**North-star pillar(s):** locations, pops

Foundation slice after scaffold PR #1; no open `audit:` findings to clear first. The decision this plan implements (Go, daily discrete ticks, phase-parallel deterministic core; Rust/TypeScript/Godot/C++ rejected) is recorded in Issue #2's body, which is self-contained for git-only readers.

## Goal

"Done" means a Go module containing a **pure `engine/` simulation library** that, from a single integer seed, deterministically builds a placeholder world (locations + aggregate pops), advances a **discrete day counter** through a **phase-parallel tick skeleton** with a **fixed reduction order**, and reduces the world to a **canonical state hash**. A headless `cmd/grand` binary runs `run --seed <n> --days <n>` and prints that hash. Smoke tests prove same seed → same hash and different seed → different hash, race-clean. `docs/architecture.md` records the Go decision and layout in the same PR. No UI, no economy systems.

**North-star test:** this slice advances **locations** and **pops** by building the substrate every later pillar rides on — strata are structure *within* pops, rulers rule *locations*, goods & trade move *between* locations. Determinism is what makes save/load, replay, audit, and agent-driven iteration possible at all; without it none of the other pillars are simulable reliably.

## In scope

- `go.mod` + house-convention layout: `engine/` (pure sim library, **no I/O**), `cmd/grand/` (binary), `map/` (world-data placeholder — README only until map-data sourcing).
- Determinism primitives: explicitly seeded RNG (no global RNG use in `engine/`), discrete `Day` counter (integer, +1 per tick, no wall-clock, no floats).
- Minimal world model: `Location` (stable ID, region partition) and `Pop` aggregates (stable ID, home location, integer size), built deterministically from the seed. **Sorted/ID-ordered traversal everywhere** — Go randomizes map iteration order by design, so sim paths must not iterate maps; any keyed collection is sorted by ID/key before use.
- Phase-parallel tick skeleton: ordered phase list as stubs, deterministic region partitioning, goroutine per partition with WaitGroup sync at phase boundaries, **results merged in partition-index order (fixed reduction order, independent of goroutine completion)**.
- Canonical deterministic state hash (fixed field order, ascending IDs, fixed-width integer encoding → SHA-256).
- `cmd/grand` headless mode: `run --seed <n> --days <n>` → prints final state hash; bad args → usage + non-zero exit.
- Smoke tests: same seed → same hash; different seed → different hash; `go test -race ./...` clean.
- `docs/architecture.md` update recording the Go decision + layout (rides in this PR; replaces the "engine/language undecided" status).

**Why one PR:** ~8 small files, expected **~350–450 lines net** (≪500). One coherent change: foundation skeleton only. Each step below is a reviewable commit-sized unit.

## Out of scope

- **TUI** (bubbletea) — later slice; the binary stays headless here.
- **Production/construction/consumption, markets/trade, migration, diplomacy/war, events** — later slices; phase functions are **no-op stubs** with a documented extension point in this slice.
- Real map data / geography sourcing (`map/` holds a placeholder only).
- Save/load, replay tooling, AI, performance tuning or benchmarks.
- CI workflow (flagged as an open question below; kept out to protect PR size).
- WASM/web visualization (deferred indefinitely per the decision).

## Steps

1. **Module + layout.** `go.mod` (module path = repo remote path), create `engine/`, `cmd/grand/`, `map/` (README placeholder describing its future role). `go build ./...` passes. No sim code yet.
2. **Determinism primitives** (`engine/`). Seeded RNG wrapper built only from an explicit seed (document ban on global `math/rand` functions inside `engine/`); `Day` type and tick-advance rule (exactly +1 per tick). Test: two generators from the same seed produce identical streams; different seeds diverge; streams reproduce across processes.
3. **World model + deterministic construction** (`engine/world.go`). `Location` and `Pop` records with stable IDs; `NewWorld(seed)` builds a small placeholder world (e.g. 32 locations / 256 pops — implementor may adjust, note in PR) entirely from the seeded RNG. Collections stored/iterated in stable-ID order; no map iteration on sim paths. Test: construction is seed-deterministic; IDs ordered.
4. **Canonical state hash** (`engine/hash.go`). Canonical encoding of world state (fixed field order, ascending IDs, fixed-width big-endian integers) → SHA-256. Test: identical state → identical hash; any field perturbation → different hash.
5. **Phase-parallel tick skeleton** (`engine/tick.go`). Explicit ordered phase list (production → consumption → pop growth → markets/trade → migration → diplomacy/war → events) as stubs. Locations partitioned into regions deterministically (sorted-ID bucketing, small fixed K, e.g. 4). Per phase: goroutine per partition, WaitGroup barrier at the boundary, per-phase results reduced in **partition-index order**; per-partition RNG streams derived from `(seed, day, phase, partition)` — never from scheduling timing. Test: race detector clean; tick count == days.
6. **Headless runner** (`cmd/grand/main.go`). `run --seed <n> --days <n>` → build world, tick N days, print final state hash (one line). Missing/invalid args → usage + exit ≠ 0. No other subcommands, no TUI.
7. **Smoke test.** Engine-level test: full sim twice with the same seed → identical hash; different seed → different hash. PR body records the exact binary commands and their outputs as manual verification.
8. **Docs.** Update `docs/architecture.md`: record the Go decision (language, daily discrete ticks, phase-parallel deterministic core), the `engine/` / `cmd/grand/` / `map/` layout, rejected alternatives (summary), reference to Issue #2; remove the "undecided" status line.

## Done when

- [ ] `go build ./...`, `go vet ./...`, `go test ./...`, and `go test -race ./...` pass from a clean checkout.
- [ ] `go run ./cmd/grand run --seed 42 --days 365` prints a hash; repeating it prints the identical hash; `--seed 43` prints a different hash (commands + outputs recorded in the PR body).
- [ ] No map iteration and no global RNG use inside `engine/` (grep-verifiable); every sim traversal is ordered by stable ID.
- [ ] `engine/` imports no I/O packages (`os`, `net`, `io`, `log`; `fmt` for errors only) — pure library; all OS interaction lives in `cmd/grand`.
- [ ] Phase skeleton syncs at phase boundaries and merges in partition-index order, independent of goroutine completion order (race-clean).
- [ ] Smoke test proves same seed → same hash and different seed → different hash.
- [ ] `docs/architecture.md` records the Go decision + layout; no "undecided" status remains.
- [ ] PR is one coherent change, ≪500 lines net; contains no TUI and no production/trade/market logic.
- [ ] Different-agent review with an explicit Verdict; consultant merges (planner does not merge or self-signoff).

## Risks / open questions

- **Toolchain (verified, not a blocker):** `go version go1.27.4 linux/amd64` on the planning host, 2026-12-09. Open question: which minimum `go` directive to pin in `go.mod` — recommend a conservative recent stable release so other machines/CI don't need the newest toolchain; implementor picks and notes it in the PR.
- **Determinism footguns (explicit in review):** Go randomizes map iteration order → sorted/ID-ordered traversal is mandatory on sim paths; global `math/rand` is randomly seeded by default → only explicit seeded generators in `engine/`; float arithmetic can vary across platforms → state stays integer-only in this slice; the hash canonicalization must fix field order and integer encoding or it will not be reproducible.
- **Skeleton over-engineering:** with stub phase bodies the parallel skeleton proves *shape*, not speed. Keep K small and fixed; no perf claims in this slice; revisit when real phases land.
- **Placeholder world size / partition count** are implementor's choice within reason (suggested: 32 locations, 256 pops, K=4); note actual values in the PR.
- **CI:** no workflow exists yet. Adding a `go test` CI here would grow the PR; recommend a follow-up Issue — PM to decide.
- **Board status field:** the GitHub project Status field could not be checked/set from this session (gh token lacks `read:project`); skipped per instructions, nothing created.
