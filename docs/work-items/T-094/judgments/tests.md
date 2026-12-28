---
judge: tests
verdict: pass
sha: 972fd0bc7b5c2b1e76bd4ca9b9fee9a171f8e4e2
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/stage/plugin_test.go:96` (with `noSource` in `tools/stage/stage_test.go`) | pass; red on base by its assertions (no plugin.json, no SKILL.md). Runs the real `make stage` and compares every skill and agent byte for byte with the tree's |
| AC-2 | `tools/stage/plugin_test.go:140`, `tools/stage/plugin_test.go:143` | pass; red on base with `no software-factory plugin found`. The staged factory runs in the seeded clone; the asserted arguments are those the stub `claude` recorded |
| AC-3 | `tools/stage/plugin_test.go:146`, `tools/stage/plugin_test.go:159`, `tools/stage/plugin_test.go:163` | pass; red on base with `no software-factory plugin found`, and for :163 with the operator's FACTORY_PLUGIN_DIR refused. `run` also asserts the 1.00 cap |
| AC-4 | `tools/stage/plugin_test.go:122` | pass; red on base (the output names no plugin directory). Reads what `make stage` printed |
| AC-5 | none, `[tried]` | waiting for a try; the mark holds, since it asks for real walks after the merge |
| smoke | `make smoke` | `smoke: pass`, as in gate.md's Smoke section |
| mutants | `factory evidence T-094` | 0/0 on every row: the branch changes no Go code outside tests, so no mutant was made |
| subtests | `go test -count=1 -run TestStage -v ./tools/stage` | every T-094 subtest and T-082's AC-1, AC-3 and AC-6 read PASS, none skipped |
| merge with T-095 | `go test -count=1 -run TestWalkOnThisRepositorysStage -v ./cmd/factory/mergetest` | PASS |
| merge with T-121 | `go test -count=1 ./tools/process` | ok, the whole package, T-121's new checks on the gotchas and a brief's sections included |
| gate.md | result fail, exit 3 at 8d57ccf | not a red check: its log reads `make check passed; the owner merges this one`, since the branch changes checked paths (D-254) |
| checks changed | `tools/stage/stage.sh`, `tools/stage/stage_test.go`, `tools/stage/plugin_test.go` | each named by D-261 (`stage.sh` by D-262 too); the narrowing of T-082 AC-1's test allows only `plugin/skills` and what is under it |
| decisions and docs | D-148, D-261, D-262; CLAUDE.md, process.md, the views, scenario T-082, gotchas | D-148 only gains a superseded-in-part line; the docs describe the plugin, the wrapper and the caps as built; the merge kept the wrapper's gotcha, now under Studies and walks |

## Earlier findings

The brief's command lists no fix commit since 5198c57. What made that verdict stale is 8d57ccf, the merge of origin/main with T-121; it leaves `tools/stage/`, `internal/` and `cmd/` as they were at 5198c57.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `tools/stage/stage.sh:125` cites D-262 in the staged greeter's adapter (ed0b814) | left: still there, listed under Not checked with its reason, and the file has not changed since |
| Important: a session the walker leaves in the background can outlive the walk (ship-notes) | left: `internal/runner` is unchanged since round 3, which read it again; D-262 records the limit |
| Important: `make product-data` does not show what `factory inception` made or cost (ship-notes) | left: `tools/stage/data.sh` is unchanged; recorded in D-262 |
| Nit: AC-5 is a person's try, no real session was started on a stage (ship-notes) | left |
| `docs/gotchas.md` conflicts with T-121, a Criteria row and not a finding (5198c57) | fixed in 8d57ccf |

## Findings

- no findings
