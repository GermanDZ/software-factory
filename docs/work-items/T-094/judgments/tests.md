---
judge: tests
verdict: pass
sha: 5198c5788db3255f109fd8600eb80cd27f818849
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/stage/plugin_test.go:96` (with `noSource` in `tools/stage/stage_test.go`) | pass; red on base by its assertions (no plugin.json, no SKILL.md). Runs the real `make stage` in an export of the tree and compares every skill and agent byte for byte with the tree's |
| AC-2 | `tools/stage/plugin_test.go:140`, `tools/stage/plugin_test.go:143` | pass; red on base with `no software-factory plugin found`. The staged factory runs in the seeded clone; the asserted arguments are those the stub `claude` recorded |
| AC-3 | `tools/stage/plugin_test.go:146`, `tools/stage/plugin_test.go:159`, `tools/stage/plugin_test.go:163` | pass; red on base with `no software-factory plugin found`, and for :163 with the operator's FACTORY_PLUGIN_DIR refused. `run` also asserts the 1.00 cap |
| AC-4 | `tools/stage/plugin_test.go:122` | pass; red on base (the output names no plugin directory). Reads what `make stage` printed |
| AC-5 | none, `[tried]` | waiting for a try; the mark holds, since it asks for real walks after the merge |
| smoke | `make smoke` | `smoke: pass`, as in gate.md's Smoke section |
| mutants | `factory evidence T-094` | 0/0 on every row: the branch changes no Go code outside tests, so no mutant was made |
| subtests | `go test -count=1 -run TestStage -v ./tools/stage` | every T-094 subtest and T-082's AC-1, AC-3 and AC-6 read PASS, none skipped |
| merge with T-095 | `go test -count=1 -run TestWalkOnThisRepositorysStage -v ./cmd/factory/mergetest` | PASS: under a walk of this stage, the wrapper's `factory claim` and `factory file` still reach the stage's origin |
| conformance | `go test -count=1 -run 'Decision\|View\|Scenario\|Conformance\|Checks\|Product\|Gotcha' ./tools/process` | ok; the package's other tests were not run here, gate.log has the whole package ok at 0f8e30d |
| gate.md | result fail, exit 3 at 0f8e30d | not a red check: its log reads `make check passed; the owner merges this one`, since the branch changes checked paths (D-254) |
| checks changed | `tools/stage/stage.sh`, `tools/stage/stage_test.go`, `tools/stage/plugin_test.go` | each named by D-261 (`stage.sh` by D-262 too); the narrowing of T-082 AC-1's test allows only `plugin/skills` and what is under it |
| decisions and docs | D-148, D-261, D-262; CLAUDE.md, process.md, the views, scenario T-082, gotchas | D-148 only gains a superseded-in-part line, beside T-095's; the docs describe the plugin, the wrapper, the caps and T-095's push as built |
| origin/main now | `git merge-tree --write-tree HEAD origin/main` | for the ship, not a defect of the change: `docs/gotchas.md` conflicts with T-121, merged since this branch's last merge of the base |

## Earlier findings

The brief's command lists no fix commit since 02a178f. What made that verdict stale is 0f8e30d, the merge of origin/main with T-095; it leaves `tools/stage/` as it was at 02a178f.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `tools/stage/stage.sh:125` cites D-262 in the staged greeter's adapter (ed0b814) | left: still there, listed under Not checked with its reason, and the file has not changed since |
| Important: a session the walker leaves in the background can outlive the walk (ship-notes) | left: T-095's merge changed `internal/runner/walk.go` and `internal/runner/runner.go`, so read again: still so (`Setpgid` at `runner.go:1986`, the walk's signals at `walk.go:403`). The branch's own diff touches neither file, and D-262 records the limit |
| Important: `make product-data` does not show what `factory inception` made or cost (ship-notes) | left: `tools/stage/data.sh` is unchanged; recorded in D-262 |
| Nit: AC-5 is a person's try, no real session was started on a stage (ship-notes) | left |

## Findings

- no findings
