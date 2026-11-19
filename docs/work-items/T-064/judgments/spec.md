---
judge: spec
verdict: fail
sha: 72ef7c5ed59b99f12c42677b9a3e46e39e54dc97
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-4 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | Scope, first bullet |
| 5 within the vision | yes | |

## Findings

- 1 testable from outside, AC-1: the proof that the helpers "start the built binary zero times" uses "a `factory` wrapper first on `PATH`", but the helpers never look the binary up on `PATH`: `Factory` (`cmd/factory/internal/factorytest/main.go:28`) and `ShipRun` (`ship.go:16`) run `exec.Command(Bin, …)` with the absolute path `factorytest.Main` builds (`bin.go:43`), and `ToolsRun` runs the `bin` path its caller passes (`tools.go:33`), so a wrapper on `PATH` logs zero calls today as well and the check cannot fail. Smallest rewrite: "with `factorytest.Bin` (and the package's `bin`) pointed at a wrapper that logs each call and then runs the built binary, the helpers that run a factory command (`Factory`, `ShipRun`, `ToolsRun`) leave the log empty, while the comparison run through the binary writes one line per command".
- 1 testable from outside, AC-4: "every top-level test it named at `origin/main` before the change" has no fixed baseline: `origin/main` moves while the branch is open, and tests other items add or rename there would make the list differ for reasons this item did not cause. Smallest rewrite: name the baseline as `git merge-base HEAD origin/main` (the commit the branch started from) in all three of AC-4's comparisons: the `-list` names, the `--- PASS` count and the `<ID> AC-n` greps.
- 1 testable from outside, AC-3: "`make smoke`" sits in a list of behaviours "a test names", but `make smoke` is a make target, not a behaviour of the binary a Go test names. Smallest rewrite: keep the list to the binary's behaviours and state separately "`make smoke` still runs the built binary and passes".
- 4 no open call, Scope first bullet: the entry point is said to take stdin, yet the sentence on `main` lists what it passes as `os.Args[1:]`, the directory, `os.Environ()`, `os.Stdout` and `os.Stderr`, with no stdin; whether commands read stdin (and the in-process helpers pass an empty reader) is left for the build to decide. Smallest rewrite: add `os.Stdin` to what `main` passes, and say in Notes what the in-process helpers give as stdin (for example an empty reader unless a test passes one).
