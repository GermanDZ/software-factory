# T-122 ship notes

## Not checked

- Important: every engine with a forge now pays the whole listing (up to 1000 pull requests with their bodies, paged by `gh` 100 at a time) on its first pull request read, so a single-item command (`factory brief`, `factory state`, a tool's `Engine.Ref`, each round of `factory run`) pays more than the one or two `--head` lookups it made. The item's scope and its draft decision chose one listing per engine; the body stays because `Engine.namesHead` reads it on the shipped path. Recorded in D-201's consequences for the owner judge; not timed online, since this session holds no forge credentials.
- Important: past 1000 pull requests, `factory status` pays the listing plus one `--head` call per branch the listing misses (every claimed branch with no pull request yet), more than before. The item's notes chose the per-branch fallback for a branch the bounded listing misses (AC-3); skipping the listing past the bound or asking the missed branches in one query is a later item. Recorded in D-201.
- Nit: one failed listing marks every branch `pull request lookup failed` where one failed lookup marked one branch; AC-4 and D-201 §3 ask for exactly this, so no per-branch retry was added.
- Pre-existing: pull requests are matched to branches by head branch name alone, as `gh pr list --head` already did, so a fork's pull request from a branch of the same name reads as the item's. Not in T-122's scope.
