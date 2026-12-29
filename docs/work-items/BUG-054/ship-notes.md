# BUG-054: ship notes

`factory run` now gives every session and tool a staticcheck cache of its own, inside the run's cache: under the same cap and removed with it. A sandboxed session gets one under its own `TMPDIR` (D-265).

The item read `verified` after merging origin/main (already up to date), and no commit outside `docs/work-items` follows the tests judge's pass at 2f5cb75, so this ship ran neither `/code-review` nor the acceptance reviewer. The verdict lists no findings.

Test plan: this session ran no tests. The tests judge ran the criteria's tests, `make smoke` and `./tools/process` (`judgments/tests.md`); the gate is the runner's `gate`.

Gotcha: a factory run's gate has `STATICCHECK_CACHE` set, so a command test that inherits its environment must strip the variable.

## Not checked

- Nit: the real effect on the operator's `~/Library/Caches/staticcheck` was not measured, since the tests' fakes write where staticcheck would; after the merge, rebuild `bin/factory` and read `du -sh` of it beside BUG-049 AC-7's try.
- Nit: the evidence's mutants column says nothing for any criterion (0/0: the mutants made did not compile).
