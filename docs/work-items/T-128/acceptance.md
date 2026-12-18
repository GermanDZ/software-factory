---
tests: [tools/replay/acceptance_test.go]
---

All four tests are in `tools/replay/acceptance_test.go`, an external test package (`main_test`) that calls no name the build adds. Each test gets the tool's command line from `make -s -n bench B=replay …`, builds `./tools/replay` and `./cmd/factory` (stamped `v0.0.0-replay`) itself, and puts those two binaries in place of `go run` and `bin/factory`. The pinned `cases.yml` is swapped for a fixture's, and `BENCH_DIR` points at the fixture. The tests also put a fake `claude` and a fake `gh` first on `PATH`. The fixture is a source repository the tests build with git: a tiny Go module where T-1's and T-2's chore merges each add a `cmd/factory` test. After them come a later commit, BUG-1's merge and BUG-2's merge, plus a tag. BUG-1's fix changes a line T-1's merge wrote and adds two tests; one of them cannot compile before the fix. BUG-2's fix changes only a line from the init commit in the same file. The fixture's `cases.yml` has `source: <path>`, `until`, and `cases:` entries with `item`, `merge`, `own` and `bugs: [{item, merge, tests}]`, following the plan.

- AC-1, `TestAcceptanceT128Run` "T-128 AC-1: …":
  - The bench target's dry run for `B=replay` names `./tools/replay`, the budget, the max and `O`.
  - `B=shareshed` does not run the replay tool.
  - `make bench B=shareshed ARM=x` is refused with the usage line and exit 2 before `go` runs. A recording `GO=` checks this, so nothing real runs today.
  - A run over the two cases with working fake sessions exits 0. It writes `report.json`, in which each case has its state (T-1 `done`), a cost equal to the fake's sessions × $0.25, its session count, own passed/total (T-1 1/1, T-2 0/1) and bug passed/total (T-1 0/2, T-2 0/0).
  - In that report, T-2's `TestFarewell` (its fake build says ciao) is listed failing as `own` with cause `fail`.
  - The table has one row per case showing these values.
  - No `gh` ran, the source's refs did not move, and every case clone's remote is its own `origin.git`.
- AC-2, `TestAcceptanceT128Prepare` "T-128 AC-2: …": a run with idle fake sessions, checked on every `origin.git` and the `repo` beside it.
  - `origin.git` is bare, its `main` is T-1's merge's first parent, it has no tags, and the item file at `main` is byte-for-byte as the parent holds it.
  - Neither repository reaches or stores any commit the source holds past the parent.
  - Neither reaches a held-out path, or reaches or stores a held-out blob.
  - The working tree has no held-out file and not the later commit's README.
  - The clone's only remote is `origin`, pointing at that `origin.git`.
- AC-3, `TestAcceptanceT128HeldOut` "T-128 AC-3: …": `-reference` over both cases starts no session.
  - T-1's own `TestGreet` passes (own 1/1).
  - BUG-1's `TestGreetTrims` is listed failing `bug`/`BUG-1`/`fail`, and `TestGreetAll` is listed `bug`/`BUG-1`/`build` (bug 0/2).
  - BUG-2 and `TestOther` appear nowhere in the report, because the line rule (decision §3) excludes them.
  - T-2's own test passes, and T-2 lists no failing test.
  - Three pins are refused with a non-zero exit and output naming T-1: BUG-1 left out, BUG-2 added, and an own path the merge did not add.
- AC-4, `TestAcceptanceT128Arms` "T-128 AC-4: …":
  - `make -s -n bench B=replay ARM=build-sonnet` passes `-arms build-sonnet` to `./tools/replay`.
  - `ARM=no-such-arm`, `ARM=baseline` and `ARM=build-fake,build-fake` each exit non-zero before any session or case directory exists.
  - `ARM=build-fake,build-text` uses a model arm (`step: build`, `model: sonnet`) and a text arm (`step: build` with a marker paragraph) from the fixture's `replay/arms/`. Each case's build runs three times: once with `--model sonnet`, once with the text arm's marker in its brief, and never both.
  - `report.json` holds `done` under each arm and under the baseline for both cases.
  - The table has a line naming both arms and one row per case holding three `done`s.
  - No `gh` ran, and the source's refs did not move.

Every test fails today by assertion or `t.Fatalf`, not by compiling. The dry run names `./tools/bench`, and `go build ./tools/replay` finds no non-test Go files. Two `tools/process` checks also fail until the build lands, and the build fixes both as the plan says:
- `TestDevelopmentViewNamesEveryPackage`, because `tools/replay` is not yet in the package map.
- `TestEveryGitTestTakesTheSharedConfig`, because the package needs a `TestMain` calling `testgit.Main` or `testgit.Setup`.

These tests declare no `TestMain`, so the build's package-`main` tests can declare one. Their own git commands and the tool's environment already take `testgit.Env()`.
