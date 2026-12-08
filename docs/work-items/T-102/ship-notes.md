# T-102 ship notes

## Not checked

- Nit: `cmd/factory/binary_test.go`'s T-064 AC-3 checks `status --help` only for the usage line as a prefix, since `statusNote` is unexported in `cmd/factory/internal/cli`; `TestStatusHelpLeftOut` checks the note's sentences on the binary, so a stray table after the help would pass both.
- Nit: a done item with an open `[tried]` criterion shows as a `try` row in the table and is also counted under `done` in the left-out line; the try row is about its criterion, the item's own done row is what was left out (D-182 §1).
