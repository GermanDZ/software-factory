# T-107 ship notes

Summary: `factory claim` now fetches the origin's `<type>/<ID>*` branches for the four branch types whatever the clone's refspec, so a `--single-branch` clone sees the holder after a lost race (AC-1). The base merged clean (up to date); the tests judge passed d35a276 and no commit outside `docs/work-items` came since, so `/code-review` and the acceptance reviewer did not run. The verdict lists no findings.

Test plan: `make check` green at the head.

Gotchas: claim's fetch maps refs temporarily and drops the unmapped ones after the claim (`dropUnmapped`); don't widen `remote.<name>.fetch`.

## Not checked

- Pre-existing: the engine lists branches under `refs/remotes/origin/` alone (`internal/state/state.go`), so with a base on another remote (`base: upstream/main`) claim's fetch brings the holder's branch and the engine still does not read it. Out of T-107's scope, which keeps the engine's branch reading.
- Pre-existing: `factory next-id` (and `factory file` through it) in a `--single-branch` clone fetches the base alone, so an id held only on another clone's pushed item or filing branch is not counted. Out of scope (claim's fetch only); belongs with the later item the item's Notes name for `status` and `state`.
- Pre-existing: a successful claim in a `--single-branch` clone leaves its own branch with no `refs/remotes/<remote>/<branch>` (a push makes a tracking ref only where a fetch refspec maps it), so `factory pr` and `merge` read no tracking ref there. Out of scope; the same later item.
- Nit: `<type>/<ID>*` also fetches neighbours (`T-1*` reaches `T-10..T-199`), with their history in a shallow clone. They are deleted after the claim (`dropUnmapped`); a narrower set needs an exact `<type>/<ID>` refspec, which fails the whole fetch when the origin lacks it, or negative refspecs (git 2.29), which D-199 does not take.
- Nit: the four branch types are process.md §3's (`claimTypes`); an adopted repository whose items live on other prefixes is not reached in a `--single-branch` clone. D-199 names the limit.
- Nit: a failed claim fetch's error echoes the four `-c` refspecs before git's reason, as the `git` helper prints every argument; the reason is still in the message.
