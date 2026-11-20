## Summary

`steps/item.md` now tells a session the criteria rules (met on the item's branch, base-read effects checked on the adapter file plus `[tried] after the merge`, fails on the base without the change, a reproducing test for flaky bugs, `file:line` for claims) and D-005 §3's five owner-question cases, and where notes go for kinds in `skip_plan_kinds`. `skills/sf-item/SKILL.md` is regenerated. The tests judge passed 3ea3876 with no findings. No branch commits outside `docs/work-items` since that verdict, so `/code-review` and the acceptance reviewer did not run.

Test plan: `factory gate T-065` (`make check` and `make smoke`) passed at 95451f5.

Gotchas: the D-005 §3 list lives in two steps (`steps/item.md`, `steps/judge-questions.md`); the `T-065 AC-3` test checks they agree, so change both together.

## Not checked

- Nit: AC-3's "and only those" is checked by the five cases being present and "scope, safety or privacy" being gone, not by proving the step lists no sixth case; a sixth case would be prose a reviewer reads, and the rule's list is five bullets under one sentence.
- Nit: whether a real `sf-item` session's next items pass `sf-judge-spec` is the item's measure after the merge (its Notes), read by a retro on kaze-webapp, not a criterion here.
