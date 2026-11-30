## Summary

`factory pr` now adds only the template's missing sections after notes that hold some of its headings, so the body no longer holds the template twice; the ship step tells the session to write an inapplicable section as not applying. No commit outside `docs/work-items` since the tests verdict at e5f1299, so `/code-review` did not run again and no reviewer agent ran. `make check` is green after merging origin/main (already up to date).

## Test plan

`make check` (lint, every test, build): pass.

Gotchas: a fix to `steps/ship.md` needs `go test ./steps -update`, and any fix outside `docs/work-items` sends the branch back to the tests judge.

## Not checked

- Nit: notes that end inside an open code fence or a multi-line HTML comment hide what `pr` appends after them, now the template's missing sections as well as `Closes #…` and `## Decisions`. This happened before the change too (the code review's finding), and `pr` does not repair the notes' markdown; left as is.
- Nit: a missing section runs from its `## ` heading to the template's next `## ` heading, so the template's last section also takes any footer after it (a `---` rule, a closing box). The item defines a section that way (D-154 §1); ending one at a `# ` heading or a rule is a later item's call.
- Nit: notes holding a single heading the template shares (say `## Summary`) and ignoring the rest get the other sections after them, without the template's preamble. This is the boundary the item draws (some headings, not none; D-154 §1, §2), and `TestPRTemplateUnfilled`'s "notes lacking two headings" case holds it.
- Nit: `steps/ship.md:140` says "those pr writes itself" with `pr` unquoted (the tests judge's nit). Fixing it is a change outside `docs/work-items` that would send the branch back to the tests judge for a one-word wording change; left as is.
