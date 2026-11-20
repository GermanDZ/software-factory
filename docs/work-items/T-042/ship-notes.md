## Summary

Ship round: the base was already merged (`origin` could not be fetched from this sandbox; the local `origin/main` was up to date). The tests verdict (pass at 8b4b696) holds for this head, and no commit outside `docs/work-items` came after it, so `/code-review` and the acceptance reviewer did not run. Test plan: `make check`.

Gotchas: a `bookkeeping` path keeps the tests verdict current but still makes the gate record stale, so the gate must run again after a done commit that touches it (the runner does).

## Not checked

- Nit: `adapter.Parse` accepts a `bookkeeping` entry above `items_dir` or the decisions directory (`bookkeeping: [docs]`), which takes every doc edit there, decision edits included, out of the branch's work. Left as is: it is a broad but valid narrowing the repository's own adapter chooses, read from the base (D-010), and the gate still sees every such change; refusing it would be a rule the item did not ask for (code review, T-042 build).
- Nit: AC-4's "this repository's own items read the same states and nexts as at the base" is proved by `TestThisRepositoryNamesNoBookkeeping` (no `bookkeeping`, so every rule reads the pathspec it read before, literally) and checked by hand in the build (base binary vs head binary, `status --all --json`, state and next per item); `origin` could not be fetched from the build's sandbox, so the hand check read the local `origin/main`.
- Nit: cmd/factory/prtest/bookkeeping_test.go:63: AC-1 says "with a passing gate record and smoke result", but `ShipPRRepoFiles` declares no `commands.smoke`, so the pull request opens ready with the smoke recorded as `none` declared. Left: it is a fixture detail, the ready outcome and the current verdict are asserted (tests judge, round 1).
- Nit: cmd/factory/prtest/bookkeeping_test.go:47: AC-1 and AC-2 name `factory status` "(and `--json`)", and the tests read only `--json`; the text table comes from the same `State`, so this is coverage, not behaviour. Left (tests judge, round 1).
