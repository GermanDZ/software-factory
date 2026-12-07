# T-096 ship notes

## Summary

`factory state <ID>` now prints what a `needs-owner` item's plan questions and a `proposed` decision wait on (`owner_questions`, `decision`, `decided_by`; text and `--json`); `status`, the dashboard and `brief` are unchanged. The tests judge passed this head (3518c35); no commit outside `docs/work-items` since its verdict, so `/code-review` was not run again and the acceptance reviewer was not started. `make check` is green.

Test plan: `make check` (lint, all tests, build) at this head; AC tests in `cmd/factory/statustest/explain_test.go` and `internal/state/explain_test.go`.

Gotchas: `factory state` shows more than its `status` row only for `needs-owner` (plan questions) and `proposed` decisions; `status --json` does not carry those fields.

## Not checked

- Nit: the tests verdict's two nits (helper `indented` in `statustest/explain_test.go`, usage line `state <ID>` in `cli.go`) are left unfixed: a fix outside `docs/work-items` would send the branch back to the tests judge for cosmetic changes. The runner carries them from the verdict.
- Nit: `git fetch` could not reach the forge from this session (no credentials), so the base merged was the local `origin/main`; the runner's `gate` merges the current one.
