Ship summary: the tests judge passed 0b6eea4 (round 2); no commit outside `docs/work-items` since its verdict, so no `/code-review` ran here and no reviewer agent started. The base merged cleanly (already up to date; the fetch could not reach the forge from this session) and `make check` is green.

Test plan: `make check`.

Gotchas: `factory next-id` could not fetch here and counted locally (T-073); a clash is possible if another branch took it.

## Not checked

- Pre-existing: `internal/runner/runner.go:289`: the runner builds the brief and drops `Brief.Notes`, so a `factory: verify:` (or review rules) note is seen only through `factory brief`, never in an automated `factory step` or `run`; T-045's notes had the same gap, and printing them from the runner is its own change.
- Nit: `factory brief --json`'s `notes` entries now carry their source label (`review rules: `, `verify: `); D-123 §3 records it, and no consumer in this repository reads the review notes' unlabelled text.
- Nit: `factory pr` reads only a bare `result: pass` or `result: fail` first line (case and spaces aside); `**result: pass**` reads as no result line and drafts. The build step says to write the line exactly; grading prose is what D-001 rules out.
- Nit: `cmd/factory/statustest/verify_test.go`'s AC-5 test compares the no-`verify:` brief with the declaring and the unusable ones, not with the base's bytes or `Render` at `Verify: ""`: a whitespace change the template made in every case would pass. Rendering the base's step file in the test would read another commit's file as it is now (BUG-016, D-108); the tests judge's run of the base's binary showed no such change, and `{{if .Verify}}…{{end}}` wraps the whole added paragraph with its trailing blank line inside.
- Pre-existing: tools/smoke/smoke.sh:17: the smoke clears `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_NOSYSTEM` but not `GIT_CONFIG_COUNT`/`GIT_CONFIG_KEY_*`/`GIT_CONFIG_PARAMETERS`, so in a judge session whose environment sets `remote.origin.pushurl` to a no-push path its own push to the temporary origin fails and `make smoke` reads red on any branch; unset those in the script as `internal/testgit` does; filed as T-073
