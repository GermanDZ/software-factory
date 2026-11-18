---
judge: spec
verdict: fail
sha: a818893238bff516f483f241e19c4719b265254d
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Scope, second and third bullets |
| 4 no open call | no | Scope, third bullet; Notes, second bullet; AC-3 |
| 5 within the vision | yes | |

The last verdict's findings are fixed: what the base holds is drafted in Notes, AC-1 says which arguments, `newRepo` is at `runner_test.go:284`, and the third Scope bullet lists every fake variable AC-3 checks. AC-5's `[tried]` mark fits D-085, since the time depends on the hardware.

## Findings

- 4 no open call, Scope third bullet and AC-3: `FAIL_GATE`, `FAIL_EVIDENCE` (`around_test.go:245`, `:269`, `:289`) and `FAKE_DIR` are read by the tool override lines `tracer` builds (`around_test.go:46-48`), not by the fake claude. Those lines run through the tools registry with `childEnv` (`internal/tools/shell.go:48`, os.Environ plus FACTORY_*), so a `Runner` field that reaches only the `claude` child (`runner.go:1091`) does not reach them. AC-3 still forbids `t.Setenv` for them, so the item cannot be built as written. Decide in Notes (agent's choice) how they reach the tools. Option (a): the test bakes the values into the override lines it builds (a literal `FAKE_DIR` path, and an override that fails or not per test), which leaves the engine unchanged. Option (b): the field also reaches tools, which is an engine change and needs its own criterion. Then reword the third Scope bullet to say which of the two each variable takes.
- 4 no open call, Notes second bullet: the bullet says the `ADOPT_*` settings are read "only" by the fake claude, but `ADOPT_OUT` is also read by the `scripts/worktree` the fake writes (`adopt_test.go:22`), which `Adopt` runs through `shellIn` (`adopt.go:279`, os.Environ plus `extra`). Moving it into a claude-only field breaks that test, and "where the adopt flow's extra can carry them" leaves open whether `Runner`'s field is appended to `shellIn`'s `extra`, which would change what the engine passes to an adopted repository's scripts. Decide it: either the fake writes the path as a literal into `scripts/worktree` (no engine change), or the field reaches `shellIn` (then say so in the second Scope bullet and AC-2).
- 3 scope in and out, Scope second bullet and AC-2: the field is scoped to "the `claude` child" alone. Whatever the two findings above decide, state there which children it reaches and which it does not (tools, `shellIn`, `gh`), so the scope and AC-2 match what the build changes.
