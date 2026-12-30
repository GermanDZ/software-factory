# T-151 ship notes

## Summary

`factory-bridge` (`cmd/factory-bridge` over `internal/bridge`) reads each repository's `factory dashboard` and keeps one Kaneo board current. It writes nothing to a repository. `/api/state` gains `run_log` and `merge`. `docs/bridge.md` says how to run it; D-278 and D-279 record the calls taken.

The tests judge passed this code at 533ccda, and the only commit since is its verdict, so the ship ran no `/code-review` and no acceptance reviewer. Its one Nit, a long doc-comment line in `internal/bridge/pass.go`, is left: rewrapping it would send the branch back to the judge.

AC-5 is `[tried]` and stays open: the owner runs the week after the merge, by `docs/bridge.md`.

## Test plan

- `go test -count=1 ./internal/bridge ./cmd/factory-bridge ./internal/dashboard ./tools/process`, run at the ship.
- The gate and the smoke are the runner's, after this session.

Gotchas: the bridge's fake Kaneo and its client come from one reading of Kaneo's source, so green tests say nothing about a real Kaneo.

## Not checked

- Important: a real Kaneo. The bridge was written from Kaneo's source at 2.53.0 (`100a37d`) and tested against a fake made from the same reading; this machine has none and its network reaches none. AC-5's week is the first contact. A card's text coming back changed by Kaneo's editor would show there, as a write on every pass.
- Important: a second bridge on one machine is refused by a lock on the configuration file, as the plan's contract has it. An editor that saves by replacing the file leaves the lock on the old one, so a `--once` run beside the loop is then not refused, and the two could each make a card for a new item. `docs/bridge.md` says to stop the bridge first. A lock file of its own needs a directory the service may write.
- Important: a repository whose adapter does not run the owner judge has no decision rows in `/api/state`, as in `factory status` (`state.Engine.decisionRows`), so its proposed decisions have no card; taking `owner` out of `judges:` moves the open ones' cards to Done. Listing them is an engine change, which the item leaves out.
- Nit: Kaneo's 30 seconds without an answer has no test, for the time it takes; a dashboard's `timeout` and a dropped connection to Kaneo have one.
- Nit: the systemd units in `docs/bridge.md` were not run.
