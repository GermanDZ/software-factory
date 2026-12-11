---
judge: spec
verdict: fail
sha: af15580bcae5b54bf29410afcc8fd4b54deda42b
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2 |
| 2 one session's worth | yes | one tool, one step's frontmatter and text; a plan can stage the tool (AC-1, AC-4) before the runner (AC-3) |
| 3 scope in and out | yes | Scope names the tool, the tests judge step, and leaves out the other four judges and signing |
| 4 no open call | no | AC-1's answer; Scope's `push` |
| 5 within the vision | yes | vision's point 7 (the known parts done by tools) and design.md's tool table name this tool |

## Findings

- 1 testable from outside, AC-2: "`factory state <ID>` shows as many findings as the answer held" is not what `factory state` can show: a refuted item's notes are capped at ten per severity group (`maxFindingNotes`, internal/state/state.go:1791), and a `pass` answer's findings show as no notes at all, so the outcome holds only for some answers and the criterion does not say which; rewrite it with the answer fixed, e.g. "AC-2 Given a `fail` answer of three findings, an `Important` one whose text holds a line starting `Nit:`, a `Nit` one whose text holds a line starting `- ` and a `Pre-existing` one, `factory state <ID>` after `factory verdict <ID> tests` shows three finding notes, the first under the Important heading and the other two under the Nit and Pre-existing heading."
- 4 no open call, AC-1: the answer is "a verdict and a list of findings", but the tests verdict carries more today and the engine and the step read it: the `## Criteria` table with each test's result line and the `smoke` and `verify` rows, the `## Earlier findings` table, the review-rules table (all in steps/judge-tests.md's body and its `judgment:` lines), which the next round's brief shows back to the judge (internal/brief/earlier.go). The item leaves open whether the answer carries that body (and how a `- ` line in it is kept from reading as a finding) or the step drops those tables and its judgment lines with them; a later session would reopen it. Draft it in Notes as a decision (agent's choice), e.g. "the answer also holds a `body` of markdown the tool writes above `## Findings`, refusing a line in it that starts `- ` or `* `", and name it in AC-1 ("writes ... the answer's body and its findings") and AC-4 (a body line starting `- ` is a fault).
- 4 no open call, Scope: `after: [verdict, push]` makes the tests judge's branch pushed by the runner, while steps/judge-tests.md:19 and :172 say the verdict is "not pushed: the ship step pushes after the gate"; and AC-1 says the tool writes "the fields a verdict carries today (T-039)" (step_hash, release, model, effort) without saying where it takes them when run by hand rather than by the runner. Add a Notes line for each: whether pushing after the judge is intended (and that the step's "don't push" goes), and where `factory verdict` reads step_hash, release, model and effort (e.g. the step file at the base, the binary's release, the adapter's model and effort for the step), so the plan does not reopen them.
