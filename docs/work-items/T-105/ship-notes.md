# T-105 ship notes

## Summary

Ship of T-105 at a verified head: the tests judge passed 534a256 and no commit outside `docs/work-items` has landed since, so `/code-review` and the acceptance reviewer did not run. Origin/main merged clean (already up to date). Test plan: `make check`.

Gotchas: a fix outside `docs/work-items` sends this branch back to the tests judge; the judge's helper-rename nit was left for that reason.

## Not checked

- Nit: cmd/factory/help_test.go:229-388: the helpers `summaryOf`, `toolUsage` and `exitCode` do not carry the file's `help` prefix. Left: renaming test helpers is a code change that would send a passing branch back to the tests judge for a naming nit.

- Pre-existing: `factory overrule D-12 --help` records and pushes an overrule whose call is "--help": the help short-cut catches a help flag only as a command's only argument, and overrule has no flag set (`cmd/factory/internal/cli/overrule.go`). Left: it is outside AC-2's case (the flag as the only argument) and changes overrule's argument rules; worth its own bug item.
- Pre-existing: a help flag after a tool's other arguments is still read as an argument (`factory new item --help` answers `"--help" is not a work item id`; `factory new item T-9 --help` writes an item titled `--help`, `internal/tools/new.go`). AC-3 covers the flag as the tool's only argument; worth its own bug item.
- Pre-existing: a wrong call to `sweep` prints `(usage: factory sweep )` with a stray space (`internal/tools/registry.go`, `run`'s two error paths build from `spec.Usage`, not `tools.Usage`). Left so AC-4's "a wrong call fails as it does today" holds byte for byte.
- Nit: `factory hello --help` for a tool with no built-in of its name prints its usage only after the adapter and the engine are read (`cmd/factory/internal/cli/cli.go`, the registry branch), so with `--fetch` it fetches and a broken engine fails the help. Left: the registry needs the adapter, and the built-ins, the case the finding met, answer before anything is read.
- Nit: `version` now has a usage line, but `factory version foo` still prints the release and exits 0; nothing checks version's arguments, as before T-105.
