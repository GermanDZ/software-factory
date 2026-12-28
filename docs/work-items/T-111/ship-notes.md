# T-111: ship notes

## Summary

In this repository a pull request that changes a `checks:` path is now left for the owner to merge (D-254): `tools/gate/gate.sh`, read with the list from `origin/main`, exits `gate_owner_exit` (3) after a passing `make check`. The adapter widens `checks:`. No engine change. This pull request merges itself, since the base it is gated on still runs `make check` alone; the rule holds from the next one.

AC-4 is `[tried]` and stays open until a try after the merge.

The tests judge passed the branch at 5ce48b3. origin/main had nothing new to merge and no commit since the verdict changes a path outside `docs/work-items`, so `/code-review` was not run again.

## Test plan

- `go test -count=1 ./tools/gate ./tools/process ./tools/judgeeval` at the branch: pass. The full gate and the smoke are the runner's `gate`.

Gotchas: the gate script runs from `origin/main`, so a branch that edits `tools/gate/gate.sh` is not exercised by its own gate run; `tools/gate/gate_test.go` is what tests the edit.

## Owed checks

- AC-4: after the merge, the next pull request that changes `Makefile` or `tools/process/` stays open after its ship with next none in `factory status`, and one that changes no `checks:` path merges itself as before.

## Not checked

- Important: `factory log --outcomes` reads merges made before this item, and those the owner merges after a hand-off, as not gated (`tools.GatePass` wants the current `commands.gate` and `result: pass`). Left: the item puts every engine change out of scope; D-254 and `docs/gotchas.md` say it.
- Important: a branch that changes a `checks:` path and breaks `make smoke` alone is handed to the owner with the smoke red, since AC-1 ties the exit to `make check` and `Engine.HandedOff` does not read the smoke. Left: an engine change is out of scope, and running the smoke in the script would run it twice; the draft shows the failure under Smoke, and D-254 says it.
- Nit: `make smoke` still reads a `GNUmakefile` a branch adds, as the gate no longer does. Left: the smoke is a report beside the gate, and the file is plain in the diff.
- Nit: `factory pr`'s text on a hand-off says the base's copy of the check files "fails by construction", which is kaze-webapp's gate and not this one. Left: the sentence is the engine's.
- Nit: a replay or a build-judge case whose base holds this adapter runs with no `gate_owner_exit` (`forge: none`), so a replayed item that changes a `checks:` path reads a red gate, exit 3. Left: no pinned case has such a base.
- Nit: whether a ship session's allowed tools let it run the new `commands.gate` line by hand after a conflict was not tried; `make check` checks the resolution the same way, and the runner's own `gate` runs the line itself.
