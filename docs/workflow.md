# Workflow

**Canonical delivery loop** for grand. Role files (`pm/`, `plan/`, `implement/`, `review/`, `qa/`, `audit/`) must stay consistent with this document. Auditors and QA treat **this file** as the process checklist for "are we following the workflow?"

**Who does what (index):** [`roles.md`](roles.md). Binding rules: root [`../AGENTS.md`](../AGENTS.md).

**Delivery board:** GitHub Issues (slices, standing work, audit findings, plan signoff).
**Plans in git:** `docs/plans/<issue-number>-<slug>.md` — see [`plans/README.md`](plans/README.md).
**Commits:** conventional commits (`feat`, `fix`, `docs`, `chore`, `ci`, …).
**Docs exception:** documentation / process / role-contract PRs **do not need a GitHub Issue** or plan signoff (still: focused PR → different-agent Verdict + QA verdict → consultant merge).

## Roles

| Role | Contract | Job in this loop | Model preference |
|---|---|---|---|
| **PM** | [`../pm/AGENTS.md`](../pm/AGENTS.md) | Keeps docs current; sequences small reviewable PRs via **GitHub Issues**; orchestrates the loop; triages audit/signoff Issues and QA verdicts; answers status reports; does not merge | Strong enough to coordinate |
| **Consultant** | human (root `AGENTS.md`) | Merges PRs; veto; environment access; judgment. One question at a time | — |
| **Planner** | [`../plan/AGENTS.md`](../plan/AGENTS.md) | After merge, writes `docs/plans/<n>-<slug>.md` for the next Issue (no feature coding) | **Smarter model + higher thinking** than implementor |
| **Implementor** | [`../implement/AGENTS.md`](../implement/AGENTS.md) | Implements a plan only after auditor `SIGNOFF` | May use lighter / faster model |
| **Reviewer** | [`../review/AGENTS.md`](../review/AGENTS.md) | Pre-merge PR-diff review (static) on GitHub | — |
| **QA** | [`../qa/AGENTS.md`](../qa/AGENTS.md) | Pre-merge: verifies a PR change **by running it** (build/tests/smoke/determinism/done-when); QA verdict on the PR | — |
| **Auditor** | [`../audit/AGENTS.md`](../audit/AGENTS.md) | **Plan signoff only:** verifies next plan vs current `main`; `SIGNOFF` / `REQUEST CHANGES` Issue. No post-merge tree audit | Capable model (plan judgment) |

Separation: **PM ≠ default implementor** for a slice; **planner ≠ implementor**; **writer ≠ reviewer**; **writer ≠ QA**; **planner ≠ auditor** (no self-signoff).

OpenCode launches the worker roles as subagents via `.opencode/agents/{planner,implementer,reviewer,qa,auditor}.md` (per-role permissions enforced there: reviewer/QA/auditor cannot edit the tree, planner can edit `docs/**` only); the PM session can run as `.opencode/agents/pm.md` (primary or subagent).

## End-to-end loop

```text
┌─────────────────────────────────────────────────────────────────┐
│  1. Planner writes docs/plans/<n>-<slug>.md for the next Issue  │
│  2. Auditor: plan signoff vs main → SIGNOFF | REQUEST CHANGES   │
│  3. If REQUEST CHANGES → planner revises → re-audit (goto 2)    │
│  4. Implementer implements the signed plan → opens PR           │
│  5. Reviewer: different-agent diff review → Verdict on PR       │
│  6. QA: different-agent pre-merge verification → QA verdict     │
│  7. Consultant merges to main                                   │
│  8. goto 1 (next slice)                                         │
└─────────────────────────────────────────────────────────────────┘
```

### Step detail

1. **Plan.** After a merge (or when the PM nominates the next Issue), the **planner** writes `docs/plans/<issue-number>-<slug>.md` on a **smarter model / higher thinking** tier. No feature coding in the planning session. The PM ensures the plan is a **reviewably small PR** (hard cap 1000 lines net — consultant, 2026-12-14; aim well under; 5000+ is unacceptable — split). Plans respect **module shape** (`docs/architecture.md`) and name their **north-star pillar(s)**.
2. **Plan signoff (auditor).** A different agent loads `audit/AGENTS.md` and checks the plan against current `main`: sound, feasible, reviewably small, *Done when* verifiable by QA. Posts **one** signoff Issue: `Plan signoff: SIGNOFF | REQUEST CHANGES` (+ `audit:` findings when something blocks the slice). `REQUEST CHANGES` → planner revises → re-audit.
3. **Implement.** The implementor codes the signed plan on a feature branch. Scope changes require the **planner** to update the plan and a **new** auditor `SIGNOFF` before continuing.
4. **Open a PR** referencing the GitHub Issue **for feature/product slices**. Docs/process-only PRs skip the Issue. Everything in git; unfinished work is not done until committed.
5. **Review (static, pre-merge).** A different agent loads `review/AGENTS.md`, inspects the diff, and posts a review with an explicit **Verdict** line (`APPROVE` / `COMMENT` / `REQUEST CHANGES`).
   - **App mode (default):** reviewer/QA/auditor act as the `donotmakemistake[bot]` GitHub App (`GH_TOKEN="$(scripts/gh-app-token)"`), making `--request-changes` / `--approve` real review states.
   - **Same-account fallback:** if `.secrets/donotmakemistake.env` is missing, author and reviewer share one GitHub account, so GitHub rejects formal reviews — use `gh pr review --comment`; the Verdict line is authoritative for the consultant.
6. **QA verification (dynamic, pre-merge).** A different agent loads `qa/AGENTS.md`, checks out the PR branch, runs build/vet/gofmt/tests/smoke/determinism checks, verifies the plan's *Done when* against observed behavior, and posts a **QA verdict** comment (`PASS` / `PASS WITH NITS` / `REQUEST CHANGES`). `REQUEST CHANGES` → implementor fixes → QA re-verifies.
7. **Consultant merges** after the reviewer Verdict and QA verdict are both non-blocking. Agents never merge (`gh pr merge`, push to `main`, etc.).
8. Repeat at 1.

## Channels (do not mix)

| Channel | Used for |
|---|---|
| **GitHub Issues** | Delivery board (slices), plan signoff, plan-blocking audit findings |
| **PR thread** (`gh pr review` + `gh pr comment`) | Pre-merge review (Verdict) + QA verification (QA verdict) |
| **`docs/plans/<n>-<slug>.md`** | Implementation plan body (in git; planner-authored; numbered by Issue) |
| **PM status report (chat)** | Consultant-triggered executive snapshot — live from Issues/PRs/plans (format in `pm/AGENTS.md`) |
| **ai-memory `decisions/`** | Why choices were made (`default` / `grand`) |

## Invariants (audit these)

- [ ] Delivery slices and signoff/findings use **GitHub Issues**; plans are `docs/plans/<n>-<slug>.md`.
- [ ] **Docs/process PRs** may land without an Issue; they still need different-agent Verdict + QA verdict + consultant merge.
- [ ] Commits on feature work follow conventional commit types.
- [ ] Planner and implementor are separate roles; planner sessions use a stronger model tier.
- [ ] Docs match claimed behavior; every plan names its **north-star pillar(s)**.
- [ ] Planned/landed PRs stay **reviewably small** (within the 1000-line cap; no ~5000+ line dumps).
- [ ] New code keeps **module shape**: no catch-all megafiles; domain modules + helpers.
- [ ] No feature implementation without **`Plan signoff: SIGNOFF`** for that issue's plan file.
- [ ] Every PR has a **different-agent** review (Verdict) **and** a **different-agent** QA verification (QA verdict) before consultant merge.
- [ ] QA verified the change **by running it** (PR branch), not only reading the diff.
- [ ] Agents did not merge to `main`.
- [ ] Role contracts still match this document.
- [ ] No PII/secrets/infra details in plans, Issues, PR text, or the tree (public repo).

## Bootstrap / first slice

Project scaffolded 2026-12-09 (roles, OpenCode wrappers, docs, GH App token helper). Engine decision landed 2026-12-09: **Go** — daily discrete ticks, phase-parallel deterministic core, TUI-first (recorded in Issue #2; the `docs/architecture.md` update rides the engine PR per plan step 8). First slice: **engine foundation** — Issue #2, plan `docs/plans/2-engine-foundation.md`, `active-plan`; auditor signoff (Issue #7): **SIGNOFF**. **No `SIGNOFF` → no feature implementation.** Docs/process PRs are outside that gate.

## Related docs

| Doc | Role |
|---|---|
| [`roles.md`](roles.md) | Role index, required reading, done-when |
| [`architecture.md`](architecture.md) | Technical shape plans must respect (engine: Go) |
| [`plans/README.md`](plans/README.md) | Plan file naming |