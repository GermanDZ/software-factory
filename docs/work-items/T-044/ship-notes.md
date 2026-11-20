## Summary

The adapter gains `checks:`, the paths that judge a change (D-117). `factory evidence` and `factory pr` print `## Checks changed` for a branch that changes one, `pr` with the decisions the branch adds that name each path, and the tests judge's brief carries the section and the rule that an unexplained change is an `Important` finding. Nothing gates on it. This repository names `Makefile`, `tools/process/`, `steps/judge-*.md` and `.claude/factory.yml`.

## Review

The item read `verified` with no commit of the branch's own outside `docs/work-items` since the judge's verdict head, so `/code-review` and the acceptance reviewer did not run; the base was already merged (up to date). The tests judge passed at 4e8abdf (round 1).

## Not checked

- Nit: the brief's and `pr`'s branch for a diff git cannot make (the error sentence, and the brief listing every `checks:` entry) has no test: no fixture makes `git diff <base>...<head>` fail for a branch the engine has just read.
- Nit: AC-4's "what they print at the base" is proved against the same binary with a `checks:` naming no changed path, and the step's checks block is proved to add nothing when off (`steps/checks_test.go`); the judge brief's `step_hash` changes with the step file's edit, as D-117 §6 says.
- Pre-existing: tools/smoke/smoke.sh: inside a runner session, `make smoke` fails at its fixture's push because the runner's `GIT_CONFIG_COUNT`/`GIT_CONFIG_KEY_0=remote.origin.pushurl` push block (T-041) reaches the smoke's own clones; the base behaves the same. Smallest fix: smoke.sh unsets `GIT_CONFIG_COUNT` and the `GIT_CONFIG_KEY_n`/`GIT_CONFIG_VALUE_n` variables for its fixture repositories.
