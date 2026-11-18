# Ship notes: T-038

## Summary

The vision row names bugbunny-sim (D-084) and the pilot item T-057 is filed. The gate passed at the head after the base's merge; the smoke passed. The tests verdict (pass at c532c83) holds for this head, and no commit outside `docs/work-items` came after it, so `/code-review` and the acceptance reviewer did not run.

Test plan: `factory gate T-038` (`make check`, `make smoke`), `factory state T-038` (verified), `factory evidence T-038`.

Gotchas: T-038 never starts `factory adopt` or `factory run`; the pilot item T-057 holds the real run.

## Not checked

- Nit: tools/process/bugbunny_test.go:79: AC-2's "the criteria Notes \"Pilot item\" lists" is checked only as the ids AC-1 to AC-16, not as their text; by reading, T-057's sixteen criteria match the Notes list one for one (AC-7 reworded, same outcome). Left: a test comparing each clause would only restate the Notes.
