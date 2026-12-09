# Plan: Construction — daily-tick construction queues with completion effects

**GitHub issue:** #12
**After merge:** #9 @ d66322c
**North-star pillar(s):** locations

First real sim logic after the engine foundation (PR #9, merged @ d66322c): locations gain construction queues that advance on daily ticks and complete into durable state. Grounded against `main` @ d66322c — see the scope note below on the phase list. No open `audit:` findings to clear first; open Issue #10 (PR #9 review nits) touches the same files but this plan does not depend on it (PM sequences).

> **Scope note (grounded in main):** Issue #12 says this slice "replaces exactly one no-op phase stub (`construction`)". The phase list in `engine/tick.go` @ d66322c has **seven** phases (production → consumption → pop growth → markets/trade → migration → diplomacy/war → events) and **no `construction` entry** — and never had one (verified against git history; ai-memory `decisions/engine-language-go.md` records the same seven-phase order). This slice therefore **inserts** `PhaseConstruction` into the canonical phase list (after `PhaseProduction`); the seven existing stub bodies stay `stubPhase`, untouched. Exactly one phase changes behavior. Flagged in Risks for auditor/PM visibility.

## Goal

"Done" means **construction is a real daily-tick phase**: construction definitions live as data in `data/construction/` (first content subdir besides `map/`), `cmd/grand` loads them at the I/O boundary and hands the engine parsed content, the deterministic world assigns every location a **seeded placeholder project** (documented as placeholder), and the new `construction` phase advances each location's queue every day — on completion it applies the smallest durable effect (a location `development` counter bump) that is observable in the canonical state hash. The determinism contract is unchanged (integer day, seeded RNG only, sorted traversal, partition-index merge order, canonical big-endian → SHA-256 hash): same seed + same definitions → same hash; different definitions → different hash; `-race` clean; contract greps clean. No player commands, no AI, no production/goods, no TUI.

**North-star test:** this slice advances **locations** — the first feature that durably changes a location (`development` via construction). Buildings are the substrate the **goods & trade** pillar (buildings → production chains) and later the pops pillar (development → growth) ride on; without location-level construction there is nothing for later pillars to build on.

## In scope

- **`data/construction/`** — first content subdir: a handful (3–5) of placeholder construction definitions, data-driven (integer `id`, `name`, `duration_days`, `development_delta`). No project data hardcoded in engine code. Wire format: see the Risks open question (default: JSON).
- **`engine/construction/`** — new pillar subpackage (locked layout: `engine/<pillar>/` mirrors `data/`): `Definition` schema (integer fields only), pure `Validate` (non-empty set, unique ids, `duration_days > 0`), pure ascending-id ordering helper, and the `Queue` state type. No I/O, no wire decoding here (see step 4).
- **Engine state + assignment** — `Location.Development`; per-location queue state `World.Queues []construction.Queue` (parallel to `Locations`, same length, indexed by location index); `NewWorld(seed, defs)` assigns each location exactly one project from the world's seeded RNG (**placeholder** — seeded chance, not AI); precomputed per-partition ascending location-index slices for the phase.
- **Tick integration** — insert `PhaseConstruction` after `PhaseProduction` (`phaseNames`, `numPhases` = 8); `runPhase` dispatches construction to the new body, the other seven phases keep `stubPhase`. Body: per-partition goroutine advances only its own partition's location queues (+1 day per tick); on `progress >= duration_days`: `development += delta`, queue cleared (location idles); the partition digest folds per-location state in ascending-ID order (keeps the `HistoryDigest` contract meaningful). Mutations touch only authoritative `World` state via partition-disjoint indices; WaitGroup barrier + partition-index reduction unchanged.
- **Canonical hash extension** — per-location encoding becomes `[id, region, development, queued_project_id, progress_days]` (all fixed-width big-endian u64, ascending location ID); fixed order documented in `hash.go`.
- **`cmd/grand` I/O boundary** — reads and wire-decodes the `data/construction/` content (the only place file I/O and decoding happen; the engine receives parsed content), validates via engine, passes to `NewWorld`; missing/invalid content → clear stderr error + non-zero exit. CLI surface unchanged (`run --seed --days`); usage text documents the content path (run from the repo root).
- **Tests** — schema validation; assignment determinism; queue advance/completion timing (a duration-D project completes on day D); hash perturbations for the new fields; **hash-sensitivity to definitions** (same seed + same defs → same hash and history digest; different defs → different hash — engine-level, no file I/O); `go test -race ./...` clean; contract greps clean across the `engine/` tree.
- **Docs** — `data/README.md` layout list gains `construction/`; PR body records the phase-list extension + old→new smoke hashes.

**Why one PR:** ~9–11 files (one content file, one new subpackage + tests, edits to `tick.go`/`world.go`/`hash.go` + their tests, `cmd/grand/main.go`, `data/README.md`), expected **~350–450 lines net including tests** (≪500). One coherent change: the construction loop, end to end. Each step below is a commit-sized unit.

## Out of scope

- **Player commands / command seam** — arrives with the TUI slice; nobody chooses projects here.
- **AI construction decisions** — assignment is seeded placeholder chance only.
- **Production/goods** — the production phase stays a stub; no costs, resources, requirements, or yields.
- **TUI** (binary stays headless) and **CI** (Issue #4, separate).
- Multiple concurrent projects per location, queue cancellation, re-queueing after completion (a location idles after its one completion), or any effect beyond `development`.
- Real map data — worlds remain seed-built placeholders (`data/map/` untouched); save/load.
- String content keys / modding tooling — future content-layer decision (this slice: integer ids).

## Steps

1. **Content + schema.** `data/construction/definitions.json` (single small file; 3–5 placeholder definitions) + `engine/construction/` package: `Definition` (integer `ID`, `Name`, `DurationDays`, `DevelopmentDelta`), pure `Validate`, pure ascending-id ordering helper, `Queue` type. Unit tests: valid set; empty set; duplicate ids; `DurationDays <= 0`; unsorted input ordered deterministically. (Wire format per the Risks decision — default JSON; if the consultant picks otherwise, only step 4's decoder changes.)
2. **Engine state + assignment + hash.** `Location.Development`; `World.Queues`; `NewWorld(seed, defs)` with the seeded placeholder assignment (documented as placeholder in a code comment); precomputed per-partition ascending index slices; `StateHash` per-location extension (fixed order, big-endian u64). Update all `NewWorld` call sites (engine tests). Tests: same seed + defs → identical queues/development; new hash perturbation cases (`development`, `queued_project_id`, `progress_days`); ordering invariants.
3. **Tick integration.** Insert `PhaseConstruction` after `PhaseProduction` (+ `phaseNames`); `runPhase` dispatch (construction body vs `stubPhase` — the other seven untouched); phase body per In scope (partition-disjoint authoritative mutation, +1/day, completion effect, ascending-ID digest fold). Tests: race-clean; completion on the expected day; idle-location no-op; `Day` counter unchanged; history digest still folds every phase.
4. **`cmd/grand` I/O boundary.** Read `data/construction/definitions.json` relative to CWD (documented in usage: run from the repo root), wire-decode (default: stdlib JSON), order + `Validate` via engine, pass to `NewWorld`; missing/invalid file or invalid definitions → stderr error + exit ≠ 0. Manual smoke recorded in the PR body: `go run ./cmd/grand run --seed 42 --days 365` twice → identical hash; `--seed 43` → different; record old hash `10034531041057628681345b298a4ff7fbf11cf9abef88e0247984a794321457` → new hash (change is expected: new phase, new state fields, phase-value shift).
5. **Determinism + hash-sensitivity tests (engine-level, no file I/O).** Same seed + same defs → same `StateHash` and `HistoryDigest`; **different defs → different hash** (two in-memory definition sets); `go test -race ./...` clean; contract greps clean across the `engine/` tree (no `os`/`net`/`io`/`log` imports in engine's own files, no map iteration on sim paths, no floats in sim state, no global `math/rand` functions).
6. **Docs + PR hygiene.** `data/README.md` layout list += `construction/`; PR body: phase-list extension note (insertion after production + rationale), old→new hashes, format-decision status (consultant answer at plan review), placeholder-assignment disclaimer.

## Done when

- [ ] `go build ./...`, `go vet ./...`, `go test ./...`, and `go test -race ./...` pass from a clean checkout.
- [ ] `data/construction/` exists with placeholder definitions; no project data hardcoded in engine code.
- [ ] The `engine/` tree (including `engine/construction/`) imports no `os`/`net`/`io`/`log` in its own files; all file reading + wire decoding lives in `cmd/grand`; contract greps clean (no map iteration, no floats, no global RNG).
- [ ] `NewWorld(seed, defs)` assigns each location exactly one placeholder project from the seeded RNG (documented as placeholder); same seed + defs → identical assignment.
- [ ] `PhaseConstruction` runs after `PhaseProduction`; the other seven phases still call `stubPhase`; a duration-D project completes exactly on day D (`development` bumped, queue cleared).
- [ ] `StateHash` covers `development` + queue state in fixed order (big-endian u64); `hash_test` perturbation cases cover the new fields.
- [ ] Tests prove: same seed + same defs → same hash and history digest; different defs → different hash; `-race` clean.
- [ ] `go run ./cmd/grand run --seed 42 --days 365` printed twice → identical hash; `--seed 43` → different; missing/invalid content → clear error + non-zero exit. PR body records the commands and old/new hashes.
- [ ] `data/README.md` lists `construction/`; PR body records the phase-list extension and rationale.
- [ ] PR is one coherent change, ≪500 lines net including tests; contains no player commands, no AI, no production/goods logic, no TUI, no CI.
- [ ] Different-agent review with an explicit Verdict; consultant merges (planner does not merge or self-signoff).

## Risks / open questions

- **Open question for the consultant — content file format.** Zero-dependency JSON (Go stdlib) vs TOML/YAML (more human-moddable — the Paradox content-layer spirit — but adds a third-party dependency). **Recommendation: JSON via stdlib for this slice.** Reasons: (1) zero new dependencies — no supply-chain/review burden on an early, agent-driven codebase; (2) stdlib `encoding/json` is well-understood and deterministic; (3) content is placeholder-scale now (3–5 definitions), so moddability pain is hypothetical; (4) the decode boundary is contained in `cmd/grand` (the engine never sees the wire format), so switching to TOML later is a small, local change when modding tooling becomes real. If the consultant weights moddability higher: prefer TOML (one well-maintained dep) over YAML. The consultant weighs in at plan-PR review; the steps assume JSON and only step 4 changes otherwise.
- **Phase-list divergence (flagged for auditor/PM).** Issue #12's "replaces exactly one no-op phase stub (`construction`)" does not match `main` @ d66322c: the seven-phase list has no `construction` stub and never had one (verified against git history and the recorded phase order in ai-memory `decisions/engine-language-go.md`). This plan inserts `PhaseConstruction` after `PhaseProduction` (economy block, before consumption/pop growth; every existing phase keeps its relative order). If the PM/auditor prefers a different slot, flag it at review — the rest of the plan is position-independent.
- **Smoke-hash change is intentional.** Plan #2 pinned the seed-42/365-day hash; this slice changes it (new phase → new digest fold; new state fields; the phase iota shift changes `deriveSeed` inputs for later phases). Old→new is recorded in the PR body; no test pins the old value.
- **Placeholder assignment is seeded chance, not intelligence.** Documented as such in code and PR body; real assignment arrives with the command-seam/AI slices. Risk: over-reading it as a feature — it is not.
- **Why decoding lives in `cmd/grand`, not engine.** Issue #12 permits parsing in engine (`encoding/json` as "pure computation"), but on the planning host (go1.27.4) `encoding/json`'s transitive import graph includes `io` and `os` (verified with `go list -deps`). Keeping all wire decoding in `cmd/grand` satisfies the purity invariant strictly (the engine's graph stays I/O-free even transitively) and matches the Issue's "cmd/grand reads … passes parsed content into the engine". Engine owns schema + validation; cmd owns the wire format.
- **Related Issue #10** (PR #9 review nits) touches `engine/tick.go` / `cmd/grand/main.go`; this plan does not depend on it — PM decides sequencing; do not smuggle the nits into this PR.