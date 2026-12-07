---
judge: tests
verdict: pass
sha: d4873663a4009e39ca1b4f2eeaa1e23d74ec2a4f
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/forgenone_test.go:92` (`TestForgeNoneAsksNoPullRequest/BUG-028 AC-1: …`) | `--- PASS` (0.82s); `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 1.214s`; on base: `--- FAIL` |
| AC-2 | `cmd/factory/statustest/forgenone_test.go:112` (`…/BUG-028 AC-2: …`) | `--- PASS` (0.82s); on base: `--- FAIL` |
| AC-3 | `cmd/factory/statustest/forgenone_test.go:130` (`…/BUG-028 AC-3: …`) | `--- PASS` (0.76s); on base: `--- FAIL` |
| AC-4 | `cmd/factory/statustest/forgenone_test.go:143` (`…/BUG-028 AC-4: …`) | `--- PASS` (0.89s); on base: `--- FAIL` |
| smoke | `make smoke` | `smoke: pass` |

Every criterion's subtest fails on its own on the merge base c7a593c with the branch's test file laid over it (each `--- FAIL` line seen in `factory evidence BUG-028`'s run), so none passes without the change. Each runs whole factory commands (`status --all`, `--json status --all`, `state`, `brief`) through `factorytest.ShipRun` on a real clone with a pushed `fix/T-1-claim-it` and a pushed `docs/D-1-judge`, with a fake `gh` on PATH that logs and exits 4; the assertions read the command's own output and the fake's log. The forge-github companion subtest passes with the same fixture and still sees the note on T-1's and D-1's rows and a `pr list` call, so the fixture does reach the lookup and the fix is scoped to forge none. `TestReviewThreadsOnTheBinary` (`cmd/factory/prtest`), whose forge-none case the branch rewrote to expect `verified` and no `gh` call, passes (`ok … prtest 3.573s`); that change is the consequence D-174 records, accepted by the owner judge.

Docs: `docs/architecture/process-view.md` names the new rule in the status row and in the `gh` failure row; `cli.go`'s comment on `newEngine` states it. D-174 is a new file; no decision was edited. The item's `status: in-progress` claims nothing the tests do not show.

| Rule | Holds |
|------|-------|
| R-3 | partly: the file is in `statustest` and every test and subtest calls `t.Parallel()`, but `rowOf`, `ghCalls`, `lookupFailed` and `exit4FakeGH` do not carry the file's `forge` prefix (Nit below) |
| R-4 | held: the only change under `cmd/factory/internal/cli` is the `a.Forge != "none"` condition; no `os.Stdout`, `os.Getenv` or bare `exec.Command` added |

## Findings

- Nit: cmd/factory/statustest/forgenone_test.go:68: helpers `rowOf`, `ghCalls` (:77) and constants `lookupFailed` (:20), `exit4FakeGH` (:14) are not named with the file's `forge` prefix, as R-3 asks so parallel branches' files in `statustest` compile together; rename them `forgeRowOf`, `forgeGHCalls`, `forgeLookupFailed`, `forgeExit4GH`.
