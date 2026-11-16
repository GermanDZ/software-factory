---
judge: spec
verdict: fail
sha: 6c609f3a69501b934fde8d5a0b34887e6eb92ec1
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | Scope bullet 1 against AC-1, AC-2, AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Scope bullet 1 (`version`) against AC-3 |
| 4 no open call | yes | |
| 5 within the vision | yes | |

## Findings

- 1 testable from outside, Scope bullet 1 and AC-1 to AC-3: the scope promises `-h`, `-help` and `--help` as help requests, but AC-1 and AC-2 test only `--help` and `-h` and AC-3 only `--help`, so a build that leaves `-help` (or `-h` on the commands of AC-3) filing, starting a session or doing the command's work passes every criterion; add to AC-3 "for each of `-h`, `-help` and `--help`" and add `-help` to AC-1 and AC-2, or drop `-help` from the scope and from the Notes' list of exact help arguments.
- 3 scope in and out, Scope bullet 1 and AC-3: the scope says "every command in `commands` (`main.go:55`)", which includes `version`, but AC-3's list leaves `version` out, so whether `factory version --help` prints a usage or the version is an open contradiction; either add `version` to AC-3's list or name it under "Not in scope" (for example "`version`, which takes no arguments and prints the version whatever follows").
