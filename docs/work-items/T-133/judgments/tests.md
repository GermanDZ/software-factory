---
judge: tests
verdict: pass
sha: a9db37aacc20f69a08f79862fbc833d95518e4f5
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/adapter/milestones_test.go:10` `TestMilestones` "T-133 AC-1: an adapter's milestones: is read…"; `internal/dashboard/board_product_test.go:190` `TestBoardProduct` "T-133 AC-1: a milestone the adapter names is headed by its name…" | `ok github.com/GermanDZ/software-factory/internal/adapter 0.114s`; `ok github.com/GermanDZ/software-factory/internal/dashboard 10.285s` (both subtests PASS). On base: red (does not build: `Milestone`, `a.Milestones` undefined). The assertions would fail on the base too: the base's heading is `<h3>{{.Milestone}}</h3>` with no sentence and no unnamed note. The board case runs the built binary's `factory board --out` on a bare origin and clone, and reads the file it wrote. |
| AC-2 | `internal/dashboard/board_product_test.go:223` and `:378` `TestBoardProduct` "T-133 AC-2: …"; `:451` `TestBoardPhases` "T-133 AC-2: every item state has a section and words…" | `ok …/internal/dashboard 10.285s` (all three PASS). On base: red (does not build: `phaseOf` undefined). The binary subtests would fail on the base: it has no `<li class="entry">` and no headings, only squares. The fixture reaches each state for real (a pushed building branch, a verified branch whose tests pass is at its head, spec `owner` plus owner `person` verdicts, a parked item, a blocked item), and the words come from the page the binary wrote, not from the fixture. |
| AC-3 | `internal/dashboard/board_product_test.go:280` `TestBoardProduct` "T-133 AC-3: the page opens with a summary per milestone…" | PASS (`ok …/internal/dashboard`). On base: red (does not build). The base page has no `data-summary` and holds `session spend` and `D-1` outside any details, so the assertions fail there. The counts are compared with the fixture's sections, the recents are checked newest first against the merge days, and the split is proved real: `$4.00`, `data-spend="4.00"` and `D-1` are inside the details. |
| AC-4 | `internal/dashboard/board_product_test.go:342` `TestBoardProduct` "T-133 AC-4: …"; `internal/dashboard/board_test.go:459` `selfContained` (T-132 AC-4's checks, shared) | PASS (`ok …/internal/dashboard`). On base: red (does not build). The base has no `<details>`, so the "exactly one, closed" assertion fails. The test asserts the spend chart, `data-spend`, the open queue with `data-cost` estimates (D-1, T-4, T-8) and the decisions table inside the details, no `<script`, and no outside load. |
| AC-5 | none: `[tried]` | waiting for a try. Only a person can try it: a product manager reading the page and saying what the product does, in light and dark. No test could reach it from outside, so the mark stands. |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

No earlier tests verdict on this branch. The lines under `## Not checked` in `ship-notes.md` came with 7855f7ba. The only commit since is a9db37aa (`docs/decisions/` only), which changes no file they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: the running-totals chart labels the day an item file was added "planned" (7855f7b) | left |
| Nit: the board's "Ready" heading holds done items while `factory status` calls a not-started item `ready` (7855f7b) | left |
| Nit: the regression check for a dependency done only on its branch passes on the code before the review fix too (7855f7b) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: `help.go` changes one string in `Summaries`; there is no `os.Stdout`, `os.Getenv` or bare `exec.Command` under the rule's directories |
| R-5 | not held in full: the `milestones` row is in the logical view's table, and an empty default is the stated meaning of "none". But `examples/*.yml` and `steps/inception.md` carry no `milestones:` line. D-203 §6, accepted by the owner judge, defers this to a later item (Nit below). |

## Checks changed

`.claude/factory.yml` (+15 −0) is named by D-203 §5, which the branch adds and the owner judge accepted. The change names M1–M4 from `docs/vision.md` and widens nothing a session may do.

## Findings

- Nit: examples/kaze.factory.yml:1: R-5 asks for a commented `milestones:` line in `examples/*.yml` and `steps/inception.md` for a new adapter field, and the branch adds neither. D-203 §6, accepted, defers it, so an adopting repository learns of the field only from the logical view. Smallest fix: a later item adding a commented `# milestones: [{id: M1, name: …, delivers: …}]` line to both examples and to the inception step's adapter template.
