---
judge: tests
verdict: pass
sha: ad477ff2cce7052675e9b834c598bd34e9482f51
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209095840-bbb2f6b7ee40
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/dashboard/board_test.go:224` (`TestBoard`, the real binary on a dated fixture: each square once, in its milestone's group, with its mark; stdout equal to `--out`); `internal/dashboard/board_test.go:469` (`TestBoardMarks`, every state's mark) | `ok  github.com/GermanDZ/software-factory/internal/dashboard 5.983s`; On base: red (does not build: `markOf`, `Marks` and the `board` command are new, and the assertions read page content only the board writes) |
| AC-2 | `internal/dashboard/board_test.go:284` (counts by mark, spend equal to the run log's sum, running totals on fixture days from dated commits, per-day `data-usd` equal to the run log's per-UTC-day `cost_usd`, both charts inline `<svg>`, a nested file and a branch-only file not counted as filings) | `ok  github.com/GermanDZ/software-factory/internal/dashboard 5.983s`; On base: red (does not build) |
| AC-3 | `internal/dashboard/board_test.go:349` (queue ids equal the expected order and its first equals `factory --offline next`'s stdout; each row's `data-cost` equals `factory --offline --json status --all`'s `estimate.cost_usd`; merged list the 10 newest done, reopened T-22 left out, `#5` named; decisions equal `factory decisions --json`'s first 10); `internal/state/queue_test.go:28` (`TestQueue`: decisions, shipped under merge self, ready in the adapter's order, `NextReady` its first row, also after parking) | `ok  github.com/GermanDZ/software-factory/internal/dashboard 5.983s`; `ok  github.com/GermanDZ/software-factory/internal/state 3.410s`; On base: red (does not build: `Engine.Queue` is new) |
| AC-4 | `internal/dashboard/board_test.go:416` (no `<script src`, `<link`, `@import`, external `url(`; both colour schemes); `internal/dashboard/board_test.go:432` (a fake `gh` and usage command on `PATH`, proven reached by an online `status`, are not reached by `board`; run log bytes unchanged; the command returns under a timeout) | `ok  github.com/GermanDZ/software-factory/internal/dashboard 5.983s`; On base: red (does not build) |
| AC-5 | none: `[tried]`, a person opening the page in a browser in light and dark mode; looking at it is not something a test can reach from outside, so the mark stands | waiting for a try |
| smoke | `make smoke` | `smoke: pass` |

Also run: `go test -count=1 ./internal/dashboard ./internal/state` (ok, the dashboard's existing tests prove `readView`'s split), `go test -count=1 -run TestHelp ./cmd/factory/` (ok), `go test -count=1 ./tools/process` (ok). By hand on this repository: `bin/factory board --out` exits 0, the page has no `<script`, `<link`, `@import` or `url(`, and holds no note.

## Earlier findings

No earlier tests verdict on this branch; the lines below are the build's, under `## Not checked` in `ship-notes.md` (cdb936cd), and no commit since changed the files they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: the open queue on a `merge: self` repository leaves out shipped items that online `factory next` would take first; the board reads offline (D-191 §3, §6) (cdb936cd) | left |
| Nit: a done day is the last commit adding a `+status: done` line anywhere in the item file, not only its frontmatter (cdb936cd) | left |
| Nit: a merged row's `#N` is the pull request of the commit that set `status: done`, the done PR where `factory done` lands by its own (cdb936cd) | left |
| Nit: `--diff-merges=first-parent` needs git 2.31; the engine already needs 2.38 (cdb936cd) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `internal/state/state.go` changes only `NextReady` into `Queue`'s first row; `hasWork` and verdict currency are untouched |
| R-4 | held: `cli.board` prints on `p.stdout` only, reads no `os.Getenv`, starts no child; `--out` is written with `os.WriteFile` to the path resolved by `p.abs` |

Docs: the development, process, logical and physical views name `factory board`, `Board`, `ReadBoard`, `itemDates`, `markOf`, `Marks` and `Engine.Queue`; the scenario `docs/architecture/scenarios/T-132.md` is added; `gotchas.md` gains two lines. D-191 is a new file, accepted by the owner judge's verdict; no accepted decision is edited. The item's `status: in-progress` claims no more than the tests show.

## Findings

- no findings
