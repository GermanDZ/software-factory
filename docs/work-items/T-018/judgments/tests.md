---
judge: tests
verdict: pass
sha: 757ed81a9b8490ebd0a3a5716f548a5c3a5762fb
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:286` (passing and failing smoke: runs in the worktree after the gate, records command, sha, pass/fail, exit, the last 30 lines, smoke.log's sha256, the three-file commit); `cmd/factory/ship_test.go:373` (none declared: `smoke_result: none`, "No smoke command is declared (commands.smoke).", no smoke.log) | `ok github.com/GermanDZ/software-factory/cmd/factory 172.577s`; On base: red (fails) |
| AC-2 | `cmd/factory/ship_test.go:1179` (real binary, fake `gh`: Smoke section between Gate and Tests judge with the command, sha, result and tail, kept out of Gate; a failing smoke still calls `pr create`, as `--draft`, with a Not checked line; forge none's shipped.md holds the same) | `ok github.com/GermanDZ/software-factory/cmd/factory 172.577s`; On base: red (fails) |
| AC-3 | `steps/steps_test.go:186` (renders `inception` with Runner.Inception's Ctx; checks the adapter block's `smoke:` line and the T-001 paragraph, and skills/sf-inception/SKILL.md) | `ok github.com/GermanDZ/software-factory/steps 0.226s`; On base: red (fails), the base step and skill lack the smoke text |
| smoke | `make smoke` (`tools/smoke/smoke.sh`), run from the worktree | `smoke: pass`, exit 0; the tracked tree stayed clean. No gate.md at the head yet |

For AC-1 and AC-2 the On base red is package-wide (`./cmd/factory`). Reading the tests answers what the column can't: the base's `GateRecord` has no `smoke_*` fields and the base's `pr` writes no `## Smoke`, so these assertions themselves fail there. None of them checks a value the test supplied in place of what the binary wrote.

The diff appends the new D-033 (`proposed`) and edits no accepted decision. Scenario 17, the development, logical and physical views, process.md §5 and gotchas are updated for the gate, pr and the judge. The planned-scenario row for T-018 is gone. The item says `status: in-progress`, which claims no more than the tests show. The plan puts every AC-n in a stage, gives facts with file:line and asks the owner no questions.

## Findings

- no findings
