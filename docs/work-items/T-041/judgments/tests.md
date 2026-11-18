---
judge: tests
verdict: fail
sha: 4ebabd3458f9a43d6b13cc3776c5db0f96c3e3cf
---

## Criteria

`factory evidence T-041` at 4ebabd3: every row `pass`; every `On base` reads `red (does not build)` (the tests use `credentialVars`, `Ctx.Runner` and the new tools, which the base lacks). That red is weaker than a failed assertion. So I read each assertion myself: each one checks what the runner or a tool produced (origin's refs read with `git for-each-ref`, a fake `gh`'s argv log, the run log's `tools` and `error`, the fake session's recorded argv, environment and exit codes, a rendered step). None checks a value the test handed in. The base passes `--allow-cmd gh` rules through, sets no `cmd.Env`, has no `push`/`open-pr`/`replies`/`merge` tools and no after lists, so each assertion would fail on the base's code.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/locked_test.go:80`, `:94` (`TestASessionHoldsNoCredentials`; through `Step`, `Run`, `File`, `Retro`) | `--- PASS` ×2; `ok github.com/GermanDZ/software-factory/internal/runner 31.418s` |
| AC-2 | `internal/runner/locked_test.go:103` (pushes exit non-zero, origin refs unchanged, commit 0, under `Step` and `Run`) | `--- PASS`; same `ok` line |
| AC-3 | `internal/runner/credentials_test.go:117` (judge-spec pushed end to end; build not pushed; the other steps by their `after:` lists), `internal/runner/file_test.go:96`, `internal/runner/retro_test.go:115` | `--- PASS`; evidence `pass` for all three |
| AC-8 | `internal/runner/credentials_test.go:225` (filing and retrospective `pr create` in the fake forge's log) | `--- PASS` |
| AC-9 | `internal/runner/credentials_test.go:162`, `:244` (`push ok`; a pre-receive refusal gives `tool push` in `error` and the outcome the engine reads) | `--- PASS` |
| AC-4 | `steps/locked_test.go:11` (every step rendered with `Runner: true` under both forges and both merges; skills keep the push). I also checked by hand that `brief.Build` sets `Runner: true` (`internal/brief/brief.go:576`). `bin/factory --offline brief T-041 --step <s>` for build, ship, plan, judge-spec, revise-item, judge-questions and judge-owner prints no forge command in `## The step`, and plan's says "the runner pushes" | `ok github.com/GermanDZ/software-factory/steps 0.215s` |
| AC-5 | `internal/runner/ship_tools_test.go:78` (the body holds `## Evidence`; `factory/gate` success posted at origin's head sha) | `--- PASS` |
| AC-6 | `internal/runner/ship_tools_test.go:95` (`pr merge 7 --merge`, `merge ok`; red gate not merged; the decision path is not tested, see Earlier findings) | `--- PASS` |
| AC-7 | `internal/runner/credentials_test.go:289`, `:305` | `--- PASS` ×2 |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

No earlier tests verdict on this branch. The earlier lines are from `ship-notes.md`'s `## Not checked`, written in 1b9bb18. Since then, 4af08c7 changed only `internal/tools/replies.go`.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: AC-6's decision merge has no end-to-end test; the decision path in `internal/tools/merge.go` is untested (1b9bb18) | left (`merge.go` unchanged since) |
| Important: AC-1 to AC-7 tested through `runner.*` and AC-4 by rendering steps, not through the `factory` binary (1b9bb18) | left |
| Important: AC-3's plan, revise-item, questions and owner judge cases checked by their `after:` lists; the owner judge's pull request (AC-8) has no end-to-end test (1b9bb18) | left |
| Important: `replies` posts to any thread id the session writes; its partial-failure rewrite of `replies.json` has no test (1b9bb18) | still stands: 4af08c7 changed `replies.go` (symlink refusal) and fixed neither part. The loop at `internal/tools/replies.go:83` still posts any well-formed id, and no test covers the rewrite or the new symlink refusal |
| Important: known limits recorded in D-096 (shared `.git/config`, hooks, credential files on disk, gate runs branch code) (1b9bb18) | left |
| Nit: under `forge: none` the merge tool trusts `gate.md`'s `result: pass` by substring (1b9bb18) | left |
| Nit: the by-hand run with a real `claude` was not done (1b9bb18) | left |
| Nit: the `merge` step's session now does nothing but end (1b9bb18) | left |

## Findings

- Important: internal/tools/replies.go:83: `replies` posts a reply to any thread id a session writes into `replies.json`, not only the item's own review threads, so a session misled by forge text can still comment on any pull request thread the operator's token reaches, which is one of the harms the item's Why names; the file changed in 4af08c7 and the partial-failure rewrite and the new symlink refusal still have no test. Smallest fix: before posting, drop or refuse any reply whose thread is not in `env.Engine.Of(id).Threads` (the engine's `LookupThreads`), and add a test with a foreign thread id, a failing second post and a symlinked file.
- Important: docs/gotchas.md:148: still says `Bash(gh:*)` is dropped "unless the operator passes `--allow-cmd gh`", but since D-096 a `gh` rule is dropped for every runner session but adopt's, whatever `--allow-cmd` says. Smallest fix: say the flag passes `gh` only to `factory adopt`'s session, citing T-041 and D-096.
- Nit: internal/runner/credentials_test.go:270: AC-7's test runs the build on an item that is not `commented` (no review threads, no pull request), whereas the criterion says "on a `commented` item". The tool does not read the state, so the outcome holds; a commented fixture (as in `cmd/factory/review_threads_test.go`) would match the criterion's wording.
- Nit: internal/runner/file_test.go:96: AC-3's filing is pushed end to end through `runner.File` only. The inbox's filing under `factory run` (`fileIssue`, which the plan said to test) shares `runner.file`'s `pushFiled` but has no test of its own.
