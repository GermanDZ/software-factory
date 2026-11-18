# Ship notes: BUG-017

Summary: the tests verdict holds for this head (`verified`, passed at 8f255a0). No commits outside `docs/work-items` since its sha, so `/code-review` and the acceptance reviewer did not run. The gate passed at 0f0d186 with smoke.

Test plan: `factory gate BUG-017` (`make check`, `make smoke`), `factory evidence BUG-017`.

Gotchas: none new.

## Not checked

- Nit: docs/gotchas.md:158: the edited line runs two sentences together ("starts at the real now A 429's reset…"), missing a period after "real now". Left: a fix outside `docs/work-items` would send the branch back to the tests judge for punctuation alone.
