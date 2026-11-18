---
judge: tests
verdict: pass
sha: 7fc4532cd5e1b055449c6b98d4186d6d1cdb6ddf
---

## Criteria

Every criterion is red on the base (`factory evidence T-036`, On base at b236bd2: `red (fails)` for each; the base binary has no `adopt` command and no `status --base`, and `internal/runner` has no `Adopt`). Result lines from `go test -count=1 -run 'TestAdopt' ./internal/runner ./cmd/factory`.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/adopt_test.go:106` (checkout's branch, index, porcelain status and stash list equal before/after with a modified, an untracked and a stashed file; the session's `pwd` is the new worktree; one sha on origin; one `pr create`; one `advanced` run-log entry with its worktree), `cmd/factory/adopt_test.go:68` (the binary prints `branch chore/adopt-factory` and the URL), `cmd/factory/adopt_test.go:105` (a relative repo path) | `--- PASS: TestAdopt (9.74s)`; `--- PASS: TestAdoptCommand (4.23s)`; evidence: pass, On base red (fails) |
| AC-2 | `internal/runner/adopt_test.go:162` (gate after the worktree command in a scratch worktree, `FACTORY_SOURCE` the checkout, the gate reads the `.env` the worktree script copied, scratch tree gone), `internal/runner/adopt_test.go:191` (seven failing modes: broken item, no items, `test` without `{paths}`, missing `scripts/smoke`, non-executable script, red gate, red worktree command; each names the check and its output, logs one `stuck` entry, leaves origin's branch as pushed), `cmd/factory/adopt_test.go:81` (binary exits non-zero naming `gate check`; `status --base` and `--fetch status --base` read the branch's item), `cmd/factory/adopt_test.go:120` (`--base` refuses `--config` and a non-remote-tracking ref) | `--- PASS: TestAdopt (9.74s)`; `--- PASS: TestAdoptCommand (4.23s)`; evidence: pass, On base red (fails) |
| AC-3 | `cmd/factory/adopt_test.go:167` (the binary's `adopt --brief` stdout, with no session run and no worktree made, and `skills/sf-adopt/SKILL.md`, each carry the adapter with `test_globs` per stack, the four `scripts/<name>` commands, the one dispatcher, `AC-n` criteria, `decisions:`, `docs/factory.md`, the adoption decision and the line against outside actions; the phrases are the step's text, rendered by the binary) | `--- PASS: TestAdoptBrief (1.12s)`; evidence: pass, On base red (fails) |
| AC-4 | `cmd/factory/adopt_test.go:196` (after a real `factory adopt --offline` with a fake session writing an item with a Notes owner question and a proposed decision, `status --base origin/chore/adopt-factory --json` reads D-001 `proposed` → `sf-judge-owner` and T-001 `ready` → `sf-judge-spec`; the brief names a deploy, a secret, a sibling's contract as a Notes question or a proposed decision) | `--- PASS: TestAdoptBrief (1.12s)`; evidence: pass, On base red (fails) |
| AC-5 | `internal/runner/adopt_test.go:228`, `:241`, `:246`, `:251`, `:258` (adapter on the base, pushed branch, local branch, open pull request, `gh` failing: each refused naming it, no session, no run-log line, no worktree), `cmd/factory/adopt_test.go:130` (binary exits non-zero naming `an adapter on origin/main`, no session) | `--- PASS: TestAdopt (9.74s)`; `--- PASS: TestAdoptCommand (4.23s)`; evidence: pass, On base red (fails) |
| smoke | `make smoke` | `smoke: pass` |

Also run: `make lint` clean; `go test -count=1 ./tools/process ./steps ./internal/adapter` ok (architecture views, scenarios and the generated skill in sync).

## Earlier findings

No earlier tests verdict on this branch. The `## Not checked` lines in `ship-notes.md` (written in 2b9c20b); the only commit since outside `docs/work-items` is 7fc4532, which touches `docs/decisions/` only, so none of the files they name changed.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: the gate check runs the unmerged branch's `commands.worktree` and `commands.gate` with the operator's environment, no sandbox, no pinning of the pushed sha (2b9c20b) | left: AC-2 requires running them; the physical view's trust boundaries record it |
| Nit: the commands check accepts any text after `scripts/<name> `; `test` and `smoke` are not run (2b9c20b) | left |
| Nit: worktree command and gate have no overall timeout (2b9c20b) | left |
| Nit: the scratch worktree is detached, so a gate reading the branch sees `HEAD` (2b9c20b) | left |
| Pre-existing: `adapter.DefaultBranch` falls back to `main` without `origin/HEAD` (2b9c20b) | left |
| Nit: `shellIn` repeats `tools.childEnv`'s PATH filter; `AdoptBrief`/`adapterForAdopt` repeat `Inception`'s rendering (2b9c20b) | left |
| Not run: a real `factory adopt` session (D-083, now D-084) (2b9c20b) | left |

## Findings

- no findings
