# Workflow

**Canonical delivery loop** for grand. Role files (`pm/`, `plan/`, `implement/`, `review/`, `audit/`) must stay consistent with this document. Auditors treat **this file** as the process checklist for "are we following the workflow?"

**Who does what (index):** [`roles.md`](roles.md). Binding rules: root [`../AGENTS.md`](../AGENTS.md).

**Delivery board:** GitHub Issues (slices, standing work, audit findings, plan signoff).
**Plans in git:** `docs/plans/<issue-number>-<slug>.md` — see [`plans/README.md`](plans/README.md).
**Commits:** conventional commits (`feat`, `fix`, `docs`, `chore`, `ci`, …).
**Docs exception:** documentation / process / role-contract PRs **do not need a GitHub Issue** or plan signoff (still: focused PR → different-agent Verdict → consultant merge).

## Roles

| Role | Contract | Job in this loop | Model preference |
|---|---|---|---|
| **PM** | [`../pm/AGENTS.md`](../pm/AGENTS.md) | Keeps docs current; sequences small reviewable PRs via **GitHub Issues**; orchestrates the loop; triages audit/signoff Issues; answers status reports; does not merge | Strong enough to coordinate |
| **Consultant** | human (root `AGENTS.md`) | Merges PRs; veto; environment access; judgment. One question at a time | — |
| **Planner** | [`../plan/AGENTS.md`](../plan/AGENTS.md) | After merge, writes `docs/plans/<n>-<slug>.md` for the next Issue (no feature coding) | **Smarter model + higher thinking** than implementor |
| **Implementor** | [`../implement/AGENTS.md`](../implement/AGENTS.md) | Implements a plan only after auditor `SIGNOFF` | May use lighter / faster model |
| **Reviewer** | [`../review/AGENTS.md`](../review/AGENTS.md) | Pre-merge PR-diff review on GitHub | — |
| **Auditor** | [`../audit/AGENTS.md`](../audit/AGENTS.md) | Post-merge: tree + next plan; GitHub Issues + plan signoff | Capable model (tree + plan judgment) |

Separation: **PM ≠ default implementor** for a slice; **planner ≠ implementor**; **writer ≠ reviewer**; **planner ≠ auditor** (no self-signoff).

OpenCode launches the worker roles as subagents via `.opencode/agents/{planner,implementer,reviewer,auditor}.md` (per-role permissions enforced there: reviewer/auditor cannot edit the tree, planner can edit `docs/**` only); the PM session can run as `.opencode/agents/pm.md` (primary or subagent).

## End-to-end loop

```text
┌─────────────────────────────────────────────────────────────────┐
│  1. Implement feature (only with prior Plan signoff: SIGNOFF)   │
│  2. Open PR (conventional commits; references #issue)           │
│  3. Different agent reviews → Verdict on PR                     │
│  4. Consultant merges to main                                   │
│  5. Planner writes docs/plans/<n>-<slug>.md for next Issue      │
│  6. Auditor checks main + that plan → GitHub Issues             │
│  7. Auditor posts Plan signoff: SIGNOFF | REQUEST CHANGES       │
│  8. If REQUEST CHANGES → planner revises → re-audit             │
│  9. If SIGNOFF → goto 1 (implementor)                           │
└─────────────────────────────────────────────────────────────────┘
```

### Step detail

1. **Implement** the signed plan on a feature branch. Scope changes require the **planner** to update the plan and a **new** auditor `SIGNOFF` before continuing.
2. **Open a PR** referencing the GitHub Issue **for feature/product slices**. Docs/process-only PRs skip the Issue. Everything in git; unfinished work is not done until committed.
3. **Review (pre-merge).** A different agent loads `review/AGENTS.md`, inspects the diff, and posts a review with an explicit **Verdict** line (`APPROVE` / `COMMENT` / `REQUEST CHANGES`).
   - **App mode (default):** reviewer/auditor act as the `donotmakemistake[bot]` GitHub App (`GH_TOKEN="$(scripts/gh-app-token)"`), making `--request-changes` / `--approve` real review states.
   - **Same-account fallback:** if `.secrets/donotmakemistake.env` is missing, author and reviewer share one GitHub account, so GitHub rejects formal reviews — use `gh pr review --comment`; the Verdict line is authoritative for the consultant.
4. **Consultant merges.** Agents never merge (`gh pr merge`, push to `main`, etc.).
5. **Next plan.** After merge, the **planner** writes `docs/plans/<issue-number>-<slug>.md` for the next open slice Issue, on a **smarter model / higher thinking** tier. No feature coding in the planning session. The PM ensures the plan is a **reviewably small PR** (aim ≪ 500 lines net; 5000+ is unacceptable — split). Plans respect **module shape** (`docs/architecture.md`) and name their **north-star pillar(s)**.
6. **Audit (post-merge).** A different agent loads `audit/AGENTS.md` and checks the **whole tree on `main`** plus the active plan.
7. **Findings + signoff on GitHub Issues:** finding Issues (`audit: …`) and one **plan signoff** Issue with **Tree verdict** (`PASS` / `PASS WITH NITS` / `FAIL`) and **Plan signoff** (`SIGNOFF` / `REQUEST CHANGES`).
8. **Gate.** `Plan signoff: SIGNOFF` is required before implementation. `REQUEST CHANGES` → planner revises → re-audit.
9. Repeat.

## Channels (do not mix)

| Channel | Used for |
|---|---|
| **GitHub Issues** | Delivery board (slices), audit findings, plan signoff |
| **PR review thread** (`gh pr review`) | Pre-merge diff findings + Verdict |
| **`docs/plans/<n>-<slug>.md`** | Implementation plan body (in git; planner-authored; numbered by Issue) |
| **PM status report (chat)** | Consultant-triggered executive snapshot — live from Issues/PRs/plans (format in `pm/AGENTS.md`) |
| **ai-memory `decisions/`** | Why choices were made (`default` / `grand`) |

## Invariants (audit these)

- [ ] Delivery slices and signoff/findings use **GitHub Issues**; plans are `docs/plans/<n>-<slug>.md`.
- [ ] **Docs/process PRs** may land without an Issue; they still need different-agent Verdict + consultant merge.
- [ ] Commits on feature work follow conventional commit types.
- [ ] Planner and implementor are separate roles; planner sessions use a stronger model tier.
- [ ] Docs match claimed behavior; every plan names its **north-star pillar(s)**.
- [ ] Planned/landed PRs stay **reviewably small** (no ~5000+ line dumps).
- [ ] New code keeps **module shape**: no catch-all megafiles; domain modules + helpers.
- [ ] No feature implementation without **`Plan signoff: SIGNOFF`** for that issue's plan file.
- [ ] Every feature PR has a **different-agent** review with an explicit Verdict before consultant merge.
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