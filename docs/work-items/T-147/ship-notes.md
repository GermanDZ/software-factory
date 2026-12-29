The tests judge and `sf-ac-reviewer` take each criterion's result from the evidence table and run a test only where the table does not settle it. The ship session under the runner leaves a clean merge of the base to the runner's `gate`. This repository's `commands.fast` is `make lint test-fast`; the gate is still `make check` (D-251).

One change goes past the item's Scope, in `internal/runner/runner.go`. The item rests on a red gate coming back to the session, and that was false for an item whose pull request is already open under `merge: self`: the runner held the ship after one attempt. `/code-review` found it and a test reproduced it (`internal/runner/redgate_test.go`). The runner now resumes a ship whose `gate` tool failed (D-251 §2).

The branch changes paths of the adapter's `checks:`: `steps/judge-tests.md`, `.claude/factory.yml` and a new test under `tools/process/`. D-251 names each.

Gotchas: a ship whose `gate` tool failed is resumed, not held, so a red gate on an open pull request can cost up to `session.retries` more attempts.

Ship: `origin/main` (9c0e1a1) was already in the branch, so the merge changed nothing. The tests verdict at 6164fbd holds, and no commit since it changes anything outside `docs/work-items`, so neither `/code-review` nor the acceptance reviewer ran.

Test plan: `make check` ran past the session's 20-minute limit at a load average of about 180 and was stopped, so its parts ran separately with the default limits. `make lint`, `make build` and `make test-race` pass, and every package's tests pass. `tools/process` failed once, in `TestNextIDReadsWhatBranchesHold`, under a `FAST_PKGS` override of this session's own, and passes without it. The runner's `gate` is the run on record.

Gotchas: a `FAST_PKGS` override that includes `./tools/process` fails `TestNextIDReadsWhatBranchesHold`, because the variable reaches the test's nested `make`; `TEST_P` defaults are unaffected.

## Not checked

- Nit: no session has run on the new texts yet; whether judge and ship sessions get shorter is for a retrospective after the merge, as the item's Notes say.
