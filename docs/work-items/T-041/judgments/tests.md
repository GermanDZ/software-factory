---
judge: tests
verdict: pass
sha: 574477703f1b211c71baab281f5e233e8e6d71e1
---

## Criteria

`factory evidence T-041` at 5744777: every row passes at the head and is red on the base (611e0e7): AC-3 `red (fails)`, every other one `red (does not build)`, since the tests call `credentialVars` and `tools.Reply`, which the base lacks. Each assertion reads what the runner, the tools or the fake forge produced (argv and environment the fake `claude` recorded, `git ls-remote`/`for-each-ref` of a bare origin, the fake `gh` log, the run log entry), not a value the test handed in. With the deny rules, the cleaned environment, the after tools or the `Runner` branches removed, they would fail. Whole packages in evidence: `ok internal/runner 189.216s`, `ok cmd/factory 316.083s`, `ok steps 0.457s`.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | internal/runner/locked_test.go:80, :94 | `ok github.com/GermanDZ/software-factory/internal/runner 40.934s` (`-run 'T-041\|…'`); evidence pass, on base red (does not build) |
| AC-2 | internal/runner/locked_test.go:103 | same run, ok; evidence pass, on base red (does not build) |
| AC-3 | internal/runner/credentials_test.go:124, internal/runner/file_test.go:96, internal/runner/retro_test.go:115, cmd/factory/inbox_test.go:158 | runner ok as above; `ok github.com/GermanDZ/software-factory/cmd/factory 19.223s` (`-run TestInbox`); evidence pass, on base red (fails) |
| AC-4 | steps/locked_test.go:11 | `ok github.com/GermanDZ/software-factory/steps 0.272s`; evidence pass, on base red (does not build) |
| AC-5 | internal/runner/ship_tools_test.go:78 | runner ok; evidence pass, on base red (does not build) |
| AC-6 | internal/runner/ship_tools_test.go:95 | runner ok; evidence pass, on base red (does not build) |
| AC-7 | internal/runner/credentials_test.go:316, :342, :355, :370, :381, :391 | runner ok; evidence pass, on base red (does not build) |
| AC-8 | internal/runner/credentials_test.go:232 | runner ok; evidence pass, on base red (does not build) |
| AC-9 | internal/runner/credentials_test.go:169, :251 | runner ok; evidence pass, on base red (does not build) |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: internal/tools/replies.go:83: `replies` posts to any thread id in `replies.json`; no test for the partial-failure rewrite or the symlink refusal (4ebabd3) | fixed in e8a421a and 3f4a333: `ownThreads` reads the item's pull request and threads through `Engine.LookupPR`/`LookupThreads` and refuses a foreign thread before any post; tests at credentials_test.go:342 (foreign id), :355 (failing second post), :370 (already answered), :381 (symlink) |
| Important: docs/gotchas.md:148: `--allow-cmd gh` still said to pass `gh` (4ebabd3) | fixed in e8a421a: the gotcha says the flag passes `gh` only to adopt's session (T-041, D-096) |
| Nit: internal/runner/credentials_test.go:270: AC-7 runs on an item that is not `commented` (4ebabd3) | left: written under Not checked with its reason; the fixture is still a claimed bug whose pull request opens with the fix, a Nit |
| Nit: internal/runner/file_test.go:96: the inbox's filing (`fileIssue`) has no push test of its own (4ebabd3) | fixed in e8a421a: cmd/factory/inbox_test.go:158 runs `factory inbox`, the session's push exits non-zero and origin holds its `docs/T-2-file` commit |
| Not checked: AC-6's decision merge has no end-to-end test (`internal/tools/merge.go`) | left: merge.go unchanged since |
| Not checked: AC-1 to AC-7 tested through `runner` functions and rendered steps, not the binary | left |
| Not checked: AC-3's plan, revise-item, questions and owner judge cases checked by `after:` lists; AC-8's owner judge pull request untested end to end | left |
| Not checked: AC-7's runner tests on a claimed bug, not a `commented` item | left (see above) |
| Not checked: `replies` fails under `--offline` with `forge: github` (D-097 §2) | left |
| Not checked: known limits of D-096 (shared `.git/config`, credential files, the gate runs as the operator) | left |
| Not checked: under `forge: none` the merge tool trusts `gate.md`'s `result: pass` by substring | left |
| Not checked: the by-hand run with a real `claude` was not done | left |
| Not checked: the `merge` step's session does nothing but end (D-095) | left |

## Findings

- Nit: internal/tools/replies.go:99: the skip of a thread the file names a second time (`seen`, 3f4a333, D-097 §3) has no test; add a case to `TestTheRunnerPostsTheReplies` whose file names `PRRT_a` twice and assert one post.
- Nit: docs/decisions/D-097.md:18: §3's last sentence and §4's "after a failed post an untracked file keeps only the replies not posted" say the same thing twice; keep one.
