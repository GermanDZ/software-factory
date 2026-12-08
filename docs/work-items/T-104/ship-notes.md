# T-104 ship notes

`factory evidence <ID> --read-only` prints a built item's evidence table from `origin/<branch>` in a detached scratch worktree, with no item worktree and no commit; without the flag the refusal now names it. The tests judge passed 7d75c11 and no commit outside `docs/work-items` has landed since, so `/code-review` and the acceptance reviewer did not run. origin/main could not be fetched here (no forge credentials); the merge was already up to date with the local ref.

Test plan: `make check` (lint, every test, build) passed after the merge.

Gotchas: `--read-only` does not fetch; fetch before reading a pushed branch.

## Not checked

- Nit: `--read-only` on a done item no branch claims reads the merged path (the base's tip), as without the flag, and says nothing about the flag. Left: the merged path is already read-only and commits nothing, D-185 §2 and the scenario say so, and the item's scope keeps the merged path unchanged.
- Nit: an adapter override or a `factory-tool-evidence` on the path now receives `--read-only` when a person passes it, since an override takes its built-in's arguments (`ArgsOf`), as gate's override receives `--base`. Left: that is the registry's rule for every built-in with its own check (D-045 for gate); a step's `before:`/`after:` still passes the id alone.
