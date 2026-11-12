# T-010 ship notes

The tests verdict (pass, 45d6acf, no findings) held when the ship step began. Merging origin/main brought the spec judge (T-008), which sends a ready bug to `sf-judge-spec` before `sf-build`; two of this branch's tests (`internal/runner/models_test.go`, `cmd/factory/models_test.go`) then ran the spec judge instead of the build and failed. The fix (0eea256) makes their adapters list `judges: [questions, tests]`, as the other runner tests do. It touches only tests, but it is outside `docs/work-items`, so the branch goes back to the tests judge before `factory evidence` and `factory pr`. Conflicts in `logical-view.md`, `scenarios.md` and `design.md` were resolved by hand: this item's scenario is now 22, the spec judge's stays 21. The gate passes at db7ba6b, smoke passes.

Gotchas: `cmd/factory`'s tests take 5 to 10 minutes on a loaded machine and the go default timeout is 10 minutes; the gate failed twice on that (a panic at 602s, not an assertion) before passing on a quieter machine.

## Not checked

- `/code-review` on the one commit since the verdict (0eea256, test setup only): not run, because the branch returns to the tests judge, which reads that commit.
