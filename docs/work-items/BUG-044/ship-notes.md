# BUG-044 ship notes

## Not checked

- Nit: the skip applies to every step's `after:` list, not only the ship's (code review). A `merge` session the API refuses no longer lets its `merge` tool merge a green decision pull request, and a refused judge no longer lets `push` carry an earlier run's commit; both wait for the next run. Kept as the item's scope states it ("the after tools are skipped for an attempt whose session was refused") and recorded in D-197's consequences.
- Nit: whether the CLI's `num_turns` is cumulative over `--resume` is not known here; `neverRan` takes the attempt's turns as the reported value less the previous attempt's, or the reported value when it went down, so it holds either way. The resumed-refusal test uses cumulative totals only.
