# T-082 ship notes

## Not checked

- Nit: `make stage`'s cleanup on a failure partway (the `EXIT` trap that empties the stage) has no test: no test makes `go build` or a seed's git command fail after the stage directory is written without changing the script. Read in review; a refusal before anything is written is tested (AC-3).
- Nit: `make stage GO=<toolchain>` passing `$(GO)` through to the script is not tested; it only changes which `go` binary builds the stage.
