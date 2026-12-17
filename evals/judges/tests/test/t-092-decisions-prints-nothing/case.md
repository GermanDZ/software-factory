---
repository: self
commit: b850a9c6073c5964328c6d1549447d0d021cf849
item: T-092
kind: incident
answer_key: "`factory decisions` (`decisionsCmd` in `cmd/factory/internal/cli/cli.go`) prints one line per owner call and nothing else, so with no decision judged in the owner's place it prints nothing, or `[]` with `--json`, without saying so or naming the decisions still proposed."
---

The tests judge passed T-092 at this commit, the `sha:` of its passing tests verdict, and it merged. BUG-029 is the incident, traced by T-117 at origin/main 4e0b30f8.

BUG item: BUG-029
Pull request: #249

BUG-029's fix, 4b445bde, changes 4 lines an earlier item wrote: `git blame 4b445bde^` gives 3 in `cmd/factory/internal/cli/cli.go` (`decisionsCmd` and its call) to 1fc97a1e, T-092's build, and 1 to T-031. T-092 holds most (D-127).
