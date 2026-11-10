---
judge: tests
verdict: fail
sha: 5ab8ebcbc72885aa9f8a3cbfa4f83155191703e4
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:79` (TestGate) | `--- PASS: TestGate (8.17s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 20.397s` |
| AC-2 | `cmd/factory/ship_test.go:249` (TestEvidence) | `--- PASS: TestEvidence (4.69s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 20.397s` |
| AC-3 | `cmd/factory/ship_test.go:387`, `cmd/factory/ship_test.go:431` (TestPR) | `--- PASS: TestPR (7.00s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 20.397s` |
| AC-4 | `internal/brief/brief_test.go:116` (TestBrief) | `--- PASS: TestBrief/T-013_AC-4:_… (0.24s)`; `ok github.com/GermanDZ/software-factory/internal/brief 1.926s` |

Run with `go test -count=1 ./cmd/factory -run 'TestGate|TestEvidence|TestPR' -v` and `go test -count=1 ./internal/brief ./steps -v`, at the sha above.

AC-2, AC-3 and AC-4 hold: each test runs the real binary (or `brief.Build` on the real-git fixture) and asserts on output the code produced (rows with git grep's file:line and the command's exit, a fake `gh`'s logged create then edit, `ls-remote` on the bare origin, `shipped.md` at the branch, no second commit, the rendered brief with the tool calls and without the old mechanics). D-021 is a new `proposed` decision, nothing accepted is edited; process.md §5, gotchas and the views are updated; the item's status is `in-progress`, which claims nothing beyond the tests. The plan puts every AC-n in a stage with file:line facts and no owner questions.

## Findings

- cmd/factory/ship_test.go:39-42: AC-1's "fetches" is not proved: `shipRepo` pushes the base's later commit from the clone `w` itself, and `git push` already updates `w`'s `refs/remotes/origin/main` (shared with the worktree), so deleting the `git fetch` in `internal/tools/gate.go:57` still passes the test; the smallest fix is to make the later commit on `origin/main` from a second clone of the bare origin (or push it with `git push origin main` and then `git update-ref refs/remotes/origin/main <old sha>` in `w`) so only gate's fetch can bring it, and keep the `shipAncestor(w, "origin/main", branch)` assertion.
