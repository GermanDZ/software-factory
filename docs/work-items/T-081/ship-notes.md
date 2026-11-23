# T-081 ship notes

## Summary

The base was merged (already up to date; `git fetch` could not reach the forge here, so the base is as last fetched). `make check` is green at the head. The tests judge's pass at 004b0b5 holds and no commit outside `docs/work-items` follows it, so `/code-review` and the acceptance reviewer did not run. The judge's helper-name Nit is carried by the pull request and left: a rename is a code change that would send the branch back to the judge for a cosmetic gain.

Test plan: `make check` (lint, every test, build).

Gotchas: the study section prints nothing until a repository declares `product:` (T-082).

## Not checked

- Nit: a `git ls-tree` failure reading `<product.dir>/studies` at the base is now a stderr note (`factory: study reports not read: …`) in `log --outcomes` and a line in the retro's outcomes text, as a failing forge is; no test triggers it, since a valid `product.dir` at a resolved base does not make `ls-tree` fail.
- Nit: an item at once taken on the base and given another `finding:` on its branch prints a stray line (`not on the base`) beside its count; D-146 §4 counts the base's copy and reports the branch's, by design.
- Nit: an item whose `finding:` is malformed is in `Engine.Broken`, so the study section neither counts nor lists it; it reads `unready` in `factory status` with the parse error, which is where its fix is asked for (D-146 §1).
- Pre-existing: the item's Scope names the vision's measure; `docs/vision.md`'s "Study findings the owner takes" row already names `factory log --outcomes` (T-081) and the done, parked and reworked counts, so it was left as written (the plan's Facts).
