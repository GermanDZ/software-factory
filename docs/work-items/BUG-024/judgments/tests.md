---
judge: tests
verdict: fail
sha: b8313fc5a8a8eda2aa6307ad2fbd5b5019a39a24
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261129093951-989f28a42de1
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/adapter/gateowner_test.go:10` (`TestGateOwnerExit/BUG-024 AC-1: gate_owner_exit parses …`), `internal/runner/gateowner_test.go:98` (`TestGateOwnerExit/BUG-024 AC-1: a gate exiting the adapter's gate_owner_exit is recorded …`) | `ok github.com/GermanDZ/software-factory/internal/adapter 0.246s`; `ok github.com/GermanDZ/software-factory/internal/runner 8.228s`. On base: red (does not build). The field is missing there, and the runner assertions (draft opened, `shipped`/`none`, one `advanced` entry, `gate ok,pr ok`) would fail on the base too, because its gate tool errors on exit 3 and `pr` never runs. The test reaches a real repository, the real runner and a fake forge, and it checks the body `pr` wrote. |
| AC-2 | `internal/runner/gateowner_test.go:129` (`TestGateOwnerExit/BUG-024 AC-2: with no gate_owner_exit, or a gate exiting another non-zero code …`) | `ok github.com/GermanDZ/software-factory/internal/runner 8.228s`. On base: red (does not build, the struct field is missing). The criterion is the base's own behaviour ("behaves as today"), so a green on the base would be expected. Three cases: no field with exit 3, field 3 with exit 1, field 3 with exit 4. Each ends retried, then stuck at verified after 3 attempts, with no pull request. |
| AC-3 | `cmd/factory/mergetest/gateowner_test.go:30` (`TestGateOwnerExitHandsOff/BUG-024 AC-3: a draft opened for gate_owner_exit reads shipped, next none …`), `cmd/factory/mergetest/gateowner_test.go:93` (`… with no gate_owner_exit the same gate is a red pull request as today …`) | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 4.551s`. On base: red (fails). There `factory gate T-1 (exit 3) exited 1`, so the hand-off subtest fails on an assertion. The second subtest describes the base's own behaviour (an open red PR reads shipped, next sf-ship). Both run the real `factory` commands (gate, pr, status, next, merge) in-process against a real origin and clone. After an items-only push and then a code push, the item reads next `sf-ship` and `pr`'s body drops the hand-off. |
| AC-4 [tried] | none: a person's try in kaze-webapp after the merge | waiting for a try. The mark holds: the criterion is a run in another repository with its own adapter and gate, and no test here can reach it. |
| smoke | `make smoke` | `smoke: pass` |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and verdict currency are untouched. `HandedOff` reads only `gate.md` and the tip's `rev-list -1 -- <path>`, never a commit count of work. |
| R-2 | held: `skills/sf-ship/SKILL.md` changes with `steps/ship.md`, and `go test ./steps` passes, so there is no drift. No new `{{.Field}}`. |
| R-3 | held: `gateowner_test.go` is in `mergetest` and calls `t.Parallel()` first. Its helper `ownerFakeGH` has its own prefix. |
| R-4 | held: no `os.Stdout`, `os.Getenv` or bare `exec.Command` added under `internal/runner` or `internal/tools`. The gate tool prints on `env.Stdout`. |
| R-5 | does not hold: `gate_owner_exit` has its row in `logical-view.md`'s adapter table and a default (0, unset). It has no commented line in `examples/kaze.factory.yml`, in `examples/studiolo.factory.yml` or in `steps/inception.md`. |

## Findings

- Important: internal/adapter/adapter.go:44: R-5 does not hold. The new adapter field `gate_owner_exit` has no commented line in `examples/kaze.factory.yml`, in `examples/studiolo.factory.yml` or in `steps/inception.md`'s adapter, so neither a repository that copies an example nor one set up by inception learns the field exists (kaze-webapp, the one that needs it, is adopted from `examples/kaze.factory.yml`). Smallest fix: add `# gate_owner_exit: 3   # the gate's exit that hands the draft to the owner (D-151); unset: every non-zero exit fails` to both examples and to the adapter in `steps/inception.md`, then run `go test ./steps -update`.
