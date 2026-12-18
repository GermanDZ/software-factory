---
judge: tests
verdict: pass
sha: 4067bd056f06c0528f94ec23bde06eb883fe47df
step_hash: 444dd2d30724
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

## Criteria

`factory evidence BUG-047` ran past the 600 s foreground limit twice (its mutant runs take about 2 min per `internal/runner` pass), so its table never printed. The `On base` column below was run by hand: `origin/main`'s tree from `git archive`, with the branch's `internal/runner/sandbox_bug047_test.go`, `internal/runner/sandbox_test.go` and `internal/sandbox/sandbox_test.go` laid over it, `go test -count=1 -run 'TestSandboxEscapes|TestSandboxGoProxy|TestSandbox$'`. In the partial mutant output, the AC-3 and AC-4 tests and `TestSandboxGoProxy` killed the mutants seen on `sessionGo` and `goEnv`.

| AC | Test (file:line) | On base | Result line |
|----|------------------|---------|-------------|
| AC-1 | internal/runner/sandbox_bug047_test.go:133 (`TestSandboxEscapes/BUG-047 AC-1: ... $HOME/.claude.json and the names beside it fail ...`) | fail: cjwrite, cjtmp, cjlock, cfgjson exit 0; the file holds the planted `evil` server; `.claude.json.lock` and `.tmp` left | `--- PASS` (2.27s) |
| AC-1 | internal/runner/sandbox_bug047_test.go:159 (`... $HOME/.claude.json a link into the Claude directory ...`) | fail: the write through the link exits 0 and changes the target | `--- PASS` (1.72s) |
| AC-1 | internal/runner/sandbox_bug047_test.go:184 (`... CLAUDE_CONFIG_DIR set ...`) | fail: ccdwrite and ccdtmp exit 0, file changed | `--- PASS` (1.73s) |
| AC-2 | internal/runner/sandbox_bug047_test.go:215 (`... reads the operator's $HOME/.claude.json as it was ...`) | pass, as expected: the base already read the real file, and the criterion guards that the fix does not break the read (the item's Notes say so) | `--- PASS` (2.25s) |
| AC-3 | internal/runner/sandbox_bug047_test.go:229 (`... writes under the operator's real GOCACHE and GOMODCACHE fail ...`) | fail: the writes to the real caches exit 0 and leave the mark; go env names the operator's caches; GOPROXY has no file proxy | `--- PASS` (2.46s) |
| AC-4 | internal/runner/sandbox_bug047_test.go:265 (`... go test in a module with no dependencies passes, and its Go caches go with its TMPDIR ...`) | fail: GOCACHE and GOMODCACHE are the operator's, and they are left after the session | `--- PASS` (10.40s) |
| AC-5 | internal/runner/sandbox_bug047_test.go:295 (`... session.sandbox unset ... the operator's own, not copied or redirected`) | pass, as expected: the criterion describes the base's unsandboxed behaviour | `--- PASS` (1.52s) |
| extra | internal/runner/sandbox_bug047_test.go:347 (`TestSandboxGoProxy/BUG-047: ... a module already in the operator's module cache reaches the session's own cache with no network`) | fail | `--- PASS` (2.11s) |
| whole packages | `go test -count=1 ./internal/runner/ ./internal/sandbox/` | n/a | `ok internal/runner 134.853s`, `ok internal/sandbox 0.048s` |
| smoke | `make smoke` | n/a | `smoke: pass` |

Each test runs a fake `claude` under the real `/usr/bin/sandbox-exec` through `Runner.Step`. Each checks the real files on disk afterwards and what `go env` printed inside the session, not a value the test supplied. AC-1 and AC-2 hold by denying the write and reading the real file: this is the item's named fallback, recorded in D-222 §1. So AC-4's "copy of `.claude.json`" does not exist, and the test checks that no `.claude.json*` is left in HOME.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: the real `claude` running with `.claude.json` unwritable is not under test (bc2284a) | left |
| Not checked: an empty module cache sends a toolchain switch and a module whose sums `go.sum` lacks to the network, with no sumdb in the file proxy (bc2284a) | left |
| Not checked: a `GOPRIVATE` or `GONOPROXY` module skips the file proxy and is cloned again, which the `~/.ssh` denial blocks (bc2284a) | left |
| Not checked: `@latest`, `go get -u` and `go mod tidy` resolve from the operator's cached version list (bc2284a) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: `goEnv` starts `go` through `environ.Command(env, ...)`. The diff adds no `os.Stdout` or `os.Getenv` under `internal/runner`. The bare `exec.Command("go", ...)` calls are in `sandbox_bug047_test.go`, the test process's own helpers, not in-process code. |

## Diff checks

| Check | Result |
|-------|--------|
| Decision log | D-217 is unedited. D-222 is new, accepted by the owner judge, and says it supersedes D-217 §3 in part. |
| Docs | The process, physical and development views, scenario T-126, the new scenario BUG-047 and the gotchas name `goEnv`, `sessionGo`, the denial and D-222. |
| Item status | `in-progress`, no further than the tests show. |

## Findings

- no findings
