# Roles

Who does what, what file they load, and what "done" means. The delivery loop is in [`workflow.md`](workflow.md). Binding rules: root [`../AGENTS.md`](../AGENTS.md).

Every agent session for a named role **must load that role's `AGENTS.md` first**, then follow the required reading below. Do not improvise a different RACI.

## Quick map

| Role | Contract | OpenCode wrapper | Does | Does not |
|---|---|---|---|---|
| **PM** | [`../pm/AGENTS.md`](../pm/AGENTS.md) | `.opencode/agents/pm.md` | Keep docs current; sequence small PRs; spawn roles; triage audit Issues + QA verdicts; own the GitHub Issues board; status reports on request | Merge; default implement/review/QA/audit of a slice |
| **Consultant** | (human; root `AGENTS.md`) | — | Merge PRs; veto; environment/secrets; judgment | Default implementer |
| **Planner** | [`../plan/AGENTS.md`](../plan/AGENTS.md) | `.opencode/agents/planner.md` | Write `docs/plans/<n>-<slug>.md` after merge (stronger model) | Implement the slice; self-signoff |
| **Implementor** | [`../implement/AGENTS.md`](../implement/AGENTS.md) | `.opencode/agents/implementer.md` | Code a **SIGNOFF**'d plan; keep PR small; update docs with behavior | Write the plan; review own PR; QA own change; merge |
| **Reviewer** | [`../review/AGENTS.md`](../review/AGENTS.md) | `.opencode/agents/reviewer.md` | Pre-merge PR diff (static) + Verdict | Merge; implement fixes in-session; edit the tree |
| **QA** | [`../qa/AGENTS.md`](../qa/AGENTS.md) | `.opencode/agents/qa.md` | Pre-merge: verify a change **by running it** (build/tests/smoke/determinism/done-when) + QA verdict on the PR | Merge; edit the tree; fix in-session; author the change |
| **Auditor** | [`../audit/AGENTS.md`](../audit/AGENTS.md) | `.opencode/agents/auditor.md` | **Plan signoff only:** verify plan vs `main`; `SIGNOFF` / `REQUEST CHANGES` Issue | Post-merge tree audit; PR review; merge; implement; edit the tree |

Separation for one slice: **planner ≠ implementor ≠ reviewer ≠ QA ≠ auditor**. PM is not the default stand-in for those roles.

## Required reading by role

### PM

1. [`../pm/AGENTS.md`](../pm/AGENTS.md) (including **Status report** when asked)
2. [`workflow.md`](workflow.md) + root [`../AGENTS.md`](../AGENTS.md)
3. Open GitHub Issues (slices + `audit:`) + active `docs/plans/<n>-<slug>.md` + open PR Verdict/QA verdict lines
4. ai-memory `decisions/` (local session retrieval before spawning)

**Done when:** the next step in the loop is assigned to the right role; docs match reality; upcoming PR scopes stay reviewable; new durable choices have `decisions/` pages; status-report requests follow the PM contract (live gather + fixed template).

### Consultant

1. Root [`../AGENTS.md`](../AGENTS.md) (agents do not merge — you do)
2. [`workflow.md`](workflow.md) (when to merge: after different-agent Verdict + QA verdict)
3. PR thread Verdict + QA verdict lines + any blocking audit Issues the PM flags

**Done when:** you have merged, vetoed, or asked one clarifying question.

### Planner

1. [`../plan/AGENTS.md`](../plan/AGENTS.md)
2. [`workflow.md`](workflow.md) + [`architecture.md`](architecture.md) + the GitHub Issue for the slice
3. Just-merged PR context + current `main`; ai-memory `decisions/` for the slice (local)

**Done when:** `docs/plans/<n>-<slug>.md` is concrete, one reviewable PR, names its north-star pillar(s), Issue `#n` has `active-plan` + Status `Todo`, handed to PM/auditor; any new architectural choice filed under `decisions/`. **No feature coding.**

### Implementor

1. [`../implement/AGENTS.md`](../implement/AGENTS.md)
2. Signed `docs/plans/<n>-<slug>.md` + the signoff Issue (`Plan signoff: SIGNOFF`)
3. Touched tool docs / [`architecture.md`](architecture.md); ai-memory `decisions/` for the slice

**Done when:** PR opened that matches the plan, docs updated for any behavior change, size still reviewable, handed to reviewer + QA. **No merge.** Do not journal the impl into memory.

### Reviewer

1. [`../review/AGENTS.md`](../review/AGENTS.md)
2. `gh pr view` / `gh pr diff` for the assigned PR
3. Root [`../AGENTS.md`](../AGENTS.md) + docs for touched areas

**Done when:** review posted with **Verdict** line; summary back to PM. **No merge. No tree edits.**

### QA

1. [`../qa/AGENTS.md`](../qa/AGENTS.md)
2. `gh pr view` / `gh pr diff` for the assigned PR + its plan (`docs/plans/<n>-<slug>.md`, *Done when*)
3. Root [`../AGENTS.md`](../AGENTS.md) + [`architecture.md`](architecture.md) (engine purity) + docs for touched areas

**Done when:** QA verdict posted on the PR (`PASS` / `PASS WITH NITS` / `REQUEST CHANGES`); working tree restored to the starting branch; summary (incl. out-of-scope observations) back to PM. **No merge. No tree edits. No fixes.**

### Auditor

1. [`../audit/AGENTS.md`](../audit/AGENTS.md)
2. [`workflow.md`](workflow.md) + current `main` + the plan `docs/plans/<n>-<slug>.md`
3. Root [`../AGENTS.md`](../AGENTS.md) + relevant `docs/`; ai-memory `decisions/` as *why* evidence (verify against the tree)

**Done when:** plan signoff Issue posted on GitHub (`SIGNOFF` or `REQUEST CHANGES`) (+ finding Issues only when something blocks the slice). **No post-merge tree audit — QA verifies changes pre-merge.**

## Shared obligations (all roles)

- **Everything in git** — work is not done until committed (and PRd when it is a change).
- **No merge** except the consultant.
- **No PII / no secrets / no infra details** (hostnames, LAN topology, personal domains) in git, Issues, PR text, or outbound prompts — the repo is public.
- **Channels:** PR thread (review Verdict + QA verdict) ≠ GitHub Issues (board/signoff/findings) ≠ ai-memory — see [`workflow.md`](workflow.md).
- **ai-memory** (`default` / `grand`): durable **why** → `decisions/`; **how it works** → `docs/`; **board** → GitHub Issues. Cloud harnesses stay git-only for memory (never wire LAN ai-memory).
- **Commits:** conventional commits; per-role authorship `grand-<role> <grand-<role>@localhost>`.
- **GitHub identity split:** author side = `s1rlon` (gh CLI); reviewer/QA/auditor side = `donotmakemistake[bot]` App (`scripts/gh-app-token`). If the App env is missing, fall back to same-account `--comment` + Verdict line.

## Where contracts live

```
pm/AGENTS.md              # project manager
plan/AGENTS.md            # planner
implement/AGENTS.md       # implementor
review/AGENTS.md          # reviewer
qa/AGENTS.md              # QA (pre-merge change verification)
audit/AGENTS.md           # auditor (plan signoff only)
.opencode/agents/*.md     # OpenCode wrappers (permissions per role)
docs/workflow.md          # loop + invariants (auditable)
docs/roles.md             # this index
scripts/gh-app-token      # donotmakemistake App installation-token helper
```

If a role file and `workflow.md` disagree, **fix `workflow.md` and fix the role file** in a docs PR (PM owns that consistency).