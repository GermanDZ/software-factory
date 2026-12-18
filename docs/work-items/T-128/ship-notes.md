# T-128 ship notes

## Summary

`make bench B=replay` re-runs ten merged items of this repository from their parent commits and scores each run with the tests that merged and the later bug tests of its lines (D-223). The base merged cleanly (already up to date), no commit outside `docs/work-items` follows the tests verdict's sha (c7f0904), so `/code-review` and the acceptance reviewer were not run. The tests judge's finding line (a `skip` counted as `fail`) is a Nit in the verdict and is carried by the pull request.

Test plan: `make check` (run at this head); the `-reference` run over the ten pins by hand on 2026-12-18.

Gotchas: a replayed case's nested `factory` reads `origin/main`'s adapter, and bug tests calling helpers their fix added read `build` (docs/gotchas.md, Running sessions).

## Not checked

- Nit: the replay makes its output directory before it checks the arms and the pins, so a refused `ARM=` or a wrong pin leaves `O` empty behind it. The acceptance test of AC-4 walks `O` after a refusal and fails when it does not exist, so the order follows it (D-223 §2).
- Nit: the plan's Facts listed no bugs for T-076; decision §3's line rule, as built and as `TestReplayCasesPinned` reads it, gives BUG-036 and BUG-046, and the pins are the rule's (D-223 §3).
- Nit: BUG-034's three tests (T-097) and BUG-036's (T-076) read `build` on every result, the merge included, since they call test helpers their fixes added and helpers are not carried (D-223 §4). The cases are kept: their own tests pass on their merges; the plan's "drop or replace" was not taken, to keep the ten the decision names.
- Nit: the line rule blames only files the item's merge changed, so a file renamed after the merge is not followed (D-223 §3).
- Not run: a real replay (`make bench B=replay` with real sessions), which spends money and is the owner's. The `-reference` run over the ten pinned cases was run by hand on 2026-12-18; its counts are in `benchmarks/README.md`'s replay section (the plan's `benchmarks/replay/README.md` is that section, beside the other benchmarks).
