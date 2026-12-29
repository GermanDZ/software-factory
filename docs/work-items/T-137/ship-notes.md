The development and logical views are cut to 12,000 bytes a `##` section and 600 bytes a package map row (D-264), with the detail moved to doc comments beside the code; the process view already fitted and is unchanged. `tools/process/viewsbudget_acceptance_test.go` holds both budgets (AC-1, AC-2). The non-test Go changes are comments and realigned fields.

The tests judge passed the branch at a3f551a. The ship's merge of origin/main added only a work item (BUG-056), and the branch has no commit of its own outside `docs/work-items` since that verdict, so no `/code-review` ran at ship. The verdict's one Nit (a long comment line at `internal/adapter/adapter.go:112`) is left as it is: rewrapping a comment would send the branch back to the tests judge for a cosmetic change.

The branch changes paths under `checks:` (`tools/process/`, `tools/gate/gate_test.go`, `tools/smoke/smoke_test.go`), all named by D-264, so the owner merges this pull request.

## Test plan

- `go test -count=1 ./tools/process` after the merge of origin/main: pass.
- The gate and the smoke: run by the runner after this session.

Gotchas: a view's section and a package map row have a byte budget (in `docs/gotchas.md`, D-264).

## Owed checks

None: no criterion changes what a user sees.
