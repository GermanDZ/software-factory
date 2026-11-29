## Summary

Cause: the `gate` tool returned an error for every non-zero exit (`internal/tools/gate.go:229` before the fix), so the runner's after list (`internal/runner/runner.go:423`, `runTools`) stopped before `pr`, and the ship step was resumed until stuck (`internal/runner/runner.go:483-485`). Fix: an adapter field `gate_owner_exit` (D-151, proposed): the gate records that exit and exits 0, `pr` opens a draft saying the owner reads the changed check files, the item reads `shipped`, next `none`, until a commit lands after the record, and `merge` declines it.

## Not checked

- Nit: `factory/gate` is posted `failure` on a hand-off draft; a repository that requires that check must override it when the owner merges. Kept: the gate did not pass, and a success would let any merge rule merge it; written in D-151's Consequences.
- Nit: on a hand-off the gate tool exits 0 whatever the smoke did; the smoke's result is still on the tool's `gate: … smoke: …` line, in gate.md and in the pull request's Smoke section and draft rule, so nothing hides it beyond the exit code, which already ignored the smoke (T-018).
- Nit: a push that changes only `items_dir` also ends the hand-off and costs one gate run, stricter than the gate's own currency rule; chosen to match AC-3's "the hand-off does not survive a push" (D-151 Consequences).
