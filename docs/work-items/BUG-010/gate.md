---
tool: gate
command: make check
sha: 9cc992f700ba69a6b5edbd0a7bc9f04cc2ecad48
result: fail
exit: 2
tree: 8f13c40ce50bc34ee8779c9021c8b6ba54dcb79e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5bf4f25785b5259930553c7b3b504bc07d9e726b17d5257315208500a08493e5
signed: "no"
---

# Gate: fail

`make check` at 9cc992f700ba69a6b5edbd0a7bc9f04cc2ecad48, exit 2. The full output is gate.log, sha256 5bf4f25785b5259930553c7b3b504bc07d9e726b17d5257315208500a08493e5. The last 30 lines of it:

```
            session` section holds where it belongs. A decision the plan drafted is written in
            the stage that makes it true: take its id with `factory next-id D` right
            before writing it. Commit as `type(scope): description` naming T-1. Don't
            push; the ship step pushes after the gate.
            
            Done means you ran the `test` command (the adapter names none: say so in your report) on what you touched and the `fast` command (the adapter names none: say so in your report), and
            read their output. If a check can't run here, say which and why instead of
            calling the work done.
            
            ## What good looks like
            
            - Reuses code that already does the job instead of adding a parallel path.
            - Each test sets up a known state, checks a result decided before the code was written, and leaves nothing behind.
            - Each test fails without the change; it would still fail if the feature's branch or template were deleted.
            - Covers the boundary and error cases the criterion implies, not only the main path.
            - Refactors in small steps with the tests green after each; the code is at least as clear as it was.
            - The docs the change affects are updated in the same commits.
FAIL
FAIL	github.com/GermanDZ/software-factory/cmd/factory	127.694s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.289s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.606s
ok  	github.com/GermanDZ/software-factory/internal/items	0.798s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.216s
ok  	github.com/GermanDZ/software-factory/internal/runner	10.245s
ok  	github.com/GermanDZ/software-factory/internal/state	16.798s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.480s
ok  	github.com/GermanDZ/software-factory/steps	0.120s
ok  	github.com/GermanDZ/software-factory/tools/process	2.818s
FAIL
make: *** [test] Error 1
```
