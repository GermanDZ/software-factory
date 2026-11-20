---
judge: tests
verdict: pass
sha: a96391307cfa3bcd2abc1d879084d42965b6f542
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/brief/verdictfields_test.go:54` (every judge's `brief.Build` on a real clone, with an adapter `models:` that moves each judge; `step_hash` equal to the embedded step's `Hash`, which `TestStepHashIsTheFilesBlob` holds to `git hash-object`), `cmd/factory/binary_test.go:55` (the stamped binary's `--json brief --step <judge>`: `release` is the stamp `v9.9.9-t064`, and the JSON's four values are lines of its `brief`) | `ok github.com/GermanDZ/software-factory/internal/brief 0.427s`; `ok github.com/GermanDZ/software-factory/cmd/factory 3.003s`; On base: red (fails) |
| AC-2 | `internal/runner/verdictfields_test.go:95` (`Runner.Step`), `:98` (`Runner.Run`): a fake judge copies the four lines from the prompt on its stdin; the pushed verdict holds all seven fields, its `model`/`effort` equal the run log's last line, at the override's `high` | `ok github.com/GermanDZ/software-factory/internal/runner 0.126s` (with the package's other tests: `ok`); On base: red (fails) |
| AC-3 | `internal/state/verdictfields_test.go:92`: five fixtures (spec, questions, tests, owner on an item, owner on a decision), each with and without the four fields: same state, next and notes, and no note names a field | `ok github.com/GermanDZ/software-factory/internal/state 6.456s`; On base: red (does not build, the file also reads `State.Verdicts`). The criterion describes behaviour the base already had (`yaml.Unmarshal` drops unknown keys), so a guard, not new code. By hand on this repository: `status --all` from the merge base's binary and from `bin/factory` are byte-identical (`diff` exit 0), and no line names `step_hash`, `release` or `effort` |
| AC-4 | `cmd/factory/statustest/verdictfields_test.go:11` (the binary's `--json status --all`: a new-format verdict with its four values, an old one with exactly `judge`, `verdict`, `sha`, a stale one not listed), `internal/state/verdictfields_test.go:119`, `:146`, `:161` | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 2.698s`; `ok github.com/GermanDZ/software-factory/internal/state 6.456s`; On base: red (fails: `verdicts []`) |
| smoke | `make smoke` | `smoke: pass`. Run with the session's push lock (`GIT_CONFIG_COUNT`'s `remote.origin.pushurl`) cleared for the smoke alone: under that lock the smoke's own push to its temp origin fails with `fatal: '.git/factory/no-push/nowhere.git' does not appear to be a git repository`, an artefact of this session's environment, not of the branch |

Also run: `go test -count=1 ./internal/... ./steps ./tools/process ./cmd/factory/statustest ./cmd/factory`, every package `ok`. By hand, `bin/factory --offline brief T-039 --step judge-tests` renders `step_hash: bcf6f8f2e3e5`, `release: dev`, `model: opus`, `effort: medium`, equal to its `--json` fields, to `git hash-object steps/judge-tests.md | cut -c1-12` and to `bin/factory version`. This verdict carries no such lines: the brief this session was given came from the base's binary, whose judge-tests step has none.

Diff checks: D-112 is a new decision, accepted by its owner verdict in `a963913` (status line and Accepted by only); no accepted decision is edited. The logical view, the development view (`internal/release`, the test layer), design.md's Judges, gotchas and the scenario `docs/architecture/scenarios/T-039.md` describe the change. The item reads `in-progress`.

## Earlier findings

No earlier tests verdict on this branch. The Not checked lines of `ship-notes.md` (written at `26cb43d`); the commits since outside `docs/work-items` are `0af5ba4` (gofmt of `cmd/factory/statustest/verdictfields_test.go`) and `a963913` (D-112's owner verdict), neither changing a file a line names.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: AC-3's test passes on the base too; the criterion is behaviour the base had (26cb43d) | left (on base it does not build; the base behaviour is named in the Criteria table) |
| Nit: under `merge: self`, a decision whose judge branch no longer merges reads `proposed` while `verdicts` lists its owner verdict (26cb43d) | left |
| Nit: the tests verdict is listed only where `tested` checks it (26cb43d) | left |
| Nit: a verdict on a decision an item's branch adds is not listed on the item's row (26cb43d) | left |
| Nit: `step_hash` hashes the embedded bytes; a `core.autocrlf` checkout embeds others (26cb43d) | left |

## Findings

- no findings
