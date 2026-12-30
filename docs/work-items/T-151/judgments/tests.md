---
judge: tests
verdict: pass
sha: 533ccdaff50902c72bcd799fb183fe7827eacc9d
step_hash: 5def8a236b95
release: v0.4.2-0.20261230191958-b92d0e8db9ca
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `cmd/factory-bridge/acceptance_test.go:124` | pass at 533ccda (evidence, and a verbose run of the package: PASS, not skipped); red on the base; mutants 9/10. The built binary against two real dashboards on fixture repositories; every card is read back from the fake Kaneo's store and compared whole: column, id, state, next step, cost, wait. |
| AC-2 | `cmd/factory-bridge/acceptance_test.go:196` | pass at 533ccda (evidence, and a verbose run of the package: PASS, not skipped); red on the base; mutants 9/10. No write on a quiet pass, one card written after a move, 230 items over three pages, and a pass cut after each of its writes with the answer lost and with the process killed. |
| AC-3 | `cmd/factory-bridge/acceptance_test.go:358` | pass at 533ccda (evidence, and a verbose run of the package: PASS, not skipped); red on the base; mutants 9/10. Seven dragged cards return with `status` alone written; the origin's refs and commit count and the fake gh's writes are unchanged. |
| AC-4 | `cmd/factory-bridge/acceptance_test.go:419` | pass at 533ccda (evidence, and a verbose run of the package: PASS, not skipped); red on the base; mutants 9/10. The loop outlives a dashboard and Kaneo; seven dashboard failures and four of Kaneo's under `--once`, each named, the other repository moved, and caught up later. |
| AC-5 | none, `[tried]` | waiting for a try; the mark is right: a week on the operator's machine with a real Kaneo is out of a test's reach |
| AC-6 | `cmd/factory-bridge/acceptance_test.go:636` | pass at 533ccda (evidence, and a verbose run of the package: PASS, not skipped); red on the base; mutants 9/10. `not known` with no log and with an empty one; then each card's cost equals what the real `/api/state` gives. |
| smoke | `make smoke` | `smoke: pass`, exit 0; no `gate.md` at the head yet |

On the base the criteria fail because there is no bridge to build. The assertions compare the board the binary wrote, so they would fail without the feature too, as the mutants show. `TestDashboardSaysWhatItRead` covers the two new `/api/state` fields.

## Earlier findings

No earlier tests verdict exists on this branch. These are the lines `ship-notes.md` left (4a47ef0); the commits since only add the owner judge's verdicts on D-278 and D-279.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: no contact with a real Kaneo (4a47ef0) | left: AC-5's try, said in `docs/bridge.md` |
| Important: an editor that replaces the configuration file escapes the lock (4a47ef0) | left: `docs/bridge.md` says to stop the bridge first |
| Important: no decision cards where the adapter does not run the owner judge (4a47ef0) | left: an engine change, out of the item's scope, said in `docs/bridge.md` |
| Nit: Kaneo's 30 seconds without an answer has no test (4a47ef0) | left |
| Nit: the systemd units were not run (4a47ef0) | left |

## Review rules

| Rule | Result |
|------|--------|
| Decision log | D-278 and D-279 are new files; no existing decision changed |
| Docs | README, vision, gotchas, the three views, scenario T-151 and `docs/bridge.md` match the code; `go test ./tools/process` passes |
| Item status | `in-progress`, no more than the tests show |
| Plan | AC-1, AC-2, AC-3 and AC-6 in stage 1, AC-4 and AC-5 in stage 2; facts carry file:line; no owner questions |
| Imports and `checks:` paths | the bridge depends on no package of the module but `internal/bridge`; no `checks:` path changed |

## Findings

- Nit: internal/bridge/pass.go:75: the last line of loop's doc comment runs on far past the others; wrap it
