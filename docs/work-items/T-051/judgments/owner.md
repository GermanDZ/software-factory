---
judge: owner
verdict: person
sha: 4c31319caa8651081693d1b64844e38f2655c2ce
step_hash: 853c84131675
release: v0.1.1-0.20261121080111-59480fa4d646
model: opus
effort: high
---

## Kept for a person

- **D-054 §2 case 1 (deploying) and case 3 (sending anything outside the repository):** the release tag `v0.2.0`. AC-1 needs a report from a checkout of a tagged release, and the only tag, `v0.1.0` (`4f591d1`), predates T-056's `tools/judgeeval`. D-015 (`docs/decisions/D-015.md` lines 15–16, 27): a pushed `v*` tag runs `.github/workflows/release.yml`, which publishes a GitHub release, and "only the owner pushes release tags; no session does". The owner's action: after T-074 merges, bump `.claude-plugin/plugin.json` (now `0.1.0`) to `0.2.0`, merge, push `v0.2.0`. Then T-051's build runs as its Notes say. If the owner cuts another version, the item's tag is revised to it.

## Answers taken (agent's choice)

- **Spec finding 1, who runs `make judge-eval` and at what budget** (not one of the five cases): T-051's build session runs it, in a detached worktree at `v0.2.0`, with `BUDGET=20`. D-054 §2 makes money beyond the adapter's budgets the owner judge's, superseding the D-005 §3 case 2 that kept D-038 §2's run for the owner; 20 USD is the target's default (`Makefile` lines 96–101) and fits D-054 §5's 40 USD daily budget. Drafted as D-NNN-a in the item's Notes; the Makefile's "nothing runs it but a person" (line 97) changes with it.
- **Spec finding 2, AC-1 names no tag:** AC-1 now names `benchmarks/judge-eval/reports/v0.2.0.json` and `release` `v0.2.0`; AC-3 names `v0.2.0` too.
- **Spec finding 3, AC-2's moving set:** pinned to `factory log --outcomes` at `origin/main` 867947a, which reads two items reworked after a tests `pass`: T-038 (already `evals/judges/tests/tune/t-038-pilot-pinned`) and BUG-019, whose only such fix commit, c923eab, is T-041's merge resolution of `docs/architecture/development-view.md`, not a defect of BUG-019's change. Since the floor adds no new case, and the `test` set holds only one incident and one control, the cases are drawn from BUG items traced to the tests-passed change they fix (as T-032's came from BUG-017), with at least two new incidents.
- **Spec finding 4, who writes answer keys:** the build session writes each from the BUG item's file and its fix commit; no person does.
- **Spec finding 5, tune/test split:** new incidents and new controls each alternate `test`, `tune`, … by item id, starting at `test`; each set keeps at least as many controls as incidents.
- **Split (scope, the judge's under D-054 §2):** the cases moved to a new item, **T-074** (filed on `docs/T-074-file`, this item's old AC-2 with findings 3–5 answered in its criteria and Notes). They must be on `origin/main` before the tag, since `make judge-eval` reads `evals/judges/` from the checkout it runs in (`Makefile` line 106), so one item could not both add them and report on them at the tag. T-051 keeps its id, so D-076 §2(c) and D-115 hold as written, and now `depends_on: [T-056, T-049, T-074]`. The spec judge agreed on the split ("split: cases (AC-2), then the run and the row"). T-074 can be built now while T-051 waits for the tag.
- New AC-2 (the report's `cases` match the `test` set at the tag) and AC-3's failing test make all three criteria testable from outside.

## Read

- `CLAUDE.md`; `docs/process.md` §3 (in the brief)
- `docs/work-items/T-051.md`, `docs/work-items/T-051/judgments/spec.md`
- D-115, D-076, D-030, D-032, D-038 (in the brief); `docs/decisions/D-054.md` §1–§5 and `docs/decisions/D-015.md` (cited by the brief and the finding)
- `Makefile` (the `judge-eval` target), `tools/judgeeval/report.go` and `main.go`/`grade.go` (grep only: report fields, how sessions are started), `.claude-plugin/plugin.json` (version)
- `evals/judges/tests/` (the four cases; `test/t-032-wall-clock-reset/case.md`, `test/t-034-control/case.md`)
- `bin/factory log --outcomes` at `origin/main` 867947a; `git show --stat c923eab`; `git log --grep=BUG-019`; the titles of `docs/work-items/BUG-*.md` on `origin/main`
- `docs/landscape.md` (grep: the "Judge calibration" row)
- `git fetch` failed in this session (no credentials), so `origin/main` and the next id (T-074) were read from what the clone held at 867947a.
