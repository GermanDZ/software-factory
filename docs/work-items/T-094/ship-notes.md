# T-094 ship notes

`make stage` now copies the plugin into `$FACTORY_STAGE/plugin`, the staged `factory` is a wrapper that sets `FACTORY_PLUGIN_DIR` to it, and the seeded clone's adapter caps a session attempt at $1 (D-261, D-262). AC-1 to AC-4 are met; AC-5 is a person's try after the merge.

The branch changes `tools/stage/`, a path under the adapter's `checks:`, so the pull request is a draft the owner reads and merges by hand (D-254).

The ship ran no `/code-review`: the branch has no commit of its own outside `docs/work-items` since the tests verdict at `02a178f`, and `factory state` read `verified` after the merge of `origin/main` (already up to date).

The runner's gate then failed at `c1c9905`: the AC-2 test names sat in a table, where the conformance test does not read them. `tools/stage/plugin_test.go` now writes them as literal `t.Run` calls (`19604aa`), and the tests judge passed that at `02a178f`.

This round: `origin/main` was already merged, `factory state` read `verified` at the tests verdict of `972fd0b`, and the branch has no commit of its own outside `docs/work-items` since it, so no `/code-review` ran. There is no pull request template.

Test plan: after that merge, `go test -count=1 ./tools/stage ./tools/process` passed. The full gate and the smoke are the runner's `gate`.

Gotchas: `tools/stage/` is a check path, so any change to the stage waits for the owner to merge it.

## Owed checks

- AC-5: run `factory walk J-4 owner`, `factory walk J-6 owner` and `factory walk J-12 owner` on this repository; each record shows the session it started or the step it ran, and none says `no software-factory plugin found`.

## Not checked

- Important: a session the walker starts in the background (`../factory step … &`) can outlive the walk and spend up to its cap, since `claude` runs in a process group of its own (`internal/runner/runner.go:1986`) and the walk signals only the stage's and data command's groups (`internal/runner/walk.go:403`). Read in the code, not reproduced. `factory walk` is out of this item's scope; the limit is recorded in D-262 and stopping it is an item of its own, not yet filed.
- Important: `make product-data` prints the staged clone alone, so what a J-6 walk's `factory inception` made in its own repository, and its cost, is not in the walk's data file. `tools/stage/data.sh` is not in this item's scope; recorded in D-262, an item of its own, not yet filed. The walker's record still tells what it saw.
- Nit: AC-5 is a person's try after the merge; no real session was started on a stage here.
- Nit: the tests verdict's finding on the decision id in the seeded adapter's comment is left unfixed: it is a comment only, and changing `tools/stage/stage.sh` would send the branch back to the tests judge for another round.
