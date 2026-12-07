# T-097 ship notes

## Summary

`factory overrule <D-n> "<the owner's call>"` writes an accepted decision superseding the named one and pushes it on `docs/<new>-overrule-<D-n>`, through `tools.Overrule`, which the dashboard's overrule now calls too.

The base merge was a no-op (`Already up to date`; the fetch could not reach the forge from this session, so origin/main is as last fetched). The tests judge's verdict (pass at d3a0e8c, no findings) holds. The branch has no commits of its own outside `docs/work-items` since that sha, so `/code-review` did not run.

Test plan: `make check` green (lint, every test, build).

Gotchas: an overrule's id comes from `NextID`, so a second overrule in one fixture gets the next id; use a fresh fixture per case.

Owed checks: None. No criterion is `[tried]`.

## Not checked

- Pre-existing: an overrule does not look for an unmerged `docs/<D-n>-judge` branch; if the owner judge has already pushed a verdict for the decision, the judge branch and the overrule branch both edit its status line, and whichever merges second conflicts. The dashboard's overrule did the same before T-097; refusing or warning is a change to what an overrule means, left for its own item.
- Pre-existing: the new decision's id comes from `NextID` with nothing reserving it, so two overrules of different decisions run at the same moment (two clones, or the dashboard and the command) can both write the same `D-n`, on branches with different names. `next-id` has always had this race across clones (gotchas: take the id right before writing, push soon after); the overrule pushes within the same command, which narrows it but does not close it.
