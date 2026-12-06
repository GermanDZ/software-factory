# T-089 ship notes

## Not checked

- Nit: `--no-show-signature` on the two `git log` calls (review finding: `log.showSignature=true` prints `gpg:` lines on stdout before the format) has no test: a fixture would need a signed commit and a gpg or ssh key; the flag is git's documented switch.
- Nit: a try row's moment is the newest unbroken run of done versions, while `outcome.doneAt` (`log --outcomes`) takes the first commit at which the item ever read done; they differ only for an item reopened and done again, which the base does not hold today. D-161 §1 names the moment this change reads.
- Nit: `WaitingSince` is computed on every `Engine.All`/`Of` (`factory next`, each `runner.pick`, the estimates' second `All`), one `git log` per person's row, not only where status or the dashboard shows it; a repository with no try or needs-person row pays nothing, and `TestGitStartsHalved`'s fixture has none.
- Pre-existing: a shipped item whose branch adds a decision with a current `person` verdict reads `needs-person` with the next step `mergeRoute` set (`sf-ship` or `sf-judge-merge`), which `runner.pick` would take (`Engine.branchDecided` after `routedNext` in `internal/state/state.go`); T-089 does not touch the routing, and the case needs a filed item of its own.
- Nit: the item-parse check in `Engine.doneSince` (a `status: done  # comment` line, which the YAML reads as done and the old line match did not) has no example test of its own.
