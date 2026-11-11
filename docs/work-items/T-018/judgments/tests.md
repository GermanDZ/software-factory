---
judge: tests
verdict: pass
sha: 2ed9d49c25cb93053a049186849a1e5b21de5e9e
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:286` (passing and failing smoke: the real binary runs it in the worktree after the gate and records command, sha, pass/fail, exit, the last 30 lines, smoke.log's sha256 and a three-file commit); `cmd/factory/ship_test.go:373` (none declared: `smoke_result: none`, "No smoke command is declared (commands.smoke).", no smoke.log) | `ok github.com/GermanDZ/software-factory/cmd/factory 272.321s`; On base: red (fails) |
| AC-2 | `cmd/factory/ship_test.go:1179` (real binary, fake `gh`: Smoke section between Gate and Tests judge with the command, sha, result and tail, kept out of Gate; a failing smoke still calls `pr create`, as `--draft`, with a Not checked line; forge none's shipped.md holds the same) | `ok github.com/GermanDZ/software-factory/cmd/factory 272.321s`; On base: red (fails) |
| AC-3 | `steps/steps_test.go:186` (renders `inception` with Runner.Inception's Ctx; checks the adapter block's `smoke:` line, the T-001 paragraph, and skills/sf-inception/SKILL.md) | `ok github.com/GermanDZ/software-factory/steps 0.259s`; On base: red (fails), the base's step and skill lack the smoke text |
| smoke | `make smoke` (`tools/smoke/smoke.sh`), run from the worktree | `smoke: pass`, exit 0; the tracked tree stayed clean. gate.md at the head says no smoke command is declared, as expected: the adapter is read from `origin/main`, which has no `commands.smoke` yet |

For AC-1 and AC-2 the On base red covers the whole package (`./cmd/factory`). Reading the tests settles what the column can't: the base's `GateRecord` has no `smoke_*` fields and the base's `pr` writes no `## Smoke`, so these assertions fail there on their own. Each one checks what the binary wrote, not a value the test supplied.

Since the last verdict (757ed81) the branch changed only through the merge of origin/main (BUG-010: build step, brief, runner, D-034). No conflict markers are left, and T-018's docs (scenario 17, the development, logical and physical views, process.md §5, gotchas) still describe the gate, pr and the judge. The diff only adds D-033 (`proposed`) under docs/decisions and edits no accepted decision. The item says `status: in-progress`, which claims no more than the tests show. The plan puts every AC-n in a stage, gives its facts with file:line and asks the owner no questions.

## Findings

- no findings
