---
judge: tests
verdict: pass
sha: e5333e7dcb29797c18d3756ca339ec82925044d1
step_hash: 06f4cc8dc19a
release: v0.3.1-0.20261219134019-ce09f8a486a8
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | internal/runner/leftpass_test.go:113 TestRunLeavesAnItemWhoseStepReadOwesNoSession "BUG-048 AC-1: …" | `--- PASS` (1.67s), `ok internal/runner 1.684s`; on base (origin/main's code, the branch's test laid over it): `--- FAIL`, `Run returned BUG-1 is claimed: it waits on none, not on a session. Name a step with --step to brief one anyway, want nil` |
| AC-2 | internal/runner/leftpass_test.go:142 TestRunLeavesAnItemWhoseStepReadOwesNoSession "BUG-048 AC-2: …" | `--- PASS` (1.60s); on base: `--- FAIL`, the same `Run returned BUG-1 is claimed: it waits on none…` |
| AC-3 | cmd/factory/mergetest/listinglag_test.go:19 TestMergeReadsAPullRequestTheListingLacks "BUG-048 AC-3: …" | `--- PASS` (0.99s), `ok cmd/factory/mergetest 1.344s`; on base: `--- FAIL`, `merge read the item verified: "merge: T-1 reads verified, not shipped; not merged\n"` and `the forge was not asked for the branch's pull request` |
| smoke | `make smoke` | `smoke: pass` |

`factory evidence BUG-048` was run first and was stopped at the session's ten-minute command limit while computing its Mutants column, before it printed; its On base column was reproduced by hand: `git archive origin/main` into a temporary directory, the branch's two test files copied over it, and each criterion's test run with `go test -count=1`. Every criterion's test fails on the base by its assertion (not a build failure), with the exact messages the item reports, and passes at HEAD. The mutants column was not seen.

Each test reaches the system: AC-1 and AC-2 run `runner.Run` (what `factory run` calls) on a real bare origin and clone from `gitfixture`, with the fake `claude` and a forge lookup that fails on the named call, and read the run's output and the run log file; AC-3 runs `factory merge` in-process (`shipRun`) against a fake `gh` whose one-command listing is `[]` and whose `--head` lookup answers the open pull request, and checks the head the fake forge merged and the forge's call log. The assertions read output the code produced (the left-this-pass line, the results and the logged session, the merged sha), not values the tests handed in. A third, unnamed subtest proves the run-level skip after a second refusal (D-234 §2).

Also run at HEAD: `go test -count=1 ./tools/process ./internal/brief ./internal/tools ./internal/runner ./cmd/factory/mergetest ./cmd/factory/prtest`, all `ok` (the views and scenarios conformance, and the gh/git start counts of the tools, included).

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: `listinglag_test.go` sits in `mergetest`, its helper is prefixed `lagFakeGH`, and the top-level test and its subtest call `t.Parallel()` first |
| R-4 | held: the `runner.go` and `merge.go` changes print through `r.logf` and the tool's `say`, read no environment and start no child |
| R-7 | held: `brief.go` only turns the refusal into a typed `NoSessionError` with the same text; no part added, the brief unchanged |

Docs: the process and physical views name the new behaviour, a scenario `docs/architecture/scenarios/BUG-048.md` quotes the three tests by file, function and name, and D-234 is a new decision (no decision edited), judged on the branch. The item's `status` is `in-progress`, claiming nothing the tests do not show.

## Findings

- Nit: internal/runner/leftpass_test.go:142: AC-2's parenthetical names `sf-judge-owner` for a built item owing the owner judge, while the test's item is claimed and its re-read step is `build`; the mechanism tested (left this pass, read again after the next fetch, step run and logged in the same run) is the same whatever the step, so this is wording, not a gap
