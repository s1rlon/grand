# Architecture

Status: **pre-alpha — engine/language undecided** (as of 2026-12). This page gains real content when the first technical decisions land; until then it records the shape plans must respect.

## North star

One continuous world simulation from the Stone Age to modern times — essentially **CK3 + EU5 + Vic3 throughout the ages**. Pillars:

- **Pops** — population as the fundamental simulated unit (Vic3 lineage)
- **Strata** — social strata within pops
- **Rulers** — characters, dynasties, personal rule (CK3 lineage)
- **Locations** — the persistent world map: places with resources and development
- **Goods & trade** — production, markets, trade flows (EU5/Vic3 lineage)

Every feature must ladder up to simulating this world (design test in root `AGENTS.md`). Plans name the pillar(s) they advance.

## Shape (provisional conventions)

- **One tool/subsystem per top-level directory** (house convention): engine, sim modules, tools, map data, etc. each live in their own dir; nothing shared or miscellaneous at the root beyond `AGENTS.md`, `docs/`, role dirs, `scripts/`, and scoped config.
- **Domain modules over megafiles**: extract helpers; no catch-all files. A PR that only fattens a hard-to-edit module violates shape.
- **Deterministic, testable simulation where possible**: sim behavior changes ship with the smoke/tests their plan names.
- **Public repo hygiene**: no PII, no secrets, no infra details (hostnames, LAN topology, personal domains) in the tree.

## Open technical decisions

- **Engine / language / map data source** — undecided. The first decision lands as an ai-memory `decisions/` page (with rejected alternatives) + a GitHub Issue.