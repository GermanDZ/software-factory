---
judge: owner
verdict: answered
sha: d7be356f70f5d48f0f6f812638cc41bfd3afa53f
step_hash: 27e52b541fa5
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: high
---

## Reasons

- The spec judge kept the item for the owner on D-005 §3 case 2, money beyond the adapter's budgets (`judgments/spec.md`). D-054 §2 supersedes D-005 §3 for all but its five cases and names money beyond the adapter's budgets as the owner judge's call, so this is answered, not passed to a person.
- Spend approved (item Notes, first "Answer taken"): run all three for `v0.3.0`, `BUDGET=80` for `make bench B=shareshed` (D-030 §4's default; `benchmarks/shareshed/reports/v0.1.0.json` reads `total.cost_usd` 32.13) and `BUDGET=20` for `make judge-eval J=tests SET=test` (`Makefile:148`'s default; `benchmarks/judge-eval/reports/v0.2.0.json` reads `cost_usd` 6.57). The release is tagged (`git tag -l` shows `v0.3.0`), so no release cut waits on a person, unlike T-051. The Why holds: `docs/vision.md:56` reads the benchmark per release and the last retrospective paid for itself (BUG-013, T-030).
- Who runs the paid runs, answered as the agent's choice with a draft decision for the build (Notes, D-NNN-a): a person, from a detached worktree at `v0.3.0` outside the checkout, copying each `report.json` to the item's branch, as T-051's draft decision D-NNN-a and D-030 do. Neither run fits a session's 600000 ms foreground command (27 to 35 minutes for the judge evaluation, `docs/work-items/T-051.md:34`; 5482 s for ShareShed at `v0.1.0`, its report's `total.seconds`). That is a person running a command the owner judge already approved, not a call still open, so no D-054 §2 case is kept.
- AC-1 rewritten to its outcome (spec finding 1): no `tools/process` check reads a benchmark report; it now names the fields `v0.1.0.json` holds: `benchmark`, `factory_version` (that report's release field), `holdout.passed` and `holdout.total`.
- AC-2 rewritten to its outcome (spec finding 1): the existing checks pin `v0.2.0` (`tools/process/judgeevalreport_test.go:16-17`); it now names `judge`, `set`, `release` and `cases` as `v0.2.0.json` holds them, against the case directories under `evals/judges/tests/test/` at `v0.3.0` (six there).
- Scope (spec finding 2): Notes now say the build writes the retrospective, the tests and the README notes, and stops with that reason while a report is missing; to avoid T-051's eight build stops (`docs/work-items/T-051.md:38-44`) the person runs both reports before the build is offered, or the operator parks the item until they are on the branch.
- The item had no `## Owner questions` section; its one owner question lived in Notes and is replaced by the answer there. `go test ./tools/process` passes with the edited item file.

## Read

- `CLAUDE.md`
- `docs/process.md` §3 (in the brief)
- `docs/work-items/T-116.md`
- `docs/work-items/T-116/judgments/spec.md`
- `docs/work-items/T-051.md` (Notes; cited by the spec finding)
- `benchmarks/shareshed/reports/v0.1.0.json` (top-level fields, `holdout`, `total`; named by the spec finding)
- `benchmarks/judge-eval/reports/v0.2.0.json` (top-level fields)
- `tools/process/judgeevalreport_test.go:1-40` (cited by the spec finding)
- `Makefile` (the `bench` and `judge-eval` targets, grep)
- `git tag -l 'v0.3*'`, `ls docs/retros`, `git ls-tree v0.3.0 evals/judges/tests/test/`
