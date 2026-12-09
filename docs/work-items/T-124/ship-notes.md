# T-124 ship notes

## Summary

Each session's whole stream-json transcript is kept under `.git/factory/sessions/` (0600 in a 0700 directory), the run log line names it, cost, turns and tokens still come from the final result, and `factory run` prunes kept files older than `session.keep_days` (default 30) at its start and says how many. Shipped on a verified head: the base merged clean, so the tests verdict at 60024e8 holds, and no commit outside `docs/work-items` follows it, so `/code-review` did not run here.

Test plan: `make check` after merging origin/main (lint, all tests, build): green.

Gotchas: the kept stream is the session's only full record; `factory step` and others keep transcripts but only `factory run` prunes.

## Not checked

- Nit: pruning runs once on `factory run`'s first pass, after the max and budget checks, so `factory run` with a max of 0, or one that ends at once on a spent budget, prunes nothing; and `factory step`, `file`, `walk`, `study` and `retro` keep transcripts but never prune. AC-3 names `factory run` alone; an operator who never runs `factory run` lets `sessions/` grow. Left for an item if the retrospective shows it.
- Nit: kept results written before T-124 stay 0644 until the pruning removes them (at most `session.keep_days`); the directory itself is set to 0700 on the next session, so other local users can no longer list or open them.
- Nit: transcripts are not redacted; a tool result that printed a secret is kept as printed, readable by the operator alone (0600 under a 0700 directory) and pruned after `session.keep_days`. Sending traces anywhere is out of the item's scope.
- Nit: `tools/judgeeval` still runs its own sessions with `--output-format json`; its cases are outside the runner and the run log, so it keeps no transcript.
- Nit: `steps/inception.md` and `examples/*.yml` do not show a commented `# keep_days: 30` under `session:` (tests judge round 1). Fixing it is a change outside `docs/work-items` that sends the branch back to the tests judge for a comment line; left for a later item.
