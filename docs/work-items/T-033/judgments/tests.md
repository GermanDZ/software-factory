---
judge: tests
verdict: pass
sha: 6d23dd2c5c22b3904f5218cb359a584218116a4a
---

## Criteria

Every criterion reads `red (does not build)` on the base (bcecc35): `internal/dashboard`, `runner.IsStart`, `Running`, `PausedPath`, `WaitPaused` and `Entry.PID` exist only on the branch. Each assertion reads output the code produced (HTTP responses from `Server.Handler`/`Serve`, refs pushed to a real bare origin, the run log a real `Runner.Step`/`Run` wrote, a fake `claude`/`gh`/usage command only at the process edge), so with the feature deleted each would fail, not only fail to build.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/start_test.go:85` `TestTheRunLogHasAStartLine` "T-033 AC-1: factory step and factory run append a start line …"; `:97` "… a start line with no ending line is running; one whose pid is gone is not"; `internal/dashboard/dashboard_test.go:172` `TestDashboardShowsWhatRuns` "T-033 AC-1: /api/state and the page name the session running now …"; `:219` "… a change pushed to origin/main shows on the next request with no restart"; `:236` "… factory dashboard listens on 127.0.0.1 and prints its port" | `--- PASS` each; `ok github.com/GermanDZ/software-factory/internal/runner 109.677s`, `ok github.com/GermanDZ/software-factory/internal/dashboard 30.559s` |
| AC-2 | `internal/dashboard/dashboard_test.go:266` `TestDashboardTimelineAndVerdicts` "T-033 AC-2: the timeline lists sessions, refusals, waits and merged pull requests newest first, and the verdicts …" | `--- PASS (0.60s)`; `ok …/internal/dashboard` |
| AC-3 | `internal/dashboard/dashboard_test.go:336` `TestDashboardBurnAndQueue` "T-033 AC-3: the factory's burn over the hour and the day …"; `:370` "… a usage command that is missing or prints junk leaves the run log's burn alone, and says so" | `--- PASS` each; `ok …/internal/dashboard` |
| AC-4 | `internal/dashboard/steer_test.go:71` `TestDashboardSteers` "T-033 AC-4: parking an item …"; `:102` "… re-prioritizing sets priority: …"; `:134` "… overruling writes the next D id (D-003, from next-id) …"; `:169` `TestOverruleTitle` "… an overrule's title cuts a long sentence at 80 characters …" | `--- PASS` each; `ok …/internal/dashboard` |
| AC-5 | `internal/dashboard/pause_test.go:30` `TestDashboardPausesAndFiles` "T-033 AC-5: pause commits the paused state to the base …"; `:69` "… a new request with a sentence files an item …"; `internal/runner/paused_test.go:59` `TestFactoryRunReadsThePause` "T-033 AC-5: while the base holds the pause factory run starts no session …"; `:96` "… a signal during the pause records the wait interrupted …" | `--- PASS` each; `ok …/internal/dashboard`, `ok …/internal/runner` |
| AC-6 | `internal/dashboard/steer_test.go:203` `TestDashboardGuard` "T-033 AC-6: a write whose Host is not 127.0.0.1:<port>, or whose Origin is present and another, is 403 …" | `--- PASS (1.14s)`; `ok …/internal/dashboard` |
| smoke | `make smoke` (no `gate.md` on the branch yet) | `smoke: pass` |

Also run: `go test -count=1 ./internal/tools ./cmd/factory ./tools/process ./steps` all `ok`; `make lint` clean. The decision log is only appended to (D-064, D-065, both `proposed`); the views, `docs/design.md`, `docs/vision.md:43`, gotchas and scenario T-033 are updated; the item stays `in-progress`.

## Findings

- no findings
