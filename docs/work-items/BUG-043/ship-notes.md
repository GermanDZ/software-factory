# BUG-043 ship notes

## Not checked

- Nit: a 5xx refusal of a ship left held (`res.Held`) now skips the item for the rest of the run, as the normal path does, but no test drives it: faking a held ship whose session also ends in a 5xx needs a red gate under `merge: self` and a refused session in one fixture. The 429 branch has the same gap and is left as it was (out of the item's scope).
- Pre-existing: on a 429, the run re-runs the refused item without picking even if it owes no step after the wait. The guard added for the 5xx path (`again` is dropped when the item's next is no `sf-*` step) covers the 429 too, since they share `again`; only the 5xx case has a test.
- Nit: a refused session that reached `--max` or spent `--budget` still waits its back-off before the run ends; the 429 branch does the same. Left so the two branches keep one order.
- Nit: a 5xx session after which the engine cannot read the item waits a back-off before the run stops on the read error, since `Step` wraps both errors; the stop comes one wait later, with the same error.
- Nit: the stop after five 5xx refusals is a progress line (the run's output, which AC-3 calls its log), not a run-log (`runs.jsonl`) line; the five refusals and four waits are there.
- Nit: untested: D-198 §1's "never capped at the block's end" with a usage command, a held item between 5xx refusals keeping the count, and a before tool's failure (now moved below it) not resetting the count.
