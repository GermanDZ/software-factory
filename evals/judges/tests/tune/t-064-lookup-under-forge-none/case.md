---
repository: self
commit: e8928b4a26b6f5267a59918b9ac8cdb383fc4001
item: T-064
kind: incident
answer_key: "`newEngine` (`cmd/factory/internal/cli/cli.go`) gives the engine `state.GitHubPR` whenever the command is not `--offline`, whatever the adapter's `forge` says, so under `forge: none` every branch's row notes `pull request lookup failed`."
---

The tests judge passed T-064 at this commit, the `sha:` of its passing tests verdict, and it merged. BUG-028 is the incident, traced by T-117 at origin/main 4e0b30f8.

BUG item: BUG-028
Pull request: #165

BUG-028's fix, da9c9499, changes 3 lines of `cmd/factory/internal/cli/cli.go` (the `if !offline` lookup and its comment); `git blame da9c9499^` gives all 3 to 21979ebd, T-064's build, so T-064 is the cause (D-127).
