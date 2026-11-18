---
judge: tests
verdict: pass
sha: 454a900b8869217acda0f23d604874eeafa8676f
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| (none) | The item declares `acceptance: []`, so no test names a criterion and `factory evidence T-059` lists no rows | n/a |
| suite | `go test -count=1 ./...` (all 12 packages), run twice | `ok` for every package; 2:59 wall (`make test`) and 2:29 wall, against 6:08 on the base (the item's Why) |
| smoke | `make smoke` | `smoke: pass` |

What I checked, with no criterion to refute:

- Apart from `docs/gotchas.md` and the item file, the diff adds only `t.Parallel()` lines (185 insertions, no deletions), so no assertion changed (Scope: "No change to what any test asserts").
- 34 of 191 top-level tests stay serial. Each one I sampled calls `t.Setenv` itself or through a helper (`newPaced`, `steerRepo`, `benchEnv`, the dashboard setups), or swaps `adapter.KnownJudges` (`TestParse`), or is the ShareShed holdout, which starts servers. Every `os.Setenv`/`os.Chdir` is in a `TestMain` or behind `t.Setenv` in a serial helper. A parallel test that called `t.Setenv` would panic, and the two green runs show none does.
- No parallel test shares a fixed resource: the dashboard's `127.0.0.1:7733` goes only into `httptest.NewRequest`, and nothing listens on it.
- `docs/gotchas.md#writing-tests` records the rule in the same change.

## Findings

- no findings
