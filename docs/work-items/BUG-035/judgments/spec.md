---
judge: spec
verdict: fail
sha: 1b2ce85fc4793e01826907dad34aefae220c0b86
step_hash: 39a04210de02
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 are a command's exit, output and a file written or not |
| 2 one session's worth | yes | one check before `gate` runs, `internal/tools/gate.go:141` |
| 3 scope in and out | no | Scope |
| 4 no open call | no | Notes |
| 5 within the vision | yes | |

## Findings

- 3 scope in and out / 4 no open call, Scope and Notes: the check the item changes, `dirtyTracked` (`internal/tools/git.go:281`), is shared: `factory pr` (`internal/tools/pr.go:43`) and `factory evidence` (`internal/tools/evidence.go:98`) call it too, and its `--untracked-files=no` is what the item turns off. The item says only "the gate's check", so the build must choose between changing the shared helper (pr and evidence also start refusing untracked files) and a gate-only check, and a later session would reopen that choice. The smallest rewrite: add one line to Scope saying whether `pr` and `evidence` refuse untracked files too or keep today's behaviour (out of scope), and draft that call in Notes as the agent's choice; if they refuse too, add an AC naming `factory pr <ID>` (or `evidence`) exiting non-zero and naming the file.
