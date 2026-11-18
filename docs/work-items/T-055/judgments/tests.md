---
judge: tests
verdict: pass
sha: 3418e268174467003e0f8acecd87c22ecfd15f06
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/state/rounds_test.go:44` (three spec fails at three blobs read needs-owner with each round's sha in a note; two read unready; a rerun at the same blob is no round), `:78` (on the base, unclaimed), `:207` (a revert to an earlier text is a new round); `cmd/factory/rounds_test.go:31` (the real binary: `factory status` and `status --json`, `rounds` in the JSON) | `ok  github.com/GermanDZ/software-factory/internal/state 14.234s`; `ok  github.com/GermanDZ/software-factory/cmd/factory 2.406s`. On base: red (fails) |
| AC-2 | `internal/state/rounds_test.go:89` (three tests fails at three reviewed commits read needs-owner; two read refuted; fail, fail, pass, fail reads refuted), `:218` (a re-judge of unchanged code after an items_dir commit is no round) | `ok  github.com/GermanDZ/software-factory/internal/state 14.234s`. On base: red (does not build, `s.Rounds` undefined); the assertions would fail too, since the base reads a third fail `refuted` |
| AC-3 | `cmd/factory/rounds_test.go:85` (`factory brief T-7` through the binary: every round's findings under `### Round n: the spec judge at <sha7>`); `internal/brief/rounds_test.go:81` (spec and tests loops, `brief.Build`), `:117` (no rounds part under the limit) | `ok  github.com/GermanDZ/software-factory/cmd/factory 2.406s`; `ok  github.com/GermanDZ/software-factory/internal/brief 2.048s`. On base: red (fails: the item reads unready/refuted, not needs-owner) |
| AC-4 | `internal/adapter/adapter_test.go:182` (unset 3, 0 and 5 kept, -1 refused by `Parse`); `internal/state/rounds_test.go:119` (`judge_rounds: 5`: unready/refuted at three, needs-owner at five; `0`: never) | `ok  github.com/GermanDZ/software-factory/internal/adapter 0.139s`; `ok  github.com/GermanDZ/software-factory/internal/state 14.234s`. On base: red (does not build); the five-round needs-owner assertion would fail on the base |
| AC-5 | `internal/state/rounds_test.go:156` (an owner `answered` after three rounds reads unready/refuted; two more rounds, the answer stale, still under; the third reads needs-owner; a `person` reads needs-person), `:236` (deleting the `person` puts it back to needs-owner) | `ok  github.com/GermanDZ/software-factory/internal/state 14.234s`. On base: red (does not build); the needs-owner assertion after three further rounds would fail on the base |
| smoke | `make smoke` (no `gate.md` at the head) | `smoke: pass` |

Every test reaches a real temporary git repository (commits, a pushed clone, `git hash-object` of the item file), and the CLI tests run the built binary; their assertions read the state, notes, JSON and brief the engine derived, not a value the test handed in. `go test ./tools/process ./steps` (conformance, architecture, scenarios, skill drift) and `make lint` pass. D-078 is a new file; D-017 and D-036 are not edited, and D-078 supersedes D-017 §2's sentence and extends D-036 §5. design.md, the logical and process views, gotchas, the scenario and the examples name the route, `judge_rounds`, `Engine.rounds` and `State.Rounds`. The plan puts every AC in a stage and cites file:line for its facts.

## Findings

- no findings
