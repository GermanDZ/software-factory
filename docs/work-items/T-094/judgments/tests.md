---
judge: tests
verdict: pass
sha: ed0b8140e51263cd936c9d97bd5e9a258fe95051
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/stage/plugin_test.go:96` (`noSource`, `tools/stage/stage_test.go:178`) | pass; red on base by its assertions (no plugin.json, no SKILL.md). Runs the real `make stage` in an export and compares every skill and agent byte for byte with the tree's |
| AC-2 | `tools/stage/plugin_test.go:137`, `tools/stage/plugin_test.go:139` | pass; red on base with `no software-factory plugin found`. The staged binary runs in the seeded clone; the arguments are the ones the stub `claude` recorded |
| AC-3 | `tools/stage/plugin_test.go:141`, `tools/stage/plugin_test.go:160`, `tools/stage/plugin_test.go:164` | pass; red on base with `no software-factory plugin found`, and for :164 with the operator's FACTORY_PLUGIN_DIR refused |
| AC-4 | `tools/stage/plugin_test.go:122` | pass; red on base (the output names no plugin directory). A `make stage` run by hand printed the line too |
| AC-5 | none, `[tried]` | waiting for a try; the mark holds, since it asks for real walks after the merge |
| smoke | `make smoke` | `smoke: pass` |
| mutants | `factory evidence T-094` | 0/0 on every row: the branch changes no Go code outside tests, so there was nothing to mutate |
| checks changed | `tools/stage/stage.sh`, `tools/stage/stage_test.go`, `tools/stage/plugin_test.go` | each named by D-261 (`stage.sh` by D-262 too); the narrowing of T-082 AC-1's test allows only `plugin/skills` and what is under it |
| docs and conformance | `go test -count=1 ./tools/process` | ok |

## Earlier findings

No earlier tests verdict exists on this branch; these are the lines of `ship-notes.md`.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: a session the walker leaves in the background can outlive the walk (ship-notes) | left: the branch changes neither `internal/runner/walk.go` nor `internal/runner/runner.go`; recorded in D-262 |
| Important: `make product-data` does not show what `factory inception` made or cost (ship-notes) | left: the branch does not change `tools/stage/data.sh`; recorded in D-262 |
| Nit: AC-5 is a person's try, no real session was started on a stage (ship-notes) | left |

## Findings

- Nit: tools/stage/stage.sh:125: the comment written into the staged greeter's own .claude/factory.yml cites D-262, a decision of this repository that the greeter's docs/decisions does not hold (it has only D-1), so a walker who looks it up finds nothing; drop the id from the seeded line and keep it in a comment of the script
