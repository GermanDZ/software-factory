---
judge: tests
verdict: pass
sha: e561a0fbd4a7f45fdc0671e831b29fc142e475e3
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261206131317-2080dfd5f890
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `steps/ownerask_test.go:28` `TestOwnerPersonAsk` "T-091 AC-1: …"; renders `sf-judge-owner` (brief and skill contexts) and reads the generated `skills/sf-judge-owner/SKILL.md`, splits at `## An item`, and finds the five headings inside a fence in each half. On base: red (fails) | `ok github.com/GermanDZ/software-factory/steps 0.185s` |
| AC-2 | `cmd/factory/statustest/ask_test.go:77` `TestPersonAsk` "T-091 AC-2: …"; fixture with proposed D-001 (current person verdict with the four sections), T-3 (spec owner, then owner person with the four sections) and T-4 (person without them). It runs `factory status` and `--json status`, and checks `pick:`/`blocks:` as first lines only, `doing`, three `options`, multi-line `recommendation`/`blocked`, and that T-4 has none of the keys. On base: red (fails) | `--- PASS: TestPersonAsk/T-091_AC-2…` / `ok …/cmd/factory/statustest 0.584s` |
| AC-3 | `internal/dashboard/ask_test.go:12` `TestDashboardAsk` "T-091 AC-3: …"; `GET /api/state` gives D-3's person entry the four fields and D-1's entry none; `GET /` holds Doing, the options as `<li>`, Pick and Blocks (HTML-escaped) in D-3's row only. On base: red (fails) | `ok github.com/GermanDZ/software-factory/internal/dashboard 13.871s` |
| AC-4 | `cmd/factory/mergetest/tryalso_test.go:35` `TestTryAlso` "T-091 AC-4: …"; the built binary's `status --all` on three fixtures: with `also: [T-2/AC-3]` there is no try row for T-1 or T-2; without `also`, T-2's row stays; with `also: [T-2/AC-1]`, T-2's row stays and the exact note sits on T-1's done row in text and in `--json` `notes`, and on no other row. On base: red (fails) | `--- PASS: TestTryAlso/T-091_AC-4…` / `ok …/cmd/factory/mergetest 1.183s` |
| AC-5 | `[tried]`: no test; evidence reads `waiting for a try`. The mark holds: whether the person can answer a real owner-judge row without opening another file is a person's judgement. The mechanics a test can reach (the fields on the row, in `--json` and on the page) are AC-2 and AC-3. | waiting for a try |
| smoke | `make smoke` | `smoke: pass` |

The unit tests `internal/state/ask_test.go` (`TestVerdictAsk`) and `internal/state/tryalso_test.go` pass in `ok github.com/GermanDZ/software-factory/internal/state 30.053s`. `make skills` leaves no diff, and the owner step's judgment list has 7 bullets.

## Earlier findings

No earlier tests verdict exists on this branch. The three lines under `## Not checked` in `ship-notes.md` came in 444263e. The only commits since (b6a16f6, e561a0f) are owner verdicts under `docs/decisions/judgments/`, and they touch none of the files those lines name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important (answered by D-166's Consequences): a person verdict's `## Options` and `## Read` lines are also findings, so they show among the needs-person row's notes (444263e) | left |
| Nit: a note for an `also` entry that closes nothing sits on the record's item's `done` row, so it shows only under `status --all` and its `--json` (444263e) | left |
| Nit: `Verdict.Ask` reads a section only under an exact `## Doing`/`## Options`/`## Recommendation`/`## Blocked` heading (444263e) | left |

## Checks changed

`steps/judge-owner.md` (+70 −1) is named by D-166, which the branch adds (owner-judged accepted). Point 1 of D-166 is the change: the step's templates gain the four headings and its rubric gains one line for them. The change is judged on D-166's reasons and holds.

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `internal/state/state.go` changes add the `Ask` field, the `tries` cache and the done row's `TriedNotes`. Neither `hasWork` nor verdict currency changes. |
| R-2 | held: `skills/sf-judge-owner/SKILL.md` changes with `steps/judge-owner.md`, and `make skills` leaves no diff. No new `{{.Field}}` and no literal `{{`. The judgment list has 7 bullets. AC-1's test reads `Render` output for headings, not judgment lines. |
| R-3 | held: `ask_test.go` is in `statustest` and `tryalso_test.go` is in `mergetest`. Helpers are prefixed (`askRepo`, `askSections`, `alsoRepo`), and both tests call `t.Parallel()` first. |
| R-4 | held: the `cli.go` change only appends to `detail`; there is no `os.Stdout`, `os.Getenv` or bare `exec.Command`. |
| R-6 | held on D-166's reasons: the template's `## Options` asks for `- ` lines, which `Verdict.Findings` reads as findings. A person verdict routes to `needs-person` on `verdict:` alone and never sends an item back to a build, so they only add notes. D-166's Consequences and the gotcha record this, and it is the left Not checked line above. |

Other checks: no decision log is edited; D-166 and D-167 are new and amend D-087 §2 through "Supersedes". The architecture views, the T-091 scenario and the gotchas are updated. The item's `status: in-progress` claims nothing beyond the tests.

## Findings

- no findings
