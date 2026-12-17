BUG-045 adds the missing test for the 429 case: after a 429-refused session and the wait, an item that owes no step is not run again and the run picks the next (`internal/runner/pace_test.go`), with the process view updated. The guard from BUG-043 already covered it, so no runner fix was needed.

Summary of review: the item read `verified` and no commit outside `docs/work-items` follows the tests verdict's sha (24656d1), so `/code-review` and the acceptance reviewer did not run here.

Test plan: `make check`.

Gotchas: none.

## Not checked

- Nit: nothing left unfixed; the tests verdict lists no findings.
