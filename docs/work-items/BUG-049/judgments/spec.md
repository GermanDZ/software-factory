---
judge: spec
verdict: fail
sha: 785612977ce76696aa0244bfbd2912d75b43ee7b
step_hash: 95d10e9d3084
release: v0.3.1-0.20261220120014-6f06151ccbe1
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-4 |
| 2 one session's worth | yes | three changes (lockedEnv's TMPDIR, the session's TMPDIR, the run's GOCACHE), each small; a build can take them in order |
| 3 scope in and out | yes | Scope, Not in scope |
| 4 no open call | no | Notes, the run's Go build cache |
| 5 within the vision | yes | no change to vision.md's scope; no gate added (D-001) |

AC-1 to AC-3 are each one outcome a test reaches from outside (a fixture command or fake session writing under `$TMPDIR`, then listing the operator's `$TMPDIR` after `factory gate` or `factory run`); AC-5 is rightly `[tried]`, a day's disk use on a real machine.

## Findings

- 1 testable from outside, AC-4: it holds three outcomes (the operator's `GOCACHE` gets no file the run wrote; the run's cache is never larger than the cap between two steps; a killed run's cache directory is removed by the next `factory run`'s start), and the second cannot be reached by a test without a way to set the cap, since the item leaves the cap at "the cap the build chooses" and a test cannot write 8 GiB; split AC-4 into three criteria (AC-4 the operator's cache untouched, AC-5 the cap, AC-6 the dead run's directory removed, renumbering the `[tried]` one), and state in the cap's criterion how it is set from outside, e.g. "with the adapter's `<field>` (or `FACTORY_GOCACHE_CAP`) set to 1 MiB and a fake session writing 2 MiB under `$(go env GOCACHE)` each step, the run's cache holds at most 1 MiB when each later step starts".
- 4 no open call, Notes (the run's Go build cache): "the build may read it from the adapter if a field is cheap to add" leaves open whether the cap is an adapter field, an environment variable or a constant, which the build, the tests and the logical view (D-008, adapter fields) all depend on; draft it as a decision in Notes: name the field or variable, its unit and its default (8 GiB), or say the cap is a constant and how a test overrides it.
- 4 no open call, Notes (the run's Go build cache): "under one per-run directory beside the run's other state" reads as the clone's git common directory's `factory/` (`internal/runner/runner.go:2084`), which a sandboxed session cannot write: `sandbox.GitDenied` holds `factory` (`internal/sandbox/sandbox.go:116`) and its deny comes after the `goDirs` allow in the profile (`internal/sandbox/sandbox.go:141`, `:190`), so a sandboxed session's `go build` would fail on the run's cache; draft in Notes where the directory lives (e.g. under the operator's `$TMPDIR` as `factory-gocache-<run>`, or under the git common directory outside `factory/`), how the start-of-run sweep finds a dead run's directory (its name or a marker tying it to a run log entry), and that a sandboxed session can write it, with a test for that among `TestSandbox*`.
