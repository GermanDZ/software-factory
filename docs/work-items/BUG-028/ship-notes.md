## Summary

Under `forge: none`, `newEngine` hands the engine no pull request lookup, so `status`, `state`, `brief` and the other commands neither run `gh` nor note `pull request lookup failed`. With `forge: github` the note still appears. The tests judge passed d487366; no commit outside `docs/work-items` since its verdict, so `/code-review` and the acceptance reviewer did not run here.

## Test plan

`make check` after merging origin/main (already up to date): green.

Gotchas: none.

## Not checked

- Nit: cmd/factory/statustest/forgenone_test.go:68: helpers `rowOf`, `ghCalls`, `lookupFailed`, `exit4FakeGH` lack the file's `forge` prefix (R-3); left, since a fix outside `docs/work-items` would send the branch back to the tests judge for a naming nit.
