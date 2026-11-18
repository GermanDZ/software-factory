---
judge: spec
verdict: fail
sha: 5903fe12d4629c23b9147a2822b4683f19922207
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is a line of `docs/vision.md` a test here reads |
| 2 one session's worth | yes | one vision row, as a chore |
| 3 scope in and out | no | title; Scope "Also here, when the person-started run…" |
| 4 no open call | no | Notes "Draft decision … a person starts `factory adopt`"; Scope second bullet; Notes "Later item" |
| 5 within the vision | yes | D-084 §1 adds bugbunny-sim to the measure; the row stays a target |

## Findings

- 4 no open call, Notes "Draft decision (agent's choice): a person starts `factory adopt`" with Scope's second bullet and Notes "Later item": the item leaves open when it is done. The draft decision says the item "waits as needs-person meanwhile" and Scope takes in `steps/adopt.md` fixes "when the person-started run shows the adopt step wrong", so T-038 would stay open across the person's `factory adopt` run; yet the pilot item, which holds that run's outcomes (its AC-1 is the adoption pull request), is `depends_on: [T-038]`, so it cannot start until T-038 is done, and no adopt run happens while T-038 is open. Also `needs-person` is reached only by an owner judge's `person` verdict (docs/design.md, state table), so a chore's build cannot make the item wait there. A build or ship session would reopen the call. Smallest rewrite: say T-038 is done once the vision row (and the pilot record's template, if kept) ships; move "a person starts `factory adopt`, then `factory run`" and any `fix(adopt)` commits to the pilot item's Notes; drop "the item waits as needs-person meanwhile" from T-038.
- 3 scope in and out, title: the title still promises "adopted by factory adopt, with one GPX import item taken from ready to merged by factory run there", which Scope now puts outside this item (in the later pilot item); docs/process.md §1 has the title say what changes for whom. Smallest rewrite: retitle to what this item delivers, e.g. "The vision names bugbunny-sim as the first `factory adopt` target (D-084), and the pilot run to adopt it and merge one GPX import item is filed", and keep the adoption-and-run wording for the pilot item's title.
- 3 scope in and out, Notes "The build session of this item prepares and checks only (the vision row, any `steps/adopt.md` fix, the pilot record's template)": the pilot record's template and filing the pilot item are work the build does that neither Scope nor a criterion names. Smallest rewrite: list both in Scope's "Here" bullets (filing the pilot item through `factory new item` with the criteria in Notes, and, if kept, `docs/work-items/T-038/pilot.md`'s headings), or drop the template and leave the record's form to the pilot item.
