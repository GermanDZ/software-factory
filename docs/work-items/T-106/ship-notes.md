# T-106 ship notes

## Summary

`brief.Ctx`'s `Cmd` fallback now names the key `commands.<name>`, the adapter file and the `<name>: <command>` line under `commands:`, and keeps "say so in your report". Tests judge passed at 097533c; no commit outside `docs/work-items` since, so `/code-review` did not run here. Merged origin/main: already up to date.

Test plan: `make check` (run by the runner's gate); AC-1 and AC-2 named by tests in `cmd/factory/statustest/cmdkey_test.go`.

Gotchas: none.

## Owed checks

None: the change is brief wording only; no `[tried]` criterion.

## Not checked

- Nit: cmd/factory/statustest/cmdkey_test.go:11: the fixture passes the `commands:` map through `--config` rather than committing it in `.claude/factory.yml`; left, the lookup is the same `a.Commands`, and a fix would send the branch back to the tests judge.
- Nit: cmd/factory/statustest/cmdkey_test.go:30: helper `undeclared` lacks the file's `cmdKey` prefix; left for the same reason, no other `undeclared` exists in `statustest` today.
