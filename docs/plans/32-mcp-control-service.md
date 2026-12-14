# Plan: MCP control service — in-process stdio server (slice 1)

**GitHub issue:** #32
**After merge:** #30 @ 27e6cf0
**North-star pillar(s):** control-plane interface to **all pillars** (pops / strata / rulers / locations / goods & trade) — consultant-sanctioned hard requirement (ai-memory `decisions/mcp-control-service-requirement.md`); not a pillar itself. Slice 1 exposes what the engine has today: locations, pops, day/time, state hash, save/load.

## Goal

AI agents can operate the simulated world over MCP: a `cmd/grand-mcp` binary runs a pure `engine/` world **in-process** and exposes query/control tools over a stdio MCP session — world-state queries, time advance, save/load. After this slice an agent session can connect, read the world, advance days, persist/restore it, and verify determinism against `cmd/grand`.

**Process model decision (consultant deferred — "Plan decides", 2026-12-14): option (a), in-process.** `cmd/grand-mcp` embeds the engine and owns the sim (one world per process). Justification: the north star is a control surface that makes the world operable by agents, and stdio + child-process lifecycle is exactly how local agents consume MCP; this is the smallest reviewable slice and keeps `engine/` pure by putting all I/O in the control plane (same boundary rule as `cmd/grand`). Option (b) (attach/proxy to a running `grand-server`) is rejected **for this slice only**: `grand-server` does not exist and its design is unsettled — building it first is multiple slices and breaks the ≪500-line reviewable-PR budget. Evolution path to (b): see Risks.

## In scope

- **Locked layout:** subsystem library lands as root dir `mcp/` (same tier as future `tui/`, `server/`); binary at `cmd/grand-mcp/`. All binaries under `cmd/`.
- **Tool surface (slice-1 minimum, exact):**
  - `world.get_state` → seed, day, state hash, location/pop counts
  - `world.list_locations` → id, region, development (all; placeholder world is 32)
  - `world.list_pops` → id, home location, size (all; placeholder world is 256)
  - `world.advance_days {days}` → new day + state hash
  - `world.save {path}` → persist current world to a file
  - `world.load {path}` → replace current world from a file
- **Engine addition (pure):** canonical snapshot/restore of full `World` state (seed, day, locations, pops, defs, queues, history digest) — no I/O imports (`encoding/json` is not on the banned list); `history` included so a post-load continuation is hash-identical to an uninterrupted run.
- **CLI:** `grand-mcp --seed <n>` (fresh world) or `--save <path>` (resume); construction definitions read from `data/construction/definitions.json` like `cmd/grand` (small wire-loader duplication; dedupe later when a shared content package earns its keep).
- **Tests:** engine snapshot round-trip + post-load hash identity; MCP handler tests over a real client session (SDK in-memory transport); determinism cross-check vs `grand run`.
- **Docs:** `docs/architecture.md` — control-plane topology (today `cmd/grand` headless; new `mcp/` + `cmd/grand-mcp` stdio control service; later `tui/`, `server/`) + layout tree.
- **Dependency:** official Go SDK `github.com/modelcontextprotocol/go-sdk` (module proxy verified reachable at plan time; implementor pins latest stable).
- **Size budget:** ≈450 lines net (engine snapshot ~140, `mcp/` ~220, `cmd/grand-mcp` ~80, docs ~15) — one reviewable PR.

## Out of scope

- `grand-server` and attach/proxy mode (needs the server slice first; evolution path in Risks).
- HTTP / remote / multi-agent transport (stdio only; HTTP later if a real need arises).
- TUI integration; concurrent TUI + agents on one world (requires process model (b)).
- Strata / rulers / goods & trade tool surface — the engine has no such state yet; tools are additive when those pillars land.
- Save-format versioning/compatibility guarantees (v1 is engine-internal).
- Agent play policies beyond tool exposure.

## Steps

1. `engine/snapshot.go` + `engine/snapshot_test.go`: pure canonical encode/decode of full `World` state; round-trip and post-load hash-identity tests; no new I/O imports (existing purity test guards).
2. `mcp/server.go` + `mcp/server_test.go`: tool registry/handlers over one `*engine.World` (mutex-guarded); stdio wiring via the official Go SDK; tests drive the handlers through a real client session.
3. `cmd/grand-mcp/main.go`: flags (`--seed` / `--save`), construction wire-loader (dup of `cmd/grand`), start the MCP server on stdio.
4. Determinism smoke (test or script QA can rerun): get_state → advance 30 days → hash equals `grand run --seed S --days 30`; save → load → continue → hash equals uninterrupted run.
5. `docs/architecture.md`: control-plane topology paragraph + layout tree update (`mcp/`, `cmd/grand-mcp/`).

## Done when

- [ ] `go build ./...`, `go vet ./...`, `gofmt -l .` clean; `go test ./...` passes, including the engine purity test (no `os`/`net`/`io`/`log` imports in `engine/`).
- [ ] MCP smoke (QA runs by launching the binary): stdio `initialize` + tools/list succeeds; all six tools respond with schema-valid results.
- [ ] Determinism: `world.advance_days` via MCP yields the same `StateHash` as `grand run` for the same seed + days; save → load → continue reproduces the uninterrupted-run `StateHash` and `HistoryDigest`.
- [ ] `world.save` / `world.load` round-trip a world from a file; load replaces in-memory state; bad path/content produces a clean MCP error, not a crash.
- [ ] `docs/architecture.md` control-plane topology matches reality; layout tree lists `mcp/` + `cmd/grand-mcp/`.
- [ ] PR < 500 lines net; no PII/secrets/infra details.

## Risks / open questions

- **Sequencing vs #14 (world geography v1) — consultant's call at plan review** (one slice at a time; shared tree). Not decided here. Both orders work: this slice's tools are additive (list/get) and geography changes land in `engine/` + `data/`, not in the MCP surface contract.
- **Save format v1 is engine-internal** — no cross-version compatibility guarantee; a versioned save contract is a follow-up slice if saves must survive engine schema changes.
- **Single world per process** — TUI + agents sharing one world needs process model (b). Evolution path: the tool schemas are the stable contract; when `grand-server` lands, `mcp/` can proxy tool calls to it or run as a server-attached frontend (same tier as `tui/`), and save/load is the natural world handoff. stdio→HTTP transport is orthogonal and additive.
- **SDK availability** — if the build environment loses module-proxy access, fallback is a hand-rolled minimal JSON-RPC 2.0 stdio layer (+~150 lines); flag to PM before exceeding the size budget.
- **Engine snapshot touches `World` internals** — must not weaken the determinism contract; step 1 ships purity + round-trip tests, QA reruns the full suite pre-merge.
