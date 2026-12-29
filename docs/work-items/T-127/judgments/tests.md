---
judge: tests
verdict: pass
sha: 9c5cfca319dd5ddbc988d20dff2b4d76ca115cc7
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

`factory evidence T-127` at 9c5cfca: every criterion `pass` on the head and `red (fails)` on the base (642a44e) with the branch's tests laid over it, so each test fails by its assertion without the change, not by a build error. Mutants: 7 of 8 tried killed. Every test runs `factory` (state, brief, evidence, pr) against a fixture origin and clone, and asserts on what the command printed or the state it derived, not on a value the test handed it.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/prtest/acceptance_test.go:85`, `:288`, `:321` | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 2.933s` (`-run TestAcceptance`); evidence: pass, on base red (fails) |
| AC-2 | `cmd/factory/prtest/acceptance_test.go:154` | same run; evidence: pass, on base red (fails) |
| AC-3 | `cmd/factory/prtest/acceptance_test.go:219` | same run; evidence: pass, on base red (fails) |
| AC-4 | `cmd/factory/prtest/acceptance_test.go:109`, `:258`, `:273`, `:298` | same run; evidence: pass, on base red (fails) |
| smoke | `make smoke` | `smoke: pass` |

Also run: `make lint` exits 0 (staticcheck is clean now), and `make test TEST_P=8 TEST_PARALLEL=8` passes every package.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: internal/state/acceptance.go:81 staticcheck S1011 fails `make lint` (be0a74b) | fixed in 9c5cfca: `append(..., clean...)`; `make lint` exits 0 |
| Important: internal/state/state.go:2333 R-1, no test on a branch that merged a moved base (be0a74b) | fixed in 9c5cfca: `acceptance_test.go:298` merges a moved `origin/main` twice and reads `planned`, next `sf-build` |
| Nit: acceptance.go:61 an unparseable record alone is not tested (be0a74b) | fixed in 9c5cfca: `acceptance_test.go:288` |
| Nit: brief.go:127 no check that the judge's brief has no `## Acceptance tests` part (be0a74b) | fixed in 9c5cfca: `acceptance_test.go:234` |
| Nit: acceptance.go:3 `strings` import grouping (be0a74b) | fixed in 9c5cfca |
| Not checked: a base merge touching a recorded path shows as the build's change | left (9c5cfca only reorders imports and the `append` in acceptance.go; `AcceptanceChanged` is unchanged) |
| Not checked: a revise that rewrites a criterion keeps the old record | left |
| Not checked: no `internal/state` unit test for the record's parse | left |
| Not checked: a first version that does not parse is read at the head, so the build may mend it | left (behavior unchanged by 9c5cfca) |
| Not checked: a record the base holds is not reported by `AcceptanceChanged` | left (behavior unchanged by 9c5cfca) |

## Checks changed

`.claude/factory.yml`, `steps/judge-tests.md` and `tools/process/checks_test.go` are each named by a decision on the branch (D-220's Consequences names all three, D-221 names `steps/judge-tests.md`). The reasons hold: the adapter turns the route on for the ten-feature trial and adds `steps/acceptance.md` to `checks:`, the test's list follows it, and the judge step gains the rule on changed acceptance tests. No acceptance test is changed by a build here, so the branch has no `## Acceptance tests changed` section.

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork(ref, id)` still diffs `<base>...<ref>` with `WorkPathspec` and keeps the decisions directory's added files aside; it now has a test on a branch that merged a moved base (`acceptance_test.go:298`) |
| R-2 | held: `steps/acceptance.md`, `build.md` and `judge-tests.md` regenerate their skills (`TestSkillsInSync` passes); judgment lists are within 3 to 8 |
| R-3 | held: `prtest/acceptance_test.go` sits in `prtest`, helpers prefixed `acc`, every test and subtest calls `t.Parallel()` |
| R-4 | held: no `os.Stdout`, `os.Getenv` or bare `exec.Command("gh")` added under cli, runner or tools |
| R-5 | held: `acceptance_author` has its row in the logical view's adapter table, a line in `examples/*.yml` and in `steps/inception.md`, and its default is the zero value |
| R-6 | held: the judge-tests rule asks for a finding line only for an unexplained change |
| R-7 | held: the `acceptance` part is read through the engine at the ref, guarded by `wants(st, "acceptance")`, closed with `mark("acceptance")`, and listed in the logical view's `reads` row |

## Findings

- no findings
