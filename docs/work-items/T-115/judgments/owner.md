---
judge: owner
verdict: answered
sha: 1b9a3be92c70c351a37ccce4ec3e96e7ea6213dd
step_hash: b6c06acd4a4f
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: high
---

## Reasons

- The question the spec judge kept (`docs/work-items/T-115/judgments/spec.md`), whether `check.yml` may spend runner minutes on each push to `main`, is none of D-054 §2's five cases. The nearest is paying: nothing is bought and no billing setting changes, and the runs draw on the plan's included allowance. Money beyond the adapter's budgets, the spec judge's D-005 §3 case 2, is this judge's under D-054 §2.
- Answer taken: yes, on pushes to `main` that change something outside `docs/`, with the job limited to 20 minutes. D-022 §1 rests on Actions starting no job, which no longer holds: `docs/work-items/BUG-027/tried/AC-3.md` records the runs for `v0.4.0` and `v0.4.1`. BUG-027 and BUG-051 are two failures only a second machine showed.
- The bounds are mine and not in the spec judge's recommendation, which kept them as a fallback. Recounted for this verdict: 164 merges in 30 days, 87 outside `docs/`. At 20 minutes each that is 1,740 minutes, under the 2,000 that GitHub Free's $12 allowance buys; with the docs-only merges it would be 3,280.
- Not checked: the account's plan, payment method and budgets, and what its other repositories use (`gh` is denied to this session). If there is a valid payment method and a busier month passes the allowance, GitHub can bill within the account's budgets. The draft decision says this. The pull request changes `checks:` paths, so the owner merges it (D-254) and sees the cost before any run is spent.
- Point 4 findings: Notes now holds the answer with the counts and the runs, and a draft decision that supersedes D-022 §1's sentence alone, keeps the local gate as the gate of record, and names `.github/workflows/check.yml` and `tools/process/` (D-117 §4).
- Point 3 findings: Scope names the T-022 AC-4 test and the seven doc lines, each found again by a search. The claim that the retrospective reads a run is gone; Scope says the owner sees it on the commit and nothing in the factory reads it, which `internal/tools/merge.go:122` bears out.
- AC-1 and AC-2 were rewritten to hold the bounds. AC-2 stays `[tried]`, since only GitHub after the merge can show it.

## Read

- `CLAUDE.md`, and `docs/process.md` §3 and D-022 (in the brief); parts of `docs/process.md` §4, §5 and §9
- `docs/work-items/T-115.md` and `docs/work-items/T-115/judgments/spec.md`
- `.github/workflows/check.yml` and `.github/workflows/release.yml`
- `tools/process/process_test.go` (cited by a finding)
- `docs/decisions/D-054.md`, `docs/decisions/D-117.md` and `docs/decisions/D-254.md` (the cases, the `checks:` rule and who merges)
- `docs/work-items/BUG-027/tried/AC-3.md` and `docs/work-items/BUG-051.md` (the release runs)
- `docs/work-items/T-111.md` and its `judgments/owner.md` (form), `gate.md` and parts of `gate.log` (test times)
- `internal/tools/merge.go` and `internal/tools/forge.go`, in part (what reads a check)
- `steps/retro.md`, in part (cited by a finding)
- the lines naming Actions or `check.yml` in `docs/architecture/`, `docs/reviews/2026-12-09.md`, D-029, D-045 and D-075; parts of `.claude/factory.yml` and `Makefile`
- https://docs.github.com/en/billing/concepts/product-billing/github-actions, for the allowance and what happens past it
