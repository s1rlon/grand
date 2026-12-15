# Plan: MCP control service — in-process stdio server (slice 1)

**GitHub issue:** #32
**After merge:** #33 @ bcdd448 (plan PR merged; revised per audit Issue #35 — purity test is a new deliverable, not an existing guard)
**North-star pillar(s):** control-plane interface to **all pillars** (pops / strata / rulers / locations / goods & trade) — consultant-sanctioned hard requirement (ai-memory `decisions/mcp-control-service-requirement.md`); not a pillar itself. Slice 1 exposes what the engine has today: locations, pops, day/time, state hash, save/load.

## Goal

AI agents can operate the simulated world over MCP: a `cmd/grand-mcp` binary runs a pure `engine/` world **in-process** and exposes query/control tools over a stdio MCP session — world-state queries, time advance, save/load. After this slice an agent session can connect, read the world, advance days, persist/restore it, and verify determinism against `cmd/grand`.

Per the consultant directive (2026-12-14), **every frontend — MCP, TUI, and whatever UI we come up with later — talks to the simulation through one shared control surface**. This slice lands that surface as a frontend-agnostic, pure facade in a standalone root package **`control/`** (queries + commands + save/load); per the consultant's follow-up directive (2026-12-14), **`engine/` keeps only the simulation** — the facade lives outside it, reaching World state through a minimal pure snapshot seam inside `engine/` (design call, see In scope). `mcp/` becomes a thin MCP adapter over `control/` (tool schemas + stdio transport only). No frontend grows private engine access; the later TUI / `grand-server` bind to the same seam.

**Process model decision (consultant deferred — "Plan decides", 2026-12-14): option (a), in-process.** `cmd/grand-mcp` embeds the engine and owns the sim (one world per process). Justification: the north star is a control surface that makes the world operable by agents, and stdio + child-process lifecycle is exactly how local agents consume MCP; this is the smallest reviewable slice and keeps `engine/` pure by putting all I/O in the control plane (same boundary rule as `cmd/grand`). Option (b) (attach/proxy to a running `grand-server`) is rejected **for this slice only**: `grand-server` does not exist and its design is unsettled — building it first is multiple slices and blows the reviewable-PR budget (cap: 1000 lines, consultant 2026-12-14). Evolution path to (b): see Risks.

## In scope

- **Locked layout:** subsystem libraries land as root dirs — `control/` (shared surface) and `mcp/` (MCP adapter), same tier as future `tui/`, `server/`; binary at `cmd/grand-mcp/`. All binaries under `cmd/`.
- **Shared control surface (consultant directives, 2026-12-14):** root package **`control/`** — pure facade `GetState`, `ListLocations`, `ListPops`, `AdvanceDays(n)`, `Save()`, `Load(bytes)` over one world (bytes only — no file I/O; that stays in `cmd/grand-mcp`). This is the single seam every UI uses: MCP now, TUI/`grand-server`/web later. **`engine/` keeps only the simulation**; `control/` reaches World state through a minimal snapshot API inside `engine/` — design call: exporting World fields would expose determinism-critical internals (`history`, partition buffers) and weaken the contract, so the seam is encapsulated instead.
- **Tool surface (slice-1 minimum, exact — thin 1:1 mappings onto the shared surface):**
  - `world.get_state` → seed, day, state hash, location/pop counts
  - `world.list_locations` → id, region, development (all; placeholder world is 32)
  - `world.list_pops` → id, home location, size (all; placeholder world is 256)
  - `world.advance_days {days}` → new day + state hash
  - `world.save {path}` → persist current world to a file
  - `world.load {path}` → replace current world from a file
- **Engine addition (pure, minimal):** only the snapshot seam — canonical encode/decode of full `World` state (seed, day, locations, pops, defs, queues, history digest) as `Snapshot()` / `Restore()`; no I/O imports (`encoding/json` is not on the banned list); `history` included so a post-load continuation is hash-identical to an uninterrupted run. **No control logic in `engine/`.**
- **CLI:** `grand-mcp --seed <n>` (fresh world) or `--save <path>` (resume); construction definitions read from `data/construction/definitions.json` like `cmd/grand` (small wire-loader duplication; dedupe later when a shared content package earns its keep).
- **Tests:** engine import-scan purity guard (`engine/purity_test.go`, new — none exists on main today); engine snapshot round-trip + post-load hash identity; `control/` facade unit tests; MCP handler tests over a real client session (SDK in-memory transport); determinism cross-check vs `grand run`.
- **Docs:** `docs/architecture.md` — control-plane topology (today `cmd/grand` headless; new `control/` shared surface + `mcp/` + `cmd/grand-mcp` stdio control service; later `tui/`, `server/`) + layout tree (`control/`, `mcp/`, `cmd/grand-mcp/`) + a note that **all UIs share one control surface** (`control/`).
- **Dependency:** official Go SDK `github.com/modelcontextprotocol/go-sdk` (module proxy verified reachable at plan time; implementor pins latest stable).
- **Size budget:** ≈500–540 lines net (engine snapshot seam + purity guard ~175, `control/` facade ~90, `mcp/` adapter ~180, `cmd/grand-mcp` ~75, docs ~15) — well under the consultant's **1000-line cap** (2026-12-14); the headroom is not an invitation to bloat. If it grows, trim test verbosity first, never the facade.

## Out of scope

- `grand-server` and attach/proxy mode (needs the server slice first; evolution path in Risks).
- HTTP / remote / multi-agent transport (stdio only; HTTP later if a real need arises).
- TUI integration; concurrent TUI + agents on one world (requires process model (b)).
- Strata / rulers / goods & trade tool surface — the engine has no such state yet; tools are additive when those pillars land.
- Save-format versioning/compatibility guarantees (v1 is engine-internal).
- Agent play policies beyond tool exposure.

## Steps

1. `engine/purity_test.go` + `engine/snapshot.go` + `engine/snapshot_test.go`: (a) **import-scanning purity guard** — walks `engine/` sources (stdlib `go/parser`, no new deps, ~30–40 lines) and fails on banned imports `os`/`net`/`io`/`log`; (b) the minimal pure snapshot seam — canonical encode/decode of full `World` state (incl. `history`); round-trip and post-load hash-identity tests. No new I/O imports (guarded by (a)).
2. `control/control.go` + `control/control_test.go`: the shared control facade over one `*engine.World` — `GetState`, `ListLocations`, `ListPops`, `AdvanceDays(n)`, `Save()`, `Load([]byte)`; pure (bytes only, no file I/O), thin, deterministic. The single seam every UI binds to.
3. `mcp/server.go` + `mcp/server_test.go`: MCP **adapter** — tool registry/handlers map 1:1 onto `control/` facade calls over one guarded facade instance (mutex); stdio wiring via the official Go SDK; tests drive the handlers through a real client session. No sim logic in `mcp/` — it only translates MCP ⇄ facade.
4. `cmd/grand-mcp/main.go`: flags (`--seed` / `--save`), construction wire-loader (dup of `cmd/grand`), save/load **file I/O** (the only place touching save paths), start the MCP server on stdio.
5. Determinism smoke (test or script QA can rerun): get_state → advance 30 days → hash equals `grand run --seed S --days 30`; save → load → continue → hash equals uninterrupted run.
6. `docs/architecture.md`: control-plane topology paragraph + layout tree update (`control/`, `mcp/`, `cmd/grand-mcp/`) + the shared-control-surface note.

## Done when

- [ ] `go build ./...`, `go vet ./...`, `gofmt -l .` clean; `go test ./...` passes, including the **new** `engine/purity_test.go` import-scanning guard (fails on `os`/`net`/`io`/`log` imports in `engine/`; stdlib `go/parser`, no new deps).
- [ ] MCP smoke (QA runs by launching the binary): stdio `initialize` + tools/list succeeds; all six tools respond with schema-valid results.
- [ ] Determinism: `world.advance_days` via MCP yields the same `StateHash` as `grand run` for the same seed + days; save → load → continue reproduces the uninterrupted-run `StateHash` and `HistoryDigest`.
- [ ] `world.save` / `world.load` round-trip a world from a file; load replaces in-memory state; bad path/content produces a clean MCP error, not a crash.
- [ ] **Shared-surface structure (consultant directives):** `mcp/` calls only the `control/` facade; `control/` reaches World state only through the engine snapshot seam; no direct `World`-internal access from `mcp/` or `control/` (grep-verifiable); `docs/architecture.md` states that all UIs (MCP, TUI, future) bind to the one surface (`control/`).
- [ ] `docs/architecture.md` control-plane topology matches reality; layout tree lists `control/` + `mcp/` + `cmd/grand-mcp/`.
- [ ] PR ≤ 1000 lines net (consultant cap, 2026-12-14) — aim ≈460–500; no PII/secrets/infra details.

## Risks / open questions

- **Sequencing vs #14 (world geography v1) — consultant's call at plan review** (one slice at a time; shared tree). Not decided here. Both orders work: this slice's tools are additive (list/get) and geography changes land in `engine/` + `data/`, not in the MCP surface contract.
- **Save format v1 is engine-internal** — no cross-version compatibility guarantee; a versioned save contract is a follow-up slice if saves must survive engine schema changes.
- **Single world per process / shared surface** — TUI + agents sharing one world needs process model (b) later. Per the consultant directives (2026-12-14; ai-memory `decisions/single-control-surface-all-uis.md`), the shared facade in root package `control/` is the single seam every UI binds to: TUI in-process, `grand-server` exposes it over the network, MCP keeps its stdio adapter; save/load is the natural world handoff. stdio→HTTP is orthogonal and additive.
- **Facade placement — RESOLVED (consultant, 2026-12-14):** the facade must NOT live in `engine/`; it lands in root package `control/` and `engine/` keeps only the simulation. Design call within that constraint: `control/` reaches World state via a minimal pure snapshot API inside `engine/` (`Snapshot()`/`Restore()`), not exported World fields — World's determinism-critical state (`history`, partition buffers) stays encapsulated.
- **SDK availability** — if the build environment loses module-proxy access, fallback is a hand-rolled minimal JSON-RPC 2.0 stdio layer (+~150 lines); flag to PM before exceeding the size budget.
- **Engine snapshot seam touches `World` internals** — must not weaken the determinism contract; step 1 ships the purity guard (`engine/purity_test.go`) + round-trip tests, QA reruns the full suite pre-merge.
- **Related open finding #22** (zero automated tests for `cmd/grand`; no contract test enforcing purity/determinism) **stays OPEN** — this slice adds the engine purity guard only; it does not claim to close #22.
