---
judge: spec
verdict: fail
sha: 98dd9694159ce9348d822c08362e8f4c655beff0
step_hash: 95d10e9d3084
release: v0.3.1-0.20261220120014-6f06151ccbe1
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-7 |
| 2 one session's worth | yes | three changes (lockedEnv's TMPDIR, the session's TMPDIR, the run's GOCACHE), each small; a build can take them in order |
| 3 scope in and out | yes | Scope, Not in scope |
| 4 no open call | no | AC-7; Notes, the run's Go build cache and the `goDirs` note; Why, last bullet |
| 5 within the vision | yes | no change to vision.md's scope; no gate added (D-001) |

The last verdict's findings are answered: the cap is `FACTORY_GOCACHE_CAP` with a unit and a default (AC-5), the cache lives under `$TMPDIR` as `factory-gocache-<pid>`, and the dead run's sweep is its own criterion (AC-6). AC-1 to AC-6 are each one outcome a test reaches from outside; AC-8 is rightly `[tried]`, a day's disk use on a real machine.

## Findings

- 4 no open call, AC-7 and Notes (the run's Go build cache; the note on `goDirs`): the item rests on code and a decision that no longer hold. `goDirs` and `Spec.Extra` are gone; since BUG-047, accepted D-222 §2 gives every sandboxed session its own cold `GOCACHE=<TMPDIR>/go-build` (`sessionGo`, `internal/runner/sandbox.go:153-157`, applied at `:108` after the session's environment is built), so the run's `GOCACHE` never reaches a sandboxed session, and D-222 made that call on purpose: a build-cache entry a session wrote inside the fence becomes code a later `go build` outside it runs (here the gate, which would share the run's cache). AC-7 asks for the opposite of D-222 with no decision recorded. Smallest rewrite: drop AC-7 and say in Notes and Scope that a sandboxed session keeps D-222's per-session caches under its own `TMPDIR` (already removed with it, so outside the run's cache and the cap), and that the run's `GOCACHE` is for unsandboxed sessions and the tools; or, if the build is to share the run's cache with sandboxed sessions, draft a decision superseding D-222 §2 that answers its poisoned-cache reason, and keep AC-7 then.
- 4 no open call, Why (last bullet) and Notes: "A sandboxed session is given that same shared cache by design (`internal/runner/sandbox.go:113-117`, D-217 §3)" and "`goDirs(env)` (`internal/runner/sandbox.go:116-130`) reads `GOCACHE` from the session's environment" are stale and would send the build to code that is not there; replace them with D-222 §2 and `sessionGo` (`internal/runner/sandbox.go:146-169`), and drop the reasoning in the run's-cache note that depends on `goDirs` ("A sandboxed session can write it because …").
