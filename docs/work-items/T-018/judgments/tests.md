---
judge: tests
verdict: pass
sha: 13c420057401d7242484f7cd7d41dffc0466f453
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:286` (passing and failing smoke: the real binary runs it in the worktree after the gate and records the command, the sha, pass/fail, the exit, the last 30 lines, smoke.log's sha256 and a three-file commit); `cmd/factory/ship_test.go:373` (none declared: `smoke_result: none`, "No smoke command is declared (commands.smoke).", no smoke.log) | `ok github.com/GermanDZ/software-factory/cmd/factory 207.164s`; On base: red (fails): the smoke never ran and gate.md had no `smoke_*` fields |
| AC-2 | `cmd/factory/ship_test.go:1179` (real binary, fake `gh`: the Smoke section sits between Gate and Tests judge with the command, sha, result and tail, kept out of Gate; a failing smoke still calls `pr create`, as `--draft`, with a Not checked line; with forge none, shipped.md holds the same) | `ok github.com/GermanDZ/software-factory/cmd/factory 207.164s`; On base: red (fails) |
| AC-3 | `steps/steps_test.go:186` (renders `inception` with the Ctx Runner.Inception uses; checks the adapter block's `smoke:` line, the T-001 paragraph and skills/sf-inception/SKILL.md) | `ok github.com/GermanDZ/software-factory/steps 0.287s`; On base: red (fails): the base's step and skill have no smoke text |
| smoke | `make smoke` (`tools/smoke/smoke.sh`), run from the worktree | `smoke: pass`, exit 0; the tracked tree stayed clean. gate.md at the head says no smoke command is declared, as expected: the adapter is read from `origin/main`, which has no `commands.smoke` yet |

The only change since the last verdict (2d46d06) is 13c4200: `tools/smoke/smoke.sh` (INT/TERM now exit, and the EXIT trap alone removes the temporary directory; `git checkout -q -B main` in the clone) and ship-notes.md. The script still writes nothing into the checkout, and `development-view.md` and `gotchas.md` still describe it. No decision log was edited; the diff adds only D-033 (`proposed`). The item says `status: in-progress`, which claims no more than the tests show.

A first `factory evidence` run gave `fail` for `./cmd/factory` at the head while two `make smoke` runs shared the machine. That run did not print which test failed. Run alone, the package passed twice (293s, then 207s inside a second `factory evidence`). This is not a finding because no test or line can be named; if it comes back, check the timing-bound test "a smoke command that leaves a child holding its output does not hang the gate" first.

## Findings

- no findings
