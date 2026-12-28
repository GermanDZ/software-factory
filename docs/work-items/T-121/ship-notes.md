# T-121: ship notes

The `docs/gotchas.md` sections a brief reads are cut to a byte budget (12,000 a section; per step 15,000 for `plan`, 24,000 for any other, D-260), with entries moved to sections no `read_first` entry names, and `TestGotchasBudget` (`tools/process/readfirst_test.go`) holds the budget.

The branch changes a path under `checks:` (`tools/process/readfirst_test.go`), so the gate exits `gate_owner_exit` on a green run and the owner merges the pull request (D-254).

The tests judge passed the branch at cc685cb. `origin/main` was already merged at ship, and no commit since the verdict changes anything outside `docs/work-items`, so neither the acceptance reviewer nor `/code-review` ran at ship.

## Test plan

- `go test -count=1 -run Gotchas -v ./tools/process`: pass (AC-1, AC-2, and every section pointed to exists).
- The full gate and the smoke: the runner's `gate`, after this session.

## Owed checks

None: no criterion changes what a user of the product sees.

Gotchas: an entry added to a `docs/gotchas.md` section that `read_first` names can fail `TestGotchasBudget`; put it in a section no entry names and point to it from the top of the section it belongs to.

## Not checked

- Nit: the process.md section 9 row for the gotchas budget (raised in both judge rounds) is not added: section 8 already states the budget, and a change outside the work items would send the branch back to the tests judge for a table row.
- Nit: T-119's sentence about checking criteria against the code stays in "Verdicts, build stops and rounds", so a plan brief no longer carries it unless the change touches that area: moving it back is likewise a change outside the work items, which the owner can ask for when merging.
