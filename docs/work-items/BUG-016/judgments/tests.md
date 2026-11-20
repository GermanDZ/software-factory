---
judge: tests
verdict: pass
sha: bfa892818b3390cbf412b35f9262baba1be1e8b7
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/bugbunny_test.go:108` (TestPilotFiledReadsTheFilingCommit, "BUG-016 AC-1: …") | `ok  github.com/GermanDZ/software-factory/tools/process 5.168s` (--- PASS: TestPilotFiledReadsTheFilingCommit) |
| AC-2 | `tools/process/bugbunny_test.go:119`, `:144` ("BUG-016 AC-2: …", both subtests) | `ok  github.com/GermanDZ/software-factory/tools/process 5.168s` |
| AC-3 | `tools/process/bugbunny_test.go:167` ("BUG-016 AC-3: …") | `ok  github.com/GermanDZ/software-factory/tools/process 5.168s`; `TestBugbunnySimIsTheFirstAdoptTarget` PASS at HEAD |
| smoke | `make smoke` | `smoke: pass` |

On base: every row reads green on 34cfd5f. That is expected here. The change is test-only: the fix is `pilotFiled`/`pilotFiling` inside `tools/process/bugbunny_test.go`, so laying the branch's test file over the base puts the whole fix on the base. To check that the change matters, I ran it by hand. On a clone of HEAD with one more commit that sets T-057 `status: done`, `depends_on: [T-038, T-058]` and a title without "GPX import item", `go test -count=1 -run TestBugbunnySimIsTheFirstAdoptTarget ./tools/process` passed (`ok … 3.146s`). With `origin/main`'s `bugbunny_test.go` restored on the same clone, it failed: `bugbunny_test.go:63: 0 items depend on T-038 alone and name bugbunny-sim; want 1`. So the assertions fail without the change.

AC-1 and AC-2 use real temp git repositories and parse the committed blob. The AC-2 cases add a later "fix" commit, which shows that the filed version, not the live file, is what gets checked. Each case asserts its named problem text (`status "in-progress"`, "lacks \"`factory run`\"", `docs/notes.md … want the item file alone`).

Diff: D-108 is new and appended, not an edit. Its owner judgment is at `docs/decisions/judgments/D-108.md`. `docs/gotchas.md` gains the matching line. No architecture view names `bugbunny_test.go`, so none goes stale. The item's `status: in-progress` claims nothing beyond the tests.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit (ship-notes Not checked): the old test required the pilot's file to be added by exactly one commit in the whole history; `pilotFiled` checks only the docs(T-038) commit that filed it (e2ec07c) | left |

## Findings

- Nit: tools/process/bugbunny_test.go:167: the BUG-016 AC-3 subtest runs `pilotFiled` on the clone, not `TestBugbunnySimIsTheFirstAdoptTarget` itself (its `factory status --json` half still reads `root`), so the automated test covers the criterion's "go test … passes on a clone" only through the shared helper; I verified the full test on such a clone by hand. The smallest fix is to run the T-038 AC-2 subtest's body against a dir parameter, or `go test -run` inside the clone.
