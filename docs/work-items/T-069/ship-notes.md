# T-069 ship notes

Summary: the tests judge passed the branch at 6c105e1 with no findings. No commits outside `docs/work-items` since that verdict, so no `/code-review` and no acceptance reviewer ran here. The gate passed at d553590 (make check and smoke). AC-1 and AC-2 pass; AC-3 is `[tried]` and ships open, waiting for a person's timing.

Test plan: `factory gate T-069` (make check, smoke), `factory evidence T-069`.

Gotchas: `factory evidence` prints FAIL lines from its "on base" run; they are the expected red, not a failure.

## Not checked

- Nit: AC-3 (wall-clock of `make test-fast` against `make test` on an 8-core Mac) is a `[tried]` criterion; no one has timed it yet.
