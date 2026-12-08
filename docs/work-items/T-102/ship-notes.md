# T-102 ship notes

## Summary

`factory status` without `--all` now prints, under its table, `left out: N state, ...; factory status --all shows them` (ready first, then the engine's state order); `--json` and `--all` are unchanged; `status --help` says what is left out and what `--all` adds.

The tests judge passed at 576054b (no findings). No commit outside `docs/work-items` since that verdict, so `/code-review` and the acceptance reviewer did not run. The merge of origin/main was clean.

## Test plan

`make check` after merging origin/main: green.

Gotchas: none.

## Owed checks

None: no criterion is marked `[tried]`.

## Not checked

- Nit: `cmd/factory/binary_test.go`'s T-064 AC-3 checks `status --help` only for the usage line as a prefix, since `statusNote` is unexported in `cmd/factory/internal/cli`; `TestStatusHelpLeftOut` checks the note's sentences on the binary, so a stray table after the help would pass both.
- Nit: a done item with an open `[tried]` criterion shows as a `try` row in the table and is also counted under `done` in the left-out line; the try row is about its criterion, the item's own done row is what was left out (D-182 §1).
