---
judge: tests
verdict: pass
sha: f747631c3d5ae858c77de3ae7628a4e00ff7d032
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/process/readfirst_test.go:194` | pass at the head; red on base by its assertion (three sections at 34744, 17786 and 37815 bytes, over 12000). It reads the real adapter and `docs/gotchas.md`, cut by `brief.Heading` as the brief cuts them, and its fixtures try 12000 (passes) and 12001 (named), an `all` entry, a missing heading and another file |
| AC-2 | `tools/process/readfirst_test.go:206` | pass at the head; red on base by its assertion (build 55601, judge-tests 37815, plan 35635 bytes). Totals go through `ReadList.For` over every step of `steps.All`; the fixtures try 15000 and 15001 for plan, 24000 and 24001 for build, `all` beside a step's own entries, a whole-file entry and an entry listed twice |
| smoke | `make smoke` | `smoke: pass` |
| mutants | evidence | 0/0 for both: the branch changes only a test and documents, so there is no line to mutate |

## Other checks

| Check | Result |
|-------|--------|
| Checks changed | `tools/process/readfirst_test.go` is named by D-260 §3, added on this branch; the change only adds a test |
| Entries kept | comparing the file's lines at the merge base and at the head, one entry is gone (package imports), enforced by `TestPackageDependencies` and listed with that test in the body of 7f8b6c6e; every other entry is there unreworded |
| Moved entries can be found | each section entries moved to is named, with when to read it, in the opening paragraph of the section they left |
| Decisions | D-260 is new and accepted by the owner judge; no other decision changed |
| Docs | process.md §8 and the development view say the budget; one gap is the Nit below |
| Status | `in-progress`, no more than the tests show |
| Base since the build | `origin/main` at fab16a4b conflicts in `docs/gotchas.md`: T-119 edited the entry "An observed judge's `fail` reads `verified`", which this branch moved to "Verdicts, build stops and rounds". The merge must carry T-119's wording to the moved entry; not a defect of this branch |

## Findings

- Nit: docs/process.md:70: section 9's table of what enforces what has no row for the docs/gotchas.md byte budget, which section 8 states without its test; add a row naming TestGotchasBudget in tools/process/readfirst_test.go
