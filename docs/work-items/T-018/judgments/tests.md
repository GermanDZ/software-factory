---
judge: tests
verdict: fail
sha: 5363533b164e3e3fa27e29d1b0fb0b9b0520ed54
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:286` (passing and failing smoke: the real binary runs it in the worktree after the gate and records the command, the sha, pass/fail, the exit, the last 30 lines, smoke.log's sha256 and a three-file commit); `cmd/factory/ship_test.go:373` (none declared: `smoke_result: none` and the sentence, no smoke.log) | `ok github.com/GermanDZ/software-factory/cmd/factory 480.680s`; On base: red (fails): `ship_test.go:303` "the smoke command did not run" |
| AC-2 | `cmd/factory/ship_test.go:1179` (real binary, fake `gh`: Smoke between Gate and Tests judge with the command and tail, kept out of Gate; a failing smoke still calls `pr create` as `--draft` with a Not checked line; forge none's shipped.md the same) | `ok github.com/GermanDZ/software-factory/cmd/factory 480.680s`; On base: red (fails): a panic at `ship_test.go:1228` on the base's body |
| AC-3 | `steps/steps_test.go:186` (renders `inception` with the Ctx Runner.Inception uses; checks the adapter block's `smoke:` line and skills/sf-inception/SKILL.md) | `ok github.com/GermanDZ/software-factory/steps 0.307s`; On base: red (fails) |
| smoke | `make smoke` (`tools/smoke/smoke.sh`), run from the worktree | `smoke: pass`, exit 0; the tracked tree stayed clean. gate.md at the head says "No smoke command is declared (commands.smoke).": the adapter is read from `origin/main`, which has no `commands.smoke` yet, as the plan and ship-notes say |

Since the last verdict (13c4200), the changes outside items_dir are 93f7567 and 5363533: the inception placeholder now says to omit `smoke:` for a project that serves no requests and renders no pages, the judge and ship steps cover an adapter with no smoke, `make smoke` runs the script by absolute path, `smoke.sh` builds with `-buildvcs=false` and commits with signing off, and gotchas.md warns that smoke.log is committed unredacted. The tests still pass and are red on the base. No decision log was edited; the diff adds only D-033 (`proposed`). The item says `status: in-progress`, which claims no more than the tests show.

## Findings

- steps/judge-tests.md:36 (and skills/sf-judge-tests/SKILL.md:33, generated from it): 93f7567's rewrite left "It it starts the application", so every judge brief carries a garbled sentence, and after the two sentences 93f7567 inserted, "It" no longer clearly means the smoke command; fix: change "It it starts the" to "The smoke command starts the", then run `go test ./steps -update`.
