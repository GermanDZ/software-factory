# T-099 ship notes

Summary: `factory --help` and `factory adopt --help` now print a note after the usage line saying the process's skills come from the software-factory Claude Code plugin, installed once per machine and never copied into a repository, with both install commands; the commands live in one place shared with `factory step`'s missing-plugin error. The tests judge passed d90ec02; no commits outside `docs/work-items` since, so `/code-review` and the acceptance reviewer did not run. The base merge was a no-op (origin/main unreachable for fetch, already up to date).

Test plan: `make check` (lint, all tests, build) exit 0 after the merge; `factory done T-099` run.

Gotchas: none.

## Not checked

- Nit: cmd/factory/help_test.go:223: the test helper `pluginNote` lacks the file's `help` prefix and shares a name with `cli.pluginNote`; left, a rename is a fix outside `docs/work-items` that would send the branch back to the tests judge for a naming nit.
