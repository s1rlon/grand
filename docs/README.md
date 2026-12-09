# docs

How grand works and how work moves through it.

| Doc | What |
|---|---|
| [`workflow.md`](workflow.md) | Canonical delivery loop + invariants (auditors check against this) |
| [`roles.md`](roles.md) | Role index: contract paths, OpenCode wrappers, required reading, done-when |
| [`architecture.md`](architecture.md) | Technical shape: north star, pillars, engine (Go), directory conventions |
| [`plans/`](plans/README.md) | Implementation plans, one per GitHub Issue: `<n>-<slug>.md` |

Binding rules live in root [`../AGENTS.md`](../AGENTS.md); the *why* behind them lives in ai-memory (`default` / `grand`, `decisions/` namespace). Keep these pages current when behavior or layout changes — stale docs that claim shipped behavior are a PM defect.