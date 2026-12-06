# T-090 ship notes

## Summary

`person_queue` in the adapter; `factory run` passes over a ready item with an `AC-n [tried]` criterion while the rows waiting on a person are at the limit, printing one waits line per item per run. This repository sets 3. The tests judge passed at aec439c; no commits of the branch's own outside `docs/work-items` since, so `/code-review` did not run. The base merged cleanly (only items and D-163 came in).

## Test plan

`make check` green after the base merge.

Gotchas: `origin` was unreachable for fetch here, so the merge used the local `origin/main`.

## Owed checks

AC-4 `[tried]`: with at least three `try` or `needs-person` rows, `factory run` starts no tried ready item and prints the waits line.

## Not checked

- Nit: an item with several `[tried]` criteria started just below the limit can push the queue past it by its own count (`runner.pick` holds only at `queue >= limit`). Holding on `queue + len(Tried()) > limit` would hold an item at 2 of 3, which AC-3 ("below the limit the run picks as today") rules out; D-164 §3 records the overshoot.
- Nit: `factory status`'s and the dashboard's estimates (`runner.Estimates`) still schedule a held tried item in the run's order, so their due dates can place an untried item behind one the run will not start. The estimate stays a floor (process view, Known limits); left for an item if the dates mislead.
- Nit: at `--max`, when every remaining ready item is held, `endAtMax` prints `no item needs a session` with no waits line of its own; the waits lines printed earlier in the run name the held items. D-164 §6 keeps the end line as the plan drafted it.
- Nit: with `judges:` without `owner`, a `needs-owner` row waits on a person yet does not count toward `person_queue`. D-164's Consequences names it; this repository runs the owner judge.
