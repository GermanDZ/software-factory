# T-116 ship notes

## Not checked

- Nit: who started the two paid runs. D-211 §1 gives them to a person at a terminal; the commit that adds the reports (f3e4046b) says a Claude session started both at the owner's request, from a clean worktree at `v0.3.0`. This build started neither. It checked that the worktree `../software-factory-bench/v0.3.0-src` is clean at the tag's commit (171d4fa6), and that both committed files are byte for byte the runs' `report.json` (`shasum`). D-211 is left as accepted: its reason, that a build session cannot hold the command, still stands.
