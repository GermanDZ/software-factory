# T-124 ship notes

## Not checked

- Nit: pruning runs once on `factory run`'s first pass, after the max and budget checks, so `factory run` with a max of 0, or one that ends at once on a spent budget, prunes nothing; and `factory step`, `file`, `walk`, `study` and `retro` keep transcripts but never prune. AC-3 names `factory run` alone; an operator who never runs `factory run` lets `sessions/` grow. Left for an item if the retrospective shows it.
- Nit: kept results written before T-124 stay 0644 until the pruning removes them (at most `session.keep_days`); the directory itself is set to 0700 on the next session, so other local users can no longer list or open them.
- Nit: transcripts are not redacted; a tool result that printed a secret is kept as printed, readable by the operator alone (0600 under a 0700 directory) and pruned after `session.keep_days`. Sending traces anywhere is out of the item's scope.
- Nit: `tools/judgeeval` still runs its own sessions with `--output-format json`; its cases are outside the runner and the run log, so it keeps no transcript.
