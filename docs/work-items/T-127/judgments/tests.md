---
judge: tests
verdict: fail
sha: be0a74b368a7b9df25c0b8e7d262a545249845a3
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/prtest/acceptance_test.go:85` `TestAcceptanceRoute`, `:284` `TestAcceptanceRecordEdges` | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 29.498s` (evidence); `--- PASS` both subtests (`go test -count=1 -run TestAcceptance ./cmd/factory/prtest`, `ok … 2.476s`). On base: red (fails) |
| AC-2 | `cmd/factory/prtest/acceptance_test.go:154` `TestAcceptanceBriefs` | same package line, `--- PASS`. On base: red (fails) |
| AC-3 | `cmd/factory/prtest/acceptance_test.go:219` `TestAcceptanceChanged` | same package line, `--- PASS`. On base: red (fails) |
| AC-4 | `cmd/factory/prtest/acceptance_test.go:109`, `:254`, `:269` | same package line, `--- PASS` all three. On base: red (fails) |
| smoke | `make smoke` | `smoke: pass` |

Every test runs the factory through its CLI on a fixture with a real bare origin and clone: `state --json`, `status --json`, `brief`, `evidence` and `pr` with the fake `gh`. Their assertions read what the engine derived (the state, the next step, the brief's sections, the `+1 −1` counts), not values the test handed it. The `On base` column is per file. Read alone, the subtest at `:284` (a record the base holds routes `sf-build`) would pass on the base, which routes every planned item to `sf-build`. That is the "as today" behaviour, and the subtest guards the new route's base-record branch: deleting `acceptanceRoute`'s base check makes it fail.

The mutants column reads 5/8 for each criterion. I applied the three survivors in a scratch worktree and ran `TestAcceptance*` against each: `internal/state/acceptance.go:61` returning `true` for a record that never parses, `internal/brief/brief.go:127` `&&` → `||`, and `internal/tools/evidence.go:86`'s `false` → `true` on the merged path. All three pass. The first two are Nits below. The third changes only whether decisions are named in a merged item's evidence, where none are printed.

I also checked R-1 by hand in a scratch worktree: an acceptance-only branch that merges a moved `origin/main` still reads `planned`, next `sf-build`. The behaviour holds, but no test on the branch shows it (finding below).

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| A base merged after the acceptance commit that touches a recorded path shows as the build's change (ship notes, cc7e9e1) | left |
| After a build stop and a revise that rewrites a criterion, the item keeps its record and routes `sf-build` (ship notes, cc7e9e1) | left |
| The record's edge cases are proved through the binary, with no unit test in `internal/state` (ship notes, cc7e9e1) | left |
| A record whose first version does not parse is read at the head, so whoever mends it decides its list (ship notes, cc7e9e1) | left |
| A base-held record's tests are not reported under `## Acceptance tests changed` on a later stage (ship notes, cc7e9e1) | left |

## Checks changed

`.claude/factory.yml`, `steps/judge-tests.md` and `tools/process/checks_test.go` are named by D-220 (Consequences), and `steps/judge-tests.md` by D-221 as well. The reasons hold: the adapter turns the field on and adds `steps/acceptance.md` to `checks:`, the checks test mirrors that list, and the judge step gains the rule for acceptance changes. D-219, D-220 and D-221 are new files, and no accepted decision is edited.

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | Does not hold: `hasWork` now excludes the record's paths, and no test runs on a branch that merged a moved base (finding below) |
| R-2 | held: `skills/sf-acceptance`, `sf-build`, `sf-judge-tests` and `sf-inception` match their steps (`go test ./steps` ok); the acceptance step has 5 judgment bullets; the new `.Acceptance` and `.AcceptanceChanged` fields exist on `steps.Ctx` |
| R-3 | held: the test is in `prtest` with `acc`-prefixed helpers, and `t.Parallel()` is called first in each test and subtest |
| R-4 | held: `internal/tools/checks.go` writes only to `env.Stderr` and starts no child process |
| R-5 | held: `acceptance_author` has a row in the logical view's adapter table, a line in `examples/*.yml` and `steps/inception.md`, and defaults to the zero `false`, with the reason given |
| R-6 | held: the new judge-tests text asks for no list per item |
| R-7 | held: the `acceptance` part is read through the engine at the ref, guarded by `wants(st, "acceptance")` and closed with `mark("acceptance")`, with its `reads` row in the logical view |

## Findings

- Important: internal/state/acceptance.go:81: `make lint` fails at the head (`go tool staticcheck`: "should replace loop with args = append(args, clean...) (S1011)"), so `make check` and the gate are red, and `tools/process`'s `TestLintStaticcheck` "T-113 AC-1 … this_tree" fails (`make lint on this tree: exit status 2`); replace the `for _, t := range clean { args = append(args, t) }` loop with `args = append(args, clean...)`.
- Important: internal/state/state.go:2333: R-1 does not hold: `hasWork(ref, id)` changes how work is counted (the record's paths are excluded), and no test covers a branch that merged a moved base; add a subtest to `cmd/factory/prtest/acceptance_test.go` in which the acceptance-only branch merges a moved `origin/main` and still reads `planned`, next `sf-build` (it holds today: checked by hand).
- Nit: internal/state/acceptance.go:61: no test shows that a record that never parses counts as none for the route (D-219 §5), so a mutant returning `ok=true` there survives; add a case where the branch holds only an unparseable record and reads next `sf-acceptance`.
- Nit: internal/brief/brief.go:127: no test shows that a step that does not read `acceptance` (judge-tests, ship) gets no `## Acceptance tests` part, so a mutant from `&&` to `||` survives; assert its absence in the AC-3 judge brief.
- Nit: internal/state/acceptance.go:3: the `"strings"` import sits between the two internal imports; group it with `"path"`.
